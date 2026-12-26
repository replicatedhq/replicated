package cmd

import (
	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/cli/print"
	"github.com/replicatedhq/replicated/pkg/types"
	"github.com/spf13/cobra"
)

func (r *runners) InitCollectionList(parent *cobra.Command) *cobra.Command {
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
	addListOptions(cmd, "name, id")

	return cmd
}

func (r *runners) listCollections(cmd *cobra.Command, args []string) error {
	collections, err := r.kotsAPI.ListCollections()
	if err != nil {
		return errors.Wrap(err, "list model collections")
	}

	collections = listRows(readListOptions(cmd), collections, func(x types.ModelCollection) listKey { return listKey{name: x.Name, id: x.ID} })
	return print.ModelCollections(r.outputFormat, r.w, collections)
}
