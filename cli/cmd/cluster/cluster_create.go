package cluster

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/cli/internal/cmdutil"
	"github.com/replicatedhq/replicated/cli/print"
	"github.com/replicatedhq/replicated/internal/poll"
	"github.com/replicatedhq/replicated/pkg/api"
	"github.com/replicatedhq/replicated/pkg/namesgenerator"
	"github.com/replicatedhq/replicated/pkg/types"
	"github.com/spf13/cobra"
)

type createOptions struct {
	*Commands
	Name                   string
	KubernetesDistribution string
	KubernetesVersion      string
	IPFamily               string
	LicenseID              string
	NodeCount              int
	MinNodeCount           string
	MaxNodeCount           string
	DiskGiB                int64
	DryRun                 bool
	TTL                    string
	WaitDuration           time.Duration
	InstanceType           string
	NodeGroups             []string
	Tags                   []string
	Addons                 []string
	NetworkPolicy          string
	Bucket                 string
}

func (c *Commands) InitClusterCreate(parent *cobra.Command) *cobra.Command {
	r := &createOptions{Commands: c}
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create test clusters.",
		Long: `The 'cluster create' command provisions a new test cluster with the specified Kubernetes distribution and configuration. You can customize the cluster's size, version, node groups, disk space, IP family, and other parameters.

This command supports creating clusters on multiple Kubernetes distributions, including setting up node groups with different instance types and counts. You can also specify a TTL (Time-To-Live) to automatically terminate the cluster after a set duration. If no TTL is specified, the default TTL is 1 hour.

Use the '--dry-run' flag to simulate the creation process and get an estimated cost without actually provisioning the cluster.`,
		Example: `# Create a new cluster with basic configuration
replicated cluster create --distribution eks --version 1.21 --nodes 3 --instance-type t3.large --disk 100 --ttl 24h

# Create a cluster with a custom node group
replicated cluster create --distribution eks --version 1.21 --nodegroup name=workers,instance-type=t3.large,nodes=5 --ttl 24h

# Simulate cluster creation (dry-run)
replicated cluster create --distribution eks --version 1.21 --nodes 3 --disk 100 --ttl 24h --dry-run

# Create a cluster with autoscaling configuration
replicated cluster create --distribution eks --version 1.21 --min-nodes 2 --max-nodes 5 --instance-type t3.large --ttl 24h

# Create a cluster with multiple node groups
replicated cluster create --distribution eks --version 1.21 \
--nodegroup name=workers,instance-type=t3.large,nodes=3 \
--nodegroup name=cpu-intensive,instance-type=c5.2xlarge,nodes=2 \
--ttl 24h

# Create a cluster with custom tags
replicated cluster create --distribution eks --version 1.21 --nodes 3 --tag env=test --tag project=demo --ttl 24h

# Create a cluster with addons
replicated cluster create --distribution eks --version 1.21 --nodes 3 --addon object-store --ttl 24h`,
		SilenceUsage: true,
		RunE:         r.createCluster,
		Args:         cobra.NoArgs,
	}
	parent.AddCommand(cmd)
	cmdutil.AllowWide(cmd)
	r.AddQuiet(cmd)
	cmd.Flags().StringVar(&r.Name, "name", "", "Cluster name (defaults to random name)")
	cmd.Flags().StringVar(&r.KubernetesDistribution, "distribution", "", "Kubernetes distribution of the cluster to provision")
	cmd.RegisterFlagCompletionFunc("distribution", r.completeClusterDistributions)
	cmd.Flags().StringVar(&r.KubernetesVersion, "version", "", "Kubernetes version to provision (format is distribution dependent)")
	cmd.RegisterFlagCompletionFunc("version", r.completeClusterVersions)
	cmd.Flags().StringVar(&r.IPFamily, "ip-family", "", "IP Family to use for the cluster (ipv4|ipv6|dual).")
	cmd.Flags().StringVar(&r.LicenseID, "license-id", "", "License ID to use for the installation (required for Embedded Cluster distribution)")
	cmd.Flags().IntVar(&r.NodeCount, "nodes", int(1), "Node count")
	cmd.Flags().StringVar(&r.MinNodeCount, "min-nodes", "", "Minimum Node count (non-negative number) (only for EKS, AKS and GKE clusters).")
	cmd.Flags().StringVar(&r.MaxNodeCount, "max-nodes", "", "Maximum Node count (non-negative number) (only for EKS, AKS and GKE clusters).")
	cmd.Flags().Int64Var(&r.DiskGiB, "disk", int64(50), "Disk Size (GiB) to request per node")
	cmd.Flags().StringVar(&r.TTL, "ttl", "", "Cluster TTL (duration, max 48h)")
	cmd.Flags().DurationVar(&r.WaitDuration, "wait", time.Second*0, "Wait duration for cluster to be ready (leave empty to not wait)")
	cmd.Flags().StringVar(&r.InstanceType, "instance-type", "", "The type of instance to use (e.g. m6i.large)")
	cmd.RegisterFlagCompletionFunc("instance-type", r.completeClusterInstanceTypes)
	cmd.Flags().StringArrayVar(&r.NodeGroups, "nodegroup", []string{}, "Node group to create (name=?,instance-type=?,nodes=?,min-nodes=?,max-nodes=?,disk=? format, can be specified multiple times). For each nodegroup, at least one flag must be specified. The flags min-nodes and max-nodes are mutually dependent.")

	cmd.Flags().StringArrayVar(&r.Tags, "tag", []string{}, "Tag to apply to the cluster (key=value format, can be specified multiple times)")

	cmd.Flags().StringArrayVar(&r.Addons, "addon", []string{}, "Addons to install on the cluster (can be specified multiple times)")
	cmd.Flags().StringVar(&r.Bucket, "bucket-prefix", "", "A prefix for the bucket name to be created (required by '--addon object-store')")
	cmd.Flags().StringVar(&r.NetworkPolicy, "network-policy", "", "The network policy to use for the cluster")

	cmd.Flags().BoolVar(&r.DryRun, "dry-run", false, "Dry run")
	cmd.MarkFlagsMutuallyExclusive("quiet", "dry-run")

	_ = cmd.MarkFlagRequired("distribution")

	return cmd
}

func (r *createOptions) validateAddonArgs(cmd *cobra.Command) error {
	for _, addon := range r.Addons {
		if addon == "object-store" {
			if r.Bucket == "" {
				if err := cmd.Help(); err != nil {
					return err
				}
				return errors.New("bucket-prefix is required for object-store addon")
			}
		} else {
			return errors.Errorf("unknown addon: %s", addon)
		}
	}

	return nil
}

func (r *createOptions) createCluster(cmd *cobra.Command, args []string) error {
	if r.Name == "" {
		r.Name = generateClusterName()
	}

	tags, err := cmdutil.ParseTags(r.Tags)
	if err != nil {
		return errors.Wrap(err, "parse tags")
	}

	nodeGroups, err := parseClusterNodeGroups(r.NodeGroups)
	if err != nil {
		return errors.Wrap(err, "parse node groups")
	}

	if err := r.validateAddonArgs(cmd); err != nil {
		return errors.Wrap(err, "validate addon args")
	}

	opts := api.CreateClusterOpts{
		Name:                   r.Name,
		KubernetesDistribution: r.KubernetesDistribution,
		KubernetesVersion:      r.KubernetesVersion,
		IPFamily:               r.IPFamily,
		LicenseID:              r.LicenseID,
		NodeCount:              r.NodeCount,
		DiskGiB:                r.DiskGiB,
		TTL:                    r.TTL,
		InstanceType:           r.InstanceType,
		NodeGroups:             nodeGroups,
		Tags:                   tags,
		NetworkPolicy:          r.NetworkPolicy,
		DryRun:                 r.DryRun,
	}
	if r.MinNodeCount != "" {
		minNodes, err := strconv.Atoi(r.MinNodeCount)
		if err != nil {
			return errors.Wrapf(err, "failed to parse min-nodes value: %s", r.MinNodeCount)
		}
		if minNodes < 0 {
			return errors.Errorf("min-nodes must be a non-negative number: %s", r.MinNodeCount)
		}
		opts.MinNodeCount = &minNodes
	}
	if r.MaxNodeCount != "" {
		maxNodes, err := strconv.Atoi(r.MaxNodeCount)
		if err != nil {
			return errors.Wrapf(err, "failed to parse max-nodes value: %s", r.MaxNodeCount)
		}
		if maxNodes < 0 {
			return errors.Errorf("max-nodes must be a non-negative number: %s", r.MaxNodeCount)
		}
		opts.MaxNodeCount = &maxNodes
	}
	cl, err := r.createAndWaitForCluster(cmd.Context(), opts, r.WaitDuration)
	var waitTimeout error
	if err != nil {
		var timeout cmdutil.ClusterTimeoutError
		if errors.As(err, &timeout) {
			// Still print the partially ready cluster below, then exit 124.
			cmdutil.PrintIfError(cmd, err)
			waitTimeout = err
		} else {
			return err
		}
	}

	if r.Addons != nil {
		if err := r.createAndWaitForAddons(cmd.Context(), cl.ID); err != nil {
			return err
		}
	}

	if r.Quiet {
		if err := r.Identifier(cl.ID); err != nil {
			return err
		}
	} else if opts.DryRun && r.OutputFormat == "json" {
		if err := print.JSON(r.Stdout, map[string]any{"dryRun": true, "result": cl}); err != nil {
			return err
		}
	} else if opts.DryRun {
		estimatedCostMessage := fmt.Sprintf("Estimated cost: %s (if run to TTL of %s)", print.CreditsToDollarsDisplay(cl.EstimatedCost), cl.TTL)
		_, err := fmt.Fprintln(r.Writer, estimatedCostMessage)
		if err != nil {
			return err
		}
		_, err = fmt.Fprintln(r.Writer, "Dry run succeeded for cluster create.")
		if err != nil {
			return err
		}
	} else if err := print.Cluster(r.OutputFormat, r.Writer, cl); err != nil {
		return err
	}

	if waitTimeout != nil {
		// Error details already printed above; map to exit 124 in main only.
		cmd.SilenceErrors = true
		return cmdutil.NewExitError(124, waitTimeout)
	}
	return nil
}

func (r *createOptions) createAndWaitForAddons(ctx context.Context, clusterID string) error {
	for _, addon := range r.Addons {
		if addon == "object-store" {
			// ClusterID, DryRun, Duration and Output are common to all
			// addons and cluster create, so they are inherited from the
			// cluster create command.
			addonOptions := objectStoreOptions{Commands: r.Commands, ClusterID: clusterID, Bucket: r.Bucket, DryRun: r.DryRun, Duration: r.WaitDuration}
			err := addonOptions.clusterAddonCreateObjectStoreCreateRun(ctx)
			if err != nil {
				return err
			}
		}
	}

	return nil
}

func (r *Commands) createAndWaitForCluster(ctx context.Context, opts api.CreateClusterOpts, wait time.Duration) (*types.Cluster, error) {
	cl, ve, err := r.API.CreateCluster(ctx, opts)
	if errors.Is(err, api.ErrForbidden) {
		return nil, cmdutil.MatrixError(err)
	} else if err != nil {
		return nil, errors.Wrap(err, "create cluster")
	}

	if ve != nil && ve.Message != "" {
		if ve.ValidationError != nil && len(ve.ValidationError.Errors) > 0 {
			if len(ve.ValidationError.SupportedDistributions) > 0 {
				_ = print.ClusterVersions("table", r.Writer, ve.ValidationError.SupportedDistributions)
			}
		}
		return nil, errors.New(ve.Message)
	}

	if opts.DryRun {
		return cl, nil
	}

	// if the wait flag was provided, we poll the api until the cluster is ready, or a timeout
	if wait > 0 {
		return waitForCluster(ctx, r.API, cl.ID, wait)
	}

	return cl, nil
}

func generateClusterName() string {
	return namesgenerator.GetRandomName(0)
}

func waitForCluster(ctx context.Context, client *api.Client, id string, duration time.Duration) (*types.Cluster, error) {
	latest := &types.Cluster{ID: id}
	err := poll.Until(ctx, duration, 5*time.Second, func(ctx context.Context) (bool, error) {
		current, err := client.GetCluster(ctx, id)
		if err != nil {
			return false, errors.Wrap(err, "get cluster")
		}
		if current == nil {
			return false, errors.New("missing cluster in response")
		}
		latest = current
		if current.Status == types.ClusterStatusError || current.Status == types.ClusterStatusUpgradeError {
			return false, errors.New("cluster failed to provision")
		}
		return current.Status == types.ClusterStatusRunning, nil
	})
	if errors.Is(err, poll.ErrTimeout) {
		return latest, cmdutil.ClusterTimeoutError{Cluster: latest, Duration: duration}
	}
	if err != nil {
		return nil, err
	}
	return latest, nil
}

func parseClusterNodeGroups(nodeGroups []string) ([]api.NodeGroup, error) {
	parsedNodeGroups := []api.NodeGroup{}
	for _, nodeGroup := range nodeGroups {
		field := strings.Split(nodeGroup, ",")
		ng := api.NodeGroup{}
		for _, f := range field {
			fieldParsed := strings.SplitN(f, "=", 2)
			if len(fieldParsed) != 2 {
				return nil, errors.Errorf("invalid node group format: %s", nodeGroup)
			}
			parsedFieldKey := fieldParsed[0]
			parsedFieldValue := fieldParsed[1]
			switch parsedFieldKey {
			case "name":
				ng.Name = parsedFieldValue
			case "instance-type":
				ng.InstanceType = parsedFieldValue
			case "nodes":
				nodes, err := strconv.Atoi(parsedFieldValue)
				if err != nil {
					return nil, errors.Wrapf(err, "failed to parse nodes value: %s", parsedFieldValue)
				}
				ng.Nodes = nodes
			case "min-nodes":
				minNodes, err := strconv.Atoi(parsedFieldValue)
				if err != nil {
					return nil, errors.Wrapf(err, "failed to parse min-nodes value: %s", parsedFieldValue)
				}
				if minNodes < 0 {
					return nil, errors.Errorf("min-nodes must be a non-negative number: %s", parsedFieldValue)
				}
				ng.MinNodes = &minNodes
			case "max-nodes":
				maxNodes, err := strconv.Atoi(parsedFieldValue)
				if err != nil {
					return nil, errors.Wrapf(err, "failed to parse max-nodes value: %s", parsedFieldValue)
				}
				if maxNodes < 0 {
					return nil, errors.Errorf("max-nodes must be a non-negative number: %s", parsedFieldValue)
				}
				ng.MaxNodes = &maxNodes
			case "disk":
				diskSize, err := strconv.Atoi(parsedFieldValue)
				if err != nil {
					return nil, errors.Wrapf(err, "failed to parse disk value: %s", parsedFieldValue)
				}
				ng.Disk = diskSize
			default:
				return nil, errors.Errorf("invalid node group field: %s", parsedFieldKey)
			}
		}

		parsedNodeGroups = append(parsedNodeGroups, ng)
	}
	return parsedNodeGroups, nil
}
