package release

import (
	"github.com/replicatedhq/replicated/cli/internal/cmdutil"
	"github.com/spf13/cobra"
)

// Commands constructs commands with shared services and invocation settings.
// Each constructor allocates its own flag values.
type Commands struct{ *cmdutil.Dependencies }

func New(deps *cmdutil.Dependencies) *Commands {
	return &Commands{Dependencies: deps}
}

// Register attaches the release commands to the root.
func (r *Commands) Register(rootCmd *cobra.Command) *cobra.Command {
	releaseCmd := &cobra.Command{
		Use:   "release",
		Short: "Manage app releases",
		Long:  `The release command allows vendors to create, display, and promote their releases.`,
	}

	rootCmd.AddCommand(releaseCmd)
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
