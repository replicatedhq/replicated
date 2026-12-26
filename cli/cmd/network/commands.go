package network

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
