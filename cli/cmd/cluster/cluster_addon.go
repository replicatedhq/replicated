package cluster

import (
	"context"
	"time"

	"github.com/replicatedhq/replicated/internal/poll"

	"github.com/replicatedhq/replicated/cli/internal/cmdutil"

	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/pkg/kotsclient"
	"github.com/replicatedhq/replicated/pkg/types"
	"github.com/spf13/cobra"
)

func (r *Commands) InitClusterAddon(parent *cobra.Command) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "addon",
		Short: "Manage cluster add-ons.",
		Long: `The 'cluster addon' command allows you to manage add-ons installed on a test cluster. Add-ons are additional components or services that can be installed and configured to enhance or extend the functionality of the cluster.

You can use various subcommands to create, list, remove, or check the status of add-ons on a cluster. This command is useful for adding databases, object storage, monitoring, security, or other specialized tools to your cluster environment.`,
		Example: `# List all add-ons installed on a cluster
replicated cluster addon ls CLUSTER_ID_OR_NAME

# Remove an add-on from a cluster
replicated cluster addon rm CLUSTER_ID_OR_NAME --id ADDON_ID

# Create an object store bucket add-on for a cluster
replicated cluster addon create object-store CLUSTER_ID_OR_NAME --bucket-prefix mybucket

# List add-ons with JSON output
replicated cluster addon ls CLUSTER_ID_OR_NAME --output json`,
	}
	parent.AddCommand(cmd)

	return cmd
}

func waitForAddon(ctx context.Context, kotsRestClient *kotsclient.VendorV3Client, clusterID string, latest *types.ClusterAddon, duration time.Duration) (*types.ClusterAddon, error) {
	if latest == nil {
		return nil, errors.New("missing created addon")
	}
	id := latest.ID
	err := poll.Until(ctx, duration, 5*time.Second, func(ctx context.Context) (bool, error) {
		current, err := kotsRestClient.GetClusterAddonContext(ctx, clusterID, id)
		if err != nil {
			return false, errors.Wrap(err, "get cluster addon")
		}
		if current == nil {
			return false, errors.New("missing cluster addon in response")
		}
		latest = current
		if current.Status == types.ClusterAddonStatusError {
			return false, errors.New("cluster addon failed to provision")
		}
		return current.Status == types.ClusterAddonStatusRunning, nil
	})
	if errors.Is(err, poll.ErrTimeout) {
		return latest, cmdutil.ErrWaitDurationExceeded
	}
	if err != nil {
		return nil, err
	}
	return latest, nil
}
