package cmd

import (
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/replicatedhq/replicated/pkg/version"
)

func (r *Commands) Version() *cobra.Command {
	var versionJson, check bool
	cmd := &cobra.Command{
		Use:   "version",
		Short: "Print the current version and exit",
		Long:  `Print the current version and exit`,
		RunE: func(cmd *cobra.Command, args []string) error {
			r.ResolveOutputFormat(cmd)

			if versionJson {
				r.OutputFormat = "json"
			}

			build := version.GetBuild()
			currentVersion := build.Version

			if check {
				updateChecker, err := version.NewUpdateChecker(currentVersion, "replicatedhq/replicated/cli")
				if err == nil {
					// If we're in a development build or unknown version, still try to get latest
					// version info but don't compare versions
					updateChecker.Debug = r.Debug
					updateInfo, err := updateChecker.GetUpdateInfo()
					if err == nil && updateInfo != nil {
						// Update the build info with latest version
						build.UpdateInfo = updateInfo
						// Also save to cache for future commands
						updateChecker.SaveUpdateCache(currentVersion, updateInfo)
					}
				}

			}
			if r.OutputFormat != "json" {
				// Special handling for development/unknown version when printing
				if currentVersion == "unknown" || currentVersion == "development" {
					fmt.Fprintf(r.Stdout, "replicated version %s (development build)\n", currentVersion)
					if build.UpdateInfo != nil {
						fmt.Fprintf(r.Stdout, "Latest release: %s\n", build.UpdateInfo.LatestVersion)
						if build.UpdateInfo.CanUpgradeInPlace {
							fmt.Fprintf(r.Stdout, "To automatically upgrade, run \"replicated version upgrade\"\n")
						} else if build.UpdateInfo.ExternalUpgradeCommand != "" {
							fmt.Fprintf(r.Stdout, "To upgrade, run \"%s\"\n", build.UpdateInfo.ExternalUpgradeCommand)
						}
					}
				} else {
					build.PrintTo(r.Stdout)
				}
			} else {
				versionInfo, err := json.MarshalIndent(build, "", "    ")
				if err != nil {
					return err
				}
				fmt.Fprintln(r.Stdout, string(versionInfo))
			}

			return nil
		},
	}

	cmd.Flags().BoolVar(&versionJson, "json", false, "output version info in json")
	_ = cmd.Flags().MarkDeprecated("json", "use --output json instead")

	cmd.Flags().BoolVar(&check, "check", false, "Check for a newer release online")
	cmd.AddCommand(r.versionUpgradeCmd())

	return cmd
}
