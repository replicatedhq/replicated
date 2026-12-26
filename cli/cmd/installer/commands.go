package installer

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

// Register attaches the installer commands to the root.
func (r *Commands) Register(rootCmd *cobra.Command) *cobra.Command {
	installerCmd := r.InitInstallerCommand(rootCmd)
	r.InitInstallerCreate(installerCmd)
	r.InitInstallerList(installerCmd)
	cmdutil.Require(installerCmd, cmdutil.WithApp)
	return installerCmd
}
