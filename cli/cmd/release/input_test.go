package release

import (
	"os"
	"strings"
	"testing"

	"github.com/replicatedhq/replicated/cli/internal/cmdutil"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
)

func TestManifestFromStdin(t *testing.T) {
	r := New(&cmdutil.IOStreams{Stdin: strings.NewReader("kind: Example")}, &cmdutil.Remote{}, &cmdutil.Application{})
	dir, err := r.StageManifest("-")
	require.NoError(t, err)
	defer os.RemoveAll(dir)
	spec, err := cmdutil.MakeReleaseFromDir(dir)
	require.NoError(t, err)
	require.Contains(t, spec, "manifest.yaml")
	require.Contains(t, spec, "kind: Example")
}
func TestReleaseLintRejectsMultipleSources(t *testing.T) {
	for _, flag := range []string{"--file", "--dir", "--yaml-file", "--yaml-dir", "-f"} {
		t.Run(flag, func(t *testing.T) {
			parent := &cobra.Command{Use: "release", SilenceErrors: true}
			(New(&cmdutil.IOStreams{}, &cmdutil.Remote{}, &cmdutil.Application{})).InitReleaseLint(parent)
			parent.SetArgs([]string{"lint", flag, "input", "--chart", "chart.tgz"})
			require.ErrorContains(t, parent.Execute(), "[file dir chart]")
		})
	}
}
