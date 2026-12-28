package cmdutil

import (
	"os"

	"github.com/replicatedhq/replicated/internal/project"
)

func resolveAppFromConfig() string {
	parser := project.NewConfigParser()
	config, err := parser.FindAndParseConfig(".")
	if err != nil {
		return ""
	}
	if config.AppSlug != "" {
		return config.AppSlug
	}
	return config.AppId
}

// resolveAppSlugOrID returns the app slug or ID to use, following the precedence:
// 1. Explicit --app flag value
// 2. REPLICATED_APP environment variable
// 3. .replicated file in cwd (or parent directories)
// 4. Cached default app
func (r *Application) ResolveAppSlugOrID(flagValue string) string {
	value, _ := r.AppSetting(flagValue)
	return value
}
func (r *Application) AppSetting(flagValue string) (string, string) {
	if flagValue != "" {
		return flagValue, "--app"
	}

	if v := os.Getenv("REPLICATED_APP"); v != "" {
		return v, "REPLICATED_APP"
	}

	if v := resolveAppFromConfig(); v != "" {
		return v, ".replicated"
	}

	if r.Cache != nil && r.Cache.DefaultApp != "" {
		return r.Cache.DefaultApp, "cached default"
	}

	return "", "unset"
}
