package channel

import (
	"errors"
	"fmt"

	"github.com/replicatedhq/replicated/cli/internal/cmdutil"

	"github.com/spf13/cobra"
)

func (r *Commands) InitChannelDisableSemanticVersioning(parent *cobra.Command) {
	cmd := &cobra.Command{
		SilenceUsage: true,
		Use:          "disable-semantic-versioning CHANNEL",
		Short:        "Disable semantic versioning for CHANNEL",
		Long:         `Disable semantic versioning for the CHANNEL.`,
		Example:      `replicated channel disable-semantic-versioning CHANNEL`,
	}
	parent.AddCommand(cmd)
	cmd.RunE = r.channelDisableSemanticVersioning
}

func (r *Commands) channelDisableSemanticVersioning(cmd *cobra.Command, args []string) error {
	if !r.HasApp() {
		return cmdutil.ErrNoApp
	}

	if len(args) != 1 {
		return errors.New("channel name, slug or ID is required")
	}
	chanID := args[0]
	if err := r.API.UpdateSemanticVersioningForChannel(cmd.Context(), r.AppID, chanID, false); err != nil {
		return err
	}

	fmt.Fprintf(r.Writer, "Semantic versioning successfully disabled for channel %s\n", chanID)
	r.Writer.Flush()

	return nil
}
