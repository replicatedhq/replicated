package channel

import (
	"fmt"

	"github.com/spf13/cobra"
)

func (c *Commands) InitChannelReleaseUnDemote(parent *cobra.Command) {
	r := &releaseSequenceOptions{Commands: c}
	cmd := &cobra.Command{
		SilenceUsage: true,
		Use:          "un-demote CHANNEL_ID_OR_NAME",
		Short:        "Un-demote a release from a channel",
		Long:         "Un-demote a channel release from a channel using a channel sequence or release sequence.",
		Example: `  # Un-demote a release from a channel by channel sequence
  replicated channel un-demote Beta --channel-sequence 15

  # Un-demote a release from a channel by release sequence
  replicated channel un-demote Beta --release-sequence 12`,
		Args: cobra.ExactArgs(1),
	}

	cmd.Flags().Int64Var(&r.ChannelSequence, "channel-sequence", 0, "The channel sequence to un-demote")
	cmd.Flags().Int64Var(&r.ReleaseSequence, "release-sequence", 0, "The release sequence to un-demote")

	parent.AddCommand(cmd)
	cmd.RunE = r.channelReleaseUnDemote
}

func (r *releaseSequenceOptions) channelReleaseUnDemote(cmd *cobra.Command, args []string) error {
	chanID := args[0]
	channelID, channelSequence, err := r.resolve(cmd, chanID)
	if err != nil {
		return err
	}

	unDemotedRelease, err := r.API.UnDemoteChannelRelease(cmd.Context(), r.AppID, channelID, channelSequence)
	if err != nil {
		return err
	}

	fmt.Fprintf(r.Writer, "Channel sequence %d (version %s, release %d) un-demoted in channel %s\n", channelSequence, unDemotedRelease.Semver, unDemotedRelease.Sequence, chanID)
	r.Writer.Flush()

	return nil
}
