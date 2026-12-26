package cluster

import (
	"context"
	"fmt"
	"time"

	"github.com/replicatedhq/replicated/cli/internal/cmdutil"

	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/cli/print"
	"github.com/replicatedhq/replicated/pkg/kotsclient"
	"github.com/replicatedhq/replicated/pkg/platformclient"
	"github.com/replicatedhq/replicated/pkg/types"
	"github.com/spf13/cobra"
)

type objectStoreOptions struct {
	*Commands
	Bucket    string
	ClusterID string
	Duration  time.Duration
	DryRun    bool
}

func (c *Commands) InitClusterAddonCreateObjectStore(parent *cobra.Command) *cobra.Command {
	r := &objectStoreOptions{Commands: c}
	cmd := &cobra.Command{
		Use:   "object-store CLUSTER_ID_OR_NAME --bucket-prefix BUCKET_PREFIX",
		Short: "Create an object store bucket for a cluster.",
		Long:  `Creates an object store bucket for a cluster, requiring a bucket name prefix. The bucket name will be auto-generated using the format "[BUCKET_PREFIX]-[ADDON_ID]-cmx". This feature provisions an object storage bucket that can be used for storage in your cluster environment.`,
		Example: `# Create an object store bucket with a specified prefix
replicated cluster addon create object-store CLUSTER_ID_OR_NAME --bucket-prefix mybucket

# Create an object store bucket and wait for it to be ready (up to 5 minutes)
replicated cluster addon create object-store CLUSTER_ID_OR_NAME --bucket-prefix mybucket --wait 5m

# Perform a dry run to validate inputs without creating the bucket
replicated cluster addon create object-store CLUSTER_ID_OR_NAME --bucket-prefix mybucket --dry-run

# Create an object store bucket and output the result in JSON format
replicated cluster addon create object-store CLUSTER_ID_OR_NAME --bucket-prefix mybucket --output json

# Create an object store bucket with a custom prefix and wait for 10 minutes
replicated cluster addon create object-store CLUSTER_ID_OR_NAME --bucket-prefix custom-prefix --wait 10m`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, cmdArgs []string) error {
			clusterID, err := r.getClusterIDFromArg(cmdArgs[0])
			if err != nil {
				return errors.Wrap(err, "get cluster id from arg")
			}
			r.ClusterID = clusterID
			return r.clusterAddonCreateObjectStoreCreateRun(cmd.Context())
		},
		ValidArgsFunction: r.completeClusterIDsAndNames,
	}
	parent.AddCommand(cmd)

	err := r.clusterAddonCreateObjectStoreFlags(cmd)
	if err != nil {
		panic(err)
	}

	return cmd
}

func (r *objectStoreOptions) clusterAddonCreateObjectStoreFlags(cmd *cobra.Command) error {
	cmd.Flags().StringVar(&r.Bucket, "bucket-prefix", "", "A prefix for the bucket name to be created (required)")
	err := cmd.MarkFlagRequired("bucket-prefix")
	if err != nil {
		return err
	}
	cmd.Flags().DurationVar(&r.Duration, "wait", 0, "Wait duration for add-on to be ready before exiting (leave empty to not wait)")
	cmd.Flags().BoolVar(&r.DryRun, "dry-run", false, "Simulate creation to verify that your inputs are valid without actually creating an add-on")
	return nil
}

func (r *objectStoreOptions) clusterAddonCreateObjectStoreCreateRun(ctx context.Context) error {
	opts := kotsclient.CreateClusterAddonObjectStoreOpts{
		ClusterID: r.ClusterID,
		Bucket:    r.Bucket,
		DryRun:    r.DryRun,
	}

	addon, err := r.createAndWaitForClusterAddonCreateObjectStore(ctx, opts, r.Duration)
	var waitTimeout error
	if err != nil {
		if errors.Cause(err) == cmdutil.ErrWaitDurationExceeded {
			// Still print the partially ready addon below, then exit 124.
			waitTimeout = err
		} else {
			return err
		}
	}

	if opts.DryRun {
		_, err := fmt.Fprintln(r.Writer, "Dry run succeeded for addon object-store creation.")
		if err != nil {
			return err
		}
	} else if err := print.Addon(r.OutputFormat, r.Writer, addon); err != nil {
		return err
	}

	if waitTimeout != nil {
		return cmdutil.NewExitError(124, waitTimeout)
	}
	return nil
}

func (r *objectStoreOptions) createAndWaitForClusterAddonCreateObjectStore(ctx context.Context, opts kotsclient.CreateClusterAddonObjectStoreOpts, waitDuration time.Duration) (*types.ClusterAddon, error) {
	addon, err := r.KotsAPI.CreateClusterAddonObjectStore(opts)
	if errors.Cause(err) == platformclient.ErrForbidden {
		if cmdutil.IsRBACDeniedError(err) {
			return nil, errors.New(err.Error())
		}
		return nil, cmdutil.ErrCompatibilityMatrixTermsNotAccepted
	} else if err != nil {
		return nil, errors.Wrap(err, "create cluster addon object store")
	}

	if opts.DryRun {
		return addon, nil
	}

	// if the wait flag was provided, we poll the api until the addon is ready, or a timeout
	if waitDuration > 0 {
		return waitForAddon(ctx, r.KotsAPI, opts.ClusterID, addon.ID, waitDuration)
	}

	return addon, nil
}
