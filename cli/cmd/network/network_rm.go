package network

import (
	"context"
	"fmt"

	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/cli/internal/cmdutil"
	"github.com/replicatedhq/replicated/pkg/api"
	"github.com/spf13/cobra"
)

type rmOptions struct {
	*Commands
	All    bool
	Names  []string
	DryRun bool
}

func (c *Commands) InitNetworkRemove(parent *cobra.Command) *cobra.Command {
	r := &rmOptions{Commands: c}
	cmd := &cobra.Command{
		Use:     "delete ID_OR_NAME [ID_OR_NAME …]",
		Aliases: []string{"rm"},
		Short:   "Remove test network(s) immediately, with options to filter by name or remove all networks.",
		Long: `The 'delete' command allows you to remove test networks from your account immediately. You can specify one or more network IDs or names directly, or use flags to filter which networks to remove based on their name or simply remove all networks at once.

This command supports multiple filtering options, including removing networks by their name or by specifying the '--all' flag to remove all networks in your account.

When specifying a name that matches multiple networks, all networks with that name will be removed.

You can also use the '--dry-run' flag to simulate the removal without actually deleting the networks.`,
		Example: `# Remove a network by ID or name
replicated network delete aaaaa11

# Remove multiple networks by ID or name
replicated network delete aaaaa11 bbbbb22 ccccc33

# Remove all networks with a specific name
replicated network delete --name test-network

# Remove all networks
replicated network delete --all

# Perform a dry run of removing all networks
replicated network delete --all --dry-run`,
		RunE:              r.removeNetworks,
		ValidArgsFunction: r.completeNetworkIDsAndNames,
		Hidden:            true,
	}
	parent.AddCommand(cmd)

	cmd.Flags().StringArrayVar(&r.Names, "name", []string{}, "Name of the network to remove (can be specified multiple times)")
	cmd.RegisterFlagCompletionFunc("name", r.completeNetworkNames)
	cmd.Flag("name").Deprecated = "use ID_OR_NAME arguments instead"

	cmd.Flags().BoolVar(&r.All, "all", false, "remove all networks")
	cmd.Flags().BoolVar(&r.DryRun, "dry-run", false, "Dry run")

	return cmd
}

func (r *rmOptions) removeNetworks(cmd *cobra.Command, args []string) error {
	if len(args) == 0 && !r.All && len(r.Names) == 0 {
		return errors.New("One of ID, --all, or --name flag required")
	} else if len(args) > 0 && (r.All || len(r.Names) > 0) {
		return errors.New("cannot specify ID and --all or --name flag")
	} else if len(args) == 0 && r.All && len(r.Names) > 0 {
		return errors.New("cannot specify --all and --name flag")
	}

	if len(r.Names) > 0 {
		networks, err := r.API.ListNetworks(cmd.Context(), false, nil, nil)
		if err != nil {
			return errors.Wrap(err, "list networks")
		}
		for _, network := range networks {
			for _, name := range r.Names {
				if network.Name == name {
					err := removeNetwork(cmd.Context(), r, network.ID)
					if err != nil {
						return errors.Wrap(err, "remove network")
					}
				}
			}
		}
	}

	if r.All {
		networks, err := r.API.ListNetworks(cmd.Context(), false, nil, nil)
		if err != nil {
			return errors.Wrap(err, "list networks")
		}
		for _, network := range networks {
			err := removeNetwork(cmd.Context(), r, network.ID)
			if err != nil {
				return errors.Wrap(err, "remove network")
			}
		}
	}

	for _, arg := range args {
		_, err := r.API.GetNetwork(cmd.Context(), arg)
		if err == nil {
			err := removeNetwork(cmd.Context(), r, arg)
			if err != nil {
				return errors.Wrap(err, "remove network")
			}
			continue
		}

		networks, err := r.API.ListNetworks(cmd.Context(), false, nil, nil)
		if err != nil {
			return errors.Wrap(err, "list networks")
		}

		found := false
		for _, network := range networks {
			if network.Name == arg {
				found = true
				err := removeNetwork(cmd.Context(), r, network.ID)
				if err != nil {
					return errors.Wrap(err, "remove network")
				}
			}
		}

		if !found {
			return errors.Errorf("Network with name or ID '%s' not found", arg)
		}
	}

	return nil
}

func removeNetwork(ctx context.Context, r *rmOptions, networkID string) error {
	if r.DryRun {
		fmt.Fprintf(r.Stdout, "would remove network %s\n", networkID)
		return nil
	}
	err := r.API.RemoveNetwork(ctx, networkID)
	if errors.Is(err, api.ErrForbidden) {
		return cmdutil.MatrixError(err)
	} else if err != nil {
		return errors.Wrap(err, "remove network")
	} else {
		fmt.Fprintf(r.Stdout, "removed network %s\n", networkID)
	}
	return nil
}
