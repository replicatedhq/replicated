package network

import (
	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/cli/internal/cmdutil"
	"github.com/replicatedhq/replicated/cli/print"
	"github.com/replicatedhq/replicated/pkg/kotsclient"
	"github.com/replicatedhq/replicated/pkg/platformclient"
	"github.com/spf13/cobra"
)

type updateOptions struct {
	*Commands
	Policy        string
	CollectReport bool
	Name          string
	ID            string
}

func (c *Commands) InitNetworkUpdateCommand(parent *cobra.Command) *cobra.Command {
	r := &updateOptions{Commands: c}
	cmd := &cobra.Command{
		Use:   "update [ID_OR_NAME]",
		Args:  cobra.MaximumNArgs(1),
		Short: "Update network settings",
		Long: `The 'update' command allows you to update various settings of a test network, including network policy and report collection.

You can either specify the network ID or name directly as a positional argument, or provide it using the '--id' or '--name' flags.

Network policies control network traffic behavior:
  - open: No restrictions on network traffic (default)
  - airgap: Blocks all network egress to simulate air-gapped environments`,
		Example: `# Set network policy to airgap
replicated network update NETWORK_ID --policy airgap

# Set network policy to open
replicated network update NETWORK_ID --policy open

# Enable network traffic reporting
replicated network update NETWORK_ID --collect-report

# Disable network reporting
replicated network update NETWORK_ID --collect-report=false

# Update multiple settings at once
replicated network update NETWORK_ID --policy airgap --collect-report
`,
		RunE:              r.updateNetwork,
		SilenceUsage:      true,
		ValidArgsFunction: r.completeNetworkIDsAndNames,
	}
	parent.AddCommand(cmd)

	cmd.PersistentFlags().StringVar(&r.Name, "name", "", "Name of the network to update")
	cmd.RegisterFlagCompletionFunc("name", r.completeNetworkNames)

	cmd.PersistentFlags().StringVar(&r.ID, "id", "", "id of the network to update (when name is not provided)")
	cmd.RegisterFlagCompletionFunc("id", r.completeNetworkIDs)

	cmd.Flags().StringVarP(&r.Policy, "policy", "p", "", "Update network policy setting")
	cmd.Flags().BoolVarP(&r.CollectReport, "collect-report", "r", false, "Enable report collection on this network (use --collect-report=false to disable)")

	return cmd
}

func (r *updateOptions) updateNetwork(cmd *cobra.Command, args []string) error {
	if err := r.ensureUpdateNetworkIDArg(args); err != nil {
		return errors.Wrap(err, "must provide network id or name")
	}

	// Check if any update flags are provided
	if r.Policy == "" && !cmd.Flags().Changed("collect-report") {
		// If no specific update flags are provided, show help
		return cmd.Help()
	}

	// Prepare update options
	opts := kotsclient.UpdateNetworkOpts{}

	if r.Policy != "" {
		opts.Policy = r.Policy
	}

	if cmd.Flags().Changed("collect-report") {
		opts.CollectReport = &r.CollectReport
	}

	// Update the network
	network, err := r.KotsAPI.UpdateNetwork(r.ID, opts)
	if errors.Cause(err) == platformclient.ErrForbidden {
		return cmdutil.ErrCompatibilityMatrixTermsNotAccepted
	}
	if err != nil {
		return errors.Wrap(err, "update network")
	}

	return print.Network(r.OutputFormat, r.Writer, network)
}

func (r *updateOptions) ensureUpdateNetworkIDArg(args []string) error {
	if len(args) > 0 {
		networkID, err := r.getNetworkIDFromArg(args[0])
		if err != nil {
			return err
		}
		r.ID = networkID
	} else if r.Name != "" {
		networks, err := r.KotsAPI.ListNetworks(false, nil, nil)
		if errors.Cause(err) == platformclient.ErrForbidden {
			return cmdutil.ErrCompatibilityMatrixTermsNotAccepted
		} else if err != nil {
			return errors.Wrap(err, "list networks")
		}
		for _, network := range networks {
			if network.Name == r.Name {
				r.ID = network.ID
				break
			}
		}
	} else if r.ID != "" {
		// do nothing
	} else {
		return errors.New("must provide network id or name")
	}

	return nil
}
