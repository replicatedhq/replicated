package cmd

import (
	"io"
	"os"
	"strings"
	"text/tabwriter"

	"github.com/replicatedhq/replicated/cli/cmd/api"
	"github.com/replicatedhq/replicated/cli/cmd/app"
	"github.com/replicatedhq/replicated/cli/cmd/channel"
	"github.com/replicatedhq/replicated/cli/cmd/cluster"
	"github.com/replicatedhq/replicated/cli/cmd/config"
	"github.com/replicatedhq/replicated/cli/cmd/customer"
	"github.com/replicatedhq/replicated/cli/cmd/defaults"
	"github.com/replicatedhq/replicated/cli/cmd/enterpriseportal"
	"github.com/replicatedhq/replicated/cli/cmd/imagepolicy"
	"github.com/replicatedhq/replicated/cli/cmd/installer"
	"github.com/replicatedhq/replicated/cli/cmd/instance"
	"github.com/replicatedhq/replicated/cli/cmd/model"
	"github.com/replicatedhq/replicated/cli/cmd/network"
	"github.com/replicatedhq/replicated/cli/cmd/notification"
	"github.com/replicatedhq/replicated/cli/cmd/policy"
	"github.com/replicatedhq/replicated/cli/cmd/profile"
	"github.com/replicatedhq/replicated/cli/cmd/registry"
	"github.com/replicatedhq/replicated/cli/cmd/release"
	"github.com/replicatedhq/replicated/cli/cmd/vm"
	"github.com/replicatedhq/replicated/cli/internal/cmdutil"

	"github.com/Masterminds/sprig/v3"
	"github.com/mattn/go-isatty"
	"github.com/pkg/errors"
	replicatedcache "github.com/replicatedhq/replicated/pkg/cache"
	"github.com/spf13/cobra"
)

// Cobra stores template functions globally. Register this static function
// once, before any command trees can be built concurrently.
func init() {
	cobra.AddTemplateFunc("indent", sprig.FuncMap()["indent"])
}

// table output settings
const (
	minWidth = 0
	tabWidth = 8
	padding  = 4
	padChar  = ' '
)

const rootCmdUsageTmpl = `
Usage:{{if .Runnable}}
  {{.UseLine}}{{end}}{{if .HasAvailableSubCommands}}
  {{.CommandPath}} [command]{{end}}{{if gt (len .Aliases) 0}}

Aliases:
  {{.NameAndAliases}}{{end}}{{if .HasExample}}

Example:
{{.Example |  indent 2}}{{end}}{{if .HasAvailableSubCommands}}

Available Commands:{{range .Commands}}{{if .IsAvailableCommand}}
  {{rpad .Name .NamePadding }} {{.Short}}{{end}}{{end}}{{end}}{{if .HasAvailableLocalFlags}}

Flags:
{{.LocalFlags.FlagUsages | trimTrailingWhitespaces}}{{end}}{{if .HasAvailableInheritedFlags}}

Global Flags:
{{.InheritedFlags.FlagUsages | trimTrailingWhitespaces}}{{end}}{{if .HasHelpSubCommands}}

Additional help topics:{{range .Commands}}{{if .IsAdditionalHelpTopicCommand}}
  {{rpad .CommandPath .CommandPathPadding}} {{.Short}}{{end}}{{end}}{{end}}{{if .HasAvailableSubCommands}}

Use "{{.CommandPath}} [command] --help" for more information about a command.{{end}}
`

// NewRootCommand constructs a fresh tree. Credential and application
// resolution are deferred to the pre-run hooks of commands that need them.
func NewRootCommand(stdin io.Reader, stdout, stderr io.Writer) (*cobra.Command, error) {
	if stdin == nil {
		stdin = strings.NewReader("")
	}
	if stdout == nil {
		stdout = io.Discard
	}
	if stderr == nil {
		stderr = io.Discard
	}
	c, err := replicatedcache.InitCache()
	if err != nil {
		return nil, errors.Wrap(err, "initialize cache")
	}
	deps := &cmdutil.Dependencies{
		Cache:  c,
		Stdin:  stdin,
		Stdout: stdout,
		Stderr: stderr,
		Writer: tabwriter.NewWriter(stdout, minWidth, tabWidth, padding, padChar, tabwriter.TabIndent),
	}
	if f, ok := stdout.(*os.File); ok {
		deps.StdoutIsTTY = isatty.IsTerminal(f.Fd())
	}
	deps.PlatformOrigin = os.Getenv("REPLICATED_API_ORIGIN")
	if deps.PlatformOrigin == "" {
		deps.PlatformOrigin = "https://api.replicated.com/vendor"
	}
	deps.KurlOrigin = "https://kurl.sh"
	deps.RegistryOrigin = os.Getenv("REPLICATED_REGISTRY_ORIGIN")
	deps.LinterOrigin = os.Getenv("LINTER_API_ORIGIN")
	return New(deps).Root(), nil
}

func (r *Commands) Root() *cobra.Command {
	deps := r.Dependencies
	rootCmd := &cobra.Command{
		Use:   "replicated",
		Short: "Manage your Commercial Software Distribution Lifecycle using Replicated",
		Long:  `The 'replicated' CLI allows Replicated customers (vendors) to manage their Commercial Software Distribution Lifecycle (CSDL) using the Replicated API.`,
	}
	rootCmd.PersistentFlags().StringVar(&deps.AppSelector, "app", "", "The app name, slug or ID to use in all calls")
	rootCmd.PersistentFlags().StringVar(&deps.Token, "token", "", "The API token to use to access your app in the Vendor API")
	rootCmd.PersistentFlags().StringVar(&deps.Profile, "profile", "", "The authentication profile to use for this command")
	rootCmd.PersistentFlags().BoolVar(&deps.Debug, "debug", os.Getenv("REPLICATED_DEBUG") == "1" || os.Getenv("REPLICATED_DEBUG") == "true", "Enable debug output")

	rootCmd.PersistentFlags().BoolVar(&deps.NonInteractive, "non-interactive", false, "Never prompt or open a browser. Supply all required inputs explicitly.")
	rootCmd.PersistentFlags().BoolVarP(&deps.AssumeYes, "yes", "y", false, "Accept confirmation prompts without prompting")
	if deps.Stderr != nil {
		rootCmd.SetErr(deps.Stderr)
		rootCmd.SetOut(deps.Stderr)
	}

	rootCmd.PersistentFlags().StringVarP(
		&deps.OutputFormat, "output", "o", "table",
		"The output format to use. Supported formats vary by command (json, table, wide). (default 'table', override with REPLICATED_OUTPUT env var)",
	)

	if deps.Stdout != nil {
		defaultHelpFunc := rootCmd.HelpFunc()
		rootCmd.SetHelpFunc(func(cmd *cobra.Command, args []string) {
			cmd.SetOut(deps.Stdout)
			defaultHelpFunc(cmd, args)
		})
	}

	r.InitCompletionCommand(rootCmd)
	channelCmd := channel.New(deps).Register(rootCmd)
	releaseCmd := release.New(deps).Register(rootCmd)
	customersCmd := customer.New(deps).Register(rootCmd)
	policies := imagepolicy.New(deps)
	customerImageAccessPolicyCmd := policies.InitCustomerImageAccessPolicyCommand(customersCmd)
	instanceCmd := instance.New(deps).Register(rootCmd)
	r.initSubresources(customersCmd, channelCmd)
	installerCmd := installer.New(deps).Register(rootCmd)
	appCmd := app.New(deps).Register(rootCmd)
	appImageAccessPolicyCmd := policies.InitAppImageAccessPolicyCommand(appCmd)
	defaultCmd := defaults.New(deps).Register(rootCmd)
	enterprisePortalCmd := enterpriseportal.New(deps).Register(rootCmd)
	registryCmd := registry.New(deps).Register(rootCmd)
	modelCmd := model.New(deps).Register(rootCmd)

	clusterCmd, clusterPrepareCmd := cluster.New(deps).Register(rootCmd)
	vmCmd := vm.New(deps).Register(rootCmd)
	networkCmd := network.New(deps).Register(rootCmd)
	profile.New(deps).Register(rootCmd)
	apiCmd := api.New(deps).Register(rootCmd)

	rootCmd.SetUsageTemplate(rootCmdUsageTmpl)

	channelCmd.PersistentPreRunE = r.setupApp
	releaseCmd.PersistentPreRunE = r.setupApp
	installerCmd.PersistentPreRunE = r.setupApp
	customersCmd.PersistentPreRunE = r.setupApp
	instanceCmd.PersistentPreRunE = r.setupApp
	clusterPrepareCmd.PersistentPreRunE = r.setupApp
	enterprisePortalCmd.PersistentPreRunE = r.setupApp

	defaultCmd.PersistentPreRunE = r.setupAPIs
	appCmd.PersistentPreRunE = r.setupAPIs
	// Policy reads and writes require a current eligibility check. The shared
	// app cache only records the scheduler inferred by older CLI versions.
	preRunImageAccessPolicy := func(cmd *cobra.Command, args []string) error {
		deps.ResolveOutputFormat(cmd)
		if err := r.setupAPIs(cmd, args); err != nil {
			return errors.Wrap(err, "set up APIs")
		}
		return policies.ResolveImageAccessPolicyApp(cmd, deps.ResolveAppSlugOrID(deps.AppSelector))
	}

	appImageAccessPolicyCmd.PersistentPreRunE = preRunImageAccessPolicy
	customerImageAccessPolicyCmd.PersistentPreRunE = preRunImageAccessPolicy
	registryCmd.PersistentPreRunE = r.setupAPIs
	clusterCmd.PersistentPreRunE = r.setupAPIs
	vmCmd.PersistentPreRunE = r.setupAPIs
	networkCmd.PersistentPreRunE = r.setupAPIs
	apiCmd.PersistentPreRunE = r.setupAPIs
	modelCmd.PersistentPreRunE = r.setupAPIs
	policyCmd := policy.New(deps).Register(rootCmd)
	policyCmd.PersistentPreRunE = r.setupAPIs
	notificationCmd := notification.New(deps).Register(rootCmd)
	notificationCmd.PersistentPreRunE = r.setupAPIs

	// Add config command with init subcommand
	configCmd := config.New(deps).Register(rootCmd)
	configCmd.PersistentPreRunE = r.setupAPIs

	rootCmd.AddCommand(r.Version())

	canonicalizeVerbs(rootCmd)
	return rootCmd
}
