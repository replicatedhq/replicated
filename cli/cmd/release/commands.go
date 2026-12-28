package release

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

// Register attaches the release commands to the root.
func (r *Commands) Register(rootCmd *cobra.Command) *cobra.Command {
	releaseCmd := &cobra.Command{
		Use:   "release",
		Short: "Manage app releases",
		Long:  `The release command allows vendors to create, display, and promote their releases.`,
	}

	rootCmd.AddCommand(releaseCmd)
	r.initBuild(releaseCmd)
	r.InitReleaseCreate(releaseCmd)
	r.InitReleaseInspect(releaseCmd)
	r.InitReleaseDownload(releaseCmd)
	r.InitReleaseList(releaseCmd)
	r.InitReleaseUpdate(releaseCmd)
	r.InitReleasePromote(releaseCmd)
	r.InitReleaseLint(releaseCmd)
	r.InitReleaseTest(releaseCmd)
	r.InitReleaseCompatibility(releaseCmd)
	r.InitReleaseImageLS(releaseCmd)
	r.InitReleasePQC(releaseCmd)
	cmdutil.Require(releaseCmd, cmdutil.WithApp)
	return releaseCmd
}
