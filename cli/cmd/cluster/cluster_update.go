package cluster

import (
	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/cli/internal/cmdutil"
	"github.com/replicatedhq/replicated/pkg/platformclient"
	"github.com/spf13/cobra"
)

func (r *Commands) InitClusterUpdateCommand(parent *cobra.Command) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "update",
		Short: "Update cluster settings.",
		Long: `The 'update' command allows you to update various settings of a test cluster, such as its name or ID.

You can either specify the cluster ID directly or provide the cluster name, and the command will resolve the corresponding cluster ID. This allows you to modify the cluster's configuration based on the unique identifier or the name of the cluster.`,
		Example: `# Update a cluster using its ID
replicated cluster update --id <cluster-id> [subcommand]

# Update a cluster using its name
replicated cluster update --name <cluster-name> [subcommand]`,
	}
	parent.AddCommand(cmd)

	cmd.PersistentFlags().String("name", "", "Name of the cluster to update.")
	cmd.RegisterFlagCompletionFunc("name", r.completeClusterNames)

	cmd.PersistentFlags().String("id", "", "id of the cluster to update (when name is not provided)")
	cmd.RegisterFlagCompletionFunc("id", r.completeClusterIDs)

	return cmd
}

func (r *Commands) ensureUpdateClusterIDArg(cmd *cobra.Command, args []string) (string, error) {
	name, _ := cmd.Flags().GetString("name")
	id, _ := cmd.Flags().GetString("id")
	if len(args) > 0 {
		clusterID, err := r.getClusterIDFromArg(args[0])
		if err != nil {
			return "", errors.Wrap(err, "get cluster id from arg")
		}
		id = clusterID
	} else if name != "" {
		clusters, err := r.KotsAPI.ListClusters(false, nil, nil)
		if errors.Cause(err) == platformclient.ErrForbidden {
			return "", cmdutil.ErrCompatibilityMatrixTermsNotAccepted
		} else if err != nil {
			return "", errors.Wrap(err, "list clusters")
		}
		for _, cluster := range clusters {
			if cluster.Name == name {
				return cluster.ID, nil
			}
		}
		return "", errors.Errorf("no matching cluster for name %q", name)
	} else if id == "" {
		return "", errors.New("must provide cluster id or name")
	}

	return id, nil
}
