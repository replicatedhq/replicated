package cluster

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

// Register attaches the cluster commands to the root.
func (r *Commands) Register(rootCmd *cobra.Command) *cobra.Command {
	clusterCmd := r.InitClusterCommand(rootCmd)
	r.InitClusterCreate(clusterCmd)
	r.InitClusterUpgrade(clusterCmd)
	r.InitClusterList(clusterCmd)
	r.InitClusterKubeconfig(clusterCmd)
	r.InitClusterRemove(clusterCmd)
	r.InitClusterVersions(clusterCmd)
	r.InitClusterShell(clusterCmd)
	clusterNodeGroupCmd := r.InitClusterNodeGroup(clusterCmd)
	r.InitClusterNodeGroupList(clusterNodeGroupCmd)
	clusterAddonCmd := r.InitClusterAddon(clusterCmd)
	r.InitClusterAddonLs(clusterAddonCmd)
	r.InitClusterAddonRm(clusterAddonCmd)
	clusterAddonCreateCmd := r.InitClusterAddonCreate(clusterAddonCmd)
	r.InitClusterAddonCreateObjectStore(clusterAddonCreateCmd)
	clusterPortCmd := r.InitClusterPort(clusterCmd)
	r.InitClusterPortLs(clusterPortCmd)
	r.InitClusterPortExpose(clusterPortCmd)
	r.InitClusterPortRm(clusterPortCmd)
	clusterPrepareCmd := r.InitClusterPrepare(clusterCmd)
	clusterUpdateCmd := r.InitClusterUpdateCommand(clusterCmd)
	r.InitClusterUpdateTTL(clusterUpdateCmd)
	r.InitClusterUpdateNodegroup(clusterUpdateCmd)
	cmdutil.Require(clusterCmd, cmdutil.WithAPI)
	cmdutil.Require(clusterPrepareCmd, cmdutil.WithApp)
	return clusterCmd
}
