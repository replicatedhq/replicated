package cmd

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

// Both the initial ID lookup and the name fallback must use the same
// configured Vendor API origin and token as the kubeconfig request.
func TestClusterKubeconfigUsesConfiguredVendorAPI(t *testing.T) {
	for _, selector := range []string{"testid", "testname"} {
		t.Run(selector, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				if req.Header.Get("Authorization") != "test-token" {
					http.Error(w, "wrong credentials", http.StatusUnauthorized)
					return
				}
				switch req.URL.Path {
				case "/vendor/v3/cluster/testname":
					http.NotFound(w, req)
				case "/vendor/v3/cluster/testid":
					fmt.Fprint(w, `{"cluster":{"id":"testid","name":"testname"}}`)
				case "/vendor/v3/clusters":
					if req.URL.Query().Get("currentPage") == "0" {
						fmt.Fprint(w, `{"clusters":[{"id":"testid","name":"testname"}],"totalClusters":1}`)
					} else {
						fmt.Fprint(w, `{"clusters":[],"totalClusters":1}`)
					}
				case "/vendor/v3/cluster/testid/kubeconfig":
					fmt.Fprint(w, `{"kubeconfig":"a3ViZQ=="}`)
				default:
					t.Errorf("unexpected path %s", req.URL.Path)
					http.NotFound(w, req)
				}
			}))
			defer server.Close()
			t.Setenv("REPLICATED_API_ORIGIN", server.URL+"/vendor")
			t.Setenv("REPLICATED_OUTPUT", "table")
			var out bytes.Buffer
			root, err := NewRootCommand(nil, &out, io.Discard)
			require.NoError(t, err)
			root.SetArgs([]string{"cluster", "kubeconfig", selector, "--stdout", "--token", "test-token"})
			require.NoError(t, root.ExecuteContext(t.Context()))
			require.Equal(t, "kube", out.String())
		})
	}
}
