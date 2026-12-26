package installer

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

// Register attaches the installer commands to the root.
func (r *Commands) Register(rootCmd *cobra.Command) *cobra.Command {
	installerCmd := r.InitInstallerCommand(rootCmd)
	r.InitInstallerCreate(installerCmd)
	r.InitInstallerList(installerCmd)
	cmdutil.Require(installerCmd, cmdutil.WithApp)
	return installerCmd
}
