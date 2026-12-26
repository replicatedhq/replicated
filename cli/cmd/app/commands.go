package app

import (
	"github.com/replicatedhq/replicated/cli/internal/cmdutil"
	"github.com/spf13/cobra"
)

type Commands struct {
	*cmdutil.IOStreams
	*cmdutil.Remote
	*cmdutil.Application
}

func New(streams *cmdutil.IOStreams, remote *cmdutil.Remote, application *cmdutil.Application) *Commands {
	return &Commands{IOStreams: streams, Remote: remote, Application: application}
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
