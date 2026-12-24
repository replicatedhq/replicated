package integration

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"

	"github.com/replicatedhq/replicated/pkg/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"helm.sh/helm/v3/pkg/chart/loader"
)

func TestReleaseCreate(t *testing.T) {
	for _, format := range []string{"table", "json"} {
		t.Run(format, func(t *testing.T) {
			mux := http.NewServeMux()
			mux.HandleFunc("GET /v3/apps", func(w http.ResponseWriter, r *http.Request) {
				io.WriteString(w, `{"apps":[{"id":"app-123","name":"Test App","slug":"test-app"}]}`)
			})
			mux.HandleFunc("POST /v3/app/app-123/release", func(w http.ResponseWriter, r *http.Request) {
				var request types.KotsCreateReleaseRequest
				if !assert.NoError(t, json.NewDecoder(r.Body).Decode(&request)) {
					return
				}
				gz, err := gzip.NewReader(bytes.NewReader(request.SpecGzip))
				if !assert.NoError(t, err) {
					return
				}
				defer gz.Close()
				spec, err := io.ReadAll(gz)
				assert.NoError(t, err)
				assert.Contains(t, string(spec), "app.yaml")
				w.WriteHeader(http.StatusCreated)
				io.WriteString(w, `{"release":{"appId":"app-123","sequence":42}}`)
			})
			mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
				t.Errorf("unexpected request %s %s", r.Method, r.URL)
				http.NotFound(w, r)
			})
			server := httptest.NewServer(mux)
			defer server.Close()
			dir := t.TempDir()
			manifest := "apiVersion: kots.io/v1beta1\nkind: Application\nmetadata:\n  name: test-app\nspec:\n  title: Test App\n"
			require.NoError(t, os.WriteFile(filepath.Join(dir, "app.yaml"), []byte(manifest), 0644))
			cmd := getCommand([]string{"release", "create", "--yaml-dir", dir, "--output", format}, server)
			cmd.Env = append(cmd.Env, "REPLICATED_APP=test-app", "HOME="+t.TempDir())
			out, err := cmd.CombinedOutput()
			require.NoError(t, err, string(out))
			if format == "json" {
				assert.JSONEq(t, `{"sequence":42,"appId":"app-123"}`, string(out))
			} else {
				assert.Contains(t, string(out), "Creating Release")
				assert.Contains(t, string(out), "SEQUENCE: 42")
			}
		})
	}
}

func TestReleaseCreateAndPromoteWithoutHelmCLI(t *testing.T) {
	dir := t.TempDir()
	for path, contents := range map[string]string{
		".replicated": "appSlug: test-app\ncharts:\n  - path: ./parent\n",
		"parent/Chart.yaml": `apiVersion: v2
name: parent
version: 1.0.0
dependencies:
  - name: child
    version: 1.0.0
    repository: file://../child
`,
		"child/Chart.yaml": "apiVersion: v2\nname: child\nversion: 1.0.0\n",
	} {
		name := filepath.Join(dir, path)
		require.NoError(t, os.MkdirAll(filepath.Dir(name), 0755))
		require.NoError(t, os.WriteFile(name, []byte(contents), 0644))
	}

	var promoted atomic.Bool
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v3/apps", func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"apps":[{"id":"app-123","name":"Test App","slug":"test-app"}]}`)
	})
	mux.HandleFunc("GET /v3/app/app-123/channel/Stable", func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"channel":{"id":"ch-123","name":"Stable","channelSlug":"stable"}}`)
	})
	mux.HandleFunc("POST /v3/app/app-123/release", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
		io.WriteString(w, `{"release":{"appId":"app-123","sequence":42}}`)
	})
	mux.HandleFunc("POST /v3/app/app-123/release/42/promote", func(w http.ResponseWriter, r *http.Request) {
		promoted.Store(true)
		io.WriteString(w, `{}`)
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("unexpected request %s %s", r.Method, r.URL)
		http.NotFound(w, r)
	})
	server := httptest.NewServer(mux)
	defer server.Close()

	cmd := getCommand([]string{"release", "create", "--promote", "Stable"}, server)
	var err error
	cmd.Path, err = filepath.Abs(cmd.Path)
	require.NoError(t, err)
	cmd.Dir = dir
	cmd.Env = append(cmd.Env, "HOME="+dir, "PATH="+t.TempDir())
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, "%s", out)
	require.True(t, promoted.Load())
	chart, err := loader.Load(filepath.Join(dir, "parent", "parent-1.0.0.tgz"))
	require.NoError(t, err)
	require.Len(t, chart.Dependencies(), 1)
	assert.Equal(t, "child", chart.Dependencies()[0].Name())
}
