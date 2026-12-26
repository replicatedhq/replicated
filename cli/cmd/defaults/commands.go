package defaults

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

// Register attaches the defaults commands to the root.
func (r *Commands) Register(rootCmd *cobra.Command) *cobra.Command {
	defaultCmd := r.InitDefaultCommand(rootCmd)
	r.InitDefaultShowCommand(defaultCmd)
	r.InitDefaultSetCommand(defaultCmd)
	r.InitDefaultClearCommand(defaultCmd)
	r.InitDefaultClearAllCommand(defaultCmd)
	cmdutil.Require(defaultCmd, cmdutil.WithCachedAPI)
	return defaultCmd
}
