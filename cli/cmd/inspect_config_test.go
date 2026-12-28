package cmd

import (
	"bytes"
	"io"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestExplainConfig(t *testing.T) {
	t.Setenv("REPLICATED_APP", "app-env")
	t.Setenv("REPLICATED_API_TOKEN", "private-token")
	t.Setenv("REPLICATED_API_ORIGIN", "https://user:secret@example.test/vendor?private-token")
	var out bytes.Buffer
	root, err := NewRootCommand(nil, &out, io.Discard)
	require.NoError(t, err)
	root.SetArgs([]string{"config", "explain", "--app", "app-flag", "--output", "json"})
	require.NoError(t, root.ExecuteContext(t.Context()))
	for _, v := range []string{"private-token", "secret", "app-env"} {
		require.NotContains(t, out.String(), v)
	}
	for _, v := range []string{"app-flag", "--app", "REPLICATED_API_TOKEN", "https://example.test/vendor"} {
		require.Contains(t, out.String(), v)
	}
}
