package config

import (
	"fmt"

	"github.com/replicatedhq/replicated/internal/project"
)

func (r *Commands) printSummary(config *project.Config, configPath string) error {

	fmt.Fprintf(r.Writer, "\nCreated %s with:\n", configPath)
	if config.AppSlug != "" {
		fmt.Fprintf(r.Writer, "  App: %s\n", config.AppSlug)
	} else if config.AppId != "" {
		fmt.Fprintf(r.Writer, "  App: %s\n", config.AppId)
	}
	if len(config.Charts) > 0 {
		fmt.Fprintf(r.Writer, "  Charts: %d configured\n", len(config.Charts))
		for _, chart := range config.Charts {
			fmt.Fprintf(r.Writer, "    - %s\n", chart.Path)
		}
	}
	if len(config.Preflights) > 0 {
		fmt.Fprintf(r.Writer, "  Preflights: %d configured\n", len(config.Preflights))
		for _, preflight := range config.Preflights {
			if preflight.ChartName != "" && preflight.ChartVersion != "" {
				fmt.Fprintf(r.Writer, "    - %s (chart: %s:%s)\n", preflight.Path, preflight.ChartName, preflight.ChartVersion)
			} else {
				fmt.Fprintf(r.Writer, "    - %s\n", preflight.Path)
			}
		}
	}
	if len(config.Manifests) > 0 {
		fmt.Fprintf(r.Writer, "  Manifests: %d pattern(s) configured\n", len(config.Manifests))
		for _, manifest := range config.Manifests {
			fmt.Fprintf(r.Writer, "    - %s\n", manifest)
		}
	}
	if config.ReplLint != nil {
		fmt.Fprintf(r.Writer, "  Linting: Configured\n")
	}

	fmt.Fprintf(r.Writer, "\nNext steps:\n")
	if len(config.Charts) > 0 || len(config.Preflights) > 0 {
		fmt.Fprintf(r.Writer, "  Run 'replicated release lint' to validate your resources\n")
	}
	fmt.Fprintf(r.Writer, "  Run 'replicated release create' to create a release\n")

	return nil
}
