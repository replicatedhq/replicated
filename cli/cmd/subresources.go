package cmd

import (
	"fmt"
	"strings"

	"github.com/replicatedhq/replicated/cli/cmd/channel"
	"github.com/replicatedhq/replicated/cli/cmd/instance"
	"github.com/replicatedhq/replicated/cli/cmd/release"

	"github.com/spf13/cobra"
)

// Reuse the original handlers and flags. Each path needs its own Cobra
// command so its parent, inherited flags and pre-run hooks stay independent.
func (r *Commands) initSubresources(customers, channels *cobra.Command) {
	instanceCommands := instance.New(&r.IOStreams, &r.Remote, &r.Application)
	instances := instanceCommands.InitInstanceCommand(customers)
	list := instanceCommands.InitInstanceLSCommand(instances)
	list.Use = "list CUSTOMER"
	list.Aliases = []string{"ls"}
	list.Example = "replicated customer instance list Acme --tag env=prod"
	positionalTargets(list, "customer")

	get := instanceCommands.InitInstanceInspectCommand(instances)
	get.Use = "get CUSTOMER INSTANCE"
	get.Aliases = []string{"inspect"}
	get.Example = "replicated customer instance get Acme production"
	positionalTargets(get, "customer", "instance")

	tag := instanceCommands.InitInstanceTagCommand(instances)
	tag.Use = "tag CUSTOMER INSTANCE"
	tag.Example = "replicated customer instance tag Acme production --tag env=prod"
	positionalTargets(tag, "customer", "instance")

	releases := &cobra.Command{Use: "release", Short: "Manage releases in a channel"}
	channels.AddCommand(releases)
	channelCommands := channel.New(&r.IOStreams, &r.Remote, &r.Application)
	history := channelCommands.InitChannelReleases(releases)
	history.Use = "list CHANNEL"
	history.Aliases = []string{"ls"}
	history.Args = cobra.ExactArgs(1)
	history.Example = strings.ReplaceAll(history.Example, "channel releases", "channel release list")
	channelCommands.InitChannelReleaseDemote(releases)
	channelCommands.InitChannelReleaseUnDemote(releases)
	for _, cmd := range releases.Commands() {
		if cmd == history {
			continue
		}
		cmd.Example = strings.ReplaceAll(cmd.Example, "replicated channel ", "replicated channel release ")
		cmd.MarkFlagsMutuallyExclusive("channel-sequence", "release-sequence")
	}
	images := release.New(&r.IOStreams, &r.Remote, &r.Application).InitReleaseImageLS(channels)
	images.Use = "list CHANNEL"
	images.Aliases = []string{"ls"}
	images.Example = strings.ReplaceAll(images.Example, "release image ls --channel", "channel image list")
	positionalTargets(images, "channel")
}

// Bind the parent first, followed by the child when required. Reject old
// selector flags on nested paths so the target cannot be specified twice.
func positionalTargets(cmd *cobra.Command, names ...string) {
	for _, name := range names {
		flag := cmd.Flags().Lookup(name)
		flag.Hidden = true
		delete(flag.Annotations, cobra.BashCompOneRequiredFlag)
	}
	cmd.Args = func(cmd *cobra.Command, args []string) error {
		if err := cobra.ExactArgs(len(names))(cmd, args); err != nil {
			return err
		}
		for i, name := range names {
			if cmd.Flags().Changed(name) || args[i] == "" {
				return fmt.Errorf("provide %s as a non-empty positional argument", name)
			}
		}
		for i, name := range names {
			if err := cmd.Flags().Set(name, args[i]); err != nil {
				return err
			}
		}
		return nil
	}
}
