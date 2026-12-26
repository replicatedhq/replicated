package policy

import (
	"strings"
	"testing"

	"github.com/replicatedhq/replicated/cli/internal/cmdutil"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
)

func TestFileFlagAliases(t *testing.T) {
	for _, key := range []string{"--definition", "--file", "-f"} {
		r := New(&cmdutil.IOStreams{Stdin: strings.NewReader("{}")}, &cmdutil.Remote{})
		cmd := r.InitPolicyCreate(&cobra.Command{})
		require.NoError(t, cmd.ParseFlags([]string{key, "-", "--name", "test"}))
		require.NoError(t, cmd.ValidateRequiredFlags())
		require.True(t, cmd.Flags().Changed("file"))
	}
}
