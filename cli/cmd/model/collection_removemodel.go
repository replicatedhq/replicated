package model

import (
	"fmt"

	"github.com/pkg/errors"
	"github.com/spf13/cobra"
)

type collectionRemovemodelOptions struct {
	*Commands
	Name         string
	CollectionID string
}

func (c *Commands) InitCollectionRemoveModel(parent *cobra.Command) *cobra.Command {
	r := &collectionRemovemodelOptions{Commands: c}
	cmd := &cobra.Command{
		Use:          "remove-model",
		Args:         cobra.NoArgs,
		Short:        "remove a model from a collection",
		Long:         `remove a model from a collection`,
		RunE:         r.removeModelFromCollection,
		SilenceUsage: true,
	}
	parent.AddCommand(cmd)

	cmd.Flags().StringVar(&r.Name, "model-name", "", "The name of the model")
	cmd.MarkFlagRequired("model-id")
	cmd.Flags().StringVar(&r.CollectionID, "collection-id", "", "The ID of the collection")
	cmd.MarkFlagRequired("collection-id")

	return cmd
}

func (r *collectionRemovemodelOptions) removeModelFromCollection(cmd *cobra.Command, args []string) error {
	err := r.API.UpdateModelsInCollection(cmd.Context(), r.CollectionID, nil, []string{r.Name})
	if err != nil {
		return errors.Wrap(err, "list model collections")
	}

	fmt.Fprintf(r.Writer, "Model %s has been removed from collection %s\n", r.Name, r.CollectionID)
	return nil
}
