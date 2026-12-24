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
	"testing"

	"github.com/replicatedhq/replicated/pkg/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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
