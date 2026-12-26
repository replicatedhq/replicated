package model

import (
	"fmt"

	"github.com/replicatedhq/replicated/cli/internal/cmdutil"

	"github.com/replicatedhq/replicated/cli/print"
	"github.com/replicatedhq/replicated/pkg/types"
	"github.com/spf13/cobra"
)

type collectionCreateOptions struct {
	*Commands
	Name string
}

func (c *Commands) InitCollectionCreate(parent *cobra.Command) *cobra.Command {
	r := &collectionCreateOptions{Commands: c}
	cmd := &cobra.Command{
		Use:          "create --name NAME",
		Args:         cmdutil.NamedCreateArgs,
		Short:        "create a collection",
		Long:         `create a new collection to group ai models together`,
		RunE:         r.createCollection,
		SilenceUsage: true,
	}
	parent.AddCommand(cmd)

	cmd.Flags().StringVar(&r.Name, "name", "", "The name of the collection")
	cmd.MarkFlagRequired("name")

	return cmd
}

func (r *collectionCreateOptions) createCollection(cmd *cobra.Command, args []string) error {
	fmt.Fprintf(cmd.ErrOrStderr(), "Creating collection %s\n", r.Name)
	collection, err := r.API.CreateCollection(cmd.Context(), r.Name)
	if err != nil {
		return err
	}

	return print.ModelCollections(r.OutputFormat, r.Writer, []types.ModelCollection{*collection})
}
