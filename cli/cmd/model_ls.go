package cmd

import (
	"github.com/replicatedhq/replicated/cli/print"
	"github.com/replicatedhq/replicated/pkg/types"
	"github.com/spf13/cobra"
)

func (r *runners) InitModelList(parent *cobra.Command) *cobra.Command {
	cmd := &cobra.Command{
		Use:          "ls",
		Args:         cobra.NoArgs,
		Aliases:      []string{"list"},
		Short:        "list models",
		Long:         `list models`,
		RunE:         r.listModels,
		SilenceUsage: true,
	}
	parent.AddCommand(cmd)
	addListOptions(cmd, "name")

	return cmd
}

func (r *runners) listModels(cmd *cobra.Command, args []string) error {
	models, err := r.kotsAPI.ListModels()
	if err != nil {
		return err
	}

	models = listRows(readListOptions(cmd), models, func(x types.Model) listKey { return listKey{name: x.Name} })
	return print.Models(r.outputFormat, r.w, models)
}
