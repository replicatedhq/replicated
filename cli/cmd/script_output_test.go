package cmd

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"text/tabwriter"

	"github.com/replicatedhq/replicated/pkg/api"
	"github.com/stretchr/testify/require"
)

func TestQuietRelease(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requirePath := "/v3/app/id/release"
		if r.URL.Path != requirePath {
			http.NotFound(w, r)
			return
		}
		w.WriteHeader(201)
		fmt.Fprint(w, `{"release":{"sequence":42}}`)
	}))
	defer server.Close()
	t.Setenv("REPLICATED_OUTPUT", "table")
	var out bytes.Buffer
	deps := &Commands{}
	deps.Stdout = &out
	deps.Stderr = io.Discard
	deps.Writer = tabwriter.NewWriter(&out, 0, 0, 1, ' ', 0)
	deps.API = api.New(server.URL, "test")
	deps.AppID = "id"
	deps.Stdin = strings.NewReader("apiVersion: v1\nkind: ConfigMap\nmetadata:\n  name: test\n")
	root := deps.Root()
	root.SetArgs([]string{"release", "create", "--file", "-", "--quiet"})
	require.NoError(t, root.ExecuteContext(t.Context()))
	require.Equal(t, "42\n", out.String())
}
