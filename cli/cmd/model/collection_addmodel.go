package model

import (
	"fmt"

	"github.com/pkg/errors"
	"github.com/spf13/cobra"
)

type collectionAddmodelOptions struct {
	*Commands
	Name         string
	CollectionID string
}

func (c *Commands) InitCollectionAddModel(parent *cobra.Command) *cobra.Command {
	r := &collectionAddmodelOptions{Commands: c}
	cmd := &cobra.Command{
		Use:          "add-model",
		Args:         cobra.NoArgs,
		Short:        "add a model to a collection",
		Long:         `add a model to a collection`,
		RunE:         r.addModelToCollection,
		SilenceUsage: true,
	}
	parent.AddCommand(cmd)

	cmd.Flags().StringVar(&r.Name, "model-name", "", "The name of the model")
	cmd.MarkFlagRequired("model-id")
	cmd.Flags().StringVar(&r.CollectionID, "collection-id", "", "The ID of the collection")
	cmd.MarkFlagRequired("collection-id")

	return cmd
}

func (r *collectionAddmodelOptions) addModelToCollection(cmd *cobra.Command, args []string) error {
	err := r.API.UpdateModelsInCollection(cmd.Context(), r.CollectionID, []string{r.Name}, nil)
	if err != nil {
		return errors.Wrap(err, "list model collections")
	}

	fmt.Fprintf(r.Writer, "Model %s has been added to collection %s\n", r.Name, r.CollectionID)
	return nil
}
