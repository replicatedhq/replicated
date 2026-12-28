package network

import (
	"context"
	"fmt"

	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/cli/internal/cmdutil"
	"github.com/replicatedhq/replicated/pkg/api"
	"github.com/spf13/cobra"
)

func (r *Commands) InitNetworkCommand(parent *cobra.Command) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "network",
		Short: "Manage test networks for VMs and Clusters",
		Long: `The 'network' command allows you to manage and interact with networks used for testing purposes.
With this command you can list the networks in use by VMs and clusters.`,
		Example: `# List all networks
replicated network list

# Update a network with an airgap policy
replicated network update NETWORK_ID --policy airgap
`,
		Hidden: false,
	}
	parent.AddCommand(cmd)

	return cmd
}

func (r *Commands) completeNetworkNames(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	err := r.InitCompletionClient()
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	networks, err := r.API.ListNetworks(cmd.Context(), false, nil, nil)
	if err != nil {
		return nil, cobra.ShellCompDirectiveError
	}

	var names []string
	for _, network := range networks {
		if network.Name != "" {
			names = append(names, network.Name)
		}
	}
	return names, cobra.ShellCompDirectiveNoFileComp
}

func (r *Commands) completeNetworkIDs(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	err := r.InitCompletionClient()
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	networks, err := r.API.ListNetworks(cmd.Context(), false, nil, nil)
	if err != nil {
		return nil, cobra.ShellCompDirectiveError
	}

	var ids []string
	for _, network := range networks {
		ids = append(ids, network.ID)
	}
	return ids, cobra.ShellCompDirectiveNoFileComp
}

func (r *Commands) completeNetworkIDsAndNames(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	err := r.InitCompletionClient()
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	networks, err := r.API.ListNetworks(cmd.Context(), false, nil, nil)
	if err != nil {
		return nil, cobra.ShellCompDirectiveError
	}

	var completions []string
	for _, network := range networks {
		completions = append(completions, network.ID)
		if network.Name != "" {
			completions = append(completions, network.Name)
		}
	}
	return completions, cobra.ShellCompDirectiveNoFileComp
}

func (r *Commands) getNetworkIDFromArg(ctx context.Context, arg string) (string, error) {
	_, err := r.API.GetNetwork(ctx, arg)
	if err == nil {
		return arg, nil
	}

	if !errors.Is(err, api.ErrNotFound) && !errors.Is(err, api.ErrForbidden) {
		return "", errors.Wrap(err, "get network")
	}

	networks, err := r.API.ListNetworks(ctx, false, nil, nil)
	if errors.Is(err, api.ErrForbidden) {
		return "", cmdutil.MatrixError(err)
	} else if err != nil {
		return "", errors.Wrap(err, "list networks")
	}

	var matchingNetworks []string
	for _, network := range networks {
		if network.Name == arg {
			matchingNetworks = append(matchingNetworks, network.ID)
		}
	}

	switch len(matchingNetworks) {
	case 0:
		return "", errors.Errorf("Network with name or ID '%s' not found", arg)
	case 1:
		return matchingNetworks[0], nil
	default:
		return "", errors.Errorf("Multiple networks found with name '%s'. Please use the network ID instead. Matching networks: %s. To view all network IDs run `replicated network list`",
			arg,
			fmt.Sprintf("%s (and %d more)", matchingNetworks[0], len(matchingNetworks)-1))
	}
}
