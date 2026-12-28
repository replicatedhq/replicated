package customer

import (
	"context"
	"fmt"

	"github.com/replicatedhq/replicated/cli/internal/cmdutil"

	"github.com/pkg/errors"
	"github.com/spf13/cobra"

	"github.com/replicatedhq/replicated/cli/print"
	"github.com/replicatedhq/replicated/pkg/types"
)

func (r *Commands) InitCustomersInspectCommand(parent *cobra.Command) *cobra.Command {
	var (
		customer string
	)
	cmd := &cobra.Command{
		Use:   "inspect CUSTOMER",
		Short: "Show detailed information about a specific customer",
		Long: `The inspect command provides comprehensive details about a customer.

	This command retrieves and displays full information about a specified customer,
	including their assigned channels, registry information, and other relevant attributes.
	It's useful for getting an in-depth view of a customer's configuration and status.

	You must specify the customer using either their name or ID.`,
		Example: `# Inspect a customer by ID
replicated customer inspect cus_abcdef123456

# Inspect a customer by name
replicated customer inspect "Acme Inc"

# Inspect a customer and output in JSON format
replicated customer inspect cus_abcdef123456 --output json

# Inspect a customer for a specific app (if you have multiple apps)
replicated customer inspect --app myapp "Acme Inc"`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return r.inspectCustomer(cmd, customer)
		},
		SilenceUsage: true,
	}
	parent.AddCommand(cmd)
	bindCustomerSelector(cmd, &customer)

	return cmd
}

func (r *Commands) inspectCustomer(cmd *cobra.Command, customer string) error {
	if !r.HasApp() {
		return cmdutil.ErrNoApp
	}

	if customer == "" {
		return errors.Errorf("missing or invalid parameters: customer")
	}

	c, err := r.API.GetCustomerByNameOrId(cmd.Context(), r.AppID, customer)
	if err != nil {
		return errors.Wrapf(err, "get customer %q", customer)
	}

	ch, err := r.customerChannel(cmd.Context(), c)
	if err != nil {
		return errors.Wrap(err, "get customer channel")
	}

	regHost, err := r.registryHostname(cmd.Context(), c, ch)
	if err != nil {
		return errors.Wrapf(err, "get registry hostname for customer %q", customer)
	}

	if err = print.CustomerAttrs(r.OutputFormat, r.Writer, r.AppSlug, ch, regHost, c); err != nil {
		return errors.Wrap(err, "print customer attrs")
	}

	return nil
}

func (r *Commands) customerChannel(ctx context.Context, customer *types.Customer) (*types.KotsChannel, error) {
	var ch *types.Channel
	if len(customer.Channels) == 0 {
		return nil, nil
	}
	if len(customer.Channels) > 1 {
		fmt.Fprintln(r.Stderr, "WARNING: customer has multiple channels, using first channel")
	}
	ch = &customer.Channels[0]

	channel, err := r.API.GetKotsChannelMetadata(ctx, r.AppID, ch.ID)
	if err != nil {
		return nil, errors.Wrapf(err, "list channels for customer %q", customer.Name)
	}

	return channel, nil
}

func (r *Commands) registryHostname(ctx context.Context, customer *types.Customer, ch *types.KotsChannel) (string, error) {
	if ch != nil && ch.CustomHostNameOverrides.Registry.Hostname != "" {
		return ch.CustomHostNameOverrides.Registry.Hostname, nil
	}

	defaultCustomHostName, err := r.getDefaultCustomRegistryHostName(ctx)
	if err != nil {
		return "", err
	}

	if defaultCustomHostName != "" {
		return defaultCustomHostName, nil
	}

	if ch != nil && ch.ReplicatedRegistryDomain != "" {
		return ch.ReplicatedRegistryDomain, nil
	}

	envHostName := r.RegistryOrigin
	if envHostName != "" {
		return envHostName, nil
	}

	return "registry.replicated.com", nil
}

func (r *Commands) getDefaultCustomRegistryHostName(ctx context.Context) (string, error) {

	customHostnames, err := r.API.ListCustomHostnames(ctx, r.AppID)
	if err != nil {
		return "", err
	}

	for _, h := range customHostnames.Registry {
		if h.IsDefault {
			return h.Hostname, nil
		}
	}

	return "", nil
}
