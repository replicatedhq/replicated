package cmd

import (
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
	"testing"
)

func TestCanonicalVerbs(t *testing.T) {
	root := &cobra.Command{Use: "root"}
	for old, verb := range map[string]string{"ls": "list", "inspect": "get", "rm": "delete"} {
		group := &cobra.Command{Use: "resource"}
		leaf := &cobra.Command{Use: old + " NAME", Aliases: []string{verb}}
		group.AddCommand(leaf)
		root.AddCommand(group)
		canonicalizeVerbs(root)
		require.Equal(t, verb+" NAME", leaf.Use)
		for _, v := range []string{old, verb} {
			got, _, err := root.Find([]string{"resource", v})
			require.NoError(t, err)
			require.Same(t, leaf, got)
		}
		root.RemoveCommand(group)
	}
}
func TestChannelUpdateRequiresExplicitSetting(t *testing.T) {
	parent := &cobra.Command{Use: "channel"}
	(&runners{}).initChannelUpdate(parent)
	c := parent.Commands()[0]
	require.Error(t, c.ValidateRequiredFlags())
	require.NoError(t, c.ParseFlags([]string{"--semantic-versioning=false"}))
	require.NoError(t, c.ValidateRequiredFlags())
}
