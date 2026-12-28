package project

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/replicatedhq/replicated/pkg/tools"

	"gopkg.in/yaml.v3"
)

// ConfigParser handles parsing of .replicated config files
type ConfigParser struct{}

// NewConfigParser creates a new config parser
func NewConfigParser() *ConfigParser {
	return &ConfigParser{}
}

// FindAndParseConfig searches for a .replicated config file starting from the given path
// and walking up the directory tree. If path is empty, starts from current directory.
// Returns the parsed config or a default config if not found.
func (p *ConfigParser) FindAndParseConfig(startPath string) (*Config, error) {
	if startPath == "" {
		var err error
		startPath, err = os.Getwd()
		if err != nil {
			return nil, fmt.Errorf("getting current directory: %w", err)
		}
	}

	// Make absolute
	absPath, err := filepath.Abs(startPath)
	if err != nil {
		return nil, fmt.Errorf("resolving absolute path: %w", err)
	}

	// If startPath is a file, parse it directly
	info, err := os.Stat(absPath)
	if err == nil && !info.IsDir() {
		config, err := p.ParseConfigFile(absPath)
		if err != nil {
			return nil, err
		}
		// Apply defaults for single-file case
		p.ApplyDefaults(config)
		return config, nil
	}

	// Collect all config files from current dir to root
	var configPaths []string
	currentDir := absPath

	for {
		// Try .replicated first, then .replicated.yaml
		candidates := []string{
			filepath.Join(currentDir, ".replicated"),
			filepath.Join(currentDir, ".replicated.yaml"),
		}

		for _, configPath := range candidates {
			if stat, err := os.Stat(configPath); err == nil {
				// Found config - make sure it's a file, not a directory
				if !stat.IsDir() {
					configPaths = append(configPaths, configPath)
					break // Only take first match per directory
				}
			}
		}

		// Move up one directory
		parentDir := filepath.Dir(currentDir)
		if parentDir == currentDir {
			// Reached root
			break
		}
		currentDir = parentDir
	}

	// No config files found - return default config for auto-discovery mode
	if len(configPaths) == 0 {
		defaultConfig := p.DefaultConfig()
		return defaultConfig, nil
	}

	// If only one config, parse it and apply defaults
	if len(configPaths) == 1 {
		config, err := p.ParseConfigFile(configPaths[0])
		if err != nil {
			return nil, err
		}
		// Apply defaults to single config
		p.ApplyDefaults(config)
		return config, nil
	}

	// Multiple configs found - parse and merge them
	// configPaths is ordered [child...parent], reverse to [parent...child]
	var configs []*Config
	for i := len(configPaths) - 1; i >= 0; i-- {
		config, err := p.ParseConfigFile(configPaths[i])
		if err != nil {
			return nil, fmt.Errorf("parsing %s: %w", configPaths[i], err)
		}
		configs = append(configs, config)
	}

	// Merge all configs (later configs override earlier)
	merged := p.mergeConfigs(configs)

	// Apply defaults to merged config
	p.ApplyDefaults(merged)

	// Deduplicate resources (charts, preflights, manifests)
	p.deduplicateResources(merged)

	return merged, nil
}

// ParseConfigFile parses a .replicated config file (supports YAML)
func (p *ConfigParser) ParseConfigFile(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading config file: %w", err)
	}

	config, err := p.ParseConfig(data)
	if err != nil {
		return nil, err
	}

	// Resolve all relative paths to absolute paths relative to the config file
	// This ensures paths work correctly regardless of where the command is invoked
	p.resolvePaths(config, path)

	return config, nil
}

// ParseConfig parses config data from YAML
// Does NOT apply defaults - caller should do that after merging
func (p *ConfigParser) ParseConfig(data []byte) (*Config, error) {
	var config Config

	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("parsing config as YAML: %w", err)
	}

	// Validate but don't apply defaults
	if err := p.validateConfig(&config); err != nil {
		return nil, fmt.Errorf("validating config: %w", err)
	}

	return &config, nil
}

// DefaultConfig returns a config with default values
func (p *ConfigParser) DefaultConfig() *Config {
	config := &Config{}
	p.ApplyDefaults(config)
	return config
}

// ApplyDefaults fills in default values for missing fields
func (p *ConfigParser) ApplyDefaults(config *Config) {
	// Initialize lint config if nil
	if config.ReplLint == nil {
		config.ReplLint = &ReplLintConfig{}
	}

	// Fill in default Disabled values for every linter. nil is a transient parse
	// state; after this block IsEnabled() never sees nil. This is the single
	// source of truth for which linters are on or off by default.
	if config.ReplLint.Linters.Helm.Disabled == nil {
		config.ReplLint.Linters.Helm.Disabled = boolPtr(false) // on by default
	}
	if config.ReplLint.Linters.Preflight.Disabled == nil {
		config.ReplLint.Linters.Preflight.Disabled = boolPtr(false) // on by default
	}
	if config.ReplLint.Linters.SupportBundle.Disabled == nil {
		config.ReplLint.Linters.SupportBundle.Disabled = boolPtr(false) // on by default
	}
	if config.ReplLint.Linters.EmbeddedCluster.Disabled == nil {
		config.ReplLint.Linters.EmbeddedCluster.Disabled = boolPtr(true) // off by default (opt-in)
	}
	if config.ReplLint.Linters.Kots.Disabled == nil {
		config.ReplLint.Linters.Kots.Disabled = boolPtr(true) // off by default (opt-in)
	}

	// Default version
	if config.ReplLint.Version == 0 {
		config.ReplLint.Version = 1
	}

	// Default tools map
	if config.ReplLint.Tools == nil {
		config.ReplLint.Tools = make(map[string]string)
	}

	// Apply "latest" for tool versions if not specified
	// The resolver will fetch the actual latest version from GitHub
	if _, exists := config.ReplLint.Tools[tools.ToolHelm]; !exists {
		config.ReplLint.Tools[tools.ToolHelm] = "latest"
	}
	if _, exists := config.ReplLint.Tools[tools.ToolPreflight]; !exists {
		config.ReplLint.Tools[tools.ToolPreflight] = "latest"
	}
	if _, exists := config.ReplLint.Tools[tools.ToolSupportBundle]; !exists {
		config.ReplLint.Tools[tools.ToolSupportBundle] = "latest"
	}
}

// GetToolVersions extracts the tool versions from a config
func GetToolVersions(config *Config) map[string]string {
	if config == nil || config.ReplLint == nil {
		return make(map[string]string)
	}

	// Return a copy to prevent modification
	versions := make(map[string]string, len(config.ReplLint.Tools))
	for k, v := range config.ReplLint.Tools {
		versions[k] = v
	}
	return versions
}

// resolvePaths resolves all relative paths in the config to absolute paths
// relative to the config file's directory. This ensures paths work correctly
// regardless of where the command is invoked.
func (p *ConfigParser) resolvePaths(config *Config, configFilePath string) {
	if config == nil {
		return
	}

	// Get the directory containing the config file
	configDir := filepath.Dir(configFilePath)

	// Resolve chart paths
	for i := range config.Charts {
		// Only resolve relative paths - leave absolute paths as-is
		if !filepath.IsAbs(config.Charts[i].Path) {
			config.Charts[i].Path = filepath.Join(configDir, config.Charts[i].Path)
		}
	}

	// Resolve preflight paths
	for i := range config.Preflights {
		// Resolve preflight path
		if config.Preflights[i].Path != "" && !filepath.IsAbs(config.Preflights[i].Path) {
			config.Preflights[i].Path = filepath.Join(configDir, config.Preflights[i].Path)
		}
		// Note: chartName and chartVersion are not paths - don't resolve them
	}

	// Resolve manifest paths (glob patterns)
	for i := range config.Manifests {
		// Manifests are glob patterns - resolve base directory but preserve pattern
		if !filepath.IsAbs(config.Manifests[i]) {
			config.Manifests[i] = filepath.Join(configDir, config.Manifests[i])
		}
	}
}

// boolPtr returns a pointer to a boolean value
// Helper for creating pointer booleans in config defaults
func boolPtr(b bool) *bool {
	return &b
}
