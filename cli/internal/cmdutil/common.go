package cmdutil

import (
	"fmt"
	"strings"
	"time"

	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/pkg/api"
	"github.com/replicatedhq/replicated/pkg/types"
	"github.com/spf13/cobra"
)

var (
	ErrCompatibilityMatrixTermsNotAccepted = errors.New("You must read and accept the Compatibility Matrix Terms of Service before using this command. To view, please visit https://vendor.replicated.com/compatibility-matrix")
)

var ErrWaitDurationExceeded = errors.New("wait duration exceeded")

type ClusterTimeoutError struct {
	Cluster  *types.Cluster
	Duration time.Duration
}

func (e ClusterTimeoutError) Error() string {
	return "wait duration exceeded"
}

var ErrVMWaitDurationExceeded = errors.New("wait duration exceeded")

type VMTimeoutError struct {
	VMs      []*types.VM
	Duration time.Duration
}

func (e VMTimeoutError) Error() string {
	return "wait duration exceeded"
}

func PrintIfError(cmd *cobra.Command, err error) {
	if err == nil {
		return
	}

	cmd.SilenceUsage = true

	var apiErr api.APIError
	var clusterErr ClusterTimeoutError
	var vmErr VMTimeoutError
	switch {
	case errors.As(err, &apiErr):
		err := apiErr
		fmt.Fprintf(cmd.ErrOrStderr(), "ERROR: %d\n", err.StatusCode)
		fmt.Fprintf(cmd.ErrOrStderr(), "METHOD: %s\n", err.Method)
		fmt.Fprintf(cmd.ErrOrStderr(), "ENDPOINT: %s\n", err.Endpoint)
		fmt.Fprintln(cmd.ErrOrStderr(), err.Message) // note that this can have multiple lines
	case errors.As(err, &clusterErr):
		err := clusterErr
		fmt.Fprintf(cmd.ErrOrStderr(), "Error: Wait timeout exceeded for cluster %s\n", err.Cluster.ID)
		fmt.Fprintf(cmd.ErrOrStderr(), "  Current Status: %s\n", err.Cluster.Status)
		if err.Cluster.LastSchedulingStatus != "" {
			fmt.Fprintf(cmd.ErrOrStderr(), "  Last Scheduling Status: %s\n", err.Cluster.LastSchedulingStatus)
		}
		fmt.Fprintf(cmd.ErrOrStderr(), "  Wait Duration: %s\n", err.Duration)
	case errors.As(err, &vmErr):
		err := vmErr
		fmt.Fprintf(cmd.ErrOrStderr(), "Error: Wait timeout exceeded for %d VM(s)\n", len(err.VMs))
		for _, vm := range err.VMs {
			if vm.Status != types.VMStatusRunning {
				fmt.Fprintf(cmd.ErrOrStderr(), "  VM %s:\n", vm.ID)
				fmt.Fprintf(cmd.ErrOrStderr(), "    Current Status: %s\n", vm.Status)
				if vm.LastSchedulingStatus != "" {
					fmt.Fprintf(cmd.ErrOrStderr(), "    Last Scheduling Status: %s\n", vm.LastSchedulingStatus)
				}
			}
		}
		fmt.Fprintf(cmd.ErrOrStderr(), "  Wait Duration: %s\n", err.Duration)
	default:
		fmt.Fprintf(cmd.ErrOrStderr(), "Error: %s\n", err.Error())
	}
}

func ParseTags(tags []string) ([]types.Tag, error) {
	parsedTags := []types.Tag{}
	for _, tag := range tags {
		tagParts := strings.SplitN(tag, "=", 2)
		if len(tagParts) != 2 {
			return nil, errors.Errorf("invalid tag format: %s", tag)
		}

		parsedTags = append(parsedTags, types.Tag{
			Key:   tagParts[0],
			Value: tagParts[1],
		})
	}
	return parsedTags, nil
}
