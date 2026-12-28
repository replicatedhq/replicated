package lint

import (
	"bytes"
	"context"
	"fmt"
	"sync"
	"text/tabwriter"

	"github.com/replicatedhq/replicated/internal/project"
)

// One worker per independent tool. Each owns one result field and a private
// output buffer. Flush in presentation order regardless of completion order.
func (r *Options) runChecks(ctx context.Context, config *project.Config, extracted *ExtractedPaths, output *JSONLintOutput) error {
	jobs := []func(*Options) error{
		func(r *Options) error {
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

			return nil
		}, func(r *Options) error {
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

			return nil
		}, func(r *Options) error {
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

			return nil
		},
	}
	var wg sync.WaitGroup
	buffers := make([]bytes.Buffer, len(jobs))
	errs := make([]error, len(jobs))
	for i, job := range jobs {
		wg.Go(func() {
			local := *r
			local.Writer = tabwriter.NewWriter(&buffers[i], 0, 8, 4, ' ', 0)
			errs[i] = job(&local)
			if err := local.Writer.Flush(); errs[i] == nil {
				errs[i] = err
			}
		})
	}
	wg.Wait()
	for i, err := range errs {
		if _, writeErr := buffers[i].WriteTo(r.Writer); writeErr != nil {
			return writeErr
		}
		if err != nil {
			return err
		}
	}
	return r.Writer.Flush()
}
