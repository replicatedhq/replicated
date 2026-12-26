package registry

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

// Register attaches the registry commands to the root.
func (r *Commands) Register(rootCmd *cobra.Command) *cobra.Command {
	registryCmd := r.InitRegistryCommand(rootCmd)
	r.InitRegistryList(registryCmd)
	r.InitRegistryRemove(registryCmd)
	r.InitRegistryTest(registryCmd)
	r.InitRegistryLogs(registryCmd)
	registryAddCmd := r.InitRegistryAdd(registryCmd)
	r.InitRegistryAddDockerHub(registryAddCmd)
	r.InitRegistryAddECR(registryAddCmd)
	r.InitRegistryAddGAR(registryAddCmd)
	r.InitRegistryAddGCR(registryAddCmd)
	r.InitRegistryAddGHCR(registryAddCmd)
	r.InitRegistryAddQuay(registryAddCmd)
	r.InitRegistryAddOther(registryAddCmd)
	cmdutil.Require(registryCmd, cmdutil.WithAPI)
	return registryCmd
}
