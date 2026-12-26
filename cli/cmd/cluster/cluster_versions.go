package cluster

import (
	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/cli/internal/cmdutil"
	"github.com/replicatedhq/replicated/cli/print"
	"github.com/replicatedhq/replicated/pkg/platformclient"
	"github.com/replicatedhq/replicated/pkg/types"
	"github.com/spf13/cobra"
)

type versionsOptions struct {
	*Commands
	Distribution string
}

func (c *Commands) InitClusterVersions(parent *cobra.Command) *cobra.Command {
	r := &versionsOptions{Commands: c}
	cmd := &cobra.Command{
		Use:   "versions",
		Short: "List cluster versions.",
		Long:  `The 'versions' command lists available Kubernetes versions for supported distributions. You can filter the versions by specifying a distribution and choose between different output formats.`,
		Example: `# List all available Kubernetes cluster versions
replicated cluster versions

# List available versions for a specific distribution (e.g., eks)
replicated cluster versions --distribution eks

# Output the versions in JSON format
replicated cluster versions --output json`,
		RunE: r.listClusterVersions,
	}
	parent.AddCommand(cmd)

	cmd.Flags().StringVar(&r.Distribution, "distribution", "", "Kubernetes distribution to filter by.")

	return cmd
}

func (r *versionsOptions) listClusterVersions(_ *cobra.Command, args []string) error {
	cv, err := r.KotsAPI.ListClusterVersions()
	if errors.Cause(err) == platformclient.ErrForbidden {
		if cmdutil.IsRBACDeniedError(err) {
			return errors.New(err.Error())
		}
		return cmdutil.ErrCompatibilityMatrixTermsNotAccepted
	} else if err != nil {
		return errors.Wrap(err, "list cluster versions")
	}

	if r.Distribution != "" {
		var filteredCV []*types.ClusterVersion
		for _, cluster := range cv {
			if cluster.Name == r.Distribution {
				filteredCV = append(filteredCV, cluster)
				break
			}
		}
		cv = filteredCV
	}

	if len(cv) == 0 {
		return print.NoClusterVersions(r.OutputFormat, r.Writer)
	}

	return print.ClusterVersions(r.OutputFormat, r.Writer, cv)
}
