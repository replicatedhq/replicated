package enterpriseportal

import (
	"fmt"

	"github.com/spf13/cobra"
)

type updateEnterprisePortalStatusOpts struct {
	status string
}

func (r *Commands) InitEnterprisePortalStatusUpdateCmd(parent *cobra.Command) *cobra.Command {
	opts := updateEnterprisePortalStatusOpts{}

	cmd := &cobra.Command{
		Use:   "update",
		Short: "Update the status of the Enterprise Portal",
		Long: `Update the current status of the Enterprise Portal for the specified application.

This command allows you to change the status of the Enterprise Portal associated
with the current application. Valid statuses are: active, inactive, pending.

If no application is specified, the command will use the default application
set in your configuration.

The new status must be provided using the --status flag.`,
		Example: `# Update the Enterprise Portal status for the default application
replicated enterprise-portal status update --status active

# Update the Enterprise Portal status for a specific application
replicated enterprise-portal status update --app myapp --status inactive

# Update the Enterprise Portal status and output in JSON format
replicated enterprise-portal status update --status pending --output json

# Update the Enterprise Portal status and output in table format (default)
replicated enterprise-portal status update --status active --output table`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return r.enterprisePortalStatusUpdate(cmd, r.AppID, opts)
		},
		SilenceUsage: true,
	}
	parent.AddCommand(cmd)
	cmd.Flags().StringVar(&opts.status, "status", "", "The status to set for the enterprise portal (active|inactive|pending)")

	cmd.MarkFlagRequired("status")

	return cmd
}

func (r *Commands) enterprisePortalStatusUpdate(cmd *cobra.Command, appID string, opts updateEnterprisePortalStatusOpts) error {
	status, err := r.API.UpdateEnterprisePortalStatus(cmd.Context(), appID, opts.status)
	if err != nil {
		return err
	}

	fmt.Fprintf(r.Stdout, "Enterprise Portal Status: %s\n", status)
	return nil
}
