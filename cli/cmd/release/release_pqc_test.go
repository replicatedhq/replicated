package release

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"text/tabwriter"

	"github.com/replicatedhq/replicated/cli/internal/cmdutil"

	"github.com/replicatedhq/replicated/pkg/kotsclient"
	"github.com/replicatedhq/replicated/pkg/platformclient"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestReleasePQCAttachUsesServerUploadLimit(t *testing.T) {
	cbom := append(bytes.Repeat([]byte{' '}, 5<<20), `{"bomFormat":"CycloneDX","specVersion":"1.6"}`...)
	digest := fmt.Sprintf("%x", sha256.Sum256(cbom))
	filename := filepath.Join(t.TempDir(), "cbom.json")
	require.NoError(t, os.WriteFile(filename, cbom, 0600))

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		assert.Equal(t, "backend", req.URL.Query().Get("service"))
		hash := sha256.New()
		n, err := io.Copy(hash, req.Body)
		assert.NoError(t, err)
		assert.Equal(t, int64(len(cbom)), n)
		assert.Equal(t, digest, fmt.Sprintf("%x", hash.Sum(nil)))
		w.WriteHeader(http.StatusCreated)
		fmt.Fprintf(w, `{"sha256":%q}`, digest)
	}))
	defer server.Close()

	var stdout bytes.Buffer
	r := New(&cmdutil.Dependencies{
		Writer:  tabwriter.NewWriter(&stdout, 0, 0, 1, ' ', 0),
		AppID:   "test-app",
		KotsAPI: &kotsclient.VendorV3Client{HTTPClient: *platformclient.NewHTTPClient(server.URL, "test-token")},
	})
	release := &cobra.Command{Use: "release"}
	r.InitReleasePQC(release)
	release.SetArgs([]string{"attach", "cbom", "42", "--service", "backend", "--file", filename})
	require.NoError(t, release.ExecuteContext(t.Context()))
	require.Equal(t, digest+"\n", stdout.String())
}

func TestReleaseAttachCBOMGenerate(t *testing.T) {
	for _, test := range []struct {
		name                 string
		complete, skipAttach bool
	}{
		{name: "attaches complete check", complete: true},
		{name: "attaches partial check"},
		{name: "prints without attaching", complete: true, skipAttach: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			complete := test.complete
			t.Chdir(t.TempDir())
			runGit := func(args ...string) string {
				t.Helper()
				output, err := exec.Command("git", args...).CombinedOutput()
				require.NoError(t, err, string(output))
				return strings.TrimSpace(string(output))
			}
			runGit("init", "-q")
			runGit("remote", "add", "origin", "git@github.com:example/vendor-app.git")
			const source = "package signer\nimport \"crypto/rsa\"\n"
			require.NoError(t, os.WriteFile("signer.go", []byte(source), 0600))
			require.NoError(t, os.WriteFile(".doomerignore", []byte("private.go\n"), 0600))
			require.NoError(t, os.WriteFile("private.go", []byte("package secret"), 0600))
			runGit("add", ".")
			runGit("-c", "user.name=Test", "-c", "user.email=test@example.com", "commit", "-qm", "fixture")
			commit := runGit("rev-parse", "HEAD")
			require.NoError(t, os.WriteFile("signer.go", []byte("package uncommitted"), 0600))
			var calls atomic.Int32
			uploads := make(chan []byte, 1)
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				call := calls.Add(1)
				assert.Equal(t, "backend", req.URL.Query().Get("service"))
				body, err := io.ReadAll(req.Body)
				assert.NoError(t, err)
				assessment, outcome := "unassessed", "unassessed"
				if complete {
					assessment, outcome = "subq", "uncertain"
				}
				switch req.URL.Path {
				case "/v3/app/test-app/release/42/pqc/cbom/generate":
					if req.Method == http.MethodPost {
						assert.Equal(t, int32(1), call)
						var input kotsclient.PQCCheckInput
						assert.NoError(t, json.Unmarshal(body, &input))
						assert.Equal(t, "example/vendor-app", input.Repository)
						assert.Equal(t, commit, input.Commit)
						assert.Contains(t, input.Diff, "diff --git a/signer.go b/signer.go")
						assert.Contains(t, input.Diff, "+package signer")
						assert.NotContains(t, input.Diff, "package uncommitted")
						assert.NotContains(t, input.Diff, "package secret")
						w.WriteHeader(http.StatusCreated)
						fmt.Fprint(w, `{"check_id":"check-123","check":{}}`)
						return
					}
					assert.Equal(t, http.MethodGet, req.Method)
					assert.Equal(t, int32(2), call)
					assert.Equal(t, "check-123", req.URL.Query().Get("check_id"))
					fmt.Fprintf(w, `{"check_id":"check-123","check":{"version":1,"category":"pqc","scope":"diff","repository":"example/vendor-app","commit":%q,"complete":%t,"files_screened":1,"assessment":%q,"findings":[{"path":"signer.go","line":2,"side":"base","rule_id":"pqc-classical-public-key","outcome":%q}]}}`, commit, complete, assessment, outcome)
				case "/v3/app/test-app/release/42/pqc/cbom":
					assert.Equal(t, int32(3), call)
					uploads <- body
					w.WriteHeader(http.StatusCreated)
					fmt.Fprint(w, `{"sha256":"receipt"}`)
				default:
					t.Errorf("unexpected request: %s", req.URL.Path)
					w.WriteHeader(http.StatusNotFound)
				}
			}))
			defer server.Close()
			var stdout, stderr bytes.Buffer
			r := New(&cmdutil.Dependencies{
				Stdout:  &stdout,
				AppID:   "test-app",
				KotsAPI: &kotsclient.VendorV3Client{HTTPClient: *platformclient.NewHTTPClient(server.URL, "test-token")},
			})
			release := &cobra.Command{Use: "release"}
			r.InitReleasePQC(release)
			args := []string{"attach", "cbom", "42", "--service", "backend", "--generate"}
			if test.skipAttach {
				args = append(args, "--skip-attach")
			}
			release.SetArgs(args)
			release.SetOut(&stderr)
			release.SetErr(&stderr)
			require.NoError(t, release.ExecuteContext(t.Context()))
			assert.NotContains(t, stderr.String(), "Created Doomer PQC check")
			if test.skipAttach {
				assert.Equal(t, int32(2), calls.Load())
				assert.Empty(t, uploads)
				assert.NotContains(t, stderr.String(), "Attached CBOM")
			} else {
				assert.Equal(t, int32(3), calls.Load())
				require.Len(t, uploads, 1)
				assert.Equal(t, stdout.Bytes(), <-uploads)
				assert.Contains(t, stderr.String(), "Attached CBOM for backend to release 42 (SHA-256 receipt)")
			}
			assessment, outcome := "unassessed", "unassessed"
			if complete {
				assessment, outcome = "subq", "uncertain"
			}
			var bom struct {
				Format       string `json:"bomFormat"`
				Components   []json.RawMessage
				Compositions []struct{ Aggregate string }
				Metadata     struct {
					Properties []struct{ Name, Value string }
				}
			}
			assert.NoError(t, json.Unmarshal(stdout.Bytes(), &bom))
			assert.Equal(t, "CycloneDX", bom.Format)
			assert.Empty(t, bom.Components)
			assert.Len(t, bom.Compositions, 1)
			if len(bom.Compositions) == 1 {
				assert.Equal(t, "incomplete", bom.Compositions[0].Aggregate)
			}
			properties := map[string]string{}
			for _, property := range bom.Metadata.Properties {
				properties[property.Name] = property.Value
			}
			assert.Equal(t, fmt.Sprint(complete), properties["doomer:scan:screening-complete"])
			assert.Equal(t, assessment, properties["doomer:scan:assessment"])
			var finding kotsclient.PQCFinding
			assert.NoError(t, json.Unmarshal([]byte(properties["doomer:scan:finding"]), &finding))
			assert.Equal(t, "base", finding.Side)
			assert.Equal(t, outcome, finding.Outcome)
			assert.NotContains(t, stdout.String(), "package signer")
		})
	}
}

func TestPQCGitOutputPreservesDiagnostics(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("LC_ALL", "C")
	_, err := pqcGitOutput(exec.CommandContext(t.Context(), "git", "rev-parse", "HEAD"))
	require.ErrorContains(t, err, "not a git repository")
	var exit *exec.ExitError
	require.ErrorAs(t, err, &exit)
}
