package vm

import (
	"fmt"

	"github.com/replicatedhq/replicated/cli/internal/cmdutil"

	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/pkg/platformclient"
	"github.com/spf13/cobra"
)

type rmOptions struct {
	*Commands
	All    bool
	Tags   []string
	Names  []string
	DryRun bool
}

func (c *Commands) InitVMRemove(parent *cobra.Command) *cobra.Command {
	r := &rmOptions{Commands: c}
	cmd := &cobra.Command{
		Use:     "rm ID_OR_NAME [ID_OR_NAME …]",
		Aliases: []string{"delete"},
		Short:   "Remove test VM(s) immediately, with options to filter by name, tag, or remove all VMs.",
		Long: `The 'rm' command allows you to remove test VMs from your account immediately. You can specify one or more VM IDs or names directly, or use flags to filter which VMs to remove based on their tags, or simply remove all VMs at once.

This command supports multiple filtering options, including removing VMs by their name or ID, by specific tags, or by specifying the '--all' flag to remove all VMs in your account.

When specifying a name that matches multiple VMs, all VMs with that name will be removed.

You can also use the '--dry-run' flag to simulate the removal without actually deleting the VMs.`,
		Example: `# Remove a VM by ID or name
replicated vm rm aaaaa11

# Remove multiple VMs by ID or name
replicated vm rm aaaaa11 bbbbb22 ccccc33

# Remove all VMs with a specific tag
replicated vm rm --tag env=dev

# Remove all VMs
replicated vm rm --all

# Perform a dry run of removing all VMs
replicated vm rm --all --dry-run`,
		RunE:              r.removeVMs,
		ValidArgsFunction: r.completeVMIDsAndNames,
	}
	parent.AddCommand(cmd)

	cmd.Flags().StringArrayVar(&r.Names, "name", []string{}, "Name of the vm to remove (can be specified multiple times)")
	cmd.RegisterFlagCompletionFunc("name", r.completeVMNames)
	cmd.Flag("name").Deprecated = "use ID_OR_NAME arguments instead"
	cmd.Flags().StringArrayVar(&r.Tags, "tag", []string{}, "Tag of the vm to remove (key=value format, can be specified multiple times)")

	cmd.Flags().BoolVar(&r.All, "all", false, "remove all vms")

	cmd.Flags().BoolVar(&r.DryRun, "dry-run", false, "Dry run")

	return cmd
}

func (r *rmOptions) removeVMs(_ *cobra.Command, args []string) error {
	selection := cmdutil.Selection{Args: args, Names: r.Names, Tags: r.Tags, All: r.All}
	ids, err := selection.Resolve("VM", func(id string) (bool, error) {
		item, err := r.KotsAPI.GetVM(id)
		if errors.Is(err, platformclient.ErrNotFound) {
			return false, nil
		}
		if err != nil {
			return false, err
		}
		if item == nil || item.ID != id {
			return false, errors.Errorf("unexpected VM returned for %q", id)
		}
		return true, nil
	}, func() ([]cmdutil.Target, error) {
		items, err := r.KotsAPI.ListVMs(false, nil, nil)
		if err != nil {
			return nil, err
		}
		targets := make([]cmdutil.Target, 0, len(items))
		for _, item := range items {
			if item == nil {
				return nil, errors.New("missing VM in response")
			}
			targets = append(targets, cmdutil.Target{ID: item.ID, Name: item.Name, Tags: item.Tags})
		}
		return targets, nil
	})
	if err != nil {
		return err
	}
	for _, id := range ids {
		if err := removeVM(r, id); err != nil {
			return err
		}
	}
	return nil
}

func removeVM(r *rmOptions, vmID string) error {
	if r.DryRun {
		fmt.Fprintf(r.Stdout, "would remove vm %s\n", vmID)
		return nil
	}
	err := r.KotsAPI.RemoveVM(vmID)
	if errors.Cause(err) == platformclient.ErrForbidden {
		if cmdutil.IsRBACDeniedError(err) {
			return errors.New(err.Error())
		}
		return cmdutil.ErrCompatibilityMatrixTermsNotAccepted
	} else if err != nil {
		return errors.Wrap(err, "remove vm")
	} else {
		fmt.Fprintf(r.Stdout, "removed vm %s\n", vmID)
	}
	return nil
}
