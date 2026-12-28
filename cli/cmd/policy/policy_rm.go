package policy

import (
	"fmt"

	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/cli/internal/cmdutil"
	"github.com/replicatedhq/replicated/pkg/api"
	"github.com/spf13/cobra"
)

func (r *Commands) InitPolicyRm(parent *cobra.Command) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "delete NAME_OR_ID",
		Aliases: []string{"rm"},
		Short:   "Remove an RBAC policy",
		Long: `Remove an RBAC policy.

The Admin, Read Only, Sales, and Support policies cannot be removed.
Vendors not on an enterprise plan cannot remove policies.`,
		Example: `  # Remove a policy by name
  replicated policy delete "My Policy"

  # Remove a policy by ID
  replicated policy delete pol_abc123`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return r.policyRm(cmd, args[0])
		},
		SilenceUsage: true,
	}
	parent.AddCommand(cmd)
	cmdutil.AddDryRun(cmd)

	return cmd
}

func (r *Commands) policyRm(cmd *cobra.Command, nameOrID string) error {
	policy, err := r.API.GetPolicyByNameOrID(cmd.Context(), nameOrID)
	if err != nil {
		return errors.Wrap(err, "get policy")
	}

	if policy.ReadOnly {
		return fmt.Errorf("policy %q is read-only and cannot be removed", policy.Name)
	}

	if cmdutil.IsDryRun(cmd) {
		return r.PreviewChange("delete policy", policy.ID)
	}
	if err := r.API.DeletePolicy(cmd.Context(), policy.ID); err != nil {
		if errors.Is(err, api.ErrForbidden) {
			return errors.New("removing policies requires an enterprise plan")
		}
		return errors.Wrap(err, "remove policy")
	}

	fmt.Fprintf(r.Writer, "Policy %s removed.\n", policy.Name)
	return r.Writer.Flush()
}
