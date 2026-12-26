package registry

import (
	"fmt"

	"github.com/replicatedhq/replicated/cli/internal/cmdutil"

	"github.com/pkg/errors"
	"github.com/spf13/cobra"
)

func (r *Commands) InitRegistryRemove(parent *cobra.Command) *cobra.Command {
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
	cmdutil.AddDryRun(cmd)

	return cmd
}

func (r *Commands) removeRegistry(cmd *cobra.Command, args []string) error {
	if len(args) == 0 {
		return errors.New("missing registry name")
	}

	if cmdutil.IsDryRun(cmd) {
		items, err := r.API.ListRegistries(cmd.Context())
		if err != nil {
			return err
		}
		for _, item := range items {
			if item.Endpoint == args[0] {
				return r.PreviewChange("remove registry", item.Endpoint)
			}
		}
		return fmt.Errorf("registry %q not found", args[0])
	}
	if err := r.API.RemoveRegistry(cmd.Context(), args[0]); err != nil {
		return err
	}

	fmt.Fprintln(r.Stdout, "Registry removed")

	return nil
}
