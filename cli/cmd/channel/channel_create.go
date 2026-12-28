package channel

import (
	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/cli/internal/cmdutil"
	"github.com/replicatedhq/replicated/cli/print"
	"github.com/spf13/cobra"
)

type createOptions struct {
	*Commands
	Name        string
	Description string
}

func (c *Commands) InitChannelCreate(parent *cobra.Command) {
	r := &createOptions{Commands: c}
	cmd := &cobra.Command{
		SilenceUsage: true,
		Use:          "create",
		Args:         cmdutil.NamedCreateArgs,
		Short:        "Create a new channel in your app",
		Long:         `Create a new channel in your app and print the channel on success.`,
		Example:      `replicated channel create --name Beta --description 'New features subject to change'`,
	}
	parent.AddCommand(cmd)
	r.AddQuiet(cmd)

	cmd.Flags().StringVar(&r.Name, "name", "", "The name of this channel")
	cmd.MarkFlagRequired("name")
	cmd.Flags().StringVar(&r.Description, "description", "", "A longer description of this channel")

	cmd.RunE = r.channelCreate
}

func (r *createOptions) channelCreate(cmd *cobra.Command, args []string) error {
	if !r.HasApp() {
		return errors.New("no app specified")
	}

	if r.Quiet {
		ch, err := r.API.CreateChannel(cmd.Context(), r.AppID, r.Name, r.Description)
		if err != nil {
			return err
		}
		return r.Identifier(ch.ID)
	}
	allChannels, err := r.API.CreateAndListChannels(cmd.Context(), r.AppID, r.Name, r.Description)
	if err != nil {
		return err
	}

	return print.Channels(r.OutputFormat, r.Writer, allChannels)
}
