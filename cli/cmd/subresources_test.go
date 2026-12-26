package cmd

import (
	"testing"

	"github.com/replicatedhq/replicated/cli/cmd/customer"
	"github.com/replicatedhq/replicated/cli/internal/cmdutil"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
)

func TestNestedResources(t *testing.T) {
	r := New(&cmdutil.Dependencies{})
	root := &cobra.Command{Use: "replicated"}
	channel := &cobra.Command{Use: "channel"}
	root.AddCommand(channel)
	r.initSubresources(customer.New(r.Dependencies).InitCustomersCommand(root), channel)
	for _, path := range [][]string{{"customer", "instance", "get"}, {"customer", "instance", "tag"}, {"customer", "instance", "ls"}, {"channel", "image", "list"}, {"channel", "release", "list"}, {"channel", "release", "demote"}, {"channel", "release", "un-demote"}} {
		c, _, err := root.Find(path)
		require.NoError(t, err)
		require.True(t, c.Runnable())
		require.Error(t, c.ValidateArgs(nil))
	}
	get, _, err := root.Find([]string{"customer", "instance", "get"})
	require.NoError(t, err)
	require.NoError(t, get.ValidateArgs([]string{"Acme", "prod"}))
	require.Equal(t, "Acme", get.Flag("customer").Value.String())
	require.Equal(t, "prod", get.Flag("instance").Value.String())
	images, _, err := root.Find([]string{"channel", "image", "list"})
	require.NoError(t, err)
	require.NoError(t, images.ValidateArgs([]string{"Stable"}))
	require.NoError(t, images.ValidateRequiredFlags())
	require.Equal(t, "Stable", images.Flag("channel").Value.String())
}
