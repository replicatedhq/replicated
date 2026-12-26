package cmd

import (
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
	"testing"
)

func TestRejectIgnoredCreateArguments(t *testing.T) {
	r := &runners{}
	for _, init := range []func(*cobra.Command){
		r.InitChannelCreate,
		func(parent *cobra.Command) { r.InitCollectionCreate(parent) },
		func(parent *cobra.Command) { r.InitCustomersCreateCommand(parent) },
	} {
		parent := &cobra.Command{Use: "resource"}
		init(parent)
		c := parent.Commands()[0]
		require.ErrorContains(t, c.ValidateArgs([]string{"Acme"}), "--name")
		require.Error(t, c.ValidateArgs(nil))
		require.NoError(t, c.Flags().Set("name", "  "))
		require.Error(t, c.ValidateArgs(nil))
		require.NoError(t, c.Flags().Set("name", "Acme"))
		require.ErrorContains(t, c.ValidateArgs([]string{"extra"}), "extra")
		require.NoError(t, c.ValidateArgs(nil))
	}
}

func TestRegistryRemovalArity(t *testing.T) {
	c := (&runners{}).InitRegistryRemove(&cobra.Command{})
	require.Error(t, c.ValidateArgs(nil))
	require.NoError(t, c.ValidateArgs([]string{"one"}))
	require.Error(t, c.ValidateArgs([]string{"one", "two"}))
}
