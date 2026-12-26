package policy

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

// Register attaches the policy commands to the root.
func (r *Commands) Register(rootCmd *cobra.Command) *cobra.Command {
	policyCmd := r.InitPolicyCommand(rootCmd)
	r.InitPolicyList(policyCmd)
	r.InitPolicyGet(policyCmd)
	r.InitPolicyCreate(policyCmd)
	r.InitPolicyUpdate(policyCmd)
	r.InitPolicyRm(policyCmd)
	cmdutil.Require(policyCmd, cmdutil.WithAPI)
	return policyCmd
}
