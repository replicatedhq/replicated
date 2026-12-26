package registry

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
