package cmd

import (
	"context"
	"fmt"
	"time"

	"github.com/replicatedhq/replicated/cli/internal/cmdutil"
	artifacts "github.com/replicatedhq/replicated/cli/internal/release"
	"github.com/replicatedhq/replicated/cli/print"
	"github.com/replicatedhq/replicated/internal/linters"
	"github.com/replicatedhq/replicated/internal/project"
	"github.com/spf13/cobra"
)

type diagnostic struct {
	Check  string `json:"check"`
	Status string `json:"status"`
	Detail string `json:"detail"`
}

func (r *Commands) doctor() *cobra.Command {
	var offline bool
	var registry, image string
	c := &cobra.Command{
		Use:          "doctor",
		Short:        "Check project inputs, authentication and API access",
		Example:      "replicated doctor\nreplicated doctor --offline\nreplicated doctor --registry registry.example.com --image team/app:latest",
		Args:         cobra.NoArgs,
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, _ []string) error {
			checks := projectChecks()
			if !offline {
				ctx, cancel := context.WithTimeout(cmd.Context(), 10*time.Second)
				defer cancel()
				checks = append(checks, r.onlineChecks(ctx, registry, image)...)
			}
			failed := false
			for _, check := range checks {
				if check.Status == "FAIL" {
					failed = true
				}
				if r.OutputFormat != "json" {
					fmt.Fprintf(r.Writer, "%s\t%s\t%s\n", check.Status, check.Check, check.Detail)
				}
			}
			if r.OutputFormat == "json" {
				if err := print.JSON(r.Stdout, checks); err != nil {
					return err
				}
			} else if err := r.Writer.Flush(); err != nil {
				return err
			}
			if failed {
				return cmdutil.NewExitError(1, fmt.Errorf("one or more checks failed"))
			}
			return nil
		},
	}
	c.Flags().BoolVar(&offline, "offline", false, "Only check local project inputs")
	c.Flags().StringVar(&registry, "registry", "", "Registry endpoint to test")
	c.Flags().StringVar(&image, "image", "", "Image to test pulling with --registry")
	c.MarkFlagsRequiredTogether("registry", "image")
	c.MarkFlagsMutuallyExclusive("offline", "registry")
	cmdutil.Require(c, cmdutil.WithCache)
	return c
}
func projectChecks() []diagnostic {
	cfg, err := project.NewConfigParser().FindAndParseConfig(".")
	if err != nil {
		return []diagnostic{{"Project", "FAIL", "Cannot read .replicated. Check its YAML and configuration fields."}}
	}
	if len(cfg.Charts) == 0 && len(cfg.Manifests) == 0 {
		return []diagnostic{{"Project", "SKIP", "No configured release inputs. Run replicated config init."}}
	}
	checks := []diagnostic{{"Project", "OK", "Configuration parsed"}}
	for _, chart := range cfg.Charts {
		paths, err := linters.DiscoverChartPaths(chart.Path)
		if err != nil || len(paths) == 0 {
			checks = append(checks, diagnostic{"Chart", "FAIL", "Check Chart.yaml and path " + chart.Path})
			continue
		}
		checks = append(checks, diagnostic{"Chart", "OK", fmt.Sprintf("%d found", len(paths))})
	}
	for _, pattern := range cfg.Manifests {
		paths, err := artifacts.CollectManifests([]string{pattern})
		if err != nil || len(paths) == 0 {
			checks = append(checks, diagnostic{"Manifests", "FAIL", "Check pattern " + pattern})
			continue
		}
		checks = append(checks, diagnostic{"Manifests", "OK", fmt.Sprintf("%d files matched", len(paths))})
	}
	return checks
}
func (r *Commands) onlineChecks(ctx context.Context, registry, image string) []diagnostic {
	if err := r.setupAPI(); err != nil {
		return []diagnostic{{"Credentials", "FAIL", "Check --profile or run replicated login."}}
	}
	if _, err := r.API.GetFeatures(ctx); err != nil {
		return []diagnostic{{"API", "FAIL", "Check API reachability and credentials. Run replicated login to refresh."}}
	}
	checks := []diagnostic{{"API", "OK", "Authenticated request succeeded"}}
	selector := r.ResolveAppSlugOrID(r.AppSelector)
	if selector == "" {
		checks = append(checks, diagnostic{"Application", "SKIP", "Use --app or set REPLICATED_APP."})
	} else if app, err := r.API.GetApp(ctx, selector, true); err != nil {
		checks = append(checks, diagnostic{"Application", "FAIL", "Check the selected app with replicated app list."})
	} else {
		checks = append(checks, diagnostic{"Application", "OK", app.Slug})
	}
	if registry != "" {
		status, err := r.API.TestKOTSRegistry(ctx, registry, image)
		if err != nil || status != 200 {
			checks = append(checks, diagnostic{"Registry", "FAIL", "Check the image name and registry pull credentials."})
		} else {
			checks = append(checks, diagnostic{"Registry", "OK", "Image access verified"})
		}
	}
	return checks
}
