package release

import (
	"context"
	"os"

	"github.com/replicatedhq/replicated/cli/internal/lint"

	"github.com/replicatedhq/replicated/cli/internal/cmdutil"

	"github.com/pkg/errors"
	"github.com/spf13/cobra"
)

func (c *Commands) InitReleaseLint(parent *cobra.Command) {
	opts := lint.Options{}
	cmd := &cobra.Command{
		Use:          "lint",
		Short:        "Lint a directory of KOTS manifests or local resources",
		Long:         "Lint a directory of KOTS manifests or local resources. Behavior depends on the release-validation-v2 feature flag.",
		SilenceUsage: true,
	}
	parent.AddCommand(cmd)
	cmdutil.InputAliases(cmd)
	cmdutil.Require(cmd, cmdutil.WithLint)

	// Old flags (for remote API lint - when flag=0 or --dir/--chart provided)
	cmd.Flags().StringVar(&opts.YAMLDir, "dir", "", "Directory containing release manifests.")
	cmd.Flags().StringVar(&opts.Chart, "chart", "", "Helm chart to lint from. Cannot be used with --dir.")
	cmd.Flags().StringVar(&opts.FailOn, "fail-on", "error", "The minimum severity to cause the command to exit with a non-zero exit code. Supported values are [info, warn, error, none].")

	// New flags (for local lint - when flag=1)
	cmd.Flags().BoolVarP(&opts.Verbose, "verbose", "v", false, "Show detailed output including extracted container images (local lint only)")

	c.AddManifestFile(cmd, &opts.YAMLDir, func(cmd *cobra.Command, _ []string) error {
		return c.lintRelease(cmd.Context(), opts)
	})
}

// lintRelease is shared by release lint and release create --lint.
func (r *Commands) lintRelease(ctx context.Context, opts lint.Options) error {
	opts.Writer = r.Writer
	opts.OutputFormat = r.OutputFormat
	if opts.YAMLDir == "" && opts.Chart == "" {
		mode := os.Getenv("REPLICATED_RELEASE_VALIDATION_V2")
		if mode == "" {
			features, err := r.PlatformAPI.GetFeatures(ctx)
			if err == nil {
				mode = features.GetFeatureValue("release-validation-v2")
			}
		}
		if mode == "1" {
			return opts.RunLocal(ctx)
		}
	}
	if !r.HasApp() {
		return errors.New("no app specified")
	}
	return opts.RunRemote(r.KotsAPI)
}
