package cmd

import (
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
)

func TestCanonicalVerbs(t *testing.T) {
	root, err := NewRootCommand(nil, nil, nil)
	require.NoError(t, err)
	var visit func(*cobra.Command)
	visit = func(c *cobra.Command) {
		for _, child := range c.Commands() {
			require.NotContains(t, []string{"ls", "inspect", "rm", "show"}, child.Name())
			for _, alias := range child.Aliases {
				got, _, err := c.Find([]string{alias})
				require.NoError(t, err)
				require.Same(t, child, got)
			}
			visit(child)
		}
	}
	visit(root)
	for _, pair := range [][3]string{{"release", "inspect", "get"}, {"app", "ls", "list"}, {"cluster", "rm", "delete"}, {"default", "show", "get"}} {
		c, _, err := root.Find(pair[:2])
		require.NoError(t, err)
		require.Equal(t, pair[2], c.Name())
	}
}
