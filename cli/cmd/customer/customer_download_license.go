package customer

import (
	"os"

	"github.com/replicatedhq/replicated/cli/internal/cmdutil"

	"github.com/pkg/errors"
	"github.com/spf13/cobra"
)

func (r *Commands) InitCustomersDownloadLicenseCommand(parent *cobra.Command) *cobra.Command {
	var (
		customer string
		output   string
	)

	cmd := &cobra.Command{
		Use:   "download-license CUSTOMER",
		Short: "Download a customer's license",
		Long: `The download-license command allows you to retrieve and save a customer's license.

This command fetches the license for a specified customer and either outputs it
to stdout or saves it to a file. The license contains crucial information about
the customer's subscription and usage rights.

You must specify the customer using either their name or ID.`,
		Example: `# Download license for a customer by ID and output to stdout
replicated customer download-license cus_abcdef123456

# Download license for a customer by name and save to a file
replicated customer download-license "Acme Inc" --output-file license.yaml

# Download license for a customer in a specific app (if you have multiple apps)
replicated customer download-license --app myapp "Acme Inc" --output-file license.yaml`,
		Args: func(cmd *cobra.Command, args []string) error {
			if cmd.Flags().Changed("customer") {
				return cobra.NoArgs(cmd, args)
			}
			return cobra.ExactArgs(1)(cmd, args)
		},
		RunE: func(cmd *cobra.Command, args []string) (err error) {
			if len(args) == 1 {
				customer = args[0]
			}
			return r.downloadCustomerLicense(cmd, customer, output)
		},
		SilenceUsage: true,
	}
	parent.AddCommand(cmd)
	cmd.Flags().StringVar(&customer, "customer", "", "The Customer Name or ID")
	cmd.Flags().StringVar(&output, "output-file", "-", "Path to output license to. Defaults to stdout")
	cmd.Flags().MarkHidden("customer")

	return cmd
}

func (r *Commands) downloadCustomerLicense(cmd *cobra.Command, customer string, output string) error {
	if !r.HasApp() {
		return cmdutil.ErrNoApp
	}

	if customer == "" {
		return errors.New("customer is required")
	}
	c, err := r.API.GetCustomerByNameOrId(cmd.Context(), r.AppID, customer)
	if err != nil {
		return errors.Wrapf(err, "find customer %q", customer)
	}

	license, err := r.API.DownloadLicense(cmd.Context(), r.AppID, c.ID)
	if err != nil {
		return errors.Wrapf(err, "download license for customer %q", c.Name)
	}

	if output == "-" {
		_, err = r.Stdout.Write(license)
		return err
	}

	return os.WriteFile(output, license, 0600)
}
