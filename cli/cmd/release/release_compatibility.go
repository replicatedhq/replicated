package release

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/cli/print"
	"github.com/spf13/cobra"
)

type compatibilityOptions struct {
	*Commands
	KubernetesDistribution string
	KubernetesVersion      string
	Success                bool
	Failure                bool
	Notes                  string
}

func (c *Commands) InitReleaseCompatibility(parent *cobra.Command) *cobra.Command {
	r := &compatibilityOptions{Commands: c}
	cmd := &cobra.Command{
		Use:   "compatibility SEQUENCE",
		Args:  cobra.ExactArgs(1),
		Short: "Report release compatibility",
		Long:  "Report release compatibility for a kubernetes distribution and version",
		RunE:  r.reportReleaseCompatibility,
	}
	parent.AddCommand(cmd)

	cmd.Flags().StringVar(&r.KubernetesDistribution, "distribution", "", "Kubernetes distribution of the cluster to report on.")
	cmd.Flags().StringVar(&r.KubernetesVersion, "version", "", "Kubernetes version of the cluster to report on (format is distribution dependent)")
	cmd.Flags().BoolVar(&r.Success, "success", false, "If set, the compatibility will be reported as a success.")
	cmd.Flags().BoolVar(&r.Failure, "failure", false, "If set, the compatibility will be reported as a failure.")
	cmd.Flags().StringVar(&r.Notes, "notes", "", "Additional notes to report.")

	cmd.MarkFlagRequired("distribution")
	cmd.MarkFlagRequired("version")

	return cmd
}

func (r *compatibilityOptions) reportReleaseCompatibility(cmd *cobra.Command, args []string) error {
	// parse sequence positional arguments
	if len(args) != 1 {
		return errors.New("release sequence is required")
	}
	seq, err := strconv.ParseInt(args[0], 10, 64)
	if err != nil {
		return fmt.Errorf("failed to parse sequence argument %s", args[0])
	}

	//Check if one of success or failure is set
	if r.Success && r.Failure {
		return fmt.Errorf("cannot set both success and failure")
	}
	if !r.Success && !r.Failure {
		return fmt.Errorf("must set either success or failure")
	}

	success := false
	if r.Success {
		success = true
	}

	ve, err := r.API.ReportReleaseCompatibility(cmd.Context(), r.AppID, seq, r.KubernetesDistribution, r.KubernetesVersion, success, r.Notes)
	if ve != nil && len(ve.Errors) > 0 {
		if len(ve.SupportedDistributions) > 0 {
			print.ClusterVersions("table", r.Writer, ve.SupportedDistributions)
		}
		return fmt.Errorf("%s", errors.New(strings.Join(ve.Errors, ",")))
	}
	if err != nil {
		return err
	}

	return nil
}
