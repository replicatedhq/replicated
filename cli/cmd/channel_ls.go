package cmd

import (
	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/cli/print"
	"github.com/replicatedhq/replicated/pkg/types"
	"github.com/spf13/cobra"
)

func (r *runners) InitChannelList(parent *cobra.Command) {
	cmd := &cobra.Command{
		Use:     "ls",
		Args:    cobra.NoArgs,
		Aliases: []string{"list"},
		Short:   "List all channels in your app",
		Long:    "List all channels in your app",
	}

	parent.AddCommand(cmd)
	addListOptions(cmd, "name, id, slug")

	cmd.RunE = r.channelList
}

func (r *runners) channelList(cmd *cobra.Command, args []string) error {
	if !r.hasApp() {
		return errors.New("no app specified")
	}

	channels, err := r.api.ListChannels(r.appID, "")
	if err != nil {
		return err
	}

	channels = listRows(readListOptions(cmd), channels, func(x *types.Channel) listKey { return listKey{name: x.Name, id: x.ID, slug: x.Slug} })
	return print.Channels(r.outputFormat, r.w, channels)
}
