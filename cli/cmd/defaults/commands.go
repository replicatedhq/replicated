package defaults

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
