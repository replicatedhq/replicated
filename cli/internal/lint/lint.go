package lint

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/replicatedhq/replicated/pkg/version"

	"github.com/replicatedhq/replicated/internal/project"

	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/cli/print"
	"github.com/replicatedhq/replicated/internal/linters"
	"github.com/replicatedhq/replicated/pkg/imageextract"
	"github.com/replicatedhq/replicated/pkg/tools"
)

// resolveToolVersion extracts and resolves a tool version from config.
// If the version is "latest" or empty, it resolves to an actual version using the resolver.
// Falls back to the provided default version if resolution fails.
func resolveToolVersion(ctx context.Context, config *project.Config, resolver func(context.Context, string) (string, error), toolName, defaultVersion string) string {
	// Get version from config
	version := "latest"
	if config.ReplLint.Tools != nil {
		if v, ok := config.ReplLint.Tools[toolName]; ok {
			version = v
		}
	}

	// Resolve "latest" to actual version
	if version == "latest" || version == "" {
		if resolved, err := resolver(ctx, toolName); err == nil {
			return resolved
		}
		return defaultVersion // Fallback
	}

	return version
}

// extractAllPathsAndMetadata extracts all paths and metadata needed for linting.
// This function consolidates extraction logic across all linters to avoid duplication.
func extractAllPathsAndMetadata(config *project.Config) (*ExtractedPaths, error) {
	result := &ExtractedPaths{}
	// Extract preflight paths with values
	if len(config.Preflights) > 0 {
		preflights, err := linters.GetPreflightWithValuesFromConfig(config)
		if err != nil {
			return nil, err
		}
		result.Preflights = preflights
	}

	// Discover HelmChart manifests ONCE (used by preflight rendering, support bundle analysis, image extraction, validation)
	if len(config.Manifests) > 0 {
		helmChartManifests, err := linters.DiscoverHelmChartManifests(config.Manifests)
		if err != nil {
			return nil, fmt.Errorf("failed to discover HelmChart manifests: %w", err)
		}
		result.HelmChartManifests = helmChartManifests
	} else {
		// No manifests configured - return empty map (validation will check if needed)
		result.HelmChartManifests = make(map[string]*linters.HelmChartManifest)
	}

	// Discover support bundles
	if len(config.Manifests) > 0 {
		sbPaths, err := linters.DiscoverSupportBundlesFromManifests(config.Manifests)
		if err != nil {
			return nil, err
		}
		result.SupportBundles = sbPaths
	}

	// Extract charts with metadata (needed for validation and image extraction)
	if len(config.Charts) > 0 {
		chartsWithMetadata, err := linters.GetChartsWithMetadataFromConfig(config)
		if err != nil {
			return nil, err
		}
		result.ChartsWithMetadata = chartsWithMetadata
		for _, chart := range chartsWithMetadata {
			result.ChartPaths = append(result.ChartPaths, chart.Path)
		}
	}

	return result, nil
}

func (r *Options) RunLocal(ctx context.Context) error {
	return r.runLocal(ctx, tools.NewResolver().ResolveLatestVersion)
}

func (r *Options) runLocal(ctx context.Context, resolver func(context.Context, string) (string, error)) error {
	// Validate output format
	if r.OutputFormat != "table" && r.OutputFormat != "json" {
		return errors.Errorf("invalid output: %s. Supported output formats: json, table", r.OutputFormat)
	}

	// Load .replicated config using tools parser (supports monorepos)
	parser := project.NewConfigParser()
	config, err := parser.FindAndParseConfig(".")

	if err != nil {
		return errors.Wrap(err, "failed to load .replicated config")
	}

	// Initialize JSON output structure
	output := &JSONLintOutput{}

	var extracted *ExtractedPaths
	var ecPaths []string
	// Check if we're in auto-discovery mode (no charts/preflights/manifests configured)
	autoDiscoveryMode := len(config.Charts) == 0 && len(config.Preflights) == 0 && len(config.Manifests) == 0

	if autoDiscoveryMode {
		showAutoDiscoveryMessages := r.OutputFormat == "table"

		if showAutoDiscoveryMessages {
			fmt.Fprintf(r.Writer, "No .replicated config found. Auto-discovering lintable resources in current directory...\n\n")
			r.Writer.Flush()
		}

		inv, err := linters.Scan(ctx)
		if err != nil {
			return errors.Wrap(err, "scan project")
		}
		extracted = &ExtractedPaths{ChartsWithMetadata: inv.Charts, SupportBundles: inv.Bundles, HelmChartManifests: inv.Manifests}
		for _, chart := range inv.Charts {
			extracted.ChartPaths = append(extracted.ChartPaths, chart.Path)
		}
		for _, path := range inv.Preflights {
			extracted.Preflights = append(extracted.Preflights, linters.PreflightWithValues{SpecPath: path})
		}
		ecPaths = inv.YAML
		if showAutoDiscoveryMessages {
			fmt.Fprintf(r.Writer, "Discovered resources:\n  - %d Helm chart(s)\n  - %d Preflight spec(s)\n  - %d Support Bundle spec(s)\n  - %d HelmChart manifest(s)\n\n", len(inv.Charts), len(inv.Preflights), len(inv.Bundles), len(inv.Manifests))
		}
	} else {
		extracted, err = extractAllPathsAndMetadata(config)
		if err != nil {
			return errors.Wrap(err, "failed to extract paths and metadata")
		}
	}
	l := config.ReplLint.Linters
	resolve := func(needed bool, tool, fallback string) string {
		if !needed {
			return config.ReplLint.Tools[tool]
		}
		return resolveToolVersion(ctx, config, resolver, tool, fallback)
	}
	extracted.HelmVersion = resolve(l.Helm.IsEnabled() && len(extracted.ChartPaths) > 0, tools.ToolHelm, tools.DefaultHelmVersion)
	extracted.PreflightVersion = resolve(l.Preflight.IsEnabled() && len(extracted.Preflights) > 0, tools.ToolPreflight, tools.DefaultPreflightVersion)
	extracted.SBVersion = resolve(l.SupportBundle.IsEnabled() && len(extracted.SupportBundles) > 0, tools.ToolSupportBundle, tools.DefaultSupportBundleVersion)
	if err := ctx.Err(); err != nil {
		return err
	}
	output.Metadata = newLintMetadata(findConfigFilePath("."), extracted.HelmVersion, extracted.PreflightVersion, extracted.SBVersion, version.Version())
	if autoDiscoveryMode && len(extracted.ChartPaths)+len(extracted.Preflights)+len(extracted.SupportBundles) == 0 && !l.EmbeddedCluster.IsEnabled() {
		if r.OutputFormat == "json" {
			output.Summary = r.calculateOverallSummary(output)
			return print.LintResults(r.OutputFormat, r.Writer, output)
		}
		fmt.Fprintln(r.Writer, "No lintable resources found in current directory.")
		return r.Writer.Flush()
	}
	if r.Verbose && r.OutputFormat == "table" {
		fmt.Fprintf(r.Writer, "Tool versions:\n  Helm: %s\n  Preflight: %s\n  Support Bundle: %s\n\n", extracted.HelmVersion, extracted.PreflightVersion, extracted.SBVersion)
	}
	// Validate chart-to-HelmChart mapping if charts are configured
	if len(extracted.ChartPaths) > 0 {
		// Charts configured but no manifests - error early
		if !autoDiscoveryMode && len(config.Manifests) == 0 && len(extracted.HelmChartManifests) == 0 {
			return errors.New("charts are configured but no manifests paths provided\n\n" +
				"HelmChart manifests (kind: HelmChart) are required for each chart.\n" +
				"Add manifest paths to your .replicated config:\n\n" +
				"manifests:\n" +
				"  - \"./manifests/**/*.yaml\"")
		}

		// Validate mapping using already-extracted metadata
		validationResult, err := linters.ValidateChartToHelmChartMapping(
			extracted.ChartsWithMetadata, // Already populated in extraction
			extracted.HelmChartManifests,
		)
		if err != nil {
			// Hard error - stop before linting
			return errors.Wrap(err, "chart validation failed")
		}

		// Display warnings (orphaned HelmChart manifests)
		if r.OutputFormat == "table" && len(validationResult.Warnings) > 0 {
			for _, warning := range validationResult.Warnings {
				fmt.Fprintf(r.Writer, "Warning: %s\n", warning)
			}
			fmt.Fprintln(r.Writer)
			r.Writer.Flush()
		}
	}

	// Extract and display images if verbose mode is enabled
	if r.Verbose && len(extracted.ChartsWithMetadata) > 0 {
		imageResults, err := r.extractImagesFromCharts(ctx, extracted.ChartsWithMetadata, extracted.HelmChartManifests)
		if err != nil {
			// Log warning but don't fail the lint command
			if r.OutputFormat == "table" {
				fmt.Fprintf(r.Writer, "Warning: Failed to extract images: %v\n\n", err)
				r.Writer.Flush()
			}
		} else {
			output.Images = imageResults
			// Display images (only for table format)
			if r.OutputFormat == "table" {
				r.displayImages(imageResults)

				// Print separator
				fmt.Fprintln(r.Writer, "────────────────────────────────────────────────────────────────────────────")
				fmt.Fprintln(r.Writer, "\nRunning lint checks...")
				fmt.Fprintln(r.Writer)
				r.Writer.Flush()
			}
		}
	}

	if err := r.runChecks(ctx, config, extracted, output); err != nil {
		return err
	}

	// Lint Embedded Cluster manifests if enabled
	if config.ReplLint.Linters.EmbeddedCluster.IsEnabled() {
		// Expand manifest glob patterns to the actual YAML files to pass to the EC CLI
		if !autoDiscoveryMode {
			ecPaths, err = linters.ExpandManifestGlobs(config.Manifests)
			if err != nil {
				return errors.Wrap(err, "expanding manifest globs for ec lint")
			}
		}
		binaryPath := config.ReplLint.Linters.EmbeddedCluster.BinaryPath
		if val := os.Getenv("REPLICATED_EMBEDDED_CLUSTER_BINARY_PATH"); val != "" {
			binaryPath = val
		}

		// Version discovery is only needed when no binary path is provided, since
		// the version is used solely to download the binary via the resolver.
		var ecVersion string
		if binaryPath == "" {
			ecVersion, err = linters.DiscoverECVersion(ecPaths)
			if err != nil {
				return errors.Wrap(err, "discovering embedded-cluster version")
			}
		}

		ecResults, err := r.lintEmbeddedClusterManifests(ctx, ecPaths, ecVersion, binaryPath, config.ReplLint.Linters.EmbeddedCluster.GetDisableChecks())
		if err != nil {
			return err
		}
		output.EmbeddedClusterResults = ecResults
	} else {
		output.EmbeddedClusterResults = &EmbeddedClusterLintResults{Enabled: false, Specs: []EmbeddedClusterLintResult{}}
		if r.OutputFormat == "table" {
			fmt.Fprintf(r.Writer, "Embedded Cluster linting is disabled in .replicated config\n\n")
		}
	}

	// Calculate overall summary
	output.Summary = r.calculateOverallSummary(output)

	// Output to stdout
	if r.OutputFormat == "json" {
		if err := print.LintResults(r.OutputFormat, r.Writer, output); err != nil {
			return errors.Wrap(err, "failed to print JSON output to stdout")
		}
	} else {
		// Table format was already displayed by individual display functions
		// Just flush the writer
		if err := r.Writer.Flush(); err != nil {
			return errors.Wrap(err, "failed to flush output")
		}
	}

	// Return error if any linting failed
	if !output.Summary.OverallSuccess {
		return errors.New("linting failed")
	}

	return nil
}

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

// displayImages displays image extraction results
func (r *Options) displayImages(results *ImageExtractResults) {
	if results == nil {
		return
	}

	// Print section header
	fmt.Fprintln(r.Writer, "════════════════════════════════════════════════════════════════════════════")
	fmt.Fprintln(r.Writer, "IMAGE EXTRACTION")
	fmt.Fprintln(r.Writer, "════════════════════════════════════════════════════════════════════════════")
	fmt.Fprintln(r.Writer)
	r.Writer.Flush()

	// Create a result for the print function
	printResult := &imageextract.Result{
		Images:   results.Images,
		Warnings: results.Warnings,
	}

	// Print images using existing print function
	if err := print.Images("table", r.Writer, printResult); err != nil {
		fmt.Fprintf(r.Writer, "Warning: Failed to display images: %v\n", err)
	}

	fmt.Fprintf(r.Writer, "\nFound %d unique images\n\n", results.Summary.UniqueImages)
	r.Writer.Flush()
}

// accumulateSummary adds results from a set of lintable resources to the summary.
// Leverages the LintableResult interface to provide generic accumulation across all resource types.
func accumulateSummary(summary *LintSummary, results []LintableResult) {
	for _, result := range results {
		summary.TotalResources++
		if result.GetSuccess() {
			summary.PassedResources++
		} else {
			summary.FailedResources++
		}
		s := result.GetSummary()
		summary.TotalErrors += s.ErrorCount
		summary.TotalWarnings += s.WarningCount
		summary.TotalInfo += s.InfoCount
	}
}

// calculateOverallSummary calculates the overall summary from all results
func (r *Options) calculateOverallSummary(output *JSONLintOutput) LintSummary {
	summary := LintSummary{}

	// Accumulate from Helm results
	if output.HelmResults != nil {
		results := make([]LintableResult, len(output.HelmResults.Charts))
		for i, chart := range output.HelmResults.Charts {
			results[i] = chart
		}
		accumulateSummary(&summary, results)
	}

	// Accumulate from Preflight results
	if output.PreflightResults != nil {
		results := make([]LintableResult, len(output.PreflightResults.Specs))
		for i, spec := range output.PreflightResults.Specs {
			results[i] = spec
		}
		accumulateSummary(&summary, results)
	}

	// Accumulate from Support Bundle results
	if output.SupportBundleResults != nil {
		results := make([]LintableResult, len(output.SupportBundleResults.Specs))
		for i, spec := range output.SupportBundleResults.Specs {
			results[i] = spec
		}
		accumulateSummary(&summary, results)
	}

	// Accumulate from Embedded Cluster results
	if output.EmbeddedClusterResults != nil {
		results := make([]LintableResult, len(output.EmbeddedClusterResults.Specs))
		for i, spec := range output.EmbeddedClusterResults.Specs {
			results[i] = spec
		}
		accumulateSummary(&summary, results)
	}

	summary.OverallSuccess = summary.FailedResources == 0

	return summary
}

// displayLintResults is a generic function to display lint results for any lintable resource.
// This eliminates duplication across chart, preflight, and support bundle display functions.
func (r *Options) displayLintResults(
	sectionTitle string,
	itemName string, // e.g., "chart", "preflight spec", "support bundle spec"
	pluralName string, // e.g., "charts", "preflight specs", "support bundle specs"
	results []LintableResult,
) error {
	if len(results) == 0 {
		return nil
	}

	// Print section header
	fmt.Fprintln(r.Writer, "════════════════════════════════════════════════════════════════════════════")
	fmt.Fprintln(r.Writer, sectionTitle)
	fmt.Fprintln(r.Writer, "════════════════════════════════════════════════════════════════════════════")
	fmt.Fprintln(r.Writer)

	for _, result := range results {
		fmt.Fprintf(r.Writer, "==> Linting %s: %s\n\n", itemName, result.GetPath())

		if len(result.GetMessages()) == 0 {
			fmt.Fprintf(r.Writer, "No issues found\n")
		} else {
			for _, msg := range result.GetMessages() {
				if msg.Path != "" {
					fmt.Fprintf(r.Writer, "[%s] %s: %s\n", msg.Severity, msg.Path, msg.Message)
				} else {
					fmt.Fprintf(r.Writer, "[%s] %s\n", msg.Severity, msg.Message)
				}
			}
		}

		summary := result.GetSummary()
		fmt.Fprintf(r.Writer, "\nSummary for %s: %d error(s), %d warning(s), %d info\n",
			result.GetPath(), summary.ErrorCount, summary.WarningCount, summary.InfoCount)

		if result.GetSuccess() {
			fmt.Fprintf(r.Writer, "Status: Passed\n\n")
		} else {
			fmt.Fprintf(r.Writer, "Status: Failed\n\n")
		}
	}

	// Print overall summary if multiple resources
	if len(results) > 1 {
		totalErrors := 0
		totalWarnings := 0
		totalInfo := 0
		failedResources := 0

		for _, result := range results {
			summary := result.GetSummary()
			totalErrors += summary.ErrorCount
			totalWarnings += summary.WarningCount
			totalInfo += summary.InfoCount
			if !result.GetSuccess() {
				failedResources++
			}
		}

		fmt.Fprintf(r.Writer, "==> Overall Summary\n")
		fmt.Fprintf(r.Writer, "%s linted: %d\n", pluralName, len(results))
		fmt.Fprintf(r.Writer, "%s passed: %d\n", pluralName, len(results)-failedResources)
		fmt.Fprintf(r.Writer, "%s failed: %d\n", pluralName, failedResources)
		fmt.Fprintf(r.Writer, "Total errors: %d\n", totalErrors)
		fmt.Fprintf(r.Writer, "Total warnings: %d\n", totalWarnings)
		fmt.Fprintf(r.Writer, "Total info: %d\n", totalInfo)

		if failedResources > 0 {
			fmt.Fprintf(r.Writer, "\nOverall Status: Failed\n")
		} else {
			fmt.Fprintf(r.Writer, "\nOverall Status: Passed\n")
		}
	}

	return nil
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

// findConfigFilePath finds the .replicated config file path
func findConfigFilePath(startPath string) string {
	currentDir := startPath
	if currentDir == "" {
		var err error
		currentDir, err = os.Getwd()
		if err != nil {
			return ".replicated"
		}
	}

	for {
		// Try .replicated first, then .replicated.yaml
		candidates := []string{
			filepath.Join(currentDir, ".replicated"),
			filepath.Join(currentDir, ".replicated.yaml"),
		}

		for _, configPath := range candidates {
			if stat, err := os.Stat(configPath); err == nil && !stat.IsDir() {
				return configPath
			}
		}

		// Move up one directory
		parentDir := filepath.Dir(currentDir)
		if parentDir == currentDir {
			// Reached root, return default
			return ".replicated"
		}
		currentDir = parentDir
	}
}
