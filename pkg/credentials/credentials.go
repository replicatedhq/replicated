package credentials

import (
	"encoding/json"
	"errors"
	"os"
	"path"
	"path/filepath"

	"github.com/adrg/xdg"
	"github.com/replicatedhq/replicated/pkg/cmxmetadata"
	"github.com/replicatedhq/replicated/pkg/credentials/types"
)

var (
	ErrCredentialsNotFound = errors.New("credentials not found")
	ErrProfileNotFound     = errors.New("profile not found")
)

func SetCurrentCredentials(token string) error {
	configFileCredentials := &types.Credentials{
		APIToken: token,
	}

	b, err := json.Marshal(configFileCredentials)
	if err != nil {
		return err
	}

	configFile := configFilePath()
	if err := os.MkdirAll(path.Dir(configFile), 0755); err != nil {
		return err
	}

	if err := os.WriteFile(configFile, b, 0600); err != nil {
		return err
	}

	return nil
}

func RemoveCurrentCredentials() error {
	configFile := configFilePath()
	if err := os.Remove(configFile); err != nil {
		return err
	}
	return nil
}

func GetCurrentCredentials() (*types.Credentials, error) {
	return GetCredentialsWithProfile("")
}

// GetCredentialsWithProfile retrieves credentials with the following priority:
// 1. Environment variables (REPLICATED_API_TOKEN)
// 2. Named profile (if profileName is provided)
// 3. Default profile from config file (if profileName is empty)
// 4. Legacy single token from config file (backward compatibility)
// 5. CMX VM metadata service (automatic OIDC auth inside Firecracker VMs)
func GetCredentialsWithProfile(profileName string) (*types.Credentials, error) {
	local, err := ResolveLocal(profileName)
	if err != nil {
		return nil, err
	}
	if local.Credentials.APIToken != "" {
		return &local.Credentials, nil
	}
	return MachineCredentials()
}

// MachineCredentials is the last resort for authenticated commands. Local
// inspection must never probe the VM metadata service.
func MachineCredentials() (*types.Credentials, error) {
	// Priority 5: CMX VM metadata service (automatic OIDC auth inside Firecracker VMs).
	// This is last so that any explicitly configured token always takes precedence,
	// making it easy to override the VM identity during development or testing.
	vmMeta, err := cmxmetadata.GetVMMetadata()
	if err == nil {
		token, err := cmxmetadata.GetAccessToken(vmMeta)
		if err == nil {
			return &types.Credentials{APIToken: token, IsCMX: true, APIOrigin: vmMeta.APIURL}, nil
		}
	}

	return nil, ErrCredentialsNotFound
}

// Local resolves credentials and associated origins from a single config read.
type Local struct {
	Credentials types.Credentials `json:"-"`
	Profile     string
	Origins     OriginConfig
}

func ResolveLocal(name string) (Local, error) {
	if token := os.Getenv("REPLICATED_API_TOKEN"); token != "" {
		return Local{Credentials: types.Credentials{APIToken: token, IsEnv: true}}, nil
	}
	c, err := readConfigFile()
	if err != nil {
		return Local{}, err
	}
	if name == "" {
		name = c.DefaultProfile
	}
	if profile, ok := c.Profiles[name]; name != "" && ok {
		if profile.APIToken == "" {
			return Local{}, errors.New("profile has no API token")
		}
		return Local{Profile: name, Credentials: types.Credentials{APIToken: profile.APIToken, IsProfile: true}, Origins: ResolveOrigins(profile)}, nil
	}
	return Local{Credentials: types.Credentials{APIToken: c.Token, IsConfigFile: c.Token != ""}}, nil
}

// GetProfileOrigins returns the API and registry origins for a given profile
// Returns empty strings if profile doesn't exist or doesn't specify origins
func GetProfileOrigins(profileName string) (apiOrigin, registryOrigin string, err error) {
	if profileName == "" {
		return "", "", nil
	}

	profile, err := GetProfile(profileName)
	if err != nil {
		return "", "", err
	}

	return profile.APIOrigin, profile.RegistryOrigin, nil
}

// Profile management functions

// readConfigFile reads the config file and returns the parsed ConfigFile struct
func readConfigFile() (*types.ConfigFile, error) {
	configFile := configFilePath()
	if _, err := os.Stat(configFile); err != nil {
		if os.IsNotExist(err) {
			// Return empty config if file doesn't exist
			return &types.ConfigFile{
				Profiles: make(map[string]types.Profile),
			}, nil
		}
		return nil, err
	}

	b, err := os.ReadFile(configFile)
	if err != nil {
		return nil, err
	}

	var config types.ConfigFile
	if err := json.Unmarshal(b, &config); err != nil {
		// Try legacy format (just a Credentials struct)
		var legacyCreds types.Credentials
		if legacyErr := json.Unmarshal(b, &legacyCreds); legacyErr == nil && legacyCreds.APIToken != "" {
			// Convert legacy format to new format
			return &types.ConfigFile{
				Token:    legacyCreds.APIToken,
				Profiles: make(map[string]types.Profile),
			}, nil
		}
		return nil, err
	}

	// Initialize profiles map if nil
	if config.Profiles == nil {
		config.Profiles = make(map[string]types.Profile)
	}

	return &config, nil
}

// writeConfigFile writes the ConfigFile struct to the config file
func writeConfigFile(config *types.ConfigFile) error {
	b, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return err
	}

	configFile := configFilePath()
	if err := os.MkdirAll(path.Dir(configFile), 0755); err != nil {
		return err
	}

	if err := os.WriteFile(configFile, b, 0600); err != nil {
		return err
	}

	return nil
}

// AddProfile adds or updates a profile in the config file
func AddProfile(name string, profile types.Profile) error {
	if name == "" {
		return errors.New("profile name cannot be empty")
	}

	config, err := readConfigFile()
	if err != nil {
		return err
	}

	config.Profiles[name] = profile

	// Set as default if it's the first profile
	if config.DefaultProfile == "" {
		config.DefaultProfile = name
	}

	return writeConfigFile(config)
}

// RemoveProfile removes a profile from the config file
func RemoveProfile(name string) error {
	config, err := readConfigFile()
	if err != nil {
		return err
	}

	if _, exists := config.Profiles[name]; !exists {
		return ErrProfileNotFound
	}

	delete(config.Profiles, name)

	// Clear default if it was the removed profile
	if config.DefaultProfile == name {
		config.DefaultProfile = ""
		// Set to first available profile if any exist
		for profileName := range config.Profiles {
			config.DefaultProfile = profileName
			break
		}
	}

	return writeConfigFile(config)
}

// GetProfile retrieves a specific profile by name
func GetProfile(name string) (*types.Profile, error) {
	config, err := readConfigFile()
	if err != nil {
		return nil, err
	}

	profile, exists := config.Profiles[name]
	if !exists {
		return nil, ErrProfileNotFound
	}

	return &profile, nil
}

// ListProfiles returns all profiles and the default profile name
func ListProfiles() (map[string]types.Profile, string, error) {
	config, err := readConfigFile()
	if err != nil {
		return nil, "", err
	}

	return config.Profiles, config.DefaultProfile, nil
}

// SetDefaultProfile sets the default profile
func SetDefaultProfile(name string) error {
	config, err := readConfigFile()
	if err != nil {
		return err
	}

	if _, exists := config.Profiles[name]; !exists {
		return ErrProfileNotFound
	}

	config.DefaultProfile = name
	return writeConfigFile(config)
}

// GetDefaultProfile returns the name of the default profile
func GetDefaultProfile() (string, error) {
	config, err := readConfigFile()
	if err != nil {
		return "", err
	}

	return config.DefaultProfile, nil
}

// configFilePath returns the path to the config file.
// It follows the XDG Base Directory specification with backward compatibility:
// 1. If the legacy config file (~/.replicated/config.yaml) exists, use it
// 2. Otherwise, use the XDG-compliant path (e.g., ~/.config/replicated/config.yaml on Linux)
func configFilePath() string {
	// Check for legacy config file first (backward compatibility)
	legacyPath := filepath.Join(homeDir(), ".replicated", "config.yaml")
	if _, err := os.Stat(legacyPath); err == nil {
		return legacyPath
	}

	// Use XDG-compliant path for new installations
	return filepath.Join(xdg.ConfigHome, "replicated", "config.yaml")
}

func homeDir() string {
	if h := os.Getenv("HOME"); h != "" {
		return h
	}
	return os.Getenv("USERPROFILE")
}
