package cluster

import (
	"fmt"

	"github.com/replicatedhq/replicated/cli/internal/cmdutil"

	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/pkg/platformclient"
	"github.com/spf13/cobra"
)

func (r *Commands) InitClusterCommand(parent *cobra.Command) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "cluster",
		Short: "Manage test Kubernetes clusters.",
		Long:  `The 'cluster' command allows you to manage and interact with Kubernetes clusters used for testing purposes. With this command, you can create, list, remove, and manage node groups within clusters, as well as retrieve information about available clusters.`,
		Example: `# Create a single-node EKS cluster
replicated cluster create --distribution eks --version 1.31

# List all clusters
replicated cluster ls

# Remove a specific cluster by ID
replicated cluster rm <cluster-id>

# List all nodegroups in a specific cluster
replicated cluster nodegroup ls <cluster-id>`,
	}
	parent.AddCommand(cmd)

	return cmd
}

func (r *Commands) completeClusterIDs(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	err := r.InitCompletionClient()
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	var clusterIDs []string
	clusters, err := r.KotsAPI.ListClusters(false, nil, nil)
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	for _, cluster := range clusters {
		clusterIDs = append(clusterIDs, cluster.ID)
	}
	return clusterIDs, cobra.ShellCompDirectiveNoFileComp
}

func (r *Commands) completeClusterNames(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	err := r.InitCompletionClient()
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	var clusterNames []string
	clusters, err := r.KotsAPI.ListClusters(false, nil, nil)
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	for _, cluster := range clusters {
		clusterNames = append(clusterNames, cluster.Name)
	}
	return clusterNames, cobra.ShellCompDirectiveNoFileComp
}

func (r *Commands) completeClusterDistributions(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	err := r.InitCompletionClient()
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	var distributions []string
	clusterVersions, err := r.KotsAPI.ListClusterVersions()
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	for _, clusterVersion := range clusterVersions {
		distributions = append(distributions, clusterVersion.Name)
	}
	return distributions, cobra.ShellCompDirectiveNoFileComp
}

func (r *Commands) completeClusterVersions(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	err := r.InitCompletionClient()
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	var versions []string
	clusterVersions, err := r.KotsAPI.ListClusterVersions()
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	for _, clusterVersion := range clusterVersions {
		if clusterVersion.Name == cmd.Flag("distribution").Value.String() {
			versions = append(versions, clusterVersion.Versions...)
		}
	}
	return versions, cobra.ShellCompDirectiveNoFileComp
}

func (r *Commands) completeClusterInstanceTypes(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	err := r.InitCompletionClient()
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	var instanceTypes []string
	clusterVersions, err := r.KotsAPI.ListClusterVersions()
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	for _, clusterVersion := range clusterVersions {
		if clusterVersion.Name == cmd.Flag("distribution").Value.String() {
			instanceTypes = append(instanceTypes, clusterVersion.InstanceTypes...)
		}
	}
	return instanceTypes, cobra.ShellCompDirectiveNoFileComp
}

func (r *Commands) completeClusterIDsAndNames(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	err := r.InitCompletionClient()
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	var completions []string
	clusters, err := r.KotsAPI.ListClusters(false, nil, nil)
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	for _, cluster := range clusters {
		completions = append(completions, cluster.ID)
		if cluster.Name != "" {
			completions = append(completions, cluster.Name)
		}
	}
	return completions, cobra.ShellCompDirectiveNoFileComp
}

func (r *Commands) getClusterIDFromArg(arg string) (string, error) {
	_, err := r.KotsAPI.GetCluster(arg)
	if err == nil {
		return arg, nil
	}

	cause := errors.Cause(err)
	if cause != platformclient.ErrNotFound && cause != platformclient.ErrForbidden {
		return "", errors.Wrap(err, "get cluster")
	}

	clusters, err := r.KotsAPI.ListClusters(false, nil, nil)
	if errors.Cause(err) == platformclient.ErrForbidden {
		if cmdutil.IsRBACDeniedError(err) {
			return "", errors.New(err.Error())
		}
		return "", cmdutil.ErrCompatibilityMatrixTermsNotAccepted
	} else if err != nil {
		return "", errors.Wrap(err, "list clusters")
	}

	var matchingClusters []string
	for _, cluster := range clusters {
		if cluster.Name == arg {
			matchingClusters = append(matchingClusters, cluster.ID)
		}
	}

	switch len(matchingClusters) {
	case 0:
		return "", errors.Errorf("Cluster with name or ID '%s' not found", arg)
	case 1:
		return matchingClusters[0], nil
	default:
		return "", errors.Errorf("Multiple clusters found with name '%s'. Please use the cluster ID instead. Matching clusters: %s. To view all cluster IDs run `replicated cluster ls`",
			arg,
			fmt.Sprintf("%s (and %d more)", matchingClusters[0], len(matchingClusters)-1))
	}
}
