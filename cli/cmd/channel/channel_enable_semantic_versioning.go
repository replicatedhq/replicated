package channel

import (
	"errors"
	"fmt"

	"github.com/replicatedhq/replicated/cli/internal/cmdutil"

	"github.com/spf13/cobra"
)

func (r *Commands) InitChannelEnableSemanticVersioning(parent *cobra.Command) {
	cmd := &cobra.Command{
		SilenceUsage: true,
		Use:          "enable-semantic-versioning CHANNEL",
		Short:        "Enable semantic versioning for CHANNEL",
		Long:         `Enable semantic versioning for the CHANNEL.`,
		Example:      `replicated channel enable-semantic-versioning CHANNEL`,
	}
	parent.AddCommand(cmd)
	cmd.RunE = r.channelEnableSemanticVersioning
}

func (r *Commands) channelEnableSemanticVersioning(cmd *cobra.Command, args []string) error {
	if !r.HasApp() {
		return cmdutil.ErrNoApp
	}

	if len(args) != 1 {
		return errors.New("channel name, slug or ID is required")
	}
	chanID := args[0]
	if err := r.API.UpdateSemanticVersioningForChannel(cmd.Context(), r.AppID, chanID, true); err != nil {
		return err
	}

	fmt.Fprintf(r.Writer, "Semantic versioning successfully enabled for channel %s\n", chanID)
	r.Writer.Flush()

	return nil
}
