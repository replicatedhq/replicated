package cluster

import (
	"testing"

	"github.com/replicatedhq/replicated/cli/internal/cmdutil"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
)

func TestClusterWatchRejectsFilter(t *testing.T) {
	cmd := (New(&cmdutil.IOStreams{}, &cmdutil.Remote{}, &cmdutil.Application{})).InitClusterList(&cobra.Command{})
	require.NoError(t, cmd.ParseFlags([]string{"--watch", "--filter", "foo"}))
	require.ErrorContains(t, cmd.PreRunE(cmd, nil), "--watch cannot be combined")
}
