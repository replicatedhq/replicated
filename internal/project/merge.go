package project

// mergeConfigs merges multiple configs with later configs taking precedence
// Configs are ordered [parent, child, grandchild] - child overrides parent
//
// Merge strategy:
// - Scalar fields (override): appId, appSlug, releaseLabel - child wins
// - Channel arrays (override): promoteToChannelIds, promoteToChannelNames - child replaces if non-empty
// - Resource arrays (append): charts, preflights, manifests - accumulate from all configs
// - ReplLint section (override): child settings override parent
func (p *ConfigParser) mergeConfigs(configs []*Config) *Config {
	if len(configs) == 0 {
		return p.DefaultConfig()
	}

	if len(configs) == 1 {
		return configs[0]
	}

	// Start with first config (most parent)
	merged := configs[0]

	// Merge in each subsequent config (moving toward child)
	for i := 1; i < len(configs); i++ {
		child := configs[i]

		// Scalar fields: child overrides parent (if non-empty)
		if child.AppId != "" {
			merged.AppId = child.AppId
		}
		if child.AppSlug != "" {
			merged.AppSlug = child.AppSlug
		}
		if child.ReleaseLabel != "" {
			merged.ReleaseLabel = child.ReleaseLabel
		}

		// Channel arrays: child completely replaces parent (if non-empty)
		// This is an override, not an append, because promotion targets are a decision
		if len(child.PromoteToChannelIds) > 0 {
			merged.PromoteToChannelIds = child.PromoteToChannelIds
		}
		if len(child.PromoteToChannelNames) > 0 {
			merged.PromoteToChannelNames = child.PromoteToChannelNames
		}

		// Resource arrays: append child to parent
		// This allows monorepo configs to accumulate resources from all levels
		merged.Charts = append(merged.Charts, child.Charts...)
		merged.Preflights = append(merged.Preflights, child.Preflights...)
		merged.Manifests = append(merged.Manifests, child.Manifests...)

		// Merge ReplLint section
		if child.ReplLint != nil {
			if merged.ReplLint == nil {
				merged.ReplLint = child.ReplLint
			} else {
				// Merge version (override if non-zero)
				if child.ReplLint.Version != 0 {
					merged.ReplLint.Version = child.ReplLint.Version
				}

				// Merge linters (only override fields explicitly set in child)
				merged.ReplLint.Linters.Helm = mergeLinterConfig(merged.ReplLint.Linters.Helm, child.ReplLint.Linters.Helm)
				merged.ReplLint.Linters.Preflight = mergeLinterConfig(merged.ReplLint.Linters.Preflight, child.ReplLint.Linters.Preflight)
				merged.ReplLint.Linters.SupportBundle = mergeLinterConfig(merged.ReplLint.Linters.SupportBundle, child.ReplLint.Linters.SupportBundle)
				merged.ReplLint.Linters.EmbeddedCluster = mergeECLinterConfig(merged.ReplLint.Linters.EmbeddedCluster, child.ReplLint.Linters.EmbeddedCluster)
				merged.ReplLint.Linters.Kots = mergeLinterConfig(merged.ReplLint.Linters.Kots, child.ReplLint.Linters.Kots)

				// Merge tools map (child versions override parent)
				if child.ReplLint.Tools != nil {
					if merged.ReplLint.Tools == nil {
						merged.ReplLint.Tools = make(map[string]string)
					}
					for toolName, version := range child.ReplLint.Tools {
						merged.ReplLint.Tools[toolName] = version
					}
				}
			}
		}
	}

	return merged
}

// mergeLinterConfig merges two linter configs
// Only overrides parent fields if child explicitly sets them (non-nil)
func mergeLinterConfig(parent, child LinterConfig) LinterConfig {
	result := parent

	// Override disabled if child explicitly sets it
	if child.Disabled != nil {
		result.Disabled = child.Disabled
	}

	return result
}

func mergeECLinterConfig(parent, child ECLinterConfig) ECLinterConfig {
	result := parent
	result.LinterConfig = mergeLinterConfig(parent.LinterConfig, child.LinterConfig)

	if len(child.DisableChecks) > 0 {
		result.DisableChecks = child.DisableChecks
	}
	if child.BinaryPath != "" {
		result.BinaryPath = child.BinaryPath
	}

	return result
}

// deduplicateResources removes duplicate entries from resource arrays
// Deduplication is based on absolute paths (which have already been resolved)
func (p *ConfigParser) deduplicateResources(config *Config) {
	if config == nil {
		return
	}

	// Deduplicate charts by path
	if len(config.Charts) > 0 {
		seen := make(map[string]bool)
		unique := make([]ChartConfig, 0, len(config.Charts))
		for _, chart := range config.Charts {
			if !seen[chart.Path] {
				seen[chart.Path] = true
				unique = append(unique, chart)
			}
		}
		config.Charts = unique
	}

	// Deduplicate preflights by path
	if len(config.Preflights) > 0 {
		seen := make(map[string]bool)
		unique := make([]PreflightConfig, 0, len(config.Preflights))
		for _, preflight := range config.Preflights {
			if !seen[preflight.Path] {
				seen[preflight.Path] = true
				unique = append(unique, preflight)
			}
		}
		config.Preflights = unique
	}

	// Deduplicate manifests (they are just strings)
	if len(config.Manifests) > 0 {
		seen := make(map[string]bool)
		unique := make([]string, 0, len(config.Manifests))
		for _, manifest := range config.Manifests {
			if !seen[manifest] {
				seen[manifest] = true
				unique = append(unique, manifest)
			}
		}
		config.Manifests = unique
	}
}
