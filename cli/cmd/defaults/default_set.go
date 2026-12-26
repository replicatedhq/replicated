package defaults

import (
	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/cli/print"
	"github.com/replicatedhq/replicated/pkg/types"
	"github.com/spf13/cobra"
)

func (r *Commands) InitDefaultSetCommand(parent *cobra.Command) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "set KEY VALUE",
		Short: "Set default value for a key",
		Long: `Sets default value for the specified key.

This command sets default values that will be used by other commands run by the current user.

Supported keys:
- app: the default application to use

The output can be customized using the --output flag to display results in
either table or JSON format.`,
		Example: `# Set default application
replicated default set app my-app-slug`,
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			return r.setDefault(cmd, args[0], args[1])
		},
	}

	parent.AddCommand(cmd)

	return cmd
}

func (r *Commands) setDefault(cmd *cobra.Command, defaultType string, defaultValue string) error {
	switch defaultType {
	case "app":
		app, err := r.getApp(cmd.Context(), defaultValue, r.API.KotsClient)
		if err != nil {
			return errors.Wrap(err, "get app")
		}

		if err := r.Cache.SetDefault(defaultType, defaultValue); err != nil {
			return errors.Wrap(err, "set default in cache")
		}

		if err := print.Apps(r.OutputFormat, r.Writer, []types.AppAndChannels{{App: app}}); err != nil {
			return errors.Wrap(err, "print app")
		}

		return nil
	default:
		return errors.Errorf("unknown default type: %s", defaultType)
	}
}
