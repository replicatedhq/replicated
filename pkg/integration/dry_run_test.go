package integration

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDeletePreviewResolvesTarget(t *testing.T) {
	for _, tc := range []struct{ command, path, response, target, action string }{
		{"app", "/v3/apps", `{"apps":[{"slug":"test","id":"app-1"}]}`, "app-1", "delete app"},
		{"registry", "/v3/external_registries", `{"external_registries":[{"endpoint":"test"}]}`, "test", "remove registry"},
		{"model", "/v3/models", `{"models":[{"name":"test"}]}`, "test", "delete model"},
		{"model collection", "/v3/models/collections", `{"collections":[{"id":"test"}]}`, "test", "remove collection"},
	} {
		t.Run(tc.command, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != "GET" || r.URL.Path != tc.path {
					t.Errorf("unexpected request %s %s", r.Method, r.URL)
					http.NotFound(w, r)
					return
				}
				io.WriteString(w, tc.response)
			}))
			defer server.Close()
			for _, target := range []string{"test", "missing"} {
				cmd := getCommand(append(strings.Fields(tc.command), "rm", target, "--dry-run", "--output", "json"), server)
				cmd.Env = append(cmd.Env, "HOME="+t.TempDir())
				out, err := cmd.CombinedOutput()
				if target == "missing" {
					require.Error(t, err)
					require.Contains(t, strings.ToLower(string(out)), "not found")
					continue
				}
				require.NoError(t, err, "%s", out)
				require.JSONEq(t, `{"action":"`+tc.action+`","target":"`+tc.target+`"}`, string(out))
			}
		})
	}
}
