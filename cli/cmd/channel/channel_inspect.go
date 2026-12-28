package channel

import (
	"errors"

	"github.com/replicatedhq/replicated/cli/internal/cmdutil"

	"github.com/spf13/cobra"

	"github.com/replicatedhq/replicated/cli/print"
)

func (r *Commands) InitChannelInspect(parent *cobra.Command) {
	cmd := &cobra.Command{
		SilenceUsage: true,
		Use:          "inspect CHANNEL",
		Short:        "Show full details for a channel",
		Long:         "Show full details for a channel",
	}
	parent.AddCommand(cmd)

	cmd.RunE = r.channelInspect
}

func (r *Commands) channelInspect(cmd *cobra.Command, args []string) error {
	if !r.HasApp() {
		return cmdutil.ErrNoApp
	}

	if len(args) != 1 {
		return errors.New("channel name, slug or ID is required")
	}

	channelNameOrID := args[0]
	appChan, err := r.API.GetChannelByName(cmd.Context(), r.AppID, channelNameOrID)
	if err != nil {
		return err
	}

	if err = print.ChannelAttrs(r.OutputFormat, r.Writer, r.AppSlug, appChan); err != nil {
		return err
	}

	return nil
}
