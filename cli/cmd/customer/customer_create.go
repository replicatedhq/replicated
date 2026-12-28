package customer

import (
	"encoding/json"
	"os"
	"time"

	"github.com/replicatedhq/replicated/cli/internal/cmdutil"

	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/cli/print"
	"github.com/replicatedhq/replicated/pkg/api"
	"github.com/spf13/cobra"
)

type createCustomerOpts struct {
	ImageAccessPolicyFile             string
	Name                              string
	CustomID                          string
	ChannelName                       string
	ExpiryDuration                    time.Duration
	ExpiresAt                         string
	EnsureChannel                     bool
	IsAirgapEnabled                   bool
	IsGitopsSupported                 bool
	IsSnapshotSupported               bool
	IsKotsInstallEnabled              bool
	IsHelmInstallEnabled              bool
	IsKurlInstallEnabled              bool
	IsEmbeddedClusterDownloadEnabled  bool
	IsEmbeddedClusterMultinodeEnabled bool
	IsGeoaxisSupported                bool
	IsHelmVMDownloadEnabled           bool
	IsIdentityServiceSupported        bool
	IsInstallerSupportEnabled         bool
	IsSupportBundleUploadEnabled      bool
	IsDeveloperModeEnabled            bool
	Email                             string
	CustomerType                      string
}

func (r *Commands) InitCustomersCreateCommand(parent *cobra.Command) *cobra.Command {
	opts := createCustomerOpts{}
	cmd := &cobra.Command{
		Use:   "create",
		Args:  cmdutil.NamedCreateArgs,
		Short: "Create a new customer for the current application",
		Long: `Create a new customer for the current application with specified attributes.

This command allows you to create a customer record with various properties such as name,
custom ID, channel, license type, and feature flags. You can set expiration dates,
enable or disable specific features, and assign the customer to a channel.

The --app flag must be set to specify the target application.`,
		Example: `# Create a basic customer with a name and assigned to a channel
replicated customer create --app myapp --name "Acme Inc" --channel stable

# Create a paid customer with specific features enabled
replicated customer create --app myapp --name "Enterprise Ltd" --type paid --channel enterprise --airgap --snapshot

# Create a trial customer with an expiration date
replicated customer create --app myapp --name "Trial User" --type trial --channel stable --expires-in 720h

# Create a customer whose license expires at a specific date
replicated customer create --app myapp --name "Annual Customer" --type paid --channel stable --expires-at 2027-01-31

# Create a customer with all available options
replicated customer create --app myapp --name "Full Options Inc" --custom-id "FULL001" \
	--channel stable --type paid --email "contact@fulloptions.com" --expires-in 8760h \
	--airgap --snapshot --kots-install --embedded-cluster-download \
	--support-bundle-upload --ensure-channel`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return r.createCustomer(cmd, opts)
		},
		SilenceUsage:  false,
		SilenceErrors: false,
	}

	parent.AddCommand(cmd)
	r.AddQuiet(cmd)
	cmd.Flags().StringVar(&opts.Name, "name", "", "Name of the customer")
	cmd.Flags().StringVar(&opts.CustomID, "custom-id", "", "Set a custom customer ID to more easily tie this customer record to your external data systems")
	cmd.Flags().StringVarP(&opts.ChannelName, "channel", "c", "", "Release channel to which the customer should be assigned")
	cmd.Flags().DurationVar(&opts.ExpiryDuration, "expires-in", 0, "If set, an expiration date will be set on the license. Supports Go durations like '72h' or '3600m'")
	cmd.Flags().StringVar(&opts.ExpiresAt, "expires-at", "", "If set, the license will expire at this date. Accepts RFC3339 timestamps like '2027-01-31T15:04:05Z' or dates like '2027-01-31' (midnight UTC)")
	cmd.Flags().BoolVar(&opts.EnsureChannel, "ensure-channel", false, "If set, channel will be created if it does not exist.")
	cmd.Flags().BoolVar(&opts.IsAirgapEnabled, "airgap", false, "If set, the license will allow airgap installs.")
	cmd.Flags().BoolVar(&opts.IsGitopsSupported, "gitops", false, "If set, the license will allow the GitOps usage.")
	cmd.Flags().BoolVar(&opts.IsSnapshotSupported, "snapshot", false, "If set, the license will allow Snapshots.")
	cmd.Flags().BoolVar(&opts.IsKotsInstallEnabled, "kots-install", true, "If set, the license will allow KOTS install. Otherwise license will allow Helm CLI installs only.")
	cmd.Flags().BoolVar(&opts.IsHelmInstallEnabled, "helm-install", false, "If set, the license will allow Helm installs. Requires --email.")
	cmd.Flags().BoolVar(&opts.IsKurlInstallEnabled, "kurl-install", false, "If set, the license will allow kURL installs.")
	cmd.Flags().BoolVar(&opts.IsEmbeddedClusterDownloadEnabled, "embedded-cluster-download", false, "If set, the license will allow Embedded Cluster downloads.")
	cmd.Flags().BoolVar(&opts.IsEmbeddedClusterMultinodeEnabled, "embedded-cluster-multinode", true, "If set, users can add nodes to Embedded Cluster instances.")
	cmd.Flags().BoolVar(&opts.IsGeoaxisSupported, "geo-axis", false, "If set, the license will allow Geo Axis usage.")
	cmd.Flags().BoolVar(&opts.IsHelmVMDownloadEnabled, "helmvm-cluster-download", false, "If set, the license will allow helmvm cluster downloads.")
	cmd.Flags().BoolVar(&opts.IsIdentityServiceSupported, "identity-service", false, "If set, the license will allow Identity Service usage.")
	cmd.Flags().BoolVar(&opts.IsInstallerSupportEnabled, "installer-support", false, "If set, the license will allow installer support.")
	cmd.Flags().BoolVar(&opts.IsSupportBundleUploadEnabled, "support-bundle-upload", false, "If set, the license will allow uploading support bundles.")
	cmd.Flags().BoolVar(&opts.IsDeveloperModeEnabled, "developer-mode", false, "If set, Replicated SDK installed in dev mode will use mock data.")
	cmd.Flags().StringVar(&opts.Email, "email", "", "Email address of the customer that is to be created.")
	cmd.Flags().StringVar(&opts.CustomerType, "type", "dev", "The license type to create. One of: dev|trial|paid|community|test (default: dev)")

	cmd.Flags().StringVar(&opts.ImageAccessPolicyFile, "image-access-policy-file", "", "Path to a JSON image access policy")

	cmd.MarkFlagRequired("name")
	cmd.MarkFlagRequired("channel")
	cmd.MarkFlagsMutuallyExclusive("expires-in", "expires-at")

	return cmd
}

func (r *Commands) createCustomer(cmd *cobra.Command, opts createCustomerOpts) (err error) {
	defer func() {
		cmdutil.PrintIfError(cmd, err)
	}()

	// Validation
	if !r.HasApp() {
		return errors.New("no app specified")
	}

	if err := validateCustomerType(opts.CustomerType); err != nil {
		return errors.Wrap(err, "validate customer type")
	}
	var expiresAt string
	if cmd.Flags().Changed("expires-at") {
		t, err := parseExpiresAt(opts.ExpiresAt)
		if err != nil {
			return err
		}
		expiresAt = t.Format(time.RFC3339)
		opts.ExpiryDuration = time.Until(t)
	}
	if opts.CustomerType == "test" && opts.ExpiryDuration > time.Hour*48 {
		return errors.New("test licenses cannot be created with an expiration date greater than 48 hours")
	}
	if opts.CustomerType == "paid" {
		opts.CustomerType = "prod"
	}

	getOrCreateChannelOptions := api.GetOrCreateChannelOptions{
		AppID:          r.AppID,
		NameOrID:       opts.ChannelName,
		Description:    "",
		CreateIfAbsent: opts.EnsureChannel,
	}

	channel, err := r.API.GetOrCreateChannelByName(cmd.Context(), getOrCreateChannelOptions)
	if err != nil {
		return errors.Wrap(err, "get channel")
	}

	channels := []api.CustomerChannel{
		{
			ID:        channel.ID,
			IsDefault: true,
		},
	}

	createOpts := api.CreateCustomerOpts{
		Name:                         opts.Name,
		CustomID:                     opts.CustomID,
		Channels:                     channels,
		AppID:                        r.AppID,
		ExpiresAt:                    expiresAt,
		IsAirgapEnabled:              opts.IsAirgapEnabled,
		IsGitopsSupported:            opts.IsGitopsSupported,
		IsSnapshotSupported:          opts.IsSnapshotSupported,
		IsKotsInstallEnabled:         opts.IsKotsInstallEnabled,
		IsGeoaxisSupported:           opts.IsGeoaxisSupported,
		IsHelmVMDownloadEnabled:      opts.IsHelmVMDownloadEnabled,
		IsIdentityServiceSupported:   opts.IsIdentityServiceSupported,
		IsInstallerSupportEnabled:    opts.IsInstallerSupportEnabled,
		IsSupportBundleUploadEnabled: opts.IsSupportBundleUploadEnabled,
		IsDeveloperModeEnabled:       opts.IsDeveloperModeEnabled,
		LicenseType:                  opts.CustomerType,
		Email:                        opts.Email,
	}

	if cmd.Flags().Changed("expires-in") {
		createOpts.ExpiresAtDuration = opts.ExpiryDuration
	}
	if cmd.Flags().Changed("helm-install") {
		createOpts.IsHelmInstallEnabled = &opts.IsHelmInstallEnabled
	}
	if cmd.Flags().Changed("kurl-install") {
		createOpts.IsKurlInstallEnabled = &opts.IsKurlInstallEnabled
	}
	if cmd.Flags().Changed("embedded-cluster-download") {
		createOpts.IsEmbeddedClusterDownloadEnabled = &opts.IsEmbeddedClusterDownloadEnabled
	}
	if cmd.Flags().Changed("embedded-cluster-multinode") {
		createOpts.IsEmbeddedClusterMultinodeEnabled = &opts.IsEmbeddedClusterMultinodeEnabled
	}

	if cmd.Flags().Changed("image-access-policy-file") {
		data, err := os.ReadFile(opts.ImageAccessPolicyFile)
		if err != nil {
			return errors.Wrap(err, "read image access policy")
		}
		var object map[string]json.RawMessage
		if err := json.Unmarshal(data, &object); err != nil || object == nil {
			return errors.New("image access policy must be a JSON object")
		}
		createOpts.ImageAccessPolicy = string(data)
	}

	customer, err := r.API.CreateCustomer(cmd.Context(), createOpts)
	if err != nil {
		return errors.Wrap(err, "create customer")
	}

	if r.Quiet {
		return r.Identifier(customer.ID)
	}
	err = print.Customer(r.OutputFormat, r.Writer, customer)
	if err != nil {
		return errors.Wrap(err, "print customer")
	}

	return nil
}

func validateCustomerType(customerType string) error {
	switch customerType {
	case "dev", "trial", "paid", "community", "test":
		return nil
	default:
		return errors.Errorf("invalid customer type: %s", customerType)
	}
}

// parseExpiresAt parses an RFC3339 timestamp or a YYYY-MM-DD date (midnight UTC).
func parseExpiresAt(value string) (time.Time, error) {
	if t, err := time.Parse(time.RFC3339, value); err == nil {
		return t.UTC(), nil
	}
	if t, err := time.Parse(time.DateOnly, value); err == nil {
		return t.UTC(), nil
	}
	return time.Time{}, errors.Errorf("invalid --expires-at value %q: must be an RFC3339 timestamp (e.g. 2027-01-31T15:04:05Z) or a date (e.g. 2027-01-31)", value)
}
