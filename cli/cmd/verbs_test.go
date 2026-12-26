package cmd

import (
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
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
