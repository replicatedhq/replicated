package customer

import (
	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/cli/internal/cmdutil"
	"github.com/replicatedhq/replicated/cli/print"
	"github.com/replicatedhq/replicated/pkg/types"
	"github.com/spf13/cobra"
)

func (r *Commands) InitCustomersLSCommand(parent *cobra.Command) *cobra.Command {
	var (
		appVersion  string
		includeTest bool
	)

	customersLsCmd := &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Args:    cobra.NoArgs,
		Short:   "List customers for the current application",
		Long: `List customers associated with the current application.

This command displays information about customers linked to your application.
By default, it shows all non-test customers. You can use flags to:
- Filter customers by a specific app version
- Include test customers in the results
- Change the output format (table or JSON)

The command requires an app to be set using the --app flag.`,
		Example: `# List all customers for the current application
replicated customer list --app myapp
# Output results in JSON format
replicated customer list --app myapp --output json

# Combine multiple flags
replicated customer list --app myapp --output json`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return r.listCustomers(cmd, appVersion, includeTest)
		},
	}

	parent.AddCommand(customersLsCmd)
	cmdutil.AddListOptions(customersLsCmd, "name, id")
	customersLsCmd.Flags().StringVar(&appVersion, "app-version", "", "Filter customers by a specific app version")
	customersLsCmd.Flags().BoolVar(&includeTest, "include-test", false, "Include test customers in the results")

	return customersLsCmd
}

func (r *Commands) listCustomers(cmd *cobra.Command, appVersion string, includeTest bool) error {
	if !r.HasApp() {
		return errors.New("no app specified")
	}

	if appVersion == "" {
		customers, err := r.API.ListCustomers(cmd.Context(), r.AppID, includeTest)
		if err != nil {
			return errors.Wrap(err, "list customers")
		}
		customers = cmdutil.ListRows(cmdutil.ReadListOptions(cmd), customers, func(x types.Customer) cmdutil.ListKey { return cmdutil.ListKey{Name: x.Name, ID: x.ID} })
		return print.Customers(r.OutputFormat, r.Writer, customers)
	} else {
		customers, err := r.API.ListCustomersByAppAndVersion(cmd.Context(), r.AppID, appVersion)
		if err != nil && r.OutputFormat == "json" {
			return print.CustomersWithInstances(r.OutputFormat, r.Writer, customers)
		} else if err != nil {
			return errors.Wrap(err, "list customers by app and app version")
		}
		customers = cmdutil.ListRows(cmdutil.ReadListOptions(cmd), customers, func(x types.Customer) cmdutil.ListKey { return cmdutil.ListKey{Name: x.Name, ID: x.ID} })
		return print.CustomersWithInstances(r.OutputFormat, r.Writer, customers)
	}
}
