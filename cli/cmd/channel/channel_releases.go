package channel

import (
	"errors"

	"github.com/replicatedhq/replicated/cli/internal/cmdutil"
	"github.com/replicatedhq/replicated/pkg/types"

	"github.com/replicatedhq/replicated/cli/print"
	"github.com/spf13/cobra"
)

type releasesOptions struct {
	*Commands
	Page     int
	PageSize int
}

func (c *Commands) InitChannelReleases(parent *cobra.Command) *cobra.Command {
	r := &releasesOptions{Commands: c}
	cmd := &cobra.Command{
		SilenceUsage: true,
		Use:          "releases CHANNEL_ID_OR_NAME",
		Short:        "List all releases in a channel",
		Long:         "List all releases promoted to a channel, including demoted releases. Accepts a channel ID or name.",
		Example: `# List releases for a channel by name
replicated channel releases Stable

# List releases for a channel by ID
replicated channel releases 2abc123

# JSON output for scripting or AI agents
replicated channel releases Stable --output json

# Paginate (second page of 50)
replicated channel releases Stable --page 1 --page-size 50`,
	}
	parent.AddCommand(cmd)

	cmd.Flags().IntVar(&r.Page, "page", 0, "The page to fetch.")
	cmd.Flags().IntVar(&r.PageSize, "page-size", 0, "The number of releases per page.")
	cmdutil.AddListOptions(cmd, "sequence, version")

	cmd.RunE = r.channelReleases
	return cmd
}

func (r *releasesOptions) channelReleases(cmd *cobra.Command, args []string) error {
	if !r.HasApp() {
		return errors.New("no app specified")
	}

	if len(args) != 1 {
		return errors.New("channel name or ID is required")
	}
	channelNameOrID := args[0]

	if r.Page != 0 && r.PageSize == 0 {
		return errors.New("--page requires --page-size")
	}

	channel, err := r.API.GetChannelByName(cmd.Context(), r.AppID, channelNameOrID)
	if err != nil {
		return err
	}

	q := cmdutil.ReadListOptions(cmd)
	page, size := q.Page, q.Size
	if q.Local() || q.Limit > 0 {
		page, size = 0, 0
	}
	releases, err := r.API.ListChannelReleasesPaged(cmd.Context(), r.AppID, channel.ID, "", page, size)
	if err != nil {
		return err
	}

	if q.Local() || q.Limit > 0 {
		releases = cmdutil.ListRows(q, releases, func(x *types.ChannelRelease) cmdutil.ListKey {
			return cmdutil.ListKey{Sequence: int64(x.Sequence), Version: x.Semver}
		})
	}
	return print.KotsChannelReleases(r.OutputFormat, r.Writer, releases)
}
