package cluster

import (
	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/cli/internal/cmdutil"
	"github.com/replicatedhq/replicated/cli/print"
	"github.com/replicatedhq/replicated/pkg/kotsclient"
	"github.com/replicatedhq/replicated/pkg/platformclient"
	"github.com/spf13/cobra"
)

type updateTTLOptions struct {
	*Commands
	TTL string
}

func (c *Commands) InitClusterUpdateTTL(parent *cobra.Command) *cobra.Command {
	r := &updateTTLOptions{Commands: c}
	cmd := &cobra.Command{
		Use:   "ttl [ID_OR_NAME]",
		Args:  cobra.MaximumNArgs(1),
		Short: "Update TTL for a test cluster.",
		Long:  `The 'ttl' command allows you to update the Time-To-Live (TTL) of a test cluster. The TTL represents the duration for which the cluster will remain active before it is automatically terminated. The duration starts from the moment the cluster becomes active. You must provide a valid duration, with a maximum limit of 48 hours. If no TTL is specified, the default TTL is 1 hour.`,
		Example: `# Update the TTL for a specific cluster
replicated cluster update ttl CLUSTER_ID_OR_NAME --ttl 24h`,
		RunE:              r.updateClusterTTL,
		SilenceUsage:      true,
		ValidArgsFunction: r.completeClusterIDsAndNames,
	}
	parent.AddCommand(cmd)

	cmd.Flags().StringVar(&r.TTL, "ttl", "", "Update TTL which starts from the moment the cluster is running (duration, max 48h).")

	cmd.MarkFlagRequired("ttl")

	return cmd
}

func (r *updateTTLOptions) updateClusterTTL(cmd *cobra.Command, args []string) error {
	targetID, err := r.ensureUpdateClusterIDArg(cmd, args)
	if err != nil {
		return errors.Wrap(err, "ensure cluster id arg")
	}

	opts := kotsclient.UpdateClusterTTLOpts{
		TTL: r.TTL,
	}
	cl, err := r.KotsAPI.UpdateClusterTTL(targetID, opts)
	if errors.Cause(err) == platformclient.ErrForbidden {
		if cmdutil.IsRBACDeniedError(err) {
			return errors.New(err.Error())
		}
		return cmdutil.ErrCompatibilityMatrixTermsNotAccepted
	} else if err != nil {
		return errors.Wrap(err, "update cluster ttl")
	}

	return print.Cluster(r.OutputFormat, r.Writer, cl)
}
