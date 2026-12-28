package cmd

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDoctorOffline(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, broken := range []bool{false, true} {
		if broken {
			require.NoError(t, os.WriteFile(".replicated", []byte("charts: ["), 0600))
		}
		var out bytes.Buffer
		root, err := NewRootCommand(nil, &out, io.Discard)
		require.NoError(t, err)
		root.SetArgs([]string{"doctor", "--offline", "-o", "json"})
		err = root.ExecuteContext(t.Context())
		require.Equal(t, broken, err != nil)
		var checks []diagnostic
		require.NoError(t, json.Unmarshal(out.Bytes(), &checks))
		require.NotEmpty(t, checks)
	}
}

func TestDoctorChecksRegistryOnRequest(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/user/features":
			fmt.Fprint(w, "{}")
		case "/v3/external_registry/test":
			fmt.Fprint(w, `{"status":401}`)
		default:
			t.Errorf("unexpected request %s", r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	t.Chdir(t.TempDir())
	t.Setenv("REPLICATED_API_ORIGIN", server.URL)
	t.Setenv("REPLICATED_APP", "")
	t.Setenv("HOME", t.TempDir())
	var out bytes.Buffer
	root, err := NewRootCommand(nil, &out, io.Discard)
	require.NoError(t, err)
	root.SetArgs([]string{"doctor", "--registry", "example.com", "--image", "demo", "--token", "secret", "--output", "json"})
	require.Error(t, root.ExecuteContext(t.Context()))
	require.NotContains(t, out.String(), "secret")
	var checks []diagnostic
	require.NoError(t, json.Unmarshal(out.Bytes(), &checks))
	require.Equal(t, "Registry", checks[len(checks)-1].Check)
	require.Equal(t, "FAIL", checks[len(checks)-1].Status)
}
