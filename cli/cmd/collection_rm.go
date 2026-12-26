package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

func (r *runners) InitCollectionRemove(parent *cobra.Command) *cobra.Command {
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
	addDryRun(cmd)

	return cmd
}

func (r *runners) removeCollection(cmd *cobra.Command, args []string) error {
	collectionID := args[0]
	if isDryRun(cmd) {
		items, err := r.kotsAPI.ListCollections()
		if err != nil {
			return err
		}
		for _, item := range items {
			if item.ID == collectionID {
				return r.previewChange("remove collection", item.ID)
			}
		}
		return fmt.Errorf("collection %q not found", collectionID)
	}
	err := r.kotsAPI.DeleteCollection(collectionID)
	if err != nil {
		return err
	}

	_, err = fmt.Fprintf(r.w, "Collection %s has been deleted\n", collectionID)
	return err
}
