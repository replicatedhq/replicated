package api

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
