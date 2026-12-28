package cmd

import (
	"fmt"
	"net/url"
	"os"
	"strings"

	"github.com/replicatedhq/replicated/cli/internal/cmdutil"
	"github.com/replicatedhq/replicated/cli/print"
	"github.com/replicatedhq/replicated/pkg/credentials"
	"github.com/spf13/cobra"
)

type settings struct {
	token, profile            string
	origin, registry, linter  string
	tokenSource, originSource string
}

func (r *Commands) localSettings() (settings, error) {
	s := settings{origin: r.PlatformOrigin, registry: r.RegistryOrigin, linter: r.LinterOrigin, originSource: "default", tokenSource: "unset"}
	if os.Getenv("REPLICATED_API_ORIGIN") != "" {
		s.originSource = "REPLICATED_API_ORIGIN"
	}
	if r.Token != "" {
		s.token = r.Token
		s.tokenSource = "--token"
		return s, nil
	}
	local, err := credentials.ResolveLocal(r.Profile)
	if err != nil {
		return settings{}, err
	}
	s.token = local.Credentials.APIToken
	switch {
	case local.Credentials.IsEnv:
		s.tokenSource = "REPLICATED_API_TOKEN"
	case local.Credentials.IsProfile:
		s.profile = local.Profile
		s.origin = strings.TrimRight(local.Origins.VendorAPI, "/")
		s.registry = strings.TrimRight(local.Origins.Registry, "/")
		s.linter = local.Origins.Linter
		s.originSource = "profile"
		s.tokenSource = "profile"
	case local.Credentials.IsConfigFile:
		s.tokenSource = "login"
	}
	return s, nil
}

func safeOrigin(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return "(invalid origin)"
	}
	return u.Scheme + "://" + u.Host + u.EscapedPath()
}

type settingRow struct {
	Name   string `json:"name"`
	Value  string `json:"value"`
	Source string `json:"source,omitempty"`
}

func (r *Commands) addInspection(parent *cobra.Command) {
	for _, name := range []string{"get", "explain"} {
		c := &cobra.Command{
			Use:     name,
			Args:    cobra.NoArgs,
			Short:   "Show local settings with secrets masked",
			Long:    "Show locally resolved settings without contacting the API or VM metadata service.",
			Example: "replicated config " + name + " --output json",
			RunE:    func(cmd *cobra.Command, _ []string) error { return r.inspectConfig(cmd, name == "explain") },
		}
		if name == "get" {
			c.Aliases = []string{"show"}
		}
		if name == "explain" {
			c.Short = "Explain which flags, environment or files supplied local settings"
		}
		cmdutil.Require(c, cmdutil.WithCache)
		parent.AddCommand(c)
	}
}
func (r *Commands) inspectConfig(cmd *cobra.Command, explain bool) error {
	s, err := r.localSettings()
	if err != nil {
		return err
	}
	app, src := r.AppSetting(r.AppSelector)
	token := "unset"
	if s.token != "" {
		token = "********"
	}
	profileSource := "unused"
	if s.profile != "" {
		profileSource = "default profile"
		if r.Profile != "" {
			profileSource = "--profile"
		}
	}
	outputSource := "default"
	if cmd.Flags().Changed("output") {
		outputSource = "--output"
	} else if os.Getenv("REPLICATED_OUTPUT") != "" {
		outputSource = "REPLICATED_OUTPUT"
	}
	registry, registrySource := s.registry, "REPLICATED_REGISTRY_ORIGIN"
	linter, linterSource := s.linter, "LINTER_API_ORIGIN"
	if s.profile != "" {
		registrySource, linterSource = "profile", "profile"
	}
	if registry == "" {
		registry, registrySource = "registry.replicated.com", "default"
	}
	if linter == "" {
		linter, linterSource = "https://lint.replicated.com", "default"
	}
	if !strings.Contains(registry, "://") {
		registry = strings.TrimPrefix(safeOrigin("https://"+registry), "https://")
	} else {
		registry = safeOrigin(registry)
	}
	rows := []settingRow{
		{"app", app, src},
		{"profile", s.profile, profileSource},
		{"api", safeOrigin(s.origin), s.originSource},
		{"registry", registry, registrySource},
		{"linter", safeOrigin(linter), linterSource},
		{"token", token, s.tokenSource},
		{"output", r.OutputFormat, outputSource},
	}
	if !explain {
		for i := range rows {
			rows[i].Source = ""
		}
	}
	if r.OutputFormat == "json" {
		return print.JSON(r.Stdout, rows)
	}
	if explain {
		fmt.Fprintln(r.Writer, "SETTING\tVALUE\tSOURCE")
	} else {
		fmt.Fprintln(r.Writer, "SETTING\tVALUE")
	}
	for _, row := range rows {
		fmt.Fprintf(r.Writer, "%s\t%s", row.Name, row.Value)
		if explain {
			fmt.Fprintf(r.Writer, "\t%s", row.Source)
		}
		fmt.Fprintln(r.Writer)
	}
	return r.Writer.Flush()
}
