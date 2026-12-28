package cluster

import (
	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/cli/print"
	"github.com/spf13/cobra"
)

type portRmOptions struct {
	*Commands
	AddonID   string
	Port      int
	Protocols []string
}

func (c *Commands) InitClusterPortRm(parent *cobra.Command) *cobra.Command {
	r := &portRmOptions{Commands: c}
	cmd := &cobra.Command{
		Use:     "delete CLUSTER_ID_OR_NAME --id PORT_ID",
		Aliases: []string{"rm"},
		Short:   "Remove cluster port by ID.",
		Long: `The 'cluster port delete' command removes a specific port from a cluster. You must provide the ID or name of the cluster and either the ID of the port or the port number and protocol(s) to remove.

This command is useful for managing the network settings of your test clusters by allowing you to clean up unused or incorrect ports. After removing a port, the updated list of ports will be displayed.

Note that you can only use either the port ID or port number when removing a port, not both at the same time.`,
		Example: `# Remove a port using its ID
replicated cluster port delete CLUSTER_ID_OR_NAME --id PORT_ID

# Remove a port using its number (deprecated)
replicated cluster port delete CLUSTER_ID_OR_NAME --port 8080 --protocol http,https

# Remove a port and display the result in JSON format
replicated cluster port delete CLUSTER_ID_OR_NAME --id PORT_ID --output json`,
		RunE:              r.clusterPortRemove,
		Args:              cobra.ExactArgs(1),
		ValidArgsFunction: r.completeClusterIDsAndNames,
	}
	parent.AddCommand(cmd)

	cmd.Flags().StringVar(&r.AddonID, "id", "", "ID of the port to remove (required)")

	// Deprecated flags
	cmd.Flags().IntVar(&r.Port, "port", 0, "Port to remove")
	err := cmd.Flags().MarkHidden("port")
	if err != nil {
		panic(err)
	}
	cmd.Flags().StringSliceVar(&r.Protocols, "protocol", []string{"http", "https"}, "Protocol to remove")
	err = cmd.Flags().MarkHidden("protocol")
	if err != nil {
		panic(err)
	}

	return cmd
}

func (r *portRmOptions) clusterPortRemove(cmd *cobra.Command, args []string) error {
	clusterID, err := r.getClusterIDFromArg(cmd.Context(), args[0])
	if err != nil {
		return err
	}

	if r.AddonID == "" && r.Port == 0 {
		return errors.New("either --id or --port must be specified")
	} else if r.AddonID != "" && r.Port > 0 {
		return errors.New("only one of --id or --port can be specified")
	}

	if r.AddonID != "" {
		err := r.API.DeleteClusterAddon(cmd.Context(), clusterID, r.AddonID)
		if err != nil {
			return err
		}

		ports, err := r.API.ListClusterPorts(cmd.Context(), clusterID)
		if err != nil {
			return err
		}

		return print.ClusterPorts(r.OutputFormat, r.Stdout, ports, true)
	}

	if len(r.Protocols) == 0 {
		return errors.New("at least one protocol must be specified")
	}

	ports, err := r.API.RemoveClusterPort(cmd.Context(), clusterID, r.Port, r.Protocols)
	if err != nil {
		return err
	}

	return print.ClusterPorts(r.OutputFormat, r.Stdout, ports, true)
}
