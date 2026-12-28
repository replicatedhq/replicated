package vm

import (
	"github.com/spf13/cobra"
)

func (r *Commands) InitVMCommand(parent *cobra.Command) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "vm",
		Short: "Manage test virtual machines.",
		Long: `The 'vm' command allows you to manage and interact with virtual machines (VMs) used for testing purposes.
With this command, you can create, list, remove, update, and manage VMs, as well as retrieve information about available VM versions.`,
		Example: `# Create a single Ubuntu VM
replicated vm create --distribution ubuntu --version 20.04

# List all VMs
replicated vm list

# Remove a specific VM by ID
replicated vm delete <vm-id>

# Update TTL for a specific VM
replicated vm update ttl <vm-id> --ttl 24h`,
	}
	parent.AddCommand(cmd)

	return cmd
}

func (r *Commands) completeVMIDs(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	err := r.InitCompletionClient()
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	var vmIDs []string
	vms, err := r.API.ListVMs(cmd.Context(), false, nil, nil)
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	for _, vm := range vms {
		vmIDs = append(vmIDs, vm.ID)
	}
	return vmIDs, cobra.ShellCompDirectiveNoFileComp
}

func (r *Commands) completeVMNames(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	err := r.InitCompletionClient()
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	var vmNames []string
	vms, err := r.API.ListVMs(cmd.Context(), false, nil, nil)
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	for _, vm := range vms {
		vmNames = append(vmNames, vm.Name)
	}
	return vmNames, cobra.ShellCompDirectiveNoFileComp
}

func (r *Commands) completeVMDistributions(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	err := r.InitCompletionClient()
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	var distributions []string
	vmVersions, err := r.API.ListVMVersions(cmd.Context())
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	for _, vmVersion := range vmVersions {
		distributions = append(distributions, vmVersion.Name)
	}
	return distributions, cobra.ShellCompDirectiveNoFileComp
}

func (r *Commands) completeVMVersions(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	err := r.InitCompletionClient()
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	var versions []string
	vmVersions, err := r.API.ListVMVersions(cmd.Context())
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	for _, vmVersion := range vmVersions {
		if vmVersion.Name == cmd.Flag("distribution").Value.String() {
			versions = append(versions, vmVersion.Versions...)
		}
	}
	return versions, cobra.ShellCompDirectiveNoFileComp
}

func (r *Commands) completeVMInstanceTypes(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	err := r.InitCompletionClient()
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	var instanceTypes []string
	vmVersions, err := r.API.ListVMVersions(cmd.Context())
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	for _, vmVersion := range vmVersions {
		if vmVersion.Name == cmd.Flag("distribution").Value.String() {
			instanceTypes = append(instanceTypes, vmVersion.InstanceTypes...)
		}
	}
	return instanceTypes, cobra.ShellCompDirectiveNoFileComp
}

func (r *Commands) completeVMIDsAndNames(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	err := r.InitCompletionClient()
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	var completions []string
	vms, err := r.API.ListVMs(cmd.Context(), false, nil, nil)
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	for _, vm := range vms {
		completions = append(completions, vm.ID)
		if vm.Name != "" {
			completions = append(completions, vm.Name)
		}
	}
	return completions, cobra.ShellCompDirectiveNoFileComp
}
