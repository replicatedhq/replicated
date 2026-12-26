package profile

import (
	"github.com/replicatedhq/replicated/cli/internal/cmdutil"
	"github.com/spf13/cobra"
)

type Commands struct {
	*cmdutil.IOStreams
}

func New(streams *cmdutil.IOStreams) *Commands { return &Commands{IOStreams: streams} }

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
