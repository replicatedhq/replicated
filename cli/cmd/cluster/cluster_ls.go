package cluster

import (
	"reflect"
	"time"

	"github.com/replicatedhq/replicated/cli/internal/cmdutil"

	"github.com/manifoldco/promptui"
	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/cli/print"
	"github.com/replicatedhq/replicated/pkg/platformclient"
	"github.com/replicatedhq/replicated/pkg/types"
	"github.com/spf13/cobra"
)

type lsOptions struct {
	*Commands
	ShowTerminated bool
	StartTime      string
	EndTime        string
	Watch          bool
}

func (c *Commands) InitClusterList(parent *cobra.Command) *cobra.Command {
	r := &lsOptions{Commands: c}
	cmd := &cobra.Command{
		Use:     "ls",
		Args:    cobra.NoArgs,
		Aliases: []string{"list"},
		Short:   "List test clusters.",
		Long: `The 'cluster ls' command lists all test clusters. This command provides information about the clusters, such as their status, name, distribution, version, and creation time. The output can be formatted in different ways, depending on your needs.

You can filter the list of clusters by time range and status (e.g., show only terminated clusters). You can also watch clusters in real-time, which updates the list every few seconds.

Clusters that have been deleted will be shown with a 'deleted' status.`,
		Example: `# List all clusters with default table output
replicated cluster ls

# Show clusters created after a specific date
replicated cluster ls --start-time 2023-01-01T00:00:00Z

# Watch for real-time updates
replicated cluster ls --watch

# List clusters with JSON output
replicated cluster ls --output json

# List only terminated clusters
replicated cluster ls --show-terminated

# List clusters with wide table output
replicated cluster ls --output wide`,
		RunE: r.listClusters,
	}
	parent.AddCommand(cmd)
	cmdutil.AddListOptions(cmd, "name, id")

	cmd.Flags().BoolVar(&r.ShowTerminated, "show-terminated", false, "when set, only show terminated clusters")
	cmd.Flags().StringVar(&r.StartTime, "start-time", "", "start time for the query (Format: 2006-01-02T15:04:05Z)")
	cmd.Flags().StringVar(&r.EndTime, "end-time", "", "end time for the query (Format: 2006-01-02T15:04:05Z)")
	cmd.Flags().BoolVarP(&r.Watch, "watch", "w", false, "watch clusters")

	return cmd
}

func (r *lsOptions) listClusters(cmd *cobra.Command, args []string) error {
	const longForm = "2006-01-02T15:04:05Z"
	var startTime, endTime *time.Time
	if r.StartTime != "" {
		st, err := time.Parse(longForm, r.StartTime)
		if err != nil {
			return errors.Wrap(err, "parse start time")
		}
		startTime = &st
	}
	if r.EndTime != "" {
		et, err := time.Parse(longForm, r.EndTime)
		if err != nil {
			return errors.Wrap(err, "parse end time")
		}
		endTime = &et
	}

	clusters, err := r.KotsAPI.ListClusters(r.ShowTerminated, startTime, endTime)
	if errors.Cause(err) == platformclient.ErrForbidden {
		if cmdutil.IsRBACDeniedError(err) {
			return errors.New(err.Error())
		}
		return cmdutil.ErrCompatibilityMatrixTermsNotAccepted
	} else if err != nil {
		return errors.Wrap(err, "list clusters")
	}

	clusters = cmdutil.ListRows(cmdutil.ReadListOptions(cmd), clusters, func(x *types.Cluster) cmdutil.ListKey { return cmdutil.ListKey{Name: x.Name, ID: x.ID} })
	header := true
	if r.Watch {

		// Checks to see if the outputFormat is table
		if r.OutputFormat != "table" && r.OutputFormat != "wide" {
			return errors.New("watch is only supported for table output")
		}

		clustersToPrint := make([]*types.Cluster, 0)

		// Prints the intial list of clusters
		if len(clusters) == 0 {
			print.NoClusters(r.OutputFormat, r.Writer)
		} else {
			clustersToPrint = append(clustersToPrint, clusters...)
		}

		// Runs until ctrl C is recognized
		for range time.Tick(2 * time.Second) {
			newClusters, err := r.KotsAPI.ListClusters(r.ShowTerminated, startTime, endTime)
			if err != nil {
				if err == promptui.ErrInterrupt {
					return errors.New("interrupted")
				}

				return errors.Wrap(err, "watch clusters")
			}

			// Create a map from the IDs of the new clusters
			newClusterMap := make(map[string]*types.Cluster)
			for _, newCluster := range newClusters {
				newClusterMap[newCluster.ID] = newCluster
			}

			// Create a map from the IDs of the old clusters
			oldClusterMap := make(map[string]*types.Cluster)
			for _, cluster := range clusters {
				oldClusterMap[cluster.ID] = cluster
			}

			// Check for new clusters and print them
			for id, newCluster := range newClusterMap {
				if oldCluster, found := oldClusterMap[id]; !found {
					clustersToPrint = append(clustersToPrint, newCluster)
				} else {
					// Check if properties of existing clusters have changed
					// reset EstimatedCost (as it is calculated on the fly and not stored in the API response)
					oldCluster.EstimatedCost = 0
					if !reflect.DeepEqual(newCluster, oldCluster) {
						clustersToPrint = append(clustersToPrint, newCluster)
					}
				}
			}

			// Check for removed clusters and print them, changing their status to be "deleted"
			for id, cluster := range oldClusterMap {
				if _, found := newClusterMap[id]; !found {
					cluster.Status = types.ClusterStatusDeleted
					clustersToPrint = append(clustersToPrint, cluster)
				}
			}

			// Prints the clusters
			if len(clustersToPrint) > 0 {
				print.Clusters(r.OutputFormat, r.Writer, clustersToPrint, header)
				header = false // only print the header once
			}

			clusters = newClusters
			clustersToPrint = make([]*types.Cluster, 0)
		}
	}

	if len(clusters) == 0 {
		return print.NoClusters(r.OutputFormat, r.Writer)
	}

	return print.Clusters(r.OutputFormat, r.Writer, clusters, true)
}
