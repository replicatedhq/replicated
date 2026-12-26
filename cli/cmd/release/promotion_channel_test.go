package release

import (
	"testing"

	"github.com/replicatedhq/replicated/cli/internal/cmdutil"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
)

func TestPromotionChannel(t *testing.T) {
	for _, args := range [][]string{{"1", "Stable"}, {"1", "-c", "Stable"}, {"1", "--channel", "Stable"}, {"1", "Stable", "--channel", "Other"}, {"1"}} {
		parent := &cobra.Command{Use: "release"}
		(New(&cmdutil.IOStreams{}, &cmdutil.Remote{}, &cmdutil.Application{})).InitReleasePromote(parent)
		c := parent.Commands()[0]
		require.NoError(t, c.ParseFlags(args))
		got, err := promotionChannel(c, c.Flags().Args())
		if len(args) == 1 || len(args) == 4 {
			require.Error(t, err)
		} else {
			require.NoError(t, err)
			require.Equal(t, "Stable", got)
		}
	}
}
func TestPromotionFlagsConflict(t *testing.T) {
	c := &cobra.Command{Use: "create", Run: func(*cobra.Command, []string) { t.Fatal("unexpected promotion") }, SilenceUsage: true, SilenceErrors: true}
	var target string
	c.Flags().StringVar(&target, "promote", "", "")
	cmdutil.BindPromoteTo(c, &target)
	c.SetArgs([]string{"--promote", "Beta", "--promote-to", "Stable"})
	require.Error(t, c.Execute())
}
