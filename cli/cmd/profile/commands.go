package profile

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

// Register attaches the profile commands to the root.
func (r *Commands) Register(rootCmd *cobra.Command) *cobra.Command {
	r.InitLoginCommand(rootCmd)
	r.InitLogoutCommand(rootCmd)
	profileCmd := r.InitProfileCommand(rootCmd)
	r.InitProfileAddCommand(profileCmd)
	r.InitProfileEditCommand(profileCmd)
	r.InitProfileLsCommand(profileCmd)
	r.InitProfileRmCommand(profileCmd)
	r.InitProfileSetDefaultCommand(profileCmd)
	r.InitProfileUseCommand(profileCmd)
	return profileCmd
}
