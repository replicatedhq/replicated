package model

import (
	"github.com/replicatedhq/replicated/cli/internal/cmdutil"
	"github.com/spf13/cobra"
)

// Commands constructs commands with shared services and invocation settings.
// Each constructor allocates its own flag values.
type Commands struct{ *cmdutil.Dependencies }

func New(deps *cmdutil.Dependencies) *Commands {
	return &Commands{Dependencies: deps}
}

// Register attaches the model commands to the root.
func (r *Commands) Register(rootCmd *cobra.Command) *cobra.Command {
	modelCmd := r.InitModelCommand(rootCmd)
	r.InitModelList(modelCmd)
	r.InitModelRemove(modelCmd)
	r.InitModelPush(modelCmd)
	r.InitModelPull(modelCmd)
	collectionCmd := r.InitCollectionCommand(modelCmd)
	r.InitCollectionList(collectionCmd)
	r.InitCollectionCreate(collectionCmd)
	r.InitCollectionRemove(collectionCmd)
	r.InitCollectionAddModel(collectionCmd)
	r.InitCollectionRemoveModel(collectionCmd)
	cmdutil.Require(modelCmd, cmdutil.WithAPI)
	return modelCmd
}
