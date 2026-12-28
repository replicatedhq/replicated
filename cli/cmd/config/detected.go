package config

import (
	"strings"

	"github.com/replicatedhq/replicated/internal/project"

	"github.com/replicatedhq/replicated/internal/linters"
)

func applyDetected(config *project.Config, detected *project.DetectedResources) {
	for _, chartPath := range detected.Charts {
		if !strings.HasPrefix(chartPath, ".") {
			chartPath = "./" + chartPath
		}
		config.Charts = append(config.Charts, project.ChartConfig{
			Path: chartPath,
		})
	}

	// Auto-assign first detected chart to preflights (if available)
	var autoChartName, autoChartVersion string
	if len(config.Charts) > 0 {
		// Get metadata from first chart
		metadata, err := linters.GetChartMetadata(config.Charts[0].Path)
		if err == nil {
			autoChartName = metadata.Name
			autoChartVersion = metadata.Version
		}
	}

	// Add detected preflights with auto-assigned chart (if available)
	for _, preflightPath := range detected.Preflights {
		if !strings.HasPrefix(preflightPath, ".") {
			preflightPath = "./" + preflightPath
		}

		preflight := project.PreflightConfig{
			Path:         preflightPath,
			ChartName:    autoChartName,    // Auto-assigned from first chart
			ChartVersion: autoChartVersion, // Auto-assigned from first chart
		}

		config.Preflights = append(config.Preflights, preflight)
	}

	// Use detected manifest patterns
	config.Manifests = detected.Manifests

	// Add detected support bundles to manifests
	for _, sbPath := range detected.SupportBundles {
		if !strings.HasPrefix(sbPath, ".") {
			sbPath = "./" + sbPath
		}
		config.Manifests = append(config.Manifests, sbPath)
	}

}
