package app

import (
	"context"
	"strings"

	"github.com/replicatedhq/replicated/cli/internal/cmdutil"

	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/cli/print"
	"github.com/replicatedhq/replicated/pkg/types"
	"github.com/spf13/cobra"
)

func (r *Commands) InitAppList(parent *cobra.Command) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "list [NAME]",
		Aliases: []string{"ls"},
		Short:   "List applications",
		Long: `List all applications in your Replicated account,
or search for a specific application by name or ID.

This command displays information about your applications, including their
names, IDs, and associated channels. If a NAME argument is provided, it will
filter the results to show only applications that match the given name or ID.

The output can be customized using the --output flag to display results in
either table or JSON format.`,
		Example: `# List all applications
replicated app list

# Search for a specific application by name
replicated app list "My App"

# List applications and output in JSON format
replicated app list --output json

# Search for an application and display results in table format
replicated app list "App Name" --output table`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return r.listApps(cmd.Context(), cmd, args)
		},
		SilenceUsage: true,
	}
	cmd.Args = cobra.MaximumNArgs(1)
	parent.AddCommand(cmd)
	cmdutil.AddListOptions(cmd, "name, id, slug")
	return cmd
}

func (r *Commands) listApps(ctx context.Context, cmd *cobra.Command, args []string) error {
	kotsApps, err := r.API.ListApps(ctx, false)
	if err != nil {
		return errors.Wrap(err, "list apps")
	}

	if len(args) > 0 {
		appSearch := args[0]
		var resultApps []types.AppAndChannels
		for _, app := range kotsApps {
			if strings.Contains(app.App.ID, appSearch) || strings.Contains(app.App.Slug, appSearch) || strings.Contains(strings.ToLower(app.App.Name), strings.ToLower(appSearch)) {
				resultApps = append(resultApps, app)
			}
		}
		kotsApps = resultApps
	}
	kotsApps = cmdutil.ListRows(cmdutil.ReadListOptions(cmd), kotsApps, func(x types.AppAndChannels) cmdutil.ListKey {
		return cmdutil.ListKey{Name: x.App.Name, ID: x.App.ID, Slug: x.App.Slug}
	})
	return print.Apps(r.OutputFormat, r.Writer, kotsApps)
}
