package vm

import (
	"github.com/replicatedhq/replicated/cli/internal/cmdutil"
	"github.com/spf13/cobra"
)

type Commands struct {
	*cmdutil.IOStreams
	*cmdutil.Remote
}

func New(streams *cmdutil.IOStreams, remote *cmdutil.Remote) *Commands {
	return &Commands{IOStreams: streams, Remote: remote}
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
