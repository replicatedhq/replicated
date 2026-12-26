package cmd

import (
	"fmt"

	"github.com/pkg/errors"
	"github.com/spf13/cobra"
)

func (r *runners) InitRegistryRemove(parent *cobra.Command) *cobra.Command {
	cmd := &cobra.Command{
		Use:          "rm NAME",
		Args:         cobra.ExactArgs(1),
		Aliases:      []string{"delete"},
		Short:        "remove registry",
		Long:         `remove registry by name`,
		RunE:         r.removeRegistry,
		SilenceUsage: true,
	}
	parent.AddCommand(cmd)
	addDryRun(cmd)

	return cmd
}

func (r *runners) removeRegistry(cmd *cobra.Command, args []string) error {
	if len(args) == 0 {
		return errors.New("missing registry name")
	}

	if isDryRun(cmd) {
		items, err := r.kotsAPI.ListRegistries()
		if err != nil {
			return err
		}
		for _, item := range items {
			if item.Endpoint == args[0] {
				return r.previewChange("remove registry", item.Endpoint)
			}
		}
		return fmt.Errorf("registry %q not found", args[0])
	}
	if err := r.kotsAPI.RemoveRegistry(args[0]); err != nil {
		return err
	}

	fmt.Println("Registry removed")

	return nil
}
