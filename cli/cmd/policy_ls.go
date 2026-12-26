package cmd

import (
	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/cli/print"
	"github.com/replicatedhq/replicated/pkg/types"
	"github.com/spf13/cobra"
)

func (r *runners) InitPolicyList(parent *cobra.Command) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "ls",
		Args:    cobra.NoArgs,
		Aliases: []string{"list"},
		Short:   "List RBAC policies",
		Long:    "List all RBAC policies for your team.",
		Example: `  # List all policies
  replicated policy ls

  # List policies in JSON format
  replicated policy ls --output json`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return r.policyList(cmd)
		},
		SilenceUsage: true,
	}
	parent.AddCommand(cmd)
	addListOptions(cmd, "name, id")

	return cmd
}

func (r *runners) policyList(cmd *cobra.Command) error {
	policies, err := r.kotsAPI.ListPolicies()
	if err != nil {
		return errors.Wrap(err, "list policies")
	}

	policies = listRows(readListOptions(cmd), policies, func(x *types.Policy) listKey { return listKey{name: x.Name, id: x.ID} })
	return print.Policies(r.outputFormat, r.w, policies)
}
