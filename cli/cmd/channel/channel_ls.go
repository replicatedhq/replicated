package channel

import (
	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/cli/internal/cmdutil"
	"github.com/replicatedhq/replicated/cli/print"
	"github.com/replicatedhq/replicated/pkg/types"
	"github.com/spf13/cobra"
)

func (r *Commands) InitChannelList(parent *cobra.Command) {
	cmd := &cobra.Command{
		SilenceUsage: true,
		Use:          "ls",
		Args:         cobra.NoArgs,
		Aliases:      []string{"list"},
		Short:        "List all channels in your app",
		Long:         "List all channels in your app",
	}

	parent.AddCommand(cmd)
	cmdutil.AddListOptions(cmd, "name, id, slug")

	cmd.RunE = r.channelList
}

func (r *Commands) channelList(cmd *cobra.Command, args []string) error {
	if !r.HasApp() {
		return errors.New("no app specified")
	}

	channels, err := r.API.ListChannels(cmd.Context(), r.AppID, "")
	if err != nil {
		return err
	}

	channels = cmdutil.ListRows(cmdutil.ReadListOptions(cmd), channels, func(x *types.Channel) cmdutil.ListKey { return cmdutil.ListKey{Name: x.Name, ID: x.ID, Slug: x.Slug} })
	return print.Channels(r.OutputFormat, r.Writer, channels)
}
