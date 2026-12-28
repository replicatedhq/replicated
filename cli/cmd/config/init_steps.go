package config

import (
	"fmt"
	"strings"

	"github.com/replicatedhq/replicated/internal/project"

	"github.com/manifoldco/promptui"
	"github.com/pkg/errors"
)

func (r *Commands) configureApp(config *project.Config, selectedAppSlug string) error {
	// Use selected app from API if available, otherwise prompt
	if selectedAppSlug != "" {
		config.AppSlug = selectedAppSlug
	} else {
		// Prompt for app ID or slug
		appPrompt := promptui.Prompt{
			Label:   "App ID or App Slug (optional, check vendor.replicated.com)",
			Default: "",
		}
		appValue, err := r.RunPrompt(appPrompt)
		if err != nil {
			if err == promptui.ErrInterrupt {
				fmt.Fprintf(r.Writer, "\nCancelled\n")
				return promptui.ErrInterrupt
			}
			return errors.Wrap(err, "failed to read app value")
		}

		// Store in AppSlug by default since that's more commonly used
		// The API accepts both, and commands will resolve it
		if appValue != "" {
			config.AppSlug = appValue
		}
	}

	return nil
}
func (r *Commands) configureCharts(config *project.Config, detected *project.DetectedResources) error {
	// Prompt for charts
	if len(detected.Charts) > 0 {
		useDetectedCharts := promptui.Select{
			Label: fmt.Sprintf("Use detected Helm charts? (%d found)", len(detected.Charts)),
			Items: []string{"Yes", "No", "Let me specify custom paths"},
		}
		_, chartChoice, err := r.RunSelect(useDetectedCharts)
		if err != nil {
			if err == promptui.ErrInterrupt {
				fmt.Fprintf(r.Writer, "\nCancelled\n")
				return promptui.ErrInterrupt
			}
			return errors.Wrap(err, "failed to read chart choice")
		}

		switch chartChoice {
		case "Yes":
			for _, chartPath := range detected.Charts {
				// Convert to relative path with ./ prefix
				if !strings.HasPrefix(chartPath, ".") {
					chartPath = "./" + chartPath
				}
				config.Charts = append(config.Charts, project.ChartConfig{
					Path: chartPath,
				})
			}
		case "Let me specify custom paths":
			charts, err := r.promptForChartPaths()
			if err != nil {
				return err
			}
			config.Charts = charts
		}
	} else {
		addCharts := promptui.Select{
			Label: "Add Helm charts?",
			Items: []string{"Yes", "No"},
		}
		_, addChartsResult, err := r.RunSelect(addCharts)
		if err != nil {
			if err == promptui.ErrInterrupt {
				fmt.Fprintf(r.Writer, "\nCancelled\n")
				return promptui.ErrInterrupt
			}
			return errors.Wrap(err, "failed to read chart option")
		}

		if addChartsResult == "Yes" {
			charts, err := r.promptForChartPaths()
			if err != nil {
				return err
			}
			config.Charts = charts
		}
	}

	return nil
}
func (r *Commands) configureManifests(config *project.Config, detected *project.DetectedResources) error {
	// Prompt for manifests
	if len(detected.Manifests) > 0 {
		useDetectedManifests := promptui.Select{
			Label: fmt.Sprintf("Use detected manifest patterns? (%d found)", len(detected.Manifests)),
			Items: []string{"Yes", "No", "Let me specify custom patterns"},
		}
		_, manifestChoice, err := r.RunSelect(useDetectedManifests)
		if err != nil {
			if err == promptui.ErrInterrupt {
				fmt.Fprintf(r.Writer, "\nCancelled\n")
				return promptui.ErrInterrupt
			}
			return errors.Wrap(err, "failed to read manifest choice")
		}

		switch manifestChoice {
		case "Yes":
			config.Manifests = detected.Manifests
			// Add detected support bundles
			for _, sbPath := range detected.SupportBundles {
				if !strings.HasPrefix(sbPath, ".") {
					sbPath = "./" + sbPath
				}
				config.Manifests = append(config.Manifests, sbPath)
			}
		case "Let me specify custom patterns":
			manifests, err := r.promptForManifests()
			if err != nil {
				return err
			}
			config.Manifests = manifests
		}
	} else {
		// No manifest directories detected, but check for support bundles
		if len(detected.SupportBundles) > 0 {
			useSupportBundles := promptui.Select{
				Label: fmt.Sprintf("Add detected support bundle specs to manifests? (%d found)", len(detected.SupportBundles)),
				Items: []string{"Yes", "No"},
			}
			_, sbChoice, err := r.RunSelect(useSupportBundles)
			if err != nil {
				if err == promptui.ErrInterrupt {
					fmt.Fprintf(r.Writer, "\nCancelled\n")
					return promptui.ErrInterrupt
				}
				return errors.Wrap(err, "failed to read support bundle choice")
			}

			if sbChoice == "Yes" {
				for _, sbPath := range detected.SupportBundles {
					if !strings.HasPrefix(sbPath, ".") {
						sbPath = "./" + sbPath
					}
					config.Manifests = append(config.Manifests, sbPath)
				}
			}
		}

		// Ask if they want to add manifest files manually
		addManifests := promptui.Select{
			Label: "Do you want to add any Kubernetes manifest files?",
			Items: []string{"No", "Yes"},
		}
		_, manifestsResult, err := r.RunSelect(addManifests)
		if err != nil {
			if err == promptui.ErrInterrupt {
				fmt.Fprintf(r.Writer, "\nCancelled\n")
				return promptui.ErrInterrupt
			}
			return errors.Wrap(err, "failed to read manifest option")
		}

		if manifestsResult == "Yes" {
			manifests, err := r.promptForManifests()
			if err != nil {
				return err
			}
			config.Manifests = manifests
		}
	}

	return nil
}
func (r *Commands) configurePreflights(config *project.Config, detected *project.DetectedResources) error {
	// Prompt for preflights
	if len(detected.Preflights) > 0 {
		useDetectedPreflights := promptui.Select{
			Label: fmt.Sprintf("Use detected preflight specs? (%d found)", len(detected.Preflights)),
			Items: []string{"Yes", "No", "Let me specify custom paths"},
		}
		_, preflightChoice, err := r.RunSelect(useDetectedPreflights)
		if err != nil {
			if err == promptui.ErrInterrupt {
				fmt.Fprintf(r.Writer, "\nCancelled\n")
				return promptui.ErrInterrupt
			}
			return errors.Wrap(err, "failed to read preflight choice")
		}

		switch preflightChoice {
		case "Yes":
			// Prompt user to select chart for preflights (if charts are available)
			var selectedChartName, selectedChartVersion string
			if len(config.Charts) > 0 {
				chartName, chartVersion, err := r.promptForChart(config.Charts)
				if err != nil {
					return err
				}
				selectedChartName = chartName
				selectedChartVersion = chartVersion
			}

			// Add all detected preflights with the selected chart
			for _, preflightPath := range detected.Preflights {
				// Convert to relative path with ./ prefix
				if !strings.HasPrefix(preflightPath, ".") {
					preflightPath = "./" + preflightPath
				}

				preflight := project.PreflightConfig{
					Path:         preflightPath,
					ChartName:    selectedChartName,
					ChartVersion: selectedChartVersion,
				}

				config.Preflights = append(config.Preflights, preflight)
			}
		case "Let me specify custom paths":
			preflights, err := r.promptForPreflightPathsWithCharts(config.Charts, detected.ValuesFiles)
			if err != nil {
				return err
			}
			config.Preflights = preflights
		}
	} else {
		addPreflights := promptui.Select{
			Label: "Add preflight specs?",
			Items: []string{"No", "Yes"},
		}
		_, addPreflightsResult, err := r.RunSelect(addPreflights)
		if err != nil {
			if err == promptui.ErrInterrupt {
				fmt.Fprintf(r.Writer, "\nCancelled\n")
				return promptui.ErrInterrupt
			}
			return errors.Wrap(err, "failed to read preflight option")
		}

		if addPreflightsResult == "Yes" {
			preflights, err := r.promptForPreflightPathsWithCharts(config.Charts, detected.ValuesFiles)
			if err != nil {
				return err
			}
			config.Preflights = preflights
		}
	}

	return nil
}
func (r *Commands) configureLint(config *project.Config) error {
	// Prompt for linting configuration
	if len(config.Charts) > 0 || len(config.Preflights) > 0 {
		configureLinting := promptui.Select{
			Label: "Configure linting? (recommended)",
			Items: []string{"Yes", "No"},
		}
		_, lintingResult, err := r.RunSelect(configureLinting)
		if err != nil {
			if err == promptui.ErrInterrupt {
				fmt.Fprintf(r.Writer, "\nCancelled\n")
				return promptui.ErrInterrupt
			}
			return errors.Wrap(err, "failed to read linting option")
		}

		if lintingResult == "Yes" {
			lintConfig, err := r.promptForLintConfig(len(config.Charts) > 0, len(config.Preflights) > 0)
			if err != nil {
				return err
			}
			config.ReplLint = lintConfig
		}
	}

	return nil
}
