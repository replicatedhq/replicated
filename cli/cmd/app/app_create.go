package app

import (
	"context"

	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/cli/print"
	"github.com/replicatedhq/replicated/pkg/kotsclient"
	"github.com/replicatedhq/replicated/pkg/types"
	"github.com/spf13/cobra"
)

type createAppOpts struct {
	name string
}

func (r *Commands) InitAppCreate(parent *cobra.Command) *cobra.Command {
	opts := createAppOpts{}
	cmd := &cobra.Command{
		Use:   "create --name NAME",
		Short: "Create a new application",
		Long: `Create a new application in your Replicated account.

This command allows you to initialize a new application that can be distributed
and managed using the KOTS platform. When you create a new app, it will be set up
with default configurations, which you can later customize.

The --name flag is required and will be used as the application's name.`,
		Example: `# Create a new app named "My App"
replicated app create --name "My App"

# Create a new app and output the result in JSON format
replicated app create --name "Another App" --output json

# Create a new app with a specific name and view details in table format
replicated app create --name "Custom App" --output table`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if opts.name == "" {
				return errors.New("missing app name")
			}

			return r.createApp(cmd.Context(), cmd, opts)
		},
		SilenceUsage: true,
	}
	cmd.Flags().StringVar(&opts.name, "name", "", "Application name")
	cmd.MarkFlagRequired("name")
	parent.AddCommand(cmd)
	return cmd
}

func (r *Commands) createApp(ctx context.Context, cmd *cobra.Command, opts createAppOpts) error {
	kotsRestClient := kotsclient.VendorV3Client{
		HTTPClient: *r.PlatformAPI,
	}

	app, err := kotsRestClient.CreateKOTSApp(ctx, opts.name)
	if err != nil {
		return errors.Wrap(err, "create app")
	}

	apps := []types.AppAndChannels{
		{
			App: &types.App{
				ID:        app.Id,
				Name:      app.Name,
				Slug:      app.Slug,
				Scheduler: "kots",
			},
		},
	}

	return print.Apps(r.OutputFormat, r.Writer, apps)
}
