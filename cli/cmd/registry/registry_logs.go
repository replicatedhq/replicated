package registry

import (
	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/cli/print"
	"github.com/spf13/cobra"
)

func (r *Commands) InitRegistryLogs(parent *cobra.Command) *cobra.Command {
	cmd := &cobra.Command{
		Use:          "logs NAME",
		Args:         cobra.ExactArgs(1),
		Short:        "show registry logs",
		Long:         `show registry logs for a single registry`,
		RunE:         r.logsRegistry,
		Hidden:       true,
		SilenceUsage: true,
	}
	parent.AddCommand(cmd)

	return cmd
}

func (r *Commands) logsRegistry(cmd *cobra.Command, args []string) error {
	if len(args) != 1 {
		return errors.New("missing endpoint")
	}
	hostname := args[0]

	logs, err := r.API.LogsRegistry(cmd.Context(), hostname)
	if err != nil {
		return errors.Wrap(err, "registry logs")
	}

	return print.RegistryLogs(r.Writer, logs)
}
