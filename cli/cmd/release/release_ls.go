package release

import (
	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/cli/internal/cmdutil"
	"github.com/replicatedhq/replicated/cli/print"
	"github.com/replicatedhq/replicated/pkg/types"
	"github.com/spf13/cobra"
)

func (r *Commands) InitReleaseList(parent *cobra.Command) {
	var limit, page, pageSize int

	cmd := &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Args:    cobra.NoArgs,
		Short:   "List all of an app's releases",
		Long:    "List all of an app's releases, newest first",
		Example: `# List all releases
replicated release list

# List the 500 most recent releases
replicated release list --limit 500

# List the 500 most recent releases, fetching 100 per request
replicated release list --limit 500 --page-size 100

# Fetch a single page (second page of 50)
replicated release list --page 1 --page-size 50`,
		SilenceUsage: true,
	}

	parent.AddCommand(cmd)
	cmd.Flags().IntVar(&limit, "limit", 0, "Maximum number of most recent releases to list, fetched across as many pages as needed (0 means no limit)")
	cmd.Flags().IntVar(&page, "page", 0, "The page to fetch, starting at 0. Use with --page-size.")
	cmd.Flags().IntVar(&pageSize, "page-size", 0, "The number of releases per page. Without --limit, only one page is fetched.")
	cmdutil.AddListOptions(cmd, "sequence")

	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		return r.releaseList(cmd, limit, page, pageSize)
	}
}

func (r *Commands) releaseList(cmd *cobra.Command, limit int, page int, pageSize int) error {
	if !r.HasApp() {
		return errors.New("no app specified")
	}
	if limit < 0 {
		return errors.New("--limit must be 0 or greater")
	}
	if cmd.Flags().Changed("page") && limit != 0 {
		return errors.New("--page cannot be used with --limit")
	}

	var releases []types.ReleaseInfo
	var err error
	if q := cmdutil.ReadListOptions(cmd); q.Local() {
		releases, err = r.API.ListReleases(cmd.Context(), r.AppID, 0, 0)
		if err == nil {
			releases = cmdutil.ListRows(q, releases, func(x types.ReleaseInfo) cmdutil.ListKey { return cmdutil.ListKey{Sequence: x.Sequence} })
		}
	} else if (cmd.Flags().Changed("page") || cmd.Flags().Changed("page-size")) && limit == 0 {
		releases, err = r.API.ListReleasesPaged(cmd.Context(), r.AppID, page, pageSize)
	} else {
		releases, err = r.API.ListReleases(cmd.Context(), r.AppID, limit, pageSize)
	}
	if err != nil {
		return err
	}

	return print.Releases(r.OutputFormat, r.Writer, releases)
}
