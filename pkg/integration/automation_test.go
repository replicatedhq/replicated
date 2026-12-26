package integration

import (
	"github.com/stretchr/testify/require"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestAppDeleteAutomation(t *testing.T) {
	var deletes atomic.Int32
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v3/apps", func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"apps":[{"id":"a","slug":"example"}]}`)
	})
	mux.HandleFunc("DELETE /v3/app/a", func(w http.ResponseWriter, r *http.Request) { deletes.Add(1); w.WriteHeader(http.StatusOK) })
	server := httptest.NewServer(mux)
	defer server.Close()
	for _, tt := range []struct {
		flags  []string
		fails  bool
		writes int32
	}{
		{nil, true, 0}, {[]string{"-y", "--dry-run"}, false, 0}, {[]string{"--yes"}, false, 1},
	} {
		cmd := getCommand(append([]string{"app", "rm", "example", "--non-interactive"}, tt.flags...), server)
		cmd.Env = append(cmd.Env, "HOME="+t.TempDir())
		out, err := cmd.CombinedOutput()
		if tt.fails {
			require.Error(t, err)
			require.Contains(t, string(out), "--non-interactive")
		} else {
			require.NoError(t, err, string(out))
		}
		require.Equal(t, tt.writes, deletes.Load())
	}
}
