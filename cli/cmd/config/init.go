package config

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/replicatedhq/replicated/internal/project"
	"github.com/replicatedhq/replicated/internal/terminal"

	"github.com/manifoldco/promptui"
	"github.com/pkg/errors"
	"github.com/spf13/cobra"
)

func (r *Commands) InitInitCommand(parent *cobra.Command) *cobra.Command {

	var skipDetection bool

	cmd := &cobra.Command{
		Use:   "init",
		Short: "Initialize a .replicated config file for your project",
		Long: `Initialize a .replicated config file for your project.

This command will guide you through setting up a .replicated configuration file
by prompting for common settings like app ID, chart paths, and linting preferences.

It will also attempt to auto-detect Helm charts and preflight specs in your project.`,
		Example: `# Initialize with interactive prompts
replicated config init

# Initialize with auto-detected resources only (no prompts)
replicated config init --non-interactive

# Initialize without auto-detection
replicated config init --skip-detection`,
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			return r.initConfig(cmd, r.NonInteractive, skipDetection)
		},
	}

	cmd.Flags().BoolVar(&skipDetection, "skip-detection", false, "Skip auto-detection of resources")

	parent.AddCommand(cmd)
	return cmd
}

func (r *Commands) initConfig(cmd *cobra.Command, nonInteractive bool, skipDetection bool) error {
	// Check if we're in a non-interactive environment
	if !nonInteractive && terminal.IsNonInteractive(r.Stdin) {
		nonInteractive = true
		fmt.Fprintf(r.Writer, "Detected non-interactive environment, using defaults\n\n")
	}

	// Check if config already exists
	exists, existingPath, err := project.ConfigExists(".")
	if err != nil {
		return errors.Wrap(err, "checking for existing config")
	}

	if exists {
		if nonInteractive {
			return fmt.Errorf("config file already exists at %s.", existingPath)
		}

		// Ask if they want to overwrite
		prompt := promptui.Select{
			Label: fmt.Sprintf("Config file already exists at %s. What would you like to do?", existingPath),
			Items: []string{"Cancel", "Overwrite", "Edit/Merge"},
		}

		_, result, err := r.RunSelect(prompt)
		if err != nil {
			return errors.Wrap(err, "prompting for action")
		}

		if result == "Cancel" {
			fmt.Fprintf(r.Writer, "Cancelled\n")
			return nil
		}

		if result == "Edit/Merge" {
			fmt.Fprintf(r.Writer, "Merge functionality not yet implemented. Please edit %s manually.\n", existingPath)
			return nil
		}

		// If "Overwrite", continue with init
		fmt.Fprintf(r.Writer, "Overwriting existing config...\n\n")
	}

	// Create new config
	config := &project.Config{}

	// If API is available (profile flag used), offer to select from apps
	var selectedAppSlug string
	if r.API != nil && !nonInteractive {
		appSlug, err := r.promptForAppSelection(cmd.Context())
		if err != nil {
			// If error fetching apps, just continue without it
			if !strings.Contains(err.Error(), "cancelled") {
				fmt.Fprintf(r.Writer, "Note: Could not fetch apps from API (%v)\n\n", err)
			} else {
				return err
			}
		} else if appSlug != "" {
			selectedAppSlug = appSlug
		}
	}

	// Auto-detect resources unless skipped
	detected := &project.DetectedResources{}
	if !skipDetection {
		fmt.Fprintf(r.Writer, "Scanning project for resources...\n")
		detected, err = project.AutoDetectResources(".")
		if err != nil {
			return errors.Wrap(err, "auto-detecting resources")
		}

		if len(detected.Charts) > 0 {
			fmt.Fprintf(r.Writer, "  Found %d Helm chart(s):\n", len(detected.Charts))
			for _, chart := range detected.Charts {
				fmt.Fprintf(r.Writer, "    - %s\n", chart)
			}
		}
		if len(detected.Preflights) > 0 {
			fmt.Fprintf(r.Writer, "  Found %d preflight spec(s):\n", len(detected.Preflights))
			for _, preflight := range detected.Preflights {
				fmt.Fprintf(r.Writer, "    - %s\n", preflight)
			}
		}
		if len(detected.SupportBundles) > 0 {
			fmt.Fprintf(r.Writer, "  Found %d support bundle spec(s):\n", len(detected.SupportBundles))
			for _, sb := range detected.SupportBundles {
				fmt.Fprintf(r.Writer, "    - %s\n", sb)
			}
		}
		if len(detected.ValuesFiles) > 0 {
			fmt.Fprintf(r.Writer, "  Found %d values file(s):\n", len(detected.ValuesFiles))
			for _, vf := range detected.ValuesFiles {
				fmt.Fprintf(r.Writer, "    - %s\n", vf)
			}
		}
		if len(detected.Manifests) > 0 {
			fmt.Fprintf(r.Writer, "  Found %d manifest directory pattern(s)\n", len(detected.Manifests))
		}
		fmt.Fprintf(r.Writer, "\n")
	}

	if nonInteractive {
		applyDetected(config, detected)
	} else {
		steps := []func() error{
			func() error { return r.configureApp(config, selectedAppSlug) },
			func() error { return r.configureCharts(config, detected) },
			func() error { return r.configureManifests(config, detected) },
			func() error { return r.configurePreflights(config, detected) },
			func() error { return r.configureLint(config) },
		}
		for _, step := range steps {
			if err := step(); err != nil {
				if errors.Is(err, promptui.ErrInterrupt) {
					return nil
				}
				return err
			}
		}
	}
	project.NewConfigParser().ApplyDefaults(config)

	// Write config file
	configPath := filepath.Join(".", ".replicated")
	if err := project.WriteConfigFile(config, configPath); err != nil {
		return errors.Wrap(err, "writing config file")
	}
	return r.printSummary(config, configPath)
}
