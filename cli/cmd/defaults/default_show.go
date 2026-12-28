package defaults

import (
	"fmt"

	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/cli/print"
	"github.com/replicatedhq/replicated/pkg/types"
	"github.com/spf13/cobra"
)

func (r *Commands) InitDefaultShowCommand(parent *cobra.Command) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "get KEY",
		Aliases: []string{"show"},
		Short:   "Show default value for a key",
		Long: `Shows defaul values for the specified key.

This command shows default values that will be used by other commands run by the current user.

Supported keys:
- app: the default application to use

The output can be customized using the --output flag to display results in
either table or JSON format.`,
		Example: `# Show default application
replicated default get app
`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return r.showDefault(cmd, args[0])
		},
	}

	parent.AddCommand(cmd)

	return cmd
}

func (r *Commands) showDefault(cmd *cobra.Command, defaultType string) error {
	defaultValue, err := r.Cache.GetDefault(defaultType)
	if err != nil {
		return errors.Wrap(err, "get default value")
	}

	if defaultValue == "" {
		if r.OutputFormat == "json" {
			fmt.Fprintln(r.Stdout, "{}")
		} else {
			fmt.Fprintf(r.Stdout, "No default set for %s\n", defaultType)
		}
		return nil
	}

	switch defaultType {
	case "app":
		app, err := r.getApp(cmd.Context(), defaultValue, r.API)
		if err != nil {
			return errors.Wrap(err, "get app")
		}

		if err := print.Apps(r.OutputFormat, r.Writer, []types.AppAndChannels{{App: app}}); err != nil {
			return errors.Wrap(err, "print app")
		}
	}

	return nil
}
