package enterpriseportal

import (
	"github.com/spf13/cobra"
)

func (r *Commands) InitEnterprisePortalCommand(parent *cobra.Command) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "enterprise-portal",
		Short:   "Manage enterprise portal",
		Long:    ``,
		Example: ``,
		Hidden:  true,
	}
	parent.AddCommand(cmd)

	return cmd
}
