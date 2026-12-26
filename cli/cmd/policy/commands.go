package policy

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
