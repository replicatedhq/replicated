package vm

import (
	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/cli/internal/cmdutil"
	"github.com/replicatedhq/replicated/cli/print"
	"github.com/replicatedhq/replicated/pkg/kotsclient"
	"github.com/replicatedhq/replicated/pkg/platformclient"
	"github.com/spf13/cobra"
)

type updateTTLOptions struct {
	*Commands
	TTL string
}

func (c *Commands) InitVMUpdateTTL(parent *cobra.Command) *cobra.Command {
	r := &updateTTLOptions{Commands: c}
	cmd := &cobra.Command{
		Use:   "ttl [ID_OR_NAME]",
		Args:  cobra.MaximumNArgs(1),
		Short: "Update TTL for a test VM.",
		Long: `The 'ttl' command allows you to update the Time to Live (TTL) for a test VM. This command modifies the lifespan of a running VM by updating its TTL, which is a duration starting from the moment the VM is provisioned.

The TTL specifies how long the VM will run before it is automatically terminated. You can specify a duration up to a maximum of 48 hours. If no TTL is specified, the default TTL is 1 hour.

The command accepts a VM ID or name as an argument and requires the '--ttl' flag to specify the new TTL value.

You can also specify the output format (json, table, wide) using the '--output' flag.`,
		Example: `# Update the TTL of a VM to 2 hours
replicated vm update ttl aaaaa11 --ttl 2h

# Update the TTL of a VM to 30 minutes using VM name
replicated vm update ttl my-test-vm --ttl 30m`,
		RunE:              r.updateVMTTL,
		SilenceUsage:      true,
		ValidArgsFunction: r.completeVMIDsAndNames,
	}
	parent.AddCommand(cmd)

	cmd.Flags().StringVar(&r.TTL, "ttl", "", "Update TTL which starts from the moment the vm is running (duration, max 48h).")

	cmd.MarkFlagRequired("ttl")

	return cmd
}

func (r *updateTTLOptions) updateVMTTL(cmd *cobra.Command, args []string) error {
	targetID, err := r.ensureUpdateVMIDArg(cmd, args)
	if err != nil {
		return errors.Wrap(err, "ensure vm id arg")
	}

	opts := kotsclient.UpdateVMTTLOpts{
		TTL: r.TTL,
	}
	vm, err := r.KotsAPI.UpdateVMTTL(targetID, opts)
	if errors.Cause(err) == platformclient.ErrForbidden {
		if cmdutil.IsRBACDeniedError(err) {
			return errors.New(err.Error())
		}
		return cmdutil.ErrCompatibilityMatrixTermsNotAccepted
	} else if err != nil {
		return errors.Wrap(err, "update vm ttl")
	}

	return print.VM(r.OutputFormat, r.Writer, vm)
}
