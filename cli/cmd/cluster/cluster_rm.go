package cluster

import (
	"fmt"

	"github.com/replicatedhq/replicated/cli/internal/cmdutil"

	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/pkg/platformclient"
	"github.com/spf13/cobra"
)

type rmOptions struct {
	*Commands
	All    bool
	Tags   []string
	Names  []string
	DryRun bool
}

func (c *Commands) InitClusterRemove(parent *cobra.Command) *cobra.Command {
	r := &rmOptions{Commands: c}
	cmd := &cobra.Command{
		Use:     "rm ID_OR_NAME [ID_OR_NAME …]",
		Aliases: []string{"delete"},
		Short:   "Remove test clusters.",
		Long: `The 'rm' command removes test clusters immediately.

You can remove clusters by specifying a cluster ID or name, or by using other criteria such as cluster tags. Alternatively, you can remove all clusters in your account at once.

When specifying a name that matches multiple clusters, all clusters with that name will be removed.

This command can also be used in a dry-run mode to simulate the removal without actually deleting anything.

You cannot mix the use of cluster IDs or names with other options like removing by tag or removing all clusters at once.`,
		Example: `# Remove a specific cluster by ID or name
replicated cluster rm CLUSTER_ID_OR_NAME

# Remove multiple clusters by ID or name
replicated cluster rm CLUSTER_ID_1 CLUSTER_NAME_2

# Remove all clusters
replicated cluster rm --all`,
		RunE:              r.removeClusters,
		ValidArgsFunction: r.completeClusterIDsAndNames,
	}
	parent.AddCommand(cmd)

	cmd.Flags().StringArrayVar(&r.Names, "name", []string{}, "Name of the cluster to remove (can be specified multiple times)")
	cmd.RegisterFlagCompletionFunc("name", r.completeClusterNames)
	cmd.Flag("name").Deprecated = "use ID_OR_NAME arguments instead"
	cmd.Flags().StringArrayVar(&r.Tags, "tag", []string{}, "Tag of the cluster to remove (key=value format, can be specified multiple times)")

	cmd.Flags().BoolVar(&r.All, "all", false, "remove all clusters")

	cmd.Flags().BoolVar(&r.DryRun, "dry-run", false, "Dry run")

	return cmd
}

func (r *rmOptions) removeClusters(_ *cobra.Command, args []string) error {
	selection := cmdutil.Selection{Args: args, Names: r.Names, Tags: r.Tags, All: r.All}
	ids, err := selection.Resolve("Cluster", func(id string) (bool, error) {
		item, err := r.KotsAPI.GetCluster(id)
		if errors.Is(err, platformclient.ErrNotFound) {
			return false, nil
		}
		if err != nil {
			return false, err
		}
		if item == nil || item.ID != id {
			return false, errors.Errorf("unexpected Cluster returned for %q", id)
		}
		return true, nil
	}, func() ([]cmdutil.Target, error) {
		items, err := r.KotsAPI.ListClusters(false, nil, nil)
		if err != nil {
			return nil, err
		}
		targets := make([]cmdutil.Target, 0, len(items))
		for _, item := range items {
			if item == nil {
				return nil, errors.New("missing Cluster in response")
			}
			targets = append(targets, cmdutil.Target{ID: item.ID, Name: item.Name, Tags: item.Tags})
		}
		return targets, nil
	})
	if err != nil {
		return err
	}
	for _, id := range ids {
		if err := removeCluster(r, id); err != nil {
			return err
		}
	}
	return nil
}

func removeCluster(r *rmOptions, clusterID string) error {
	if r.DryRun {
		fmt.Fprintf(r.Stdout, "would remove cluster %s\n", clusterID)
		return nil
	}
	err := r.KotsAPI.RemoveCluster(clusterID)
	if errors.Cause(err) == platformclient.ErrForbidden {
		if cmdutil.IsRBACDeniedError(err) {
			return errors.New(err.Error())
		}
		return cmdutil.ErrCompatibilityMatrixTermsNotAccepted
	} else if err != nil {
		return errors.Wrap(err, "remove cluster")
	} else {
		fmt.Fprintf(r.Stdout, "removed cluster %s\n", clusterID)
	}
	return nil
}
