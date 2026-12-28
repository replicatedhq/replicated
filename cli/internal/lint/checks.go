package lint

import (
	"context"
	"fmt"

	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/internal/linters"
	"github.com/replicatedhq/replicated/pkg/imageextract"
	"github.com/replicatedhq/replicated/pkg/tools"
)

func (r *Options) lintHelmCharts(ctx context.Context, chartPaths []string, helmVersion string) (*HelmLintResults, error) {
	results := &HelmLintResults{
		Enabled: true,
		Charts:  make([]ChartLintResult, 0, len(chartPaths)),
	}

	// Lint all charts and collect results
	for _, chartPath := range chartPaths {
		lint2Result, err := linters.LintChart(ctx, chartPath, helmVersion)
		if err != nil {
			return nil, errors.Wrapf(err, "failed to lint chart: %s", chartPath)
		}

		// Convert to structured format
		chartResult := ChartLintResult{
			Path:     chartPath,
			Success:  lint2Result.Success,
			Messages: convertMessages(lint2Result.Messages),
			Summary:  calculateResourceSummary(lint2Result.Messages),
		}
		results.Charts = append(results.Charts, chartResult)
	}

	// Display results in table format (only if table output)
	if r.OutputFormat == "table" {
		// Convert to []LintableResult for generic display
		lintableResults := make([]LintableResult, len(results.Charts))
		for i, chart := range results.Charts {
			lintableResults[i] = chart
		}
		if err := r.displayLintResults("HELM CHARTS", "chart", "charts", lintableResults); err != nil {
			return nil, errors.Wrap(err, "failed to display helm results")
		}
	}

	return results, nil
}

func (r *Options) lintPreflightSpecs(ctx context.Context, preflights []linters.PreflightWithValues, helmChartManifests map[string]*linters.HelmChartManifest, preflightVersion string) (*PreflightLintResults, error) {
	results := &PreflightLintResults{
		Enabled: true,
		Specs:   make([]PreflightLintResult, 0, len(preflights)),
	}

	// Lint all preflight specs and collect results
	for _, pf := range preflights {
		lint2Result, err := linters.LintPreflight(
			ctx,
			pf.SpecPath,
			pf.ValuesPath,
			pf.ChartName,
			pf.ChartVersion,
			helmChartManifests,
			preflightVersion,
		)
		if err != nil {
			return nil, errors.Wrapf(err, "failed to lint preflight spec: %s", pf.SpecPath)
		}

		// Convert to structured format
		preflightResult := PreflightLintResult{
			Path:     pf.SpecPath,
			Success:  lint2Result.Success,
			Messages: convertMessages(lint2Result.Messages),
			Summary:  calculateResourceSummary(lint2Result.Messages),
		}
		results.Specs = append(results.Specs, preflightResult)
	}

	// Display results in table format (only if table output)
	if r.OutputFormat == "table" {
		// Convert to []LintableResult for generic display
		lintableResults := make([]LintableResult, len(results.Specs))
		for i, spec := range results.Specs {
			lintableResults[i] = spec
		}
		if err := r.displayLintResults("PREFLIGHT CHECKS", "preflight spec", "preflight specs", lintableResults); err != nil {
			return nil, errors.Wrap(err, "failed to display preflight results")
		}
	}

	return results, nil
}

func (r *Options) lintSupportBundleSpecs(ctx context.Context, sbPaths []string, sbVersion string) (*SupportBundleLintResults, error) {
	results := &SupportBundleLintResults{
		Enabled: true,
		Specs:   make([]SupportBundleLintResult, 0, len(sbPaths)),
	}

	// If no support bundles found, that's not an error - they're optional
	if len(sbPaths) == 0 {
		return results, nil
	}

	// Lint all support bundle specs and collect results
	for _, specPath := range sbPaths {
		lint2Result, err := linters.LintSupportBundle(ctx, specPath, sbVersion)
		if err != nil {
			return nil, errors.Wrapf(err, "failed to lint support bundle spec: %s", specPath)
		}

		// Convert to structured format
		sbResult := SupportBundleLintResult{
			Path:     specPath,
			Success:  lint2Result.Success,
			Messages: convertMessages(lint2Result.Messages),
			Summary:  calculateResourceSummary(lint2Result.Messages),
		}
		results.Specs = append(results.Specs, sbResult)
	}

	// Display results in table format (only if table output)
	if r.OutputFormat == "table" {
		// Convert to []LintableResult for generic display
		lintableResults := make([]LintableResult, len(results.Specs))
		for i, spec := range results.Specs {
			lintableResults[i] = spec
		}
		if err := r.displayLintResults("SUPPORT BUNDLES", "support bundle spec", "support bundle specs", lintableResults); err != nil {
			return nil, errors.Wrap(err, "failed to display support bundle results")
		}
	}

	return results, nil
}

// Removed unused generic display helpers in favor of specific display functions

// extractImagesFromConfig extracts images from charts and returns structured results.
// Accepts already-extracted ChartsWithMetadata and HelmChartManifests to avoid redundant extraction.
func (r *Options) extractImagesFromCharts(ctx context.Context, charts []linters.ChartWithMetadata, helmChartManifests map[string]*linters.HelmChartManifest) (*ImageExtractResults, error) {
	extractor := imageextract.NewExtractor()

	if len(charts) == 0 {
		return &ImageExtractResults{
			Images:   []imageextract.ImageRef{},
			Warnings: []imageextract.Warning{},
			Summary:  ImageSummary{TotalImages: 0, UniqueImages: 0},
		}, nil
	}

	// Collect all images from all charts
	imageMap := make(map[string]imageextract.ImageRef) // For deduplication
	var allWarnings []imageextract.Warning

	for _, chart := range charts {
		// Create options for this chart
		opts := imageextract.Options{
			IncludeDuplicates: false,
			NoWarnings:        false,
		}

		// Look for matching HelmChart manifest and apply builder values
		if helmChartManifest := linters.FindHelmChartManifest(chart.Name, chart.Version, helmChartManifests); helmChartManifest != nil {
			// Apply builder values from HelmChart manifest
			opts.HelmValues = helmChartManifest.BuilderValues
		}

		result, err := extractor.ExtractFromChart(ctx, chart.Path, opts)
		if err != nil {
			allWarnings = append(allWarnings, imageextract.Warning{
				Image:   chart.Path,
				Message: fmt.Sprintf("Failed to extract images: %v", err),
			})
			continue
		}

		// Add images to deduplicated map
		for _, img := range result.Images {
			if existing, ok := imageMap[img.Raw]; ok {
				// Merge sources
				existing.Sources = append(existing.Sources, img.Sources...)
				imageMap[img.Raw] = existing
			} else {
				imageMap[img.Raw] = img
			}
		}

		allWarnings = append(allWarnings, result.Warnings...)
	}

	// Convert map back to slice
	var allImages []imageextract.ImageRef
	for _, img := range imageMap {
		allImages = append(allImages, img)
	}

	return &ImageExtractResults{
		Images:   allImages,
		Warnings: allWarnings,
		Summary: ImageSummary{
			TotalImages:  len(allImages),
			UniqueImages: len(allImages),
		},
	}, nil
}

// lintEmbeddedClusterManifests runs the EC CLI lint tool against the provided paths.
func (r *Options) lintEmbeddedClusterManifests(ctx context.Context, paths []string, ecVersion string, ecBinaryPath string, disableChecks []string) (*EmbeddedClusterLintResults, error) {
	results := &EmbeddedClusterLintResults{
		Enabled: true,
		Specs:   []EmbeddedClusterLintResult{},
	}

	if ecBinaryPath == "" {
		resolver := tools.NewResolver()
		var err error
		ecBinaryPath, err = resolver.Resolve(ctx, tools.ToolEmbeddedCluster, ecVersion)
		if err != nil {
			return nil, errors.Wrap(err, "resolving embedded-cluster binary")
		}
	}

	lint2Result, err := linters.LintEmbeddedCluster(ctx, paths, ecBinaryPath, disableChecks)
	if err != nil {
		return nil, errors.Wrap(err, "failed to run ec lint")
	}

	// We treat the entire run as one result (EC lint scans across files itself).
	// Individual messages carry their own file path from the EC lint output,
	// so we use a short summary label here rather than joining all paths.
	var pathLabel string
	switch len(paths) {
	case 0:
		pathLabel = "embedded-cluster"
	case 1:
		pathLabel = paths[0]
	default:
		pathLabel = fmt.Sprintf("%d manifest files", len(paths))
	}
	ecResult := EmbeddedClusterLintResult{
		Path:     pathLabel,
		Success:  lint2Result.Success,
		Messages: convertMessages(lint2Result.Messages),
		Summary:  calculateResourceSummary(lint2Result.Messages),
	}
	results.Specs = append(results.Specs, ecResult)

	if r.OutputFormat == "table" {
		lintableResults := []LintableResult{ecResult}
		if err := r.displayLintResults("EMBEDDED CLUSTER", "embedded cluster path", "paths", lintableResults); err != nil {
			return nil, errors.Wrap(err, "failed to display embedded cluster results")
		}
	}

	return results, nil
}
