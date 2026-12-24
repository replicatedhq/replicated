package cmd

import (
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
	"os"
	"strings"
	"testing"
)

func TestManifestFromStdin(t *testing.T) {
	r := runners{stdin: strings.NewReader("kind: Example")}
	dir, err := r.stageManifest("-")
	require.NoError(t, err)
	defer os.RemoveAll(dir)
	spec, err := makeReleaseFromDir(dir)
	require.NoError(t, err)
	require.Contains(t, spec, "manifest.yaml")
	require.Contains(t, spec, "kind: Example")
}
func TestFileFlagAliases(t *testing.T) {
	for _, key := range []string{"--definition", "--file", "-f"} {
		r := runners{stdin: strings.NewReader("{}")}
		cmd := r.InitPolicyCreate(&cobra.Command{})
		require.NoError(t, cmd.ParseFlags([]string{key, "-", "--name", "test"}))
		require.NoError(t, cmd.ValidateRequiredFlags())
		require.True(t, cmd.Flags().Changed("file"))
	}
}
