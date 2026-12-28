package cluster

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"
)

type clusterAddonRmArgs struct {
	id        string
	clusterID string
}

func (r *Commands) InitClusterAddonRm(parent *cobra.Command) *cobra.Command {
	args := clusterAddonRmArgs{}

	cmd := &cobra.Command{
		Use:     "delete CLUSTER_ID_OR_NAME --id ADDON_ID",
		Aliases: []string{"rm"},
		Short:   "Remove cluster add-on by ID.",
		Long: `The 'cluster addon delete' command allows you to remove a specific add-on from a cluster by specifying the cluster ID or name and the add-on ID.

This command is useful when you want to deprovision an add-on that is no longer needed or when troubleshooting issues related to specific add-ons. The add-on will be removed immediately, and you will receive confirmation upon successful removal.`,
		Example: `# Remove an add-on with ID 'abc123' from cluster 'cluster456'
replicated cluster addon delete cluster456 --id abc123`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, cmdArgs []string) error {
			args.clusterID = cmdArgs[0]
			return r.clusterAddonRmRun(cmd.Context(), args)
		},
		ValidArgsFunction: r.completeClusterIDs,
	}
	parent.AddCommand(cmd)

	err := r.clusterAddonRmFlags(cmd, &args)
	if err != nil {
		panic(err)
	}

	return cmd
}

func (r *Commands) clusterAddonRmFlags(cmd *cobra.Command, args *clusterAddonRmArgs) error {
	cmd.Flags().StringVar(&args.id, "id", "", "The ID of the cluster add-on to remove (required)")
	cmd.RegisterFlagCompletionFunc("id", r.completeClusterIDs)
	err := cmd.MarkFlagRequired("id")
	if err != nil {
		return err
	}
	return nil
}

func (r *Commands) clusterAddonRmRun(ctx context.Context, args clusterAddonRmArgs) error {
	err := r.API.DeleteClusterAddon(ctx, args.clusterID, args.id)
	if err != nil {
		return err
	}

	_, err = fmt.Fprintf(r.Writer, "Add-on %s has been deleted\n", args.id)
	return err
}
