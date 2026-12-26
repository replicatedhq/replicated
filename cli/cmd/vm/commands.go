package vm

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

// Register attaches the vm commands to the root.
func (r *Commands) Register(rootCmd *cobra.Command) *cobra.Command {
	vmCmd := r.InitVMCommand(rootCmd)
	r.InitVMCreate(vmCmd)
	r.InitVMList(vmCmd)
	r.InitVMVersions(vmCmd)
	r.InitVMRemove(vmCmd)
	r.InitVMSSHEndpoint(vmCmd)
	r.InitVMSCPEndpoint(vmCmd)
	vmUpdateCmd := r.InitVMUpdateCommand(vmCmd)
	r.InitVMUpdateTTL(vmUpdateCmd)
	r.InitVMUpdateRBACPolicy(vmUpdateCmd)
	vmPortCmd := r.InitVMPort(vmCmd)
	r.InitVMPortLs(vmPortCmd)
	r.InitVMPortExpose(vmPortCmd)
	r.InitVMPortRm(vmPortCmd)
	cmdutil.Require(vmCmd, cmdutil.WithAPI)
	return vmCmd
}
