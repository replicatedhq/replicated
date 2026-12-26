package channel

import (
	"errors"
	"fmt"

	"github.com/replicatedhq/replicated/client"
	"github.com/spf13/cobra"
)

type releaseUndemoteOptions struct {
	*Commands
	ReleaseSequence int64
	ChannelSequence int64
}

func (c *Commands) InitChannelReleaseUnDemote(parent *cobra.Command) {
	r := &releaseUndemoteOptions{Commands: c}
	cmd := &cobra.Command{
		Use:   "un-demote CHANNEL_ID_OR_NAME",
		Short: "Un-demote a release from a channel",
		Long:  "Un-demote a channel release from a channel using a channel sequence or release sequence.",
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

func (r *releaseUndemoteOptions) channelReleaseUnDemote(cmd *cobra.Command, args []string) error {
	if !r.HasApp() {
		return errors.New("no app specified")
	}

	if r.ChannelSequence == 0 && r.ReleaseSequence == 0 {
		return errors.New("one of --channel-sequence or --release-sequence is required")
	}

	if r.ChannelSequence != 0 && r.ReleaseSequence != 0 {
		fmt.Fprintf(r.Writer, "Warning: Both --channel-sequence and --release-sequence provided. Using --channel-sequence %d\n", r.ChannelSequence)
	}

	chanID := args[0]

	opts := client.GetOrCreateChannelOptions{
		AppID:          r.AppID,
		NameOrID:       chanID,
		CreateIfAbsent: false,
	}
	foundChannel, err := r.API.GetOrCreateChannelByName(opts)
	if err != nil {
		return err
	}

	channelSequence := r.ChannelSequence
	if r.ReleaseSequence != 0 {
		kotsChannel, err := r.API.KotsClient.GetKotsChannel(r.AppID, foundChannel.ID, "")
		if err != nil {
			return err
		}

		for _, channelRelease := range kotsChannel.Releases {
			if int64(channelRelease.Sequence) == r.ReleaseSequence {
				channelSequence = int64(channelRelease.ChannelSequence)
				break
			}
		}

		if channelSequence == 0 {
			return fmt.Errorf("release sequence %d not found in channel %s", r.ReleaseSequence, foundChannel.ID)
		}
	}

	unDemotedRelease, err := r.API.ChannelReleaseUnDemote(r.AppID, foundChannel.ID, channelSequence)
	if err != nil {
		return err
	}

	fmt.Fprintf(r.Writer, "Channel sequence %d (version %s, release %d) un-demoted in channel %s\n", channelSequence, unDemotedRelease.Semver, unDemotedRelease.Sequence, chanID)
	r.Writer.Flush()

	return nil
}
