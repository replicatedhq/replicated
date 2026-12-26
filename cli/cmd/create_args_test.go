package cmd

import (
	"testing"

	"github.com/replicatedhq/replicated/cli/cmd/channel"
	"github.com/replicatedhq/replicated/cli/cmd/customer"
	"github.com/replicatedhq/replicated/cli/cmd/model"
	"github.com/replicatedhq/replicated/cli/cmd/registry"
	"github.com/replicatedhq/replicated/cli/internal/cmdutil"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
)

func TestRejectIgnoredCreateArguments(t *testing.T) {
	deps := &cmdutil.Dependencies{}
	for _, init := range []func(*cobra.Command){
		channel.New(deps).InitChannelCreate,
		func(parent *cobra.Command) { model.New(deps).InitCollectionCreate(parent) },
		func(parent *cobra.Command) { customer.New(deps).InitCustomersCreateCommand(parent) },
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
	c := registry.New(&cmdutil.Dependencies{}).InitRegistryRemove(&cobra.Command{})
	require.Error(t, c.ValidateArgs(nil))
	require.NoError(t, c.ValidateArgs([]string{"one"}))
	require.Error(t, c.ValidateArgs([]string{"one", "two"}))
}
