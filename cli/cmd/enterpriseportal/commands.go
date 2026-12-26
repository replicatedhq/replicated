package enterpriseportal

import (
	"github.com/replicatedhq/replicated/cli/internal/cmdutil"
	"github.com/spf13/cobra"
)

type Commands struct {
	*cmdutil.IOStreams
	*cmdutil.Remote
	*cmdutil.Application
	*cmdutil.Auth
}

func New(streams *cmdutil.IOStreams, remote *cmdutil.Remote, application *cmdutil.Application, auth *cmdutil.Auth) *Commands {
	return &Commands{IOStreams: streams, Remote: remote, Application: application, Auth: auth}
}

// Register attaches the enterpriseportal commands to the root.
func (r *Commands) Register(rootCmd *cobra.Command) *cobra.Command {
	enterprisePortalCmd := r.InitEnterprisePortalCommand(rootCmd)
	enterprisePortalStatusCmd := r.InitEnterprisePortalStatusCmd(enterprisePortalCmd)
	r.InitEnterprisePortalStatusGetCmd(enterprisePortalStatusCmd)
	r.InitEnterprisePortalStatusUpdateCmd(enterprisePortalStatusCmd)
	r.InitEnterprisePortalInviteCmd(enterprisePortalCmd)
	enterprisePortalUserCmd := r.InitEnterprisePortalUserCmd(enterprisePortalCmd)
	r.InitEnterprisePortalUserLsCmd(enterprisePortalUserCmd)
	cmdutil.Require(r.InitEnterprisePortalPreviewCmd(enterprisePortalCmd), cmdutil.WithCache)
	cmdutil.Require(enterprisePortalCmd, cmdutil.WithApp)
	return enterprisePortalCmd
}
