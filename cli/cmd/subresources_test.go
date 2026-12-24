package cmd

import (
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
	"testing"
)

func TestNestedResources(t *testing.T) {
	r := &runners{}
	root := &cobra.Command{Use: "replicated"}
	channel := &cobra.Command{Use: "channel"}
	root.AddCommand(channel)
	r.initSubresources(r.InitCustomersCommand(root), channel)
	for _, path := range [][]string{{"customer", "instance", "get"}, {"customer", "instance", "tag"}, {"customer", "instance", "ls"}, {"channel", "image", "list"}, {"channel", "release", "list"}, {"channel", "release", "demote"}, {"channel", "release", "un-demote"}} {
		c, _, err := root.Find(path)
		require.NoError(t, err)
		require.True(t, c.Runnable())
		require.Error(t, c.ValidateArgs(nil))
	}
	get, _, err := root.Find([]string{"customer", "instance", "get"})
	require.NoError(t, err)
	require.NoError(t, get.ValidateArgs([]string{"Acme", "prod"}))
	require.Equal(t, "Acme", r.args.instanceInspectCustomer)
	require.Equal(t, "prod", r.args.instanceInspectInstance)
	images, _, err := root.Find([]string{"channel", "image", "list"})
	require.NoError(t, err)
	require.NoError(t, images.ValidateArgs([]string{"Stable"}))
	require.NoError(t, images.ValidateRequiredFlags())
	require.Equal(t, "Stable", r.args.releaseImageLSChannel)
}
