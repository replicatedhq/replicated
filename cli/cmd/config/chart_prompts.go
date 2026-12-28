package config

import (
	"fmt"

	"github.com/replicatedhq/replicated/internal/project"

	"github.com/manifoldco/promptui"
	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/internal/linters"
)

func (r *Commands) promptForChartPaths() ([]project.ChartConfig, error) {
	var charts []project.ChartConfig

	for {
		pathPrompt := promptui.Prompt{
			Label:   "Chart path (glob patterns supported, e.g., ./charts/*)",
			Default: "",
		}
		path, err := r.RunPrompt(pathPrompt)
		if err != nil {
			if err == promptui.ErrInterrupt {
				return nil, errors.New("cancelled")
			}
			return nil, errors.Wrap(err, "failed to read chart path")
		}
		if path == "" {
			break
		}

		chart := project.ChartConfig{Path: path}

		// Ask if they want to specify versions (optional)
		addVersions := promptui.Select{
			Label: "Specify chart/app versions? (optional)",
			Items: []string{"No", "Yes"},
		}
		_, addVersionsResult, err := r.RunSelect(addVersions)
		if err != nil {
			if err == promptui.ErrInterrupt {
				return nil, errors.New("cancelled")
			}
			return nil, errors.Wrap(err, "failed to read version option")
		}

		if addVersionsResult == "Yes" {
			chartVersionPrompt := promptui.Prompt{
				Label:   "Chart version (optional)",
				Default: "",
			}
			chart.ChartVersion, err = r.RunPrompt(chartVersionPrompt)
			if err != nil {
				if err == promptui.ErrInterrupt {
					return nil, errors.New("cancelled")
				}
				return nil, errors.Wrap(err, "failed to read chart version")
			}

			appVersionPrompt := promptui.Prompt{
				Label:   "App version (optional)",
				Default: "",
			}
			chart.AppVersion, err = r.RunPrompt(appVersionPrompt)
			if err != nil {
				if err == promptui.ErrInterrupt {
					return nil, errors.New("cancelled")
				}
				return nil, errors.Wrap(err, "failed to read app version")
			}
		}

		charts = append(charts, chart)

		addAnother := promptui.Select{
			Label: "Add another chart?",
			Items: []string{"No", "Yes"},
		}
		_, result, err := r.RunSelect(addAnother)
		if err != nil {
			if err == promptui.ErrInterrupt {
				return nil, errors.New("cancelled")
			}
			return nil, errors.Wrap(err, "failed to read add another option")
		}

		if result == "No" {
			break
		}
	}

	return charts, nil
}

// promptForChart prompts the user to select a chart for preflight configuration.
// Returns chart name and version to be stored in the config.
// Displays charts as "name:version (from path)" for clarity.
func (r *Commands) promptForChart(charts []project.ChartConfig) (string, string, error) {
	if len(charts) == 0 {
		return "", "", errors.New("no charts available to select from")
	}

	// Build chart selection list with metadata
	type chartOption struct {
		displayName string // For UI: "myapp:1.0.0 (from ./charts/myapp)"
		name        string // For config
		version     string // For config
		path        string // For context
	}

	var options []chartOption
	for _, chart := range charts {
		// Get chart metadata to extract name and version
		metadata, err := linters.GetChartMetadata(chart.Path)
		if err != nil {
			// Skip charts we can't read
			continue
		}
		options = append(options, chartOption{
			displayName: fmt.Sprintf("%s:%s (from %s)", metadata.Name, metadata.Version, chart.Path),
			name:        metadata.Name,
			version:     metadata.Version,
			path:        chart.Path,
		})
	}

	if len(options) == 0 {
		return "", "", errors.New("no valid charts found (could not read Chart.yaml from any chart)")
	}

	// Extract just display names for prompt
	displayNames := make([]string, len(options))
	for i, opt := range options {
		displayNames[i] = opt.displayName
	}

	prompt := promptui.Select{
		Label: "Select chart for preflight checks",
		Items: displayNames,
	}

	idx, _, err := r.RunSelect(prompt)
	if err != nil {
		if err == promptui.ErrInterrupt {
			return "", "", errors.New("cancelled")
		}
		return "", "", errors.Wrap(err, "failed to select chart")
	}

	selected := options[idx]
	return selected.name, selected.version, nil
}
