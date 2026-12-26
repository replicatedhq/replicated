package app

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

// Register attaches the app commands to the root.
func (r *Commands) Register(rootCmd *cobra.Command) *cobra.Command {
	appCmd := r.InitAppCommand(rootCmd)
	r.InitAppList(appCmd)
	r.InitAppCreate(appCmd)
	r.InitAppRm(appCmd)
	appHostnameCmd := r.InitAppHostnameCommand(appCmd)
	r.InitAppHostnameListCommand(appHostnameCmd)
	cmdutil.Require(appHostnameCmd, cmdutil.WithCachedAPI)
	cmdutil.Require(appCmd, cmdutil.WithAPI)
	return appCmd
}
