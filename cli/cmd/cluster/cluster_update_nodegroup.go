package cluster

import (
	"strconv"

	"github.com/replicatedhq/replicated/cli/internal/cmdutil"

	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/cli/print"
	"github.com/replicatedhq/replicated/pkg/kotsclient"
	"github.com/replicatedhq/replicated/pkg/platformclient"
	"github.com/spf13/cobra"
)

type updateNodegroupOptions struct {
	*Commands
	ID       string
	Name     string
	Count    int
	MinCount string
	MaxCount string
}

func (c *Commands) InitClusterUpdateNodegroup(parent *cobra.Command) *cobra.Command {
	r := &updateNodegroupOptions{Commands: c}
	cmd := &cobra.Command{
		Use:   "nodegroup [ID_OR_NAME]",
		Args:  cobra.MaximumNArgs(1),
		Short: "Update a nodegroup for a test cluster.",
		Long: `The 'nodegroup' command allows you to update the configuration of a nodegroup within a test cluster. You can update attributes like the number of nodes, minimum and maximum node counts for autoscaling, and more.

If you do not provide the nodegroup ID, the command will try to resolve it based on the nodegroup name provided.`,
		Example: `# Update the number of nodes in a nodegroup
replicated cluster update nodegroup CLUSTER_ID_OR_NAME --nodegroup-id NODEGROUP_ID --nodes 3

# Update the autoscaling limits for a nodegroup
replicated cluster update nodegroup CLUSTER_ID_OR_NAME --nodegroup-id NODEGROUP_ID --min-nodes 2 --max-nodes 5`,
		RunE:              r.updateClusterNodegroup,
		SilenceUsage:      true,
		ValidArgsFunction: r.completeClusterIDs,
	}
	parent.AddCommand(cmd)

	cmd.Flags().StringVar(&r.ID, "nodegroup-id", "", "The ID of the nodegroup to update")
	cmd.Flags().StringVar(&r.Name, "nodegroup-name", "", "The name of the nodegroup to update")
	cmd.Flags().IntVar(&r.Count, "nodes", 0, "The number of nodes in the nodegroup")
	cmd.Flags().StringVar(&r.MinCount, "min-nodes", "", "The minimum number of nodes in the nodegroup")
	cmd.Flags().StringVar(&r.MaxCount, "max-nodes", "", "The maximum number of nodes in the nodegroup")

	return cmd
}

func (r *updateNodegroupOptions) updateClusterNodegroup(cmd *cobra.Command, args []string) error {
	targetID, err := r.ensureUpdateClusterIDArg(cmd, args)
	if err != nil {
		return errors.Wrap(err, "ensure cluster id arg")
	}

	// if we don't have a node group id, we need to get it
	nodeGroupID := r.ID
	if nodeGroupID == "" {
		cl, err := r.KotsAPI.GetCluster(targetID)
		if err != nil {
			return errors.Wrap(err, "get cluster")
		}

		for _, ng := range cl.NodeGroups {
			if ng.Name == r.Name {
				nodeGroupID = ng.ID
				break
			}
		}
	}
	if nodeGroupID == "" {
		return errors.New("nodegroup not found")
	}

	opts := kotsclient.UpdateClusterNodegroupOpts{
		Count: int64(r.Count),
	}

	if r.MinCount != "" {
		parsed, err := strconv.ParseInt(r.MinCount, 10, 64)
		if err != nil {
			return errors.New("min-nodes must be an integer if provided")
		}

		opts.MinCount = &parsed
	}

	if r.MaxCount != "" {
		parsed, err := strconv.ParseInt(r.MaxCount, 10, 64)
		if err != nil {
			return errors.New("max-nodes must be an integer if provided")
		}

		opts.MaxCount = &parsed
	}

	cl, ve, err := r.KotsAPI.UpdateClusterNodegroup(targetID, nodeGroupID, opts)
	if errors.Cause(err) == platformclient.ErrForbidden {
		if cmdutil.IsRBACDeniedError(err) {
			return errors.New(err.Error())
		}
		return cmdutil.ErrCompatibilityMatrixTermsNotAccepted
	} else if err != nil {
		return errors.Wrap(err, "update cluster nodegroup")
	}

	if ve != nil && ve.Message != "" {
		return errors.New(ve.Message)
	}

	return print.Cluster(r.OutputFormat, r.Writer, cl)
}
