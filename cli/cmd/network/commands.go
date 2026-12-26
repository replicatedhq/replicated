package network

import (
	"github.com/replicatedhq/replicated/cli/internal/cmdutil"
	"github.com/spf13/cobra"
)

type Commands struct {
	*cmdutil.IOStreams
	*cmdutil.Remote
}

func New(streams *cmdutil.IOStreams, remote *cmdutil.Remote) *Commands {
	return &Commands{IOStreams: streams, Remote: remote}
}

// Register attaches the network commands to the root.
func (r *Commands) Register(rootCmd *cobra.Command) *cobra.Command {
	networkCmd := r.InitNetworkCommand(rootCmd)
	r.InitNetworkCreate(networkCmd)
	r.InitNetworkList(networkCmd)
	r.InitNetworkRemove(networkCmd)
	r.InitNetworkReport(networkCmd)
	r.InitNetworkUpdateCommand(networkCmd)
	cmdutil.Require(networkCmd, cmdutil.WithAPI)
	return networkCmd
}
