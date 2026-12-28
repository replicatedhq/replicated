package config

import (
	"context"
	"fmt"

	"github.com/replicatedhq/replicated/internal/project"

	"github.com/manifoldco/promptui"
	"github.com/pkg/errors"
)

func (r *Commands) promptForPreflightPathsWithCharts(charts []project.ChartConfig, detectedValuesFiles []string) ([]project.PreflightConfig, error) {
	var preflights []project.PreflightConfig
	var sharedChartName, sharedChartVersion string
	var checkedForChart bool

	for {
		pathPrompt := promptui.Prompt{
			Label:   "Preflight spec path (e.g., ./preflight.yaml)",
			Default: "",
		}
		path, err := r.RunPrompt(pathPrompt)
		if err != nil {
			if err == promptui.ErrInterrupt {
				return nil, errors.New("cancelled")
			}
			return nil, errors.Wrap(err, "failed to read preflight path")
		}
		if path == "" {
			break
		}

		preflight := project.PreflightConfig{Path: path}

		// If we haven't prompted for chart yet and charts are available, prompt now
		if !checkedForChart && len(charts) > 0 {
			chartName, chartVersion, err := r.promptForChart(charts)
			if err != nil {
				return nil, err
			}
			sharedChartName = chartName
			sharedChartVersion = chartVersion
			checkedForChart = true
		}

		// Apply shared chart selection
		preflight.ChartName = sharedChartName
		preflight.ChartVersion = sharedChartVersion

		preflights = append(preflights, preflight)

		addAnother := promptui.Select{
			Label: "Add another preflight spec?",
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

	return preflights, nil
}

func (r *Commands) promptForManifests() ([]string, error) {
	var manifests []string

	for {
		manifestPrompt := promptui.Prompt{
			Label:   "Manifest path (glob patterns supported, e.g., ./manifests/*.yaml)",
			Default: "",
		}
		path, err := r.RunPrompt(manifestPrompt)
		if err != nil {
			if err == promptui.ErrInterrupt {
				return nil, errors.New("cancelled")
			}
			return nil, errors.Wrap(err, "failed to read manifest path")
		}
		if path == "" {
			break
		}

		manifests = append(manifests, path)

		addAnother := promptui.Select{
			Label: "Add another manifest pattern?",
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

	return manifests, nil
}

func (r *Commands) promptForLintConfig(hasCharts, hasPreflights bool) (*project.ReplLintConfig, error) {
	config := &project.ReplLintConfig{
		Version: 1,
		Linters: project.LintersConfig{},
		Tools:   make(map[string]string),
	}

	// Prompt for relevant linters based on what resources are configured
	if hasCharts {
		enableHelm := promptui.Select{
			Label: "Enable Helm linting?",
			Items: []string{"Yes", "No"},
		}
		_, result, err := r.RunSelect(enableHelm)
		if err != nil {
			if err == promptui.ErrInterrupt {
				return nil, errors.New("cancelled")
			}
			return nil, errors.Wrap(err, "failed to read helm linting option")
		}

		disabled := result == "No"
		config.Linters.Helm.Disabled = &disabled
	}

	if hasPreflights {
		enablePreflight := promptui.Select{
			Label: "Enable preflight linting?",
			Items: []string{"Yes", "No"},
		}
		_, result, err := r.RunSelect(enablePreflight)
		if err != nil {
			if err == promptui.ErrInterrupt {
				return nil, errors.New("cancelled")
			}
			return nil, errors.Wrap(err, "failed to read preflight linting option")
		}

		disabled := result == "No"
		config.Linters.Preflight.Disabled = &disabled
	}

	// Support bundle linting (common for troubleshooting)
	enableSupportBundle := promptui.Select{
		Label: "Enable support bundle linting?",
		Items: []string{"Yes", "No"},
	}
	_, sbResult, err := r.RunSelect(enableSupportBundle)
	if err != nil {
		if err == promptui.ErrInterrupt {
			return nil, errors.New("cancelled")
		}
		return nil, errors.Wrap(err, "failed to read support bundle linting option")
	}

	sbDisabled := sbResult == "No"
	config.Linters.SupportBundle.Disabled = &sbDisabled

	return config, nil
}

func (r *Commands) promptForAppSelection(ctx context.Context) (string, error) {
	// Fetch apps from API
	fmt.Fprintf(r.Writer, "Fetching apps from your account...\n")
	r.Writer.Flush()

	kotsApps, err := r.API.ListApps(ctx, false)
	if err != nil {
		return "", errors.Wrap(err, "failed to list apps")
	}

	if len(kotsApps) == 0 {
		fmt.Fprintf(r.Writer, "No apps found in your account.\n\n")
		return "", nil
	}

	// Build list of app display names
	type appChoice struct {
		label string
		slug  string
	}

	choices := []appChoice{}
	choices = append(choices, appChoice{label: "Skip (enter manually)", slug: ""})

	for _, app := range kotsApps {
		label := fmt.Sprintf("%s (%s)", app.App.Name, app.App.Slug)
		choices = append(choices, appChoice{label: label, slug: app.App.Slug})
	}

	// Create list of labels for promptui
	labels := make([]string, len(choices))
	for i, choice := range choices {
		labels[i] = choice.label
	}

	prompt := promptui.Select{
		Label: "Select an app",
		Items: labels,
		Size:  10,
	}

	idx, _, err := r.RunSelect(prompt)
	if err != nil {
		if err == promptui.ErrInterrupt {
			return "", errors.New("cancelled")
		}
		return "", errors.Wrap(err, "failed to select app")
	}

	fmt.Fprintf(r.Writer, "\n")
	return choices[idx].slug, nil
}
