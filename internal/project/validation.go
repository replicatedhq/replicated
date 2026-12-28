package project

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/bmatcuk/doublestar/v4"
)

// validateConfig validates the config structure
func (p *ConfigParser) validateConfig(config *Config) error {
	// Validate chart paths
	for i, chart := range config.Charts {
		if chart.Path == "" {
			return fmt.Errorf("chart[%d]: path is required", i)
		}
	}

	// Validate preflight paths
	for i, preflight := range config.Preflights {
		if preflight.Path == "" {
			return fmt.Errorf("preflight[%d]: path is required", i)
		}

		// chartName and chartVersion are optional, but must be provided together
		if preflight.ChartName != "" && preflight.ChartVersion == "" {
			return fmt.Errorf("preflight[%d]: chartVersion is required when chartName is specified", i)
		}
		if preflight.ChartVersion != "" && preflight.ChartName == "" {
			return fmt.Errorf("preflight[%d]: chartName is required when chartVersion is specified", i)
		}
	}

	// Validate manifest paths (array can be empty, but elements cannot be empty strings)
	for i, manifest := range config.Manifests {
		if manifest == "" {
			return fmt.Errorf("manifest[%d]: path cannot be empty string", i)
		}
	}

	// Validate glob patterns in all paths
	if err := p.validateGlobPatterns(config); err != nil {
		return err
	}

	// Skip validation if no lint config
	if config.ReplLint == nil {
		return nil
	}

	// Validate version (0 is allowed, will be defaulted to 1)
	if config.ReplLint.Version < 0 {
		return fmt.Errorf("invalid version %d: must be >= 0", config.ReplLint.Version)
	}

	// Validate tool versions (semantic versioning or "latest")
	for toolName, version := range config.ReplLint.Tools {
		// Allow "latest" as a special case
		if version != "latest" && !isValidSemver(version) {
			return fmt.Errorf("invalid version %q for tool %q: must be semantic version (e.g., 1.2.3) or 'latest'", version, toolName)
		}
	}

	return nil
}

// validateGlobPatterns validates all glob patterns in the config for correct syntax.
// This provides early validation before attempting to expand patterns during linting.
func (p *ConfigParser) validateGlobPatterns(config *Config) error {
	// Validate chart paths
	for i, chart := range config.Charts {
		if containsGlob(chart.Path) {
			if !doublestar.ValidatePattern(chart.Path) {
				return fmt.Errorf("invalid glob pattern in charts[%d].path %q: invalid glob syntax", i, chart.Path)
			}
		}
	}

	// Validate preflight paths
	for i, preflight := range config.Preflights {
		if containsGlob(preflight.Path) {
			if !doublestar.ValidatePattern(preflight.Path) {
				return fmt.Errorf("invalid glob pattern in preflights[%d].path %q: invalid glob syntax", i, preflight.Path)
			}
		}
	}

	// Validate manifest patterns
	for i, manifest := range config.Manifests {
		if containsGlob(manifest) {
			if !doublestar.ValidatePattern(manifest) {
				return fmt.Errorf("invalid glob pattern in manifests[%d] %q: invalid glob syntax", i, manifest)
			}
		}
	}

	return nil
}

// containsGlob checks if a path contains glob wildcards (* ? [ {)
func containsGlob(path string) bool {
	return strings.ContainsAny(path, "*?[{")
}

// isValidSemver checks if a version string is valid semantic versioning
// Accepts formats like: 1.2.3, v1.2.3, 1.2.3-beta, 1.2.3+build
func isValidSemver(version string) bool {
	// Remove leading 'v' if present
	version = strings.TrimPrefix(version, "v")

	// Basic semver regex pattern
	// Matches: major.minor.patch with optional pre-release and build metadata
	semverPattern := `^(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)(?:-((?:0|[1-9]\d*|\d*[a-zA-Z-][0-9a-zA-Z-]*)(?:\.(?:0|[1-9]\d*|\d*[a-zA-Z-][0-9a-zA-Z-]*))*))?(?:\+([0-9a-zA-Z-]+(?:\.[0-9a-zA-Z-]+)*))?$`

	matched, _ := regexp.MatchString(semverPattern, version)
	return matched
}
