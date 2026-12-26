package enterpriseportal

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
