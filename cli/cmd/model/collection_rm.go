package model

import (
	"fmt"

	"github.com/replicatedhq/replicated/cli/internal/cmdutil"

	"github.com/spf13/cobra"
)

func (r *Commands) InitCollectionRemove(parent *cobra.Command) *cobra.Command {
	cmd := &cobra.Command{
		Use:          "rm COLLECTION_ID",
		Aliases:      []string{"delete"},
		Short:        "remove a collection",
		Long:         `remove a collection, unlinking any model from the collection (but not deleting the model)`,
		RunE:         r.removeCollection,
		Args:         cobra.ExactArgs(1),
		SilenceUsage: true,
	}
	parent.AddCommand(cmd)
	cmdutil.AddDryRun(cmd)

	return cmd
}

func (r *Commands) removeCollection(cmd *cobra.Command, args []string) error {
	collectionID := args[0]
	if cmdutil.IsDryRun(cmd) {
		items, err := r.API.ListCollections(cmd.Context())
		if err != nil {
			return err
		}
		for _, item := range items {
			if item.ID == collectionID {
				return r.PreviewChange("remove collection", item.ID)
			}
		}
		return fmt.Errorf("collection %q not found", collectionID)
	}
	err := r.API.DeleteCollection(cmd.Context(), collectionID)
	if err != nil {
		return err
	}

	_, err = fmt.Fprintf(r.Writer, "Collection %s has been deleted\n", collectionID)
	return err
}
