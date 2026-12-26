package channel

import (
	"fmt"

	"github.com/spf13/cobra"
)

func (c *Commands) InitChannelReleaseDemote(parent *cobra.Command) {
	r := &releaseSequenceOptions{Commands: c}
	cmd := &cobra.Command{
		SilenceUsage: true,
		Use:          "demote CHANNEL_ID_OR_NAME",
		Short:        "Demote a release from a channel",
		Long:         "Demote a channel release from a channel using a channel sequence or release sequence.",
		Example: `  # Demote a release from a channel by channel sequence
  replicated channel demote Beta --channel-sequence 15

  # Demote a release from a channel by release sequence
  replicated channel demote Beta --release-sequence 12`,
		Args: cobra.ExactArgs(1),
	}

	cmd.Flags().Int64Var(&r.ChannelSequence, "channel-sequence", 0, "The channel sequence to demote")
	cmd.Flags().Int64Var(&r.ReleaseSequence, "release-sequence", 0, "The release sequence to demote")

	parent.AddCommand(cmd)
	cmd.RunE = r.channelReleaseDemote
}

func (r *releaseSequenceOptions) channelReleaseDemote(cmd *cobra.Command, args []string) error {
	chanID := args[0]
	channelID, channelSequence, err := r.resolve(cmd, chanID)
	if err != nil {
		return err
	}

	demotedRelease, err := r.API.DemoteChannelRelease(cmd.Context(), r.AppID, channelID, channelSequence)
	if err != nil {
		return err
	}

	fmt.Fprintf(r.Writer, "Channel sequence %d (version %s, release %d) demoted in channel %s\n", channelSequence, demotedRelease.Semver, demotedRelease.Sequence, chanID)
	r.Writer.Flush()

	return nil
}
