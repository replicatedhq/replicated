package customer

import (
	"github.com/replicatedhq/replicated/cli/internal/cmdutil"
	"github.com/spf13/cobra"
)

// Commands constructs commands with shared services and invocation settings.
// Each constructor allocates its own flag values.
type Commands struct{ *cmdutil.Dependencies }

func New(deps *cmdutil.Dependencies) *Commands {
	return &Commands{Dependencies: deps}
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
