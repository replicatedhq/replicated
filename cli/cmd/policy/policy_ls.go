package policy

import (
	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/cli/internal/cmdutil"
	"github.com/replicatedhq/replicated/cli/print"
	"github.com/replicatedhq/replicated/pkg/types"
	"github.com/spf13/cobra"
)

func (r *Commands) InitPolicyList(parent *cobra.Command) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Args:    cobra.NoArgs,
		Short:   "List RBAC policies",
		Long:    "List all RBAC policies for your team.",
		Example: `  # List all policies
  replicated policy list

  # List policies in JSON format
  replicated policy list --output json`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return r.policyList(cmd)
		},
		SilenceUsage: true,
	}
	parent.AddCommand(cmd)
	cmdutil.AddListOptions(cmd, "name, id")

	return cmd
}

func (r *Commands) policyList(cmd *cobra.Command) error {
	policies, err := r.API.ListPolicies(cmd.Context())
	if err != nil {
		return errors.Wrap(err, "list policies")
	}

	policies = cmdutil.ListRows(cmdutil.ReadListOptions(cmd), policies, func(x *types.Policy) cmdutil.ListKey { return cmdutil.ListKey{Name: x.Name, ID: x.ID} })
	return print.Policies(r.OutputFormat, r.Writer, policies)
}
