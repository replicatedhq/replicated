package model

import (
	"github.com/replicatedhq/replicated/cli/internal/cmdutil"
	"github.com/spf13/cobra"
)

type Commands struct {
	*cmdutil.IOStreams
	*cmdutil.Remote
}

func New(streams *cmdutil.IOStreams, remote *cmdutil.Remote) *Commands {
	return &Commands{IOStreams: streams, Remote: remote}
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
