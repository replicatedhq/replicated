package model

import (
	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/cli/internal/cmdutil"
	"github.com/replicatedhq/replicated/cli/print"
	"github.com/replicatedhq/replicated/pkg/types"
	"github.com/spf13/cobra"
)

func (r *Commands) InitCollectionList(parent *cobra.Command) *cobra.Command {
	cmd := &cobra.Command{
		Use:          "ls",
		Args:         cobra.NoArgs,
		Aliases:      []string{"list"},
		Short:        "list model collections",
		Long:         `list model collections`,
		RunE:         r.listCollections,
		SilenceUsage: true,
	}
	parent.AddCommand(cmd)
	cmdutil.AddListOptions(cmd, "name, id")

	return cmd
}

func (r *Commands) listCollections(cmd *cobra.Command, args []string) error {
	collections, err := r.API.ListCollections(cmd.Context())
	if err != nil {
		return errors.Wrap(err, "list model collections")
	}

	collections = cmdutil.ListRows(cmdutil.ReadListOptions(cmd), collections, func(x types.ModelCollection) cmdutil.ListKey { return cmdutil.ListKey{Name: x.Name, ID: x.ID} })
	return print.ModelCollections(r.OutputFormat, r.Writer, collections)
}
