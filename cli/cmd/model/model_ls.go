package model

import (
	"github.com/replicatedhq/replicated/cli/internal/cmdutil"
	"github.com/replicatedhq/replicated/cli/print"
	"github.com/replicatedhq/replicated/pkg/types"
	"github.com/spf13/cobra"
)

func (r *Commands) InitModelList(parent *cobra.Command) *cobra.Command {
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
	cmdutil.AddListOptions(cmd, "name")

	return cmd
}

func (r *Commands) listModels(cmd *cobra.Command, args []string) error {
	models, err := r.API.ListModels(cmd.Context())
	if err != nil {
		return err
	}

	models = cmdutil.ListRows(cmdutil.ReadListOptions(cmd), models, func(x types.Model) cmdutil.ListKey { return cmdutil.ListKey{Name: x.Name} })
	return print.Models(r.OutputFormat, r.Writer, models)
}
