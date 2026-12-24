package integration

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestImageAccessPolicyRequiresEligibleApp(t *testing.T) {
	home := t.TempDir()
	dir := filepath.Join(home, ".replicated", "cache")
	require.NoError(t, os.MkdirAll(dir, 0700))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "replicated.cache"), []byte(`{"apps":[{"id":"app-id","slug":"example","scheduler":"kots"}]}`), 0600))
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v3/apps" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL)
			http.NotFound(w, r)
			return
		}
		io.WriteString(w, `{"apps":[{"id":"app-id","slug":"example","isKotsApp":false}]}`)
	}))
	defer server.Close()
	for _, args := range [][]string{
		{"app", "image-access-policy", "get"},
		{"app", "image-access-policy", "set", "--file", "-"},
		{"customer", "image-access-policy", "get", "customer-id"},
		{"customer", "image-access-policy", "set", "customer-id", "--file", "-"},
		{"customer", "image-access-policy", "clear", "customer-id"},
	} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			cmd := getCommand(append(args, "--app", "app-id"), server)
			cmd.Env = append(cmd.Env, "HOME="+home)
			cmd.Stdin = strings.NewReader("{}")
			out, err := cmd.CombinedOutput()
			require.Error(t, err)
			require.Contains(t, string(out), "image access policies require a KOTS app")
		})
	}
}

func TestImageAccessPolicyResolvesEligibleSlug(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v3/apps", func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"apps":[{"id":"app-id","slug":"example","isKotsApp":true}]}`)
	})
	mux.HandleFunc("GET /v3/app/app-id/image_access_policy", func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"policy":"{}"}`)
	})
	server := httptest.NewServer(mux)
	defer server.Close()
	cmd := getCommand([]string{"app", "image-access-policy", "get", "--app", "example"}, server)
	cmd.Env = append(cmd.Env, "HOME="+t.TempDir())
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, string(out))
	require.JSONEq(t, "{}", string(out))
}
