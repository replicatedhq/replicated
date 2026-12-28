package cmd

import (
	"io"
	"os"
	"path/filepath"
	"testing"
	"text/tabwriter"

	"github.com/replicatedhq/replicated/cli/internal/cmdutil"
	"github.com/stretchr/testify/require"
)

func TestOfflineCreate(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("REPLICATED_OUTPUT", "table")
	require.NoError(t, os.Mkdir("manifests", 0700))
	require.NoError(t, os.WriteFile("manifests/example.yaml", []byte("apiVersion: v1\nkind: ConfigMap\nmetadata:\n  name: test\n"), 0600))
	deps := &Commands{IOStreams: cmdutil.IOStreams{Stdout: io.Discard, Stderr: io.Discard, Writer: tabwriter.NewWriter(io.Discard, 0, 0, 1, ' ', 0)}}
	root := deps.Root()
	root.SetArgs([]string{"release", "create", "--dir", "manifests", "--no-upload", "--output-dir", "out"})
	require.NoError(t, root.ExecuteContext(t.Context()))
	require.FileExists(t, filepath.Join("out", "release.json"))
	require.Nil(t, deps.API)
	require.Nil(t, deps.Cache)
}
