package model

import (
	"fmt"

	"github.com/replicatedhq/replicated/cli/internal/cmdutil"

	"github.com/replicatedhq/replicated/cli/print"
	"github.com/spf13/cobra"
)

func (r *Commands) InitModelRemove(parent *cobra.Command) *cobra.Command {
	cmd := &cobra.Command{
		Use:          "rm NAME",
		Aliases:      []string{"delete"},
		Short:        "remove a model",
		Long:         `remove a model`,
		RunE:         r.removeModel,
		SilenceUsage: true,
		Args:         cobra.ExactArgs(1),
	}
	parent.AddCommand(cmd)
	cmdutil.AddDryRun(cmd)

	return cmd
}

func (r *Commands) removeModel(cmd *cobra.Command, args []string) error {
	if cmdutil.IsDryRun(cmd) {
		items, err := r.API.ListModels(cmd.Context())
		if err != nil {
			return err
		}
		for _, item := range items {
			if item.Name == args[0] {
				return r.PreviewChange("delete model", item.Name)
			}
		}
		return fmt.Errorf("model %q not found", args[0])
	}
	models, err := r.API.RemoveModel(cmd.Context(), args[0])
	if err != nil {
		return err
	}

	// we delete from the oci repository here

	return print.Models(r.OutputFormat, r.Writer, models)
}
