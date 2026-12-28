package cmd

import (
	"io"
	"os"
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
	"github.com/spf13/cobra"
)

// Cobra stores template functions globally. Register this static function
// once, before any command trees can be built concurrently.
func init() {
	cobra.AddTemplateFunc("helpGroups", helpGroups)
	cobra.AddTemplateFunc("requiredFlags", requiredFlags)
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

{{if not .HasParent}}Get started:
  replicated login
  replicated app list
  replicated config init
{{range helpGroups .}}{{if .Commands}}
{{.Title}}:{{range .Commands}}
  {{rpad .Name .NamePadding }} {{.Short}}{{end}}
{{end}}{{end}}{{else}}Available Commands:{{range .Commands}}{{if .IsAvailableCommand}}
  {{rpad .Name .NamePadding }} {{.Short}}{{end}}{{end}}{{end}}{{end}}{{with requiredFlags .}}

Required flags: {{.}}{{end}}{{if .HasAvailableLocalFlags}}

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
		stdin = os.Stdin
	}
	if stdout == nil {
		stdout = io.Discard
	}
	if stderr == nil {
		stderr = io.Discard
	}
	deps := &Commands{IOStreams: cmdutil.IOStreams{
		Stdin:  stdin,
		Stdout: stdout,
		Stderr: stderr,
		Writer: tabwriter.NewWriter(stdout, minWidth, tabWidth, padding, padChar, tabwriter.TabIndent)},
	}

	deps.PlatformOrigin = os.Getenv("REPLICATED_API_ORIGIN")
	if deps.PlatformOrigin == "" {
		deps.PlatformOrigin = "https://api.replicated.com/vendor"
	}
	deps.RegistryOrigin = os.Getenv("REPLICATED_REGISTRY_ORIGIN")
	deps.LinterOrigin = os.Getenv("LINTER_API_ORIGIN")
	return deps.Root(), nil
}

func (r *Commands) Root() *cobra.Command {
	deps := r
	deps.SetupAPI = deps.setupAPI
	rootCmd := &cobra.Command{
		Use:   "replicated",
		Short: "Manage applications and releases",
		Long:  `Build, distribute, and manage your application.`,
	}
	rootCmd.PersistentFlags().StringVar(&deps.AppSelector, "app", "", "The app name, slug or ID to use in all calls")
	rootCmd.PersistentFlags().StringVar(&deps.Token, "token", "", "The API token to use to access your app in the Vendor API")
	rootCmd.PersistentFlags().StringVar(&deps.Profile, "profile", "", "The authentication profile to use for this command")
	rootCmd.PersistentFlags().BoolVar(&deps.Debug, "debug", os.Getenv("REPLICATED_DEBUG") == "1" || os.Getenv("REPLICATED_DEBUG") == "true", "Enable debug output")

	rootCmd.PersistentFlags().BoolVar(&deps.NonInteractive, "non-interactive", false, "Never prompt or open a browser. Supply all required inputs explicitly.")
	rootCmd.PersistentFlags().BoolVarP(&deps.AssumeYes, "yes", "y", false, "Accept confirmation prompts without prompting")
	rootCmd.SetIn(deps.Stdin)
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
	channelCmd := channel.New(&deps.IOStreams, &deps.Remote, &deps.Application).Register(rootCmd)
	release.New(&deps.IOStreams, &deps.Remote, &deps.Application).Register(rootCmd)
	customersCmd := customer.New(&deps.IOStreams, &deps.Remote, &deps.Application).Register(rootCmd)
	policies := imagepolicy.New(&deps.IOStreams, &deps.Remote, &deps.Application)
	customerImageAccessPolicyCmd := policies.InitCustomerImageAccessPolicyCommand(customersCmd)
	instance.New(&deps.IOStreams, &deps.Remote, &deps.Application).Register(rootCmd)
	r.initSubresources(customersCmd, channelCmd)
	installer.New(&deps.IOStreams, &deps.Remote, &deps.Application).Register(rootCmd)
	appCmd := app.New(&deps.IOStreams, &deps.Remote, &deps.Application).Register(rootCmd)
	appImageAccessPolicyCmd := policies.InitAppImageAccessPolicyCommand(appCmd)
	defaults.New(&deps.IOStreams, &deps.Remote, &deps.Application).Register(rootCmd)
	enterpriseportal.New(&deps.IOStreams, &deps.Remote, &deps.Application, &deps.Auth).Register(rootCmd)
	registry.New(&deps.IOStreams, &deps.Remote).Register(rootCmd)
	model.New(&deps.IOStreams, &deps.Remote).Register(rootCmd)

	cluster.New(&deps.IOStreams, &deps.Remote, &deps.Application).Register(rootCmd)
	vm.New(&deps.IOStreams, &deps.Remote).Register(rootCmd)
	network.New(&deps.IOStreams, &deps.Remote).Register(rootCmd)
	profile.New(&deps.IOStreams).Register(rootCmd)
	api.New(&deps.IOStreams, &deps.Remote).Register(rootCmd)

	rootCmd.SetUsageTemplate(rootCmdUsageTmpl)

	cmdutil.Require(appImageAccessPolicyCmd, cmdutil.WithPolicyApp)
	cmdutil.Require(customerImageAccessPolicyCmd, cmdutil.WithPolicyApp)
	policy.New(&deps.IOStreams, &deps.Remote).Register(rootCmd)
	notification.New(&deps.IOStreams, &deps.Remote).Register(rootCmd)
	config.New(&deps.IOStreams, &deps.Remote).Register(rootCmd)

	rootCmd.AddCommand(r.Version())

	canonicalizeVerbs(rootCmd)
	cmdutil.BindSetup(rootCmd, cmdutil.Local, r.prepare)
	return rootCmd
}
