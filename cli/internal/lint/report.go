package lint

import (
	"fmt"

	"github.com/replicatedhq/replicated/cli/print"
	"github.com/replicatedhq/replicated/pkg/imageextract"
)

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
