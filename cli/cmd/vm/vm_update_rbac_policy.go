package vm

import (
	"fmt"

	"github.com/replicatedhq/replicated/cli/internal/cmdutil"

	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/pkg/platformclient"
	"github.com/spf13/cobra"
)

type updateRbacPolicyOptions struct {
	*Commands
	RBACPolicyName string
}

func (c *Commands) InitVMUpdateRBACPolicy(parent *cobra.Command) *cobra.Command {
	r := &updateRbacPolicyOptions{Commands: c}
	cmd := &cobra.Command{
		Use:    "rbac-policy [ID_OR_NAME]",
		Args:   cobra.MaximumNArgs(1),
		Hidden: true,
		Short:  "(alpha) Update the RBAC policy assigned to a VM.",
		Long: `(alpha) The 'rbac-policy' command assigns or removes the RBAC policy on a running VM.

When a policy is assigned, the VM's OIDC client credentials are used by the replicated CLI
inside the VM to authenticate with vendor-api automatically using that policy's permissions.
Pass an empty string to '--rbac-policy-name' to remove the policy from the VM.

Note: this feature is currently in alpha and requires the cmx_vm_rbac feature flag to be enabled.`,
		Example: `# Assign an RBAC policy to a VM by VM ID
replicated vm update rbac-policy aaaaa11 --rbac-policy-name "Read Only"

# Assign an RBAC policy to a VM by VM name
replicated vm update rbac-policy my-test-vm --rbac-policy-name "Read Only"

# Remove the RBAC policy from a VM
replicated vm update rbac-policy my-test-vm --rbac-policy-name ""`,
		RunE:              r.updateVMRBACPolicy,
		SilenceUsage:      true,
		ValidArgsFunction: r.completeVMIDsAndNames,
	}
	parent.AddCommand(cmd)

	cmd.Flags().StringVar(&r.RBACPolicyName, "rbac-policy-name", "", "(alpha) Name of the RBAC policy to assign to the VM (pass empty string to remove)")
	cmd.MarkFlagRequired("rbac-policy-name")

	return cmd
}

func (r *updateRbacPolicyOptions) updateVMRBACPolicy(cmd *cobra.Command, args []string) error {
	targetID, err := r.ensureUpdateVMIDArg(cmd, args)
	if err != nil {
		return errors.Wrap(err, "ensure vm id arg")
	}

	var policyID string
	if r.RBACPolicyName != "" {
		p, err := r.KotsAPI.GetPolicyByName(r.RBACPolicyName)
		if err != nil {
			return errors.Wrap(err, "get rbac policy")
		}
		policyID = p.ID
	}

	if err := r.KotsAPI.UpdateVMRBACPolicy(targetID, policyID); err != nil {
		if errors.Cause(err) == platformclient.ErrForbidden {
			if cmdutil.IsRBACDeniedError(err) {
				return errors.New(err.Error())
			}
			return cmdutil.ErrCompatibilityMatrixTermsNotAccepted
		}
		return errors.Wrap(err, "update vm rbac policy")
	}

	fmt.Fprintln(r.Writer, "RBAC policy updated.")
	return nil
}
