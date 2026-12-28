package lint

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/replicatedhq/replicated/internal/project"

	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/cli/print"
	"github.com/replicatedhq/replicated/internal/linters"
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
// If verbose is true, it will also extract ChartsWithMetadata for image extraction.
// Accepts already-resolved tool versions.
func extractAllPathsAndMetadata(ctx context.Context, config *project.Config, verbose bool, helmVersion, preflightVersion, sbVersion string) (*ExtractedPaths, error) {
	result := &ExtractedPaths{
		HelmVersion:      helmVersion,
		PreflightVersion: preflightVersion,
		SBVersion:        sbVersion,
	}

	// Extract chart paths (for Helm linting)
	if len(config.Charts) > 0 {
		chartPaths, err := linters.GetChartPathsFromConfig(config)
		if err != nil {
			return nil, err
		}
		result.ChartPaths = chartPaths
	}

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

	// Resolve all tool versions (including "latest" to actual versions)
	helmVersion := resolveToolVersion(ctx, config, resolver, tools.ToolHelm, tools.DefaultHelmVersion)
	preflightVersion := resolveToolVersion(ctx, config, resolver, tools.ToolPreflight, tools.DefaultPreflightVersion)
	supportBundleVersion := resolveToolVersion(ctx, config, resolver, tools.ToolSupportBundle, tools.DefaultSupportBundleVersion)

	// Populate metadata with all resolved versions
	configPath := findConfigFilePath(".")
	output.Metadata = newLintMetadata(configPath, helmVersion, preflightVersion, supportBundleVersion, "v0.90.0") // TODO: Get actual CLI version

	// Check if we're in auto-discovery mode (no charts/preflights/manifests configured)
	autoDiscoveryMode := len(config.Charts) == 0 && len(config.Preflights) == 0 && len(config.Manifests) == 0

	if autoDiscoveryMode {
		showAutoDiscoveryMessages := r.OutputFormat == "table"

		if showAutoDiscoveryMessages {
			fmt.Fprintf(r.Writer, "No .replicated config found. Auto-discovering lintable resources in current directory...\n\n")
			r.Writer.Flush()
		}

		// Auto-discover Helm charts (for counting and display)
		chartPaths, err := linters.DiscoverChartPaths(filepath.Join(".", "**"))
		if err != nil {
			return errors.Wrap(err, "failed to discover helm charts")
		}

		// Auto-discover Preflight specs (for counting and display)
		preflightPaths, err := linters.DiscoverPreflightPaths(filepath.Join(".", "**"))
		if err != nil {
			return errors.Wrap(err, "failed to discover preflight specs")
		}

		// Auto-discover Support Bundle specs (for counting and display)
		sbPaths, err := linters.DiscoverSupportBundlePaths(filepath.Join(".", "**"))
		if err != nil {
			return errors.Wrap(err, "failed to discover support bundle specs")
		}

		// Auto-discover HelmChart manifests (for counting and display)
		helmChartPaths, err := linters.DiscoverHelmChartPaths(filepath.Join(".", "**"))
		if err != nil {
			return errors.Wrap(err, "failed to discover HelmChart manifests")
		}

		// Store glob patterns (not explicit paths) for extraction phase
		// This matches non-autodiscovery behavior and uses lenient filtering
		if len(chartPaths) > 0 {
			config.Charts = []project.ChartConfig{{Path: "./**"}}
		}
		if len(preflightPaths) > 0 {
			config.Preflights = []project.PreflightConfig{
				{Path: "./**"},
			}
		}
		// Both Support Bundles and HelmChart manifests go into config.Manifests
		if len(sbPaths) > 0 || len(helmChartPaths) > 0 {
			config.Manifests = []string{"./**"}
		}

		// Print what was discovered
		if showAutoDiscoveryMessages {
			fmt.Fprintf(r.Writer, "Discovered resources:\n")
			fmt.Fprintf(r.Writer, "  - %d Helm chart(s)\n", len(chartPaths))
			fmt.Fprintf(r.Writer, "  - %d Preflight spec(s)\n", len(preflightPaths))
			fmt.Fprintf(r.Writer, "  - %d Support Bundle spec(s)\n", len(sbPaths))
			fmt.Fprintf(r.Writer, "  - %d HelmChart manifest(s)\n\n", len(helmChartPaths))
			r.Writer.Flush()
		}

		// If nothing was found and EC linting is not enabled, exit early.
		// EC linting runs after this block, so don't bail out when it's enabled.
		if len(chartPaths) == 0 && len(preflightPaths) == 0 && len(sbPaths) == 0 && !config.ReplLint.Linters.EmbeddedCluster.IsEnabled() {
			if showAutoDiscoveryMessages {
				fmt.Fprintf(r.Writer, "No lintable resources found in current directory.\n")
				r.Writer.Flush()
			}
			if r.OutputFormat == "json" {
				output.Summary = r.calculateOverallSummary(output)
				if err := print.LintResults(r.OutputFormat, r.Writer, output); err != nil {
					return errors.Wrap(err, "failed to print JSON output to stdout")
				}
			}
			return nil
		}
	}

	// Display tool versions if verbose mode is enabled
	if r.Verbose && r.OutputFormat == "table" {
		fmt.Fprintln(r.Writer, "Tool versions:")

		// Display already resolved versions
		fmt.Fprintf(r.Writer, "  Helm: %s\n", helmVersion)
		fmt.Fprintf(r.Writer, "  Preflight: %s\n", preflightVersion)
		fmt.Fprintf(r.Writer, "  Support Bundle: %s\n", supportBundleVersion)

		fmt.Fprintln(r.Writer)
		r.Writer.Flush()
	}

	// Extract all paths and metadata once (consolidates extraction logic across linters)
	extracted, err := extractAllPathsAndMetadata(ctx, config, r.Verbose, helmVersion, preflightVersion, supportBundleVersion)
	if err != nil {
		return errors.Wrap(err, "failed to extract paths and metadata")
	}

	// Validate chart-to-HelmChart mapping if charts are configured
	if len(config.Charts) > 0 {
		// Charts configured but no manifests - error early
		if len(config.Manifests) == 0 {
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

	// Lint Helm charts if enabled
	if config.ReplLint.Linters.Helm.IsEnabled() {
		if len(extracted.ChartPaths) == 0 {
			output.HelmResults = &HelmLintResults{Enabled: true, Charts: []ChartLintResult{}}
			if r.OutputFormat == "table" {
				fmt.Fprintf(r.Writer, "No Helm charts configured (skipping Helm linting)\n\n")
			}
		} else {
			helmResults, err := r.lintHelmCharts(ctx, extracted.ChartPaths, extracted.HelmVersion)
			if err != nil {
				return err
			}
			output.HelmResults = helmResults
		}
	} else {
		output.HelmResults = &HelmLintResults{Enabled: false, Charts: []ChartLintResult{}}
		if r.OutputFormat == "table" {
			fmt.Fprintf(r.Writer, "Helm linting is disabled in .replicated config\n\n")
		}
	}

	// Lint Preflight specs if enabled
	if config.ReplLint.Linters.Preflight.IsEnabled() {
		if len(extracted.Preflights) == 0 {
			output.PreflightResults = &PreflightLintResults{Enabled: true, Specs: []PreflightLintResult{}}
			if r.OutputFormat == "table" {
				fmt.Fprintf(r.Writer, "No preflight specs configured (skipping preflight linting)\n\n")
			}
		} else {
			preflightResults, err := r.lintPreflightSpecs(ctx, extracted.Preflights, extracted.HelmChartManifests, extracted.PreflightVersion)
			if err != nil {
				return err
			}
			output.PreflightResults = preflightResults
		}
	} else {
		output.PreflightResults = &PreflightLintResults{Enabled: false, Specs: []PreflightLintResult{}}
		if r.OutputFormat == "table" {
			fmt.Fprintf(r.Writer, "Preflight linting is disabled in .replicated config\n\n")
		}
	}

	// Lint Support Bundle specs if enabled
	if config.ReplLint.Linters.SupportBundle.IsEnabled() {
		sbResults, err := r.lintSupportBundleSpecs(ctx, extracted.SupportBundles, extracted.SBVersion)
		if err != nil {
			return err
		}
		output.SupportBundleResults = sbResults
	} else {
		output.SupportBundleResults = &SupportBundleLintResults{Enabled: false, Specs: []SupportBundleLintResult{}}
		if r.OutputFormat == "table" {
			fmt.Fprintf(r.Writer, "Support Bundle linting is disabled in .replicated config\n\n")
		}
	}

	// Lint Embedded Cluster manifests if enabled
	if config.ReplLint.Linters.EmbeddedCluster.IsEnabled() {
		// Expand manifest glob patterns to the actual YAML files to pass to the EC CLI
		manifestPatterns := config.Manifests
		if autoDiscoveryMode {
			manifestPatterns = []string{"./**"}
		}
		ecPaths, err := linters.ExpandManifestGlobs(manifestPatterns)
		if err != nil {
			return errors.Wrap(err, "expanding manifest globs for ec lint")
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
