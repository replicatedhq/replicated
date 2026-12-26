package config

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

// Register attaches the config commands to the root.
func (r *Commands) Register(rootCmd *cobra.Command) *cobra.Command {
	configCmd := r.InitConfigCommand(rootCmd)
	r.InitInitCommand(configCmd)
	cmdutil.Require(configCmd, cmdutil.WithAPI)
	return configCmd
}
