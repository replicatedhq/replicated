package vm

import (
	"github.com/replicatedhq/replicated/cli/print"
	"github.com/spf13/cobra"
)

type portRmOptions struct {
	*Commands
	AddonID string
}

func (c *Commands) InitVMPortRm(parent *cobra.Command) *cobra.Command {
	r := &portRmOptions{Commands: c}
	cmd := &cobra.Command{
		Use:     "delete VM_ID_OR_NAME --id PORT_ID",
		Aliases: []string{"rm"},
		Short:   "Remove vm port by ID.",
		Long: `The 'vm port delete' command removes a specific port from a vm. You must provide the ID or name of the vm and the ID of the port to remove.

This command is useful for managing the network settings of your test vms by allowing you to clean up unused or incorrect ports. After removing a port, the updated list of ports will be displayed.`,
		Example: `# Remove a port using its ID
replicated vm port delete VM_ID_OR_NAME --id PORT_ID

# Remove a port and display the result in JSON format
replicated vm port delete VM_ID_OR_NAME --id PORT_ID --output json`,
		RunE:              r.vmPortRemove,
		Args:              cobra.ExactArgs(1),
		ValidArgsFunction: r.completeVMIDsAndNames,
	}
	parent.AddCommand(cmd)

	cmd.Flags().StringVar(&r.AddonID, "id", "", "ID of the port to remove (required)")
	err := cmd.MarkFlagRequired("id")
	if err != nil {
		panic(err)
	}

	return cmd
}

func (r *portRmOptions) vmPortRemove(cmd *cobra.Command, args []string) error {
	vmID, err := r.getVMIDFromArg(cmd.Context(), args[0])
	if err != nil {
		return err
	}

	err = r.API.DeleteVMAddon(cmd.Context(), vmID, r.AddonID)
	if err != nil {
		return err
	}

	ports, err := r.API.ListVMPorts(cmd.Context(), vmID)
	if err != nil {
		return err
	}

	return print.VMPorts(r.OutputFormat, r.Stdout, ports, true)
}
