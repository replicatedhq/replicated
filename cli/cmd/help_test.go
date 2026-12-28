package cmd

import (
	"bytes"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
)

func TestGuidedHelp(t *testing.T) {
	var out bytes.Buffer
	root, err := NewRootCommand(nil, &out, &out)
	require.NoError(t, err)
	require.NoError(t, root.Help())
	for _, label := range []string{"Get started:", "replicated app list", "Releases:", "Testing:", "Account and configuration:"} {
		require.Contains(t, out.String(), label)
	}
	for _, c := range root.Commands() {
		if c.IsAvailableCommand() {
			require.Contains(t, out.String(), c.Short)
		}
	}
	child := &cobra.Command{Use: "demo", Run: func(*cobra.Command, []string) {}}
	child.Flags().String("name", "", "Example")
	require.NoError(t, child.MarkFlagRequired("name"))
	root.AddCommand(child)
	out.Reset()
	require.NoError(t, child.Help())
	require.Contains(t, out.String(), "Required flags: --name")
	require.NotContains(t, out.String(), "Get started:")
}
