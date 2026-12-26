package channel

import (
	"github.com/replicatedhq/replicated/cli/internal/cmdutil"
	"github.com/spf13/cobra"
)

type Commands struct {
	*cmdutil.IOStreams
	*cmdutil.Remote
	*cmdutil.Application
}

func New(streams *cmdutil.IOStreams, remote *cmdutil.Remote, application *cmdutil.Application) *Commands {
	return &Commands{IOStreams: streams, Remote: remote, Application: application}
}

// Register attaches the channel commands to the root.
func (r *Commands) Register(rootCmd *cobra.Command) *cobra.Command {
	channelCmd := &cobra.Command{
		Use:   "channel",
		Short: "Manage channels",
		Long:  `The channel command allows vendors to create, manage, and inspect their channels.`,
	}
	rootCmd.AddCommand(channelCmd)
	r.InitChannelCreate(channelCmd)
	r.InitChannelUpdate(channelCmd)
	r.InitChannelInspect(channelCmd)
	r.InitChannelReleases(channelCmd)
	r.InitChannelList(channelCmd)
	r.InitChannelRemove(channelCmd)
	r.InitChannelEnableSemanticVersioning(channelCmd)
	r.InitChannelDisableSemanticVersioning(channelCmd)
	r.InitChannelReleaseDemote(channelCmd)
	r.InitChannelReleaseUnDemote(channelCmd)
	cmdutil.Require(channelCmd, cmdutil.WithApp)
	return channelCmd
}
