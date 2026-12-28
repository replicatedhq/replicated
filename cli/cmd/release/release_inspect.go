package release

import (
	"fmt"
	"strconv"

	"github.com/replicatedhq/replicated/cli/internal/cmdutil"

	"github.com/replicatedhq/replicated/cli/print"
	"github.com/replicatedhq/replicated/pkg/api"
	"github.com/spf13/cobra"
)

func (r *Commands) InitReleaseInspect(parent *cobra.Command) {
	cmd := &cobra.Command{
		Use:   "inspect RELEASE_SEQUENCE",
		Short: "Long: information about a release",
		Long: `Show information about the specified application release.

This command displays detailed information about a specific release of an application.

The output can be customized using the --output flag to display results in
either table or JSON format.
		`,
		Example: `# Display information about a release
replicated release inspect 123

# Display information about a release in JSON format
replicated release inspect 123 --output json`,
		Args: cobra.ExactArgs(1),
	}
	parent.AddCommand(cmd)

	cmd.RunE = r.releaseInspect
}

func (r *Commands) releaseInspect(cmd *cobra.Command, args []string) error {
	if !r.HasApp() {
		return cmdutil.ErrNoApp
	}

	seq, err := strconv.ParseInt(args[0], 10, 64)
	if err != nil {
		return fmt.Errorf("Failed to parse sequence argument %s", args[0])
	}

	release, err := r.API.GetRelease(cmd.Context(), r.AppID, seq)
	if err != nil {
		if err == api.ErrNotFound {
			return fmt.Errorf("No such release %d", seq)
		}
		return err
	}

	return print.Release(r.OutputFormat, r.Writer, release)
}
