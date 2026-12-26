package customer

import (
	"github.com/replicatedhq/replicated/cli/internal/cmdutil"
	"github.com/spf13/cobra"
)

type Commands struct {
	*cmdutil.IOStreams
	*cmdutil.Remote
	*cmdutil.Application
}

func New(streams *cmdutil.IOStreams, remote *cmdutil.Remote, application *cmdutil.Application) *Commands {
	return &Commands{IOStreams: streams, Remote: remote, Application: application}
}

// Register attaches the customer commands to the root.
func (r *Commands) Register(rootCmd *cobra.Command) *cobra.Command {
	customersCmd := r.InitCustomersCommand(rootCmd)
	r.InitCustomersLSCommand(customersCmd)
	r.InitCustomersCreateCommand(customersCmd)
	r.InitCustomersDownloadLicenseCommand(customersCmd)
	r.InitCustomersArchiveCommand(customersCmd)
	r.InitCustomersUnarchiveCommand(customersCmd)
	r.InitCustomersInspectCommand(customersCmd)
	r.InitCustomerUpdateCommand(customersCmd)
	cmdutil.Require(customersCmd, cmdutil.WithApp)
	return customersCmd
}
