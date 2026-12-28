package channel

import (
	"errors"
	"fmt"

	"github.com/replicatedhq/replicated/cli/internal/cmdutil"

	"github.com/replicatedhq/replicated/pkg/api"
	"github.com/spf13/cobra"
)

type releaseSequenceOptions struct {
	*Commands
	ReleaseSequence int64
	ChannelSequence int64
}

func (r *releaseSequenceOptions) resolve(cmd *cobra.Command, selector string) (string, int64, error) {
	if !r.HasApp() {
		return "", 0, cmdutil.ErrNoApp
	}
	byChannel := cmd.Flags().Changed("channel-sequence")
	byRelease := cmd.Flags().Changed("release-sequence")
	if !byChannel && !byRelease {
		return "", 0, errors.New("one of --channel-sequence or --release-sequence is required")
	}
	channel, err := r.API.GetOrCreateChannelByName(cmd.Context(), api.GetOrCreateChannelOptions{AppID: r.AppID, NameOrID: selector})
	if err != nil {
		return "", 0, err
	}
	if byChannel {
		if byRelease {
			fmt.Fprintf(r.Writer, "Warning: Both --channel-sequence and --release-sequence provided. Using --channel-sequence %d\n", r.ChannelSequence)
		}
		return channel.ID, r.ChannelSequence, nil
	}
	details, err := r.API.GetKotsChannel(cmd.Context(), r.AppID, channel.ID, "")
	if err != nil {
		return "", 0, err
	}
	for _, release := range details.Releases {
		if int64(release.Sequence) == r.ReleaseSequence {
			return channel.ID, int64(release.ChannelSequence), nil
		}
	}
	return "", 0, fmt.Errorf("release sequence %d not found in channel %s", r.ReleaseSequence, channel.ID)
}
