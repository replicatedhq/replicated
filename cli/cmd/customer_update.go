package cmd

import (
	"time"

	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/cli/print"
	"github.com/replicatedhq/replicated/client"
	"github.com/replicatedhq/replicated/pkg/kotsclient"
	"github.com/spf13/cobra"
)

type updateCustomerOpts struct {
	CustomerID                        string
	Name                              string
	CustomID                          string
	Channel                           string
	ExpiryDuration                    time.Duration
	ExpiresAt                         string
	EnsureChannel                     bool
	IsAirgapEnabled                   bool
	IsGitopsSupported                 bool
	IsSnapshotSupported               bool
	IsKotsInstallEnabled              bool
	IsEmbeddedClusterDownloadEnabled  bool
	IsEmbeddedClusterMultinodeEnabled bool
	IsGeoaxisSupported                bool
	IsHelmVMDownloadEnabled           bool
	IsIdentityServiceSupported        bool
	IsSupportBundleUploadEnabled      bool
	IsDeveloperModeEnabled            bool
	Email                             string
	Type                              string
	IsHelmInstallEnabled              bool
	IsKurlInstallEnabled              bool
}

var customerUpdateFieldFlags = []string{
	"name",
	"custom-id",
	"channel",
	"expires-in",
	"expires-at",
	"airgap",
	"gitops",
	"snapshot",
	"kots-install",
	"helm-install",
	"kurl-install",
	"embedded-cluster-download",
	"embedded-cluster-multinode",
	"geo-axis",
	"helmvm-cluster-download",
	"identity-service",
	"support-bundle-upload",
	"developer-mode",
	"email",
	"type",
}

func (r *runners) InitCustomerUpdateCommand(parent *cobra.Command) *cobra.Command {
	opts := updateCustomerOpts{}

	cmd := &cobra.Command{
		Use:   "update --customer <id> [options]",
		Short: "Update an existing customer",
		Long: `Update an existing customer's information and settings.

	This command allows you to modify various attributes of a customer, including their name,
	custom ID, assigned channel, license type, and feature flags. You can update expiration dates,
	enable or disable specific features, and change the channel assignment.

	The --customer flag is required to specify which customer to update.`,
		Example: `# Update a customer's name
replicated customer update --customer cus_abcdef123456 --name "New Company Name"

# Change a customer's channel
replicated customer update --customer cus_abcdef123456 --channel stable

# Enable airgap installations for a customer
replicated customer update --customer cus_abcdef123456 --airgap

# Update multiple attributes at once
replicated customer update --customer cus_abcdef123456 --name "Updated Corp" --type paid --channel enterprise --airgap --snapshot

# Set an expiration date for a customer's license
replicated customer update --customer cus_abcdef123456 --expires-in 8760h

# Set the license to expire at a specific date and time
replicated customer update --customer cus_abcdef123456 --expires-at 2027-01-31T00:00:00Z

# Update a customer and output the result in JSON format
replicated customer update --customer cus_abcdef123456 --name "JSON Corp" --output json`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return r.updateCustomer(cmd, opts)
		},
		SilenceUsage:  false,
		SilenceErrors: false,
	}

	parent.AddCommand(cmd)

	cmd.Flags().StringVar(&opts.CustomerID, "customer", "", "The ID of the customer to update")
	cmd.Flags().StringVar(&opts.Name, "name", "", "Name of the customer")
	cmd.Flags().StringVar(&opts.CustomID, "custom-id", "", "Set a custom customer ID to more easily tie this customer record to your external data systems")
	cmd.Flags().StringVar(&opts.Channel, "channel", "", "Release channel to which the customer should be assigned")
	cmd.Flags().DurationVar(&opts.ExpiryDuration, "expires-in", 0, "If set, an expiration date will be set on the license. Supports Go durations like '72h' or '3600m'")
	cmd.Flags().StringVar(&opts.ExpiresAt, "expires-at", "", "If set, the license will expire at this date. Accepts RFC3339 timestamps like '2027-01-31T15:04:05Z' or dates like '2027-01-31' (midnight UTC)")
	cmd.Flags().BoolVar(&opts.EnsureChannel, "ensure-channel", false, "If set, channel will be created if it does not exist.")
	cmd.Flags().BoolVar(&opts.IsAirgapEnabled, "airgap", false, "If set, the license will allow airgap installs.")
	cmd.Flags().BoolVar(&opts.IsGitopsSupported, "gitops", false, "If set, the license will allow the GitOps usage.")
	cmd.Flags().BoolVar(&opts.IsSnapshotSupported, "snapshot", false, "If set, the license will allow Snapshots.")
	cmd.Flags().BoolVar(&opts.IsKotsInstallEnabled, "kots-install", true, "If set, the license will allow KOTS install. Otherwise license will allow Helm CLI installs only.")
	cmd.Flags().BoolVar(&opts.IsHelmInstallEnabled, "helm-install", false, "If set, the license will allow Helm installs.")
	cmd.Flags().BoolVar(&opts.IsKurlInstallEnabled, "kurl-install", false, "If set, the license will allow kURL installs.")
	cmd.Flags().BoolVar(&opts.IsEmbeddedClusterDownloadEnabled, "embedded-cluster-download", false, "If set, the license will allow Embedded Cluster downloads.")
	cmd.Flags().BoolVar(&opts.IsEmbeddedClusterMultinodeEnabled, "embedded-cluster-multinode", true, "If set, users can add nodes to Embedded Cluster instances.")
	cmd.Flags().BoolVar(&opts.IsGeoaxisSupported, "geo-axis", false, "If set, the license will allow Geo Axis usage.")
	cmd.Flags().BoolVar(&opts.IsHelmVMDownloadEnabled, "helmvm-cluster-download", false, "If set, the license will allow helmvm cluster downloads.")
	cmd.Flags().BoolVar(&opts.IsIdentityServiceSupported, "identity-service", false, "If set, the license will allow Identity Service usage.")
	cmd.Flags().BoolVar(&opts.IsSupportBundleUploadEnabled, "support-bundle-upload", false, "If set, the license will allow uploading support bundles.")
	cmd.Flags().BoolVar(&opts.IsDeveloperModeEnabled, "developer-mode", false, "If set, Replicated SDK installed in dev mode will use mock data.")
	cmd.Flags().StringVar(&opts.Email, "email", "", "Email address of the customer that is to be updated.")
	cmd.Flags().StringVar(&opts.Type, "type", "", "The license type to update. One of: dev|trial|paid|community|test")

	cmd.MarkFlagRequired("customer")
	cmd.MarkFlagsMutuallyExclusive("expires-in", "expires-at")

	return cmd
}

func (r *runners) updateCustomer(cmd *cobra.Command, opts updateCustomerOpts) (err error) {
	defer func() {
		printIfError(cmd, err)
	}()

	if !r.hasApp() {
		return errors.New("no app specified")
	}

	if opts.CustomerID == "" {
		return errors.New("missing or invalid parameters: customer")
	}

	if opts.EnsureChannel && !cmd.Flags().Changed("channel") {
		return errors.New("--ensure-channel requires --channel")
	}

	if !hasCustomerUpdate(cmd) {
		return errors.New("at least one customer field must be specified")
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

	if cmd.Flags().Changed("type") {
		// This validation also occurs in the API, but fail fast when possible.
		if err := validateCustomerType(opts.Type); err != nil {
			return errors.Wrap(err, "validate customer type")
		}
		if opts.Type == "test" && opts.ExpiryDuration > time.Hour*48 {
			return errors.New("test licenses cannot be updated with an expiration date greater than 48 hours")
		}
		if opts.Type == "paid" {
			opts.Type = "prod"
		}
	}

	if cmd.Flags().Changed("expires-in") && opts.ExpiryDuration <= 0 {
		return errors.New("--expires-in must be greater than zero")
	}

	updateOpts := kotsclient.UpdateCustomerOpts{
		LicenseType: opts.Type,
	}

	if cmd.Flags().Changed("name") {
		updateOpts.Name = &opts.Name
	}
	if cmd.Flags().Changed("custom-id") {
		updateOpts.CustomID = &opts.CustomID
	}
	if cmd.Flags().Changed("expires-in") {
		updateOpts.ExpiresAtDuration = &opts.ExpiryDuration
	}
	if cmd.Flags().Changed("expires-at") {
		updateOpts.ExpiresAt = &expiresAt
	}
	if cmd.Flags().Changed("airgap") {
		updateOpts.IsAirgapEnabled = &opts.IsAirgapEnabled
	}
	if cmd.Flags().Changed("gitops") {
		updateOpts.IsGitopsSupported = &opts.IsGitopsSupported
	}
	if cmd.Flags().Changed("snapshot") {
		updateOpts.IsSnapshotSupported = &opts.IsSnapshotSupported
	}
	if cmd.Flags().Changed("kots-install") {
		updateOpts.IsKotsInstallEnabled = &opts.IsKotsInstallEnabled
	}
	if cmd.Flags().Changed("helm-install") {
		updateOpts.IsHelmInstallEnabled = &opts.IsHelmInstallEnabled
	}
	if cmd.Flags().Changed("kurl-install") {
		updateOpts.IsKurlInstallEnabled = &opts.IsKurlInstallEnabled
	}
	if cmd.Flags().Changed("embedded-cluster-download") {
		updateOpts.IsEmbeddedClusterDownloadEnabled = &opts.IsEmbeddedClusterDownloadEnabled
	}
	if cmd.Flags().Changed("embedded-cluster-multinode") {
		updateOpts.IsEmbeddedClusterMultinodeEnabled = &opts.IsEmbeddedClusterMultinodeEnabled
	}
	if cmd.Flags().Changed("geo-axis") {
		updateOpts.IsGeoaxisSupported = &opts.IsGeoaxisSupported
	}
	if cmd.Flags().Changed("helmvm-cluster-download") {
		updateOpts.IsHelmVMDownloadEnabled = &opts.IsHelmVMDownloadEnabled
	}
	if cmd.Flags().Changed("identity-service") {
		updateOpts.IsIdentityServiceSupported = &opts.IsIdentityServiceSupported
	}
	if cmd.Flags().Changed("support-bundle-upload") {
		updateOpts.IsSupportBundleUploadEnabled = &opts.IsSupportBundleUploadEnabled
	}
	if cmd.Flags().Changed("developer-mode") {
		updateOpts.IsDeveloperModeEnabled = &opts.IsDeveloperModeEnabled
	}
	if cmd.Flags().Changed("email") {
		updateOpts.Email = &opts.Email
	}

	currentCustomer, err := r.resolveCustomer(opts.CustomerID, false)
	if err != nil {
		return err
	}
	if currentCustomer.ID == "" {
		return errors.New("resolved customer has no ID")
	}
	if cmd.Flags().Changed("channel") {

		getOrCreateChannelOptions := client.GetOrCreateChannelOptions{
			AppID:          r.appID,
			NameOrID:       opts.Channel,
			Description:    "",
			CreateIfAbsent: opts.EnsureChannel,
		}

		channel, err := r.api.GetOrCreateChannelByName(getOrCreateChannelOptions)
		if err != nil {
			return errors.Wrap(err, "get channel")
		}

		updateOpts.AddChannels = []kotsclient.CustomerChannel{{
			ID:        channel.ID,
			IsDefault: true,
		}}
		for _, currentChannel := range currentCustomer.Channels {
			if currentChannel.ID != channel.ID {
				updateOpts.RemoveChannels = append(updateOpts.RemoveChannels, currentChannel.ID)
			}
		}
	}

	customer, err := r.api.UpdateCustomer(currentCustomer.ID, updateOpts)
	if err != nil {
		return errors.Wrap(err, "update customer")
	}

	err = print.Customer(r.outputFormat, r.w, customer)
	if err != nil {
		return errors.Wrap(err, "print customer")
	}

	return nil
}

func hasCustomerUpdate(cmd *cobra.Command) bool {
	for _, flagName := range customerUpdateFieldFlags {
		if cmd.Flags().Changed(flagName) {
			return true
		}
	}
	return false
}
