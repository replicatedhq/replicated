package cmd

import (
	"fmt"
	"io"
	"os"
	"strings"
	"text/tabwriter"

	"github.com/Masterminds/sprig/v3"
	"github.com/mattn/go-isatty"
	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/client"
	replicatedcache "github.com/replicatedhq/replicated/pkg/cache"
	"github.com/replicatedhq/replicated/pkg/credentials"
	"github.com/replicatedhq/replicated/pkg/platformclient"
	"github.com/replicatedhq/replicated/pkg/tools"
	"github.com/replicatedhq/replicated/pkg/types"
	"github.com/replicatedhq/replicated/pkg/version"
	"github.com/spf13/cobra"
)

// table output settings
const (
	minWidth = 0
	tabWidth = 8
	padding  = 4
	padChar  = ' '
)

var (
	appSlugOrID        string
	apiToken           string
	profileNameFlag    string
	platformOrigin     = "https://api.replicated.com/vendor"
	kurlDotSHOrigin    = "https://kurl.sh"
	cache              *replicatedcache.Cache
	debugFlag          bool
	nonInteractiveFlag bool
	assumeYes          bool
)

func init() {
	originFromEnv := os.Getenv("REPLICATED_API_ORIGIN")
	if originFromEnv != "" {
		platformOrigin = originFromEnv
	}

	c, err := replicatedcache.InitCache()
	if err != nil {
		panic(err)
	}
	cache = c

	// Set debug mode from environment variable
	if os.Getenv("REPLICATED_DEBUG") == "1" || os.Getenv("REPLICATED_DEBUG") == "true" {
		debugFlag = true
		version.SetDebugMode(true)
	}
}

// RootCmd represents the base command when called without any subcommands
func GetRootCmd() *cobra.Command {
	rootCmd := &cobra.Command{
		Use:   "replicated",
		Short: "Manage your Commercial Software Distribution Lifecycle using Replicated",
		Long:  `The 'replicated' CLI allows Replicated customers (vendors) to manage their Commercial Software Distribution Lifecycle (CSDL) using the Replicated API.`,
	}
	rootCmd.PersistentFlags().StringVar(&appSlugOrID, "app", "", "The app name, slug or ID to use in all calls")
	rootCmd.PersistentFlags().StringVar(&apiToken, "token", "", "The API token to use to access your app in the Vendor API")
	rootCmd.PersistentFlags().StringVar(&profileNameFlag, "profile", "", "The authentication profile to use for this command")
	rootCmd.PersistentFlags().BoolVar(&debugFlag, "debug", false, "Enable debug output")

	rootCmd.PersistentFlags().BoolVar(&nonInteractiveFlag, "non-interactive", false, "Never prompt or open a browser. Supply all required inputs explicitly.")
	rootCmd.PersistentFlags().BoolVarP(&assumeYes, "yes", "y", false, "Accept confirmation prompts without prompting")
	return rootCmd
}

// Almost the same as the default but don't print help subcommand
var rootCmdUsageTmpl = `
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

// resolveAppFromConfig looks for a .replicated config file in the current directory
// and walks up the tree to find an app slug or app id.
func resolveAppFromConfig() string {
	parser := tools.NewConfigParser()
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
func resolveAppSlugOrID(flagValue string) string {
	if flagValue != "" {
		return flagValue
	}

	if v := os.Getenv("REPLICATED_APP"); v != "" {
		return v
	}

	if v := resolveAppFromConfig(); v != "" {
		return v
	}

	if cache.DefaultApp != "" {
		return cache.DefaultApp
	}

	return ""
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute(rootCmd *cobra.Command, stdin io.Reader, stdout io.Writer, stderr io.Writer) error {
	w := tabwriter.NewWriter(stdout, minWidth, tabWidth, padding, padChar, tabwriter.TabIndent)

	stdoutIsTTY := false
	if f, ok := stdout.(*os.File); ok {
		stdoutIsTTY = isatty.IsTerminal(f.Fd())
	}

	// get api client and app ID after flags are parsed
	runCmds := &runners{
		rootCmd:     rootCmd,
		stdin:       stdin,
		stdout:      stdout,
		w:           w,
		stdoutIsTTY: stdoutIsTTY,
	}
	if runCmds.rootCmd == nil {
		runCmds.rootCmd = GetRootCmd()
	}
	if stderr != nil {
		runCmds.rootCmd.SetErr(stderr)
		runCmds.rootCmd.SetOut(stderr)
	}

	runCmds.rootCmd.PersistentFlags().StringVarP(
		&runCmds.outputFormat, "output", "o", "table",
		"The output format to use. Supported formats vary by command (json, table, wide). (default 'table', override with REPLICATED_OUTPUT env var)",
	)

	if stdout != nil {
		defaultHelpFunc := runCmds.rootCmd.HelpFunc()
		runCmds.rootCmd.SetHelpFunc(func(cmd *cobra.Command, args []string) {
			cmd.SetOut(stdout)
			defaultHelpFunc(cmd, args)
		})
	}

	// Setup PersistentPreRun to handle --debug flag
	runCmds.rootCmd.PersistentPreRun = func(cmd *cobra.Command, args []string) {
		// Enable debug mode if flag is set
		if debugFlag {
			version.SetDebugMode(true)
		}
	}

	channelCmd := &cobra.Command{
		Use:   "channel",
		Short: "Manage channels",
		Long:  `The channel command allows vendors to create, manage, and inspect their channels.`,
	}
	releaseCmd := &cobra.Command{
		Use:   "release",
		Short: "Manage app releases",
		Long:  `The release command allows vendors to create, display, and promote their releases.`,
	}

	runCmds.InitCompletionCommand(runCmds.rootCmd)

	runCmds.rootCmd.AddCommand(channelCmd)
	runCmds.InitChannelCreate(channelCmd)
	runCmds.initChannelUpdate(channelCmd)
	runCmds.InitChannelInspect(channelCmd)
	runCmds.InitChannelReleases(channelCmd)
	runCmds.InitChannelList(channelCmd)
	runCmds.InitChannelRemove(channelCmd)
	runCmds.InitChannelEnableSemanticVersioning(channelCmd)
	runCmds.InitChannelDisableSemanticVersioning(channelCmd)
	runCmds.InitChannelReleaseDemote(channelCmd)
	runCmds.InitChannelReleaseUnDemote(channelCmd)

	runCmds.rootCmd.AddCommand(releaseCmd)
	err := runCmds.InitReleaseCreate(releaseCmd)
	if err != nil {
		return errors.Wrap(err, "initialize release create command")
	}
	runCmds.InitReleaseInspect(releaseCmd)
	runCmds.InitReleaseDownload(releaseCmd)
	runCmds.IniReleaseList(releaseCmd)
	runCmds.InitReleaseUpdate(releaseCmd)
	runCmds.InitReleasePromote(releaseCmd)
	runCmds.InitReleaseLint(releaseCmd)
	runCmds.InitReleaseTest(releaseCmd)
	runCmds.InitReleaseCompatibility(releaseCmd)
	runCmds.InitReleaseImageLS(releaseCmd)
	runCmds.InitReleasePQC(releaseCmd)

	customersCmd := runCmds.InitCustomersCommand(runCmds.rootCmd)
	runCmds.InitCustomersLSCommand(customersCmd)
	runCmds.InitCustomersCreateCommand(customersCmd)
	runCmds.InitCustomersDownloadLicenseCommand(customersCmd)
	runCmds.InitCustomersArchiveCommand(customersCmd)
	runCmds.InitCustomersUnarchiveCommand(customersCmd)
	runCmds.InitCustomersInspectCommand(customersCmd)
	runCmds.InitCustomerUpdateCommand(customersCmd)
	customerImageAccessPolicyCmd := runCmds.InitCustomerImageAccessPolicyCommand(customersCmd)

	instanceCmd := runCmds.InitInstanceCommand(runCmds.rootCmd)
	runCmds.InitInstanceLSCommand(instanceCmd)
	runCmds.InitInstanceInspectCommand(instanceCmd)
	runCmds.InitInstanceTagCommand(instanceCmd)
	runCmds.initSubresources(customersCmd, channelCmd)

	installerCmd := runCmds.InitInstallerCommand(runCmds.rootCmd)
	runCmds.InitInstallerCreate(installerCmd)
	runCmds.InitInstallerList(installerCmd)

	appCmd := runCmds.InitAppCommand(runCmds.rootCmd)
	runCmds.InitAppList(appCmd)
	runCmds.InitAppCreate(appCmd)
	runCmds.InitAppRm(appCmd)
	appImageAccessPolicyCmd := runCmds.InitAppImageAccessPolicyCommand(appCmd)

	appHostnameCmd := runCmds.InitAppHostnameCommand(appCmd)
	runCmds.InitAppHostnameListCommand(appHostnameCmd)

	defaultCmd := runCmds.InitDefaultCommand(runCmds.rootCmd)
	runCmds.InitDefaultShowCommand(defaultCmd)
	runCmds.InitDefaultSetCommand(defaultCmd)
	runCmds.InitDefaultClearCommand(defaultCmd)
	runCmds.InitDefaultClearAllCommand(defaultCmd)

	enterprisePortalCmd := runCmds.InitEnterprisePortalCommand(runCmds.rootCmd)
	enterprisePortalStatusCmd := runCmds.InitEnterprisePortalStatusCmd(enterprisePortalCmd)
	runCmds.InitEnterprisePortalStatusGetCmd(enterprisePortalStatusCmd)
	runCmds.InitEnterprisePortalStatusUpdateCmd(enterprisePortalStatusCmd)
	runCmds.InitEnterprisePortalInviteCmd(enterprisePortalCmd)
	enterprisePortalUserCmd := runCmds.InitEnterprisePortalUserCmd(enterprisePortalCmd)
	runCmds.InitEnterprisePortalUserLsCmd(enterprisePortalUserCmd)
	runCmds.InitEnterprisePortalPreviewCmd(enterprisePortalCmd)

	registryCmd := runCmds.InitRegistryCommand(runCmds.rootCmd)
	runCmds.InitRegistryList(registryCmd)
	runCmds.InitRegistryRemove(registryCmd)
	runCmds.InitRegistryTest(registryCmd)
	runCmds.InitRegistryLogs(registryCmd)
	registryAddCmd := runCmds.InitRegistryAdd(registryCmd)
	runCmds.InitRegistryAddDockerHub(registryAddCmd)
	runCmds.InitRegistryAddECR(registryAddCmd)
	runCmds.InitRegistryAddGAR(registryAddCmd)
	runCmds.InitRegistryAddGCR(registryAddCmd)
	runCmds.InitRegistryAddGHCR(registryAddCmd)
	runCmds.InitRegistryAddQuay(registryAddCmd)
	runCmds.InitRegistryAddOther(registryAddCmd)

	modelCmd := runCmds.InitModelCommand(runCmds.rootCmd)
	runCmds.InitModelList(modelCmd)
	runCmds.InitModelRemove(modelCmd)
	runCmds.InitModelPush(modelCmd)
	runCmds.InitModelPull(modelCmd)
	collectionCmd := runCmds.InitCollectionCommand(modelCmd)
	runCmds.InitCollectionList(collectionCmd)
	runCmds.InitCollectionCreate(collectionCmd)
	runCmds.InitCollectionRemove(collectionCmd)
	runCmds.InitCollectionAddModel(collectionCmd)
	runCmds.InitCollectionRemoveModel(collectionCmd)

	clusterCmd := runCmds.InitClusterCommand(runCmds.rootCmd)
	runCmds.InitClusterCreate(clusterCmd)
	runCmds.InitClusterUpgrade(clusterCmd)
	runCmds.InitClusterList(clusterCmd)
	runCmds.InitClusterKubeconfig(clusterCmd)
	runCmds.InitClusterRemove(clusterCmd)
	runCmds.InitClusterVersions(clusterCmd)
	runCmds.InitClusterShell(clusterCmd)

	clusterNodeGroupCmd := runCmds.InitClusterNodeGroup(clusterCmd)
	runCmds.InitClusterNodeGroupList(clusterNodeGroupCmd)

	clusterAddonCmd := runCmds.InitClusterAddon(clusterCmd)
	runCmds.InitClusterAddonLs(clusterAddonCmd)
	runCmds.InitClusterAddonRm(clusterAddonCmd)
	clusterAddonCreateCmd := runCmds.InitClusterAddonCreate(clusterAddonCmd)
	runCmds.InitClusterAddonCreateObjectStore(clusterAddonCreateCmd)

	clusterPortCmd := runCmds.InitClusterPort(clusterCmd)
	runCmds.InitClusterPortLs(clusterPortCmd)
	runCmds.InitClusterPortExpose(clusterPortCmd)
	runCmds.InitClusterPortRm(clusterPortCmd)

	clusterPrepareCmd := runCmds.InitClusterPrepare(clusterCmd)

	clusterUpdateCmd := runCmds.InitClusterUpdateCommand(clusterCmd)
	runCmds.InitClusterUpdateTTL(clusterUpdateCmd)
	runCmds.InitClusterUpdateNodegroup(clusterUpdateCmd)

	vmCmd := runCmds.InitVMCommand(runCmds.rootCmd)
	runCmds.InitVMCreate(vmCmd)
	runCmds.InitVMList(vmCmd)
	runCmds.InitVMVersions(vmCmd)
	runCmds.InitVMRemove(vmCmd)
	runCmds.InitVMSSHEndpoint(vmCmd)
	runCmds.InitVMSCPEndpoint(vmCmd)

	vmUpdateCmd := runCmds.InitVMUpdateCommand(vmCmd)
	runCmds.InitVMUpdateTTL(vmUpdateCmd)
	runCmds.InitVMUpdateRBACPolicy(vmUpdateCmd)

	vmPortCmd := runCmds.InitVMPort(vmCmd)
	runCmds.InitVMPortLs(vmPortCmd)
	runCmds.InitVMPortExpose(vmPortCmd)
	runCmds.InitVMPortRm(vmPortCmd)

	networkCmd := runCmds.InitNetworkCommand(runCmds.rootCmd)
	runCmds.InitNetworkCreate(networkCmd)
	runCmds.InitNetworkList(networkCmd)
	runCmds.InitNetworkRemove(networkCmd)
	runCmds.InitNetworkReport(networkCmd)

	runCmds.InitNetworkUpdateCommand(networkCmd)

	runCmds.InitLoginCommand(runCmds.rootCmd)
	runCmds.InitLogoutCommand(runCmds.rootCmd)

	profileCmd := runCmds.InitProfileCommand(runCmds.rootCmd)
	runCmds.InitProfileAddCommand(profileCmd)
	runCmds.InitProfileEditCommand(profileCmd)
	runCmds.InitProfileLsCommand(profileCmd)
	runCmds.InitProfileRmCommand(profileCmd)
	runCmds.InitProfileSetDefaultCommand(profileCmd)
	runCmds.InitProfileUseCommand(profileCmd)

	apiCmd := runCmds.InitAPICommand(runCmds.rootCmd)
	runCmds.InitAPIGet(apiCmd)
	runCmds.InitAPIPost(apiCmd)
	runCmds.InitAPIPut(apiCmd)
	runCmds.InitAPIPatch(apiCmd)

	cobra.AddTemplateFunc("indent", sprig.FuncMap()["indent"])
	runCmds.rootCmd.SetUsageTemplate(rootCmdUsageTmpl)

	preRunSetupAPIs := func(cmd *cobra.Command, args []string) error {
		// Subcommands' PersistentPreRunE shadows the root PersistentPreRun, so
		// enable debug mode here too for --debug to take effect.
		if debugFlag {
			version.SetDebugMode(true)
		}
		runCmds.resolveOutputFormat(cmd)
		switch runCmds.outputFormat {
		case "table", "json", "wide":
		default:
			return errors.Errorf("unsupported --output %q (use table, json or wide)", runCmds.outputFormat)
		}
		if apiToken == "" {
			// Try to load profile from --profile flag, then default profile
			var profileName string
			if profileNameFlag != "" {
				// Command-line flag takes precedence
				profileName = profileNameFlag
			} else {
				// Fall back to default profile from ~/.replicated/config.yaml
				defaultProfileName, err := credentials.GetDefaultProfile()
				if err == nil && defaultProfileName != "" {
					profileName = defaultProfileName
				}
			}
			// Get credentials with profile support
			creds, err := credentials.GetCredentialsWithProfile(profileName)
			if err != nil {
				if err == credentials.ErrCredentialsNotFound || err == credentials.ErrProfileNotFound {
					msg := "Please provide your API token or log in with `replicated login`"
					if profileName != "" {
						msg = fmt.Sprintf("%s (profile '%s' not found; run `replicated profile add %s --token=<your-token>`)", msg, profileName, profileName)
					}
					return errors.New(msg)
				}
				return errors.Wrap(err, "get current credentials")
			}

			apiToken = creds.APIToken

			if debugFlag {
				maskedToken := apiToken
				if len(maskedToken) > 8 {
					maskedToken = maskedToken[:4] + "..." + maskedToken[len(maskedToken)-4:]
				}
			}

			// If using a profile, resolve origins (namespace-based or explicit)
			if creds.IsProfile && profileName != "" {
				origins, err := credentials.ResolveOriginsFromProfileName(profileName)
				if err == nil {
					// Use resolved vendor API origin
					platformOrigin = strings.TrimRight(origins.VendorAPI, "/")

					// Set registry origin env var
					if origins.Registry != "" {
						normalizedRegistryOrigin := strings.TrimRight(origins.Registry, "/")
						os.Setenv("REPLICATED_REGISTRY_ORIGIN", normalizedRegistryOrigin)
					}

					// Set linter origin env var
					if origins.Linter != "" {
						os.Setenv("LINTER_API_ORIGIN", origins.Linter)
					}

					// Set kurl origin env var
					if origins.KurlSH != "" {
						kurlDotSHOrigin = origins.KurlSH
					}

					if debugFlag {
						if origins.UsingNamespace {
							fmt.Fprintf(os.Stderr, "[DEBUG] Using namespace-based origins\n")
						}
						fmt.Fprintf(os.Stderr, "[DEBUG] Vendor API origin: %s\n", platformOrigin)
						fmt.Fprintf(os.Stderr, "[DEBUG] Registry origin: %s\n", origins.Registry)
						fmt.Fprintf(os.Stderr, "[DEBUG] Linter origin: %s\n", origins.Linter)
					}
				}
			}

			// If running inside a CMX VM, use the api_url from the MMDS so the CLI
			// talks to the same vendor-api instance that issued the token. Only
			// applies when REPLICATED_API_ORIGIN is not explicitly set by the user.
			if creds.IsCMX && creds.APIOrigin != "" && os.Getenv("REPLICATED_API_ORIGIN") == "" {
				platformOrigin = strings.TrimRight(creds.APIOrigin, "/")
				if debugFlag {
					fmt.Fprintf(os.Stderr, "[DEBUG] Using CMX MMDS vendor API origin: %s\n", platformOrigin)
				}
			}

			if debugFlag {
				fmt.Fprintf(os.Stderr, "[DEBUG] Platform API origin: %s\n", platformOrigin)
			}
		}

		// allow override
		if os.Getenv("KURL_SH_ORIGIN") != "" {
			kurlDotSHOrigin = os.Getenv("KURL_SH_ORIGIN")
		}

		runCmds.api = client.NewClient(platformOrigin, apiToken, kurlDotSHOrigin)
		runCmds.kotsAPI = runCmds.api.KotsClient
		runCmds.platformAPI = &runCmds.kotsAPI.HTTPClient

		// Print update info from cache, then start background update for next time
		version.PrintIfUpgradeAvailable()
		version.CheckForUpdatesInBackground(version.Version(), "replicatedhq/replicated/cli")

		return nil
	}

	prerunCommand := func(cmd *cobra.Command, args []string) (err error) {
		runCmds.resolveOutputFormat(cmd)
		if cmd.SilenceErrors { // when SilenceErrors is set, command wants to use custom error printer
			defer func() {
				printIfError(cmd, err)
			}()
		}

		// release lint with REPLICATED_RELEASE_VALIDATION_V2=1 (local lint) reads
		// .replicated independently for lint config and doesn't need app context.
		// Skip .replicated app resolution only in that specific case to avoid
		// unnecessary API calls when the app slug in .replicated doesn't exist.
		isV2Lint := cmd.Name() == "lint" && cmd.Parent() != nil && cmd.Parent().Name() == "release" &&
			os.Getenv("REPLICATED_RELEASE_VALIDATION_V2") == "1"

		// v2 lint runs locally and intentionally works without API credentials.
		if !isV2Lint {
			if err = preRunSetupAPIs(cmd, args); err != nil {
				return errors.Wrap(err, "set up APIs")
			}
		}
		if isV2Lint {
			if appSlugOrID == "" {
				appSlugOrID = os.Getenv("REPLICATED_APP")
			}
			if appSlugOrID == "" && cache.DefaultApp != "" {
				appSlugOrID = cache.DefaultApp
			}
		} else {
			appSlugOrID = resolveAppSlugOrID(appSlugOrID)
		}

		// attempt to load the app from cache
		if appSlugOrID != "" {
			var app *types.App
			var err error
			if isV2Lint {
				// Local v2 lint intentionally works without an API. It is the only
				// path allowed to resolve an app slug from the origin-agnostic cache.
				app, err = cache.GetApp(appSlugOrID)
			} else {
				// IDs are globally unique enough to cache. Slugs are not: the same
				// slug can identify different apps when switching API origins.
				app, err = cache.GetAppByID(appSlugOrID)
			}
			if err != nil {
				return errors.Wrap(err, "get app from cache")
			}

			if app != nil {
				runCmds.appID = app.ID
				runCmds.appSlug = app.Slug
			}
		}

		if !isV2Lint && appSlugOrID != "" && (runCmds.appID == "" || runCmds.appSlug == "") {
			app, err := runCmds.kotsAPI.GetApp(cmd.Context(), appSlugOrID, true)
			if err != nil {
				return errors.Wrap(err, "get app")
			}

			if err := cache.SetApp(app); err != nil {
				return errors.Wrap(err, "set app in cache")
			}

			runCmds.appID = app.ID
			runCmds.appSlug = app.Slug
		}

		return nil
	}

	channelCmd.PersistentPreRunE = prerunCommand
	releaseCmd.PersistentPreRunE = prerunCommand
	installerCmd.PersistentPreRunE = prerunCommand
	customersCmd.PersistentPreRunE = prerunCommand
	instanceCmd.PersistentPreRunE = prerunCommand
	clusterPrepareCmd.PersistentPreRunE = prerunCommand
	enterprisePortalCmd.PersistentPreRunE = prerunCommand

	defaultCmd.PersistentPreRunE = preRunSetupAPIs
	appCmd.PersistentPreRunE = preRunSetupAPIs
	// Policy reads and writes require a current eligibility check. The shared
	// app cache only records the scheduler inferred by older CLI versions.
	preRunImageAccessPolicy := func(cmd *cobra.Command, args []string) error {
		runCmds.resolveOutputFormat(cmd)
		if err := preRunSetupAPIs(cmd, args); err != nil {
			return errors.Wrap(err, "set up APIs")
		}
		return runCmds.resolveImageAccessPolicyApp(cmd, resolveAppSlugOrID(appSlugOrID))
	}
	appImageAccessPolicyCmd.PersistentPreRunE = preRunImageAccessPolicy
	customerImageAccessPolicyCmd.PersistentPreRunE = preRunImageAccessPolicy
	registryCmd.PersistentPreRunE = preRunSetupAPIs
	clusterCmd.PersistentPreRunE = preRunSetupAPIs
	vmCmd.PersistentPreRunE = preRunSetupAPIs
	networkCmd.PersistentPreRunE = preRunSetupAPIs
	apiCmd.PersistentPreRunE = preRunSetupAPIs
	modelCmd.PersistentPreRunE = preRunSetupAPIs

	policyCmd := runCmds.InitPolicyCommand(runCmds.rootCmd)
	runCmds.InitPolicyList(policyCmd)
	runCmds.InitPolicyGet(policyCmd)
	runCmds.InitPolicyCreate(policyCmd)
	runCmds.InitPolicyUpdate(policyCmd)
	runCmds.InitPolicyRm(policyCmd)
	policyCmd.PersistentPreRunE = preRunSetupAPIs

	notificationCmd := runCmds.InitNotificationCommand(runCmds.rootCmd)
	notificationSubscriptionCmd := runCmds.InitNotificationSubscriptionCommand(notificationCmd)
	runCmds.InitNotificationSubscriptionList(notificationSubscriptionCmd)
	runCmds.InitNotificationSubscriptionGet(notificationSubscriptionCmd)
	runCmds.InitNotificationSubscriptionCreate(notificationSubscriptionCmd)
	runCmds.InitNotificationSubscriptionUpdate(notificationSubscriptionCmd)
	runCmds.InitNotificationSubscriptionRemove(notificationSubscriptionCmd)
	runCmds.InitNotificationSubscriptionEvents(notificationSubscriptionCmd)

	notificationEventCmd := runCmds.InitNotificationEventCommand(notificationCmd)
	runCmds.InitNotificationEventList(notificationEventCmd)
	runCmds.InitNotificationEventRetry(notificationEventCmd)

	notificationEventTypeCmd := runCmds.InitNotificationEventTypeCommand(notificationCmd)
	runCmds.InitNotificationEventTypeList(notificationEventTypeCmd)

	notificationEmailCmd := runCmds.InitNotificationEmailCommand(notificationCmd)
	runCmds.InitNotificationEmailResendVerification(notificationEmailCmd)
	runCmds.InitNotificationEmailVerify(notificationEmailCmd)

	notificationWebhookCmd := runCmds.InitNotificationWebhookCommand(notificationCmd)
	runCmds.InitNotificationWebhookTest(notificationWebhookCmd)
	notificationCmd.PersistentPreRunE = preRunSetupAPIs

	// Add config command with init subcommand
	configCmd := runCmds.InitConfigCommand(runCmds.rootCmd)
	runCmds.InitInitCommand(configCmd)
	configCmd.PersistentPreRunE = preRunSetupAPIs

	runCmds.rootCmd.AddCommand(runCmds.Version())

	canonicalizeVerbs(runCmds.rootCmd)
	return runCmds.rootCmd.Execute()
}

func printIfError(cmd *cobra.Command, err error) {
	if err == nil {
		return
	}

	cmd.SilenceUsage = true

	switch err := errors.Cause(err).(type) {
	case platformclient.APIError:
		fmt.Fprintf(os.Stderr, "ERROR: %d\n", err.StatusCode)
		fmt.Fprintf(os.Stderr, "METHOD: %s\n", err.Method)
		fmt.Fprintf(os.Stderr, "ENDPOINT: %s\n", err.Endpoint)
		fmt.Fprintln(os.Stderr, err.Message) // note that this can have multiple lines
	case ClusterTimeoutError:
		fmt.Fprintf(os.Stderr, "Error: Wait timeout exceeded for cluster %s\n", err.Cluster.ID)
		fmt.Fprintf(os.Stderr, "  Current Status: %s\n", err.Cluster.Status)
		if err.Cluster.LastSchedulingStatus != "" {
			fmt.Fprintf(os.Stderr, "  Last Scheduling Status: %s\n", err.Cluster.LastSchedulingStatus)
		}
		fmt.Fprintf(os.Stderr, "  Wait Duration: %s\n", err.Duration)
	case VMTimeoutError:
		fmt.Fprintf(os.Stderr, "Error: Wait timeout exceeded for %d VM(s)\n", len(err.VMs))
		for _, vm := range err.VMs {
			if vm.Status != types.VMStatusRunning {
				fmt.Fprintf(os.Stderr, "  VM %s:\n", vm.ID)
				fmt.Fprintf(os.Stderr, "    Current Status: %s\n", vm.Status)
				if vm.LastSchedulingStatus != "" {
					fmt.Fprintf(os.Stderr, "    Last Scheduling Status: %s\n", vm.LastSchedulingStatus)
				}
			}
		}
		fmt.Fprintf(os.Stderr, "  Wait Duration: %s\n", err.Duration)
	default:
		fmt.Fprintf(os.Stderr, "Error: %s\n", err.Error())
	}
}

func parseTags(tags []string) ([]types.Tag, error) {
	parsedTags := []types.Tag{}
	for _, tag := range tags {
		tagParts := strings.SplitN(tag, "=", 2)
		if len(tagParts) != 2 {
			return nil, errors.Errorf("invalid tag format: %s", tag)
		}

		parsedTags = append(parsedTags, types.Tag{
			Key:   tagParts[0],
			Value: tagParts[1],
		})
	}
	return parsedTags, nil
}
