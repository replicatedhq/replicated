package instance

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

// Register attaches the instance commands to the root.
func (r *Commands) Register(rootCmd *cobra.Command) *cobra.Command {
	instanceCmd := r.InitInstanceCommand(rootCmd)
	r.InitInstanceLSCommand(instanceCmd)
	r.InitInstanceInspectCommand(instanceCmd)
	r.InitInstanceTagCommand(instanceCmd)
	cmdutil.Require(instanceCmd, cmdutil.WithApp)
	return instanceCmd
}
