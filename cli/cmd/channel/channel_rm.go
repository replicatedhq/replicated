package channel

import (
	"errors"
	"fmt"

	"github.com/replicatedhq/replicated/cli/internal/cmdutil"

	"github.com/spf13/cobra"
)

func (r *Commands) InitChannelRemove(parent *cobra.Command) {
	cmd := &cobra.Command{
		SilenceUsage: true,
		Use:          "rm CHANNEL_ID_OR_NAME",
		Args:         cobra.ExactArgs(1),
		Aliases:      []string{"delete"},
		Short:        "Remove (archive) a channel",
		Long:         "Remove (archive) a channel",
	}
	parent.AddCommand(cmd)
	cmdutil.AddDryRun(cmd)
	cmd.RunE = r.channelRemove
}

func (r *Commands) channelRemove(cmd *cobra.Command, args []string) error {
	if !r.HasApp() {
		return errors.New("no app specified")
	}

	if len(args) != 1 {
		return errors.New("channel name or ID is required")
	}

	channelNameOrID := args[0]
	channel, err := r.API.GetChannelByName(cmd.Context(), r.AppID, channelNameOrID)
	if err != nil {
		return err
	}

	if cmdutil.IsDryRun(cmd) {
		return r.PreviewChange("archive channel", channel.ID)
	}
	if err := r.API.ArchiveChannel(cmd.Context(), r.AppID, channel.ID); err != nil {
		return err
	}

	// ignore the error since operation was successful
	fmt.Fprintf(r.Writer, "Channel %s successfully archived\n", channelNameOrID)
	r.Writer.Flush()

	return nil
}
