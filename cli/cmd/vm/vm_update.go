package vm

import (
	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/cli/internal/cmdutil"
	"github.com/replicatedhq/replicated/pkg/platformclient"
	"github.com/spf13/cobra"
)

func (r *Commands) InitVMUpdateCommand(parent *cobra.Command) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "update",
		Short: "Update VM settings.",
		Long: `The 'vm update' command allows you to modify the settings of a virtual machine. You can update a VM either by providing its ID or name directly as an argument to subcommands, or by using the '--id' or '--name' flags. This command supports updating various VM settings, which will be handled by specific subcommands.

- To update the VM by its ID or name, use the subcommand directly with the ID or name as an argument.
- Alternatively, to update the VM by its ID, use the '--id' flag.
- Alternatively, to update the VM by its name, use the '--name' flag.

Subcommands will allow for more specific updates like TTL.`,
		Example: `# Update a VM TTL by specifying its ID or name directly
replicated vm update ttl my-test-vm --ttl 12h

# Update a VM by specifying its ID with a flag
replicated vm update --id aaaaa11 --ttl 12h

# Update a VM by specifying its name with a flag
replicated vm update --name my-test-vm --ttl 12h`,
	}
	parent.AddCommand(cmd)

	cmd.PersistentFlags().String("name", "", "Name of the vm to update.")
	cmd.RegisterFlagCompletionFunc("name", r.completeVMNames)

	cmd.PersistentFlags().String("id", "", "id of the vm to update (when name is not provided)")
	cmd.RegisterFlagCompletionFunc("id", r.completeVMIDs)

	return cmd
}

func (r *Commands) ensureUpdateVMIDArg(cmd *cobra.Command, args []string) (string, error) {
	name, _ := cmd.Flags().GetString("name")
	id, _ := cmd.Flags().GetString("id")
	if len(args) > 0 {
		return r.getVMIDFromArg(args[0])
	} else if name != "" {
		vms, err := r.KotsAPI.ListVMs(false, nil, nil)
		if errors.Cause(err) == platformclient.ErrForbidden {
			return "", cmdutil.ErrCompatibilityMatrixTermsNotAccepted
		} else if err != nil {
			return "", errors.Wrap(err, "list vms")
		}
		for _, vm := range vms {
			if vm.Name == name {
				return vm.ID, nil
			}
		}
		return "", errors.Errorf("no matching vm for name %q", name)
	} else if id == "" {
		return "", errors.New("must provide vm id or name")
	}

	return id, nil
}
