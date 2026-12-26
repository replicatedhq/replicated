package channel

import (
	"testing"

	"github.com/replicatedhq/replicated/cli/internal/cmdutil"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
)

func TestChannelUpdateRequiresExplicitSetting(t *testing.T) {
	parent := &cobra.Command{Use: "channel"}
	(New(&cmdutil.IOStreams{}, &cmdutil.Remote{}, &cmdutil.Application{})).InitChannelUpdate(parent)
	c := parent.Commands()[0]
	require.Error(t, c.ValidateRequiredFlags())
	require.NoError(t, c.ParseFlags([]string{"--semantic-versioning=false"}))
	require.NoError(t, c.ValidateRequiredFlags())
}
