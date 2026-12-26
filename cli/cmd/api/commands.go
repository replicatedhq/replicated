package api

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

// Register attaches the api commands to the root.
func (r *Commands) Register(rootCmd *cobra.Command) *cobra.Command {
	apiCmd := r.InitAPICommand(rootCmd)
	r.InitAPIGet(apiCmd)
	r.InitAPIPost(apiCmd)
	r.InitAPIPut(apiCmd)
	r.InitAPIPatch(apiCmd)
	cmdutil.Require(apiCmd, cmdutil.WithAPI)
	return apiCmd
}
