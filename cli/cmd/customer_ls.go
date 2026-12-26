package cmd

import (
	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/cli/print"
	"github.com/replicatedhq/replicated/pkg/types"
	"github.com/spf13/cobra"
)

func (r *runners) InitCustomersLSCommand(parent *cobra.Command) *cobra.Command {
	var (
		appVersion  string
		includeTest bool
	)

	customersLsCmd := &cobra.Command{
		Use:     "ls",
		Args:    cobra.NoArgs,
		Aliases: []string{"list"},
		Short:   "List customers for the current application",
		Long: `List customers associated with the current application.

This command displays information about customers linked to your application.
By default, it shows all non-test customers. You can use flags to:
- Filter customers by a specific app version
- Include test customers in the results
- Change the output format (table or JSON)

The command requires an app to be set using the --app flag.`,
		Example: `# List all customers for the current application
replicated customer ls --app myapp
# Output results in JSON format
replicated customer ls --app myapp --output json

# Combine multiple flags
replicated customer ls --app myapp --output json`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return r.listCustomers(cmd, appVersion, includeTest)
		},
	}

	parent.AddCommand(customersLsCmd)
	addListOptions(customersLsCmd, "name, id")
	customersLsCmd.Flags().StringVar(&appVersion, "app-version", "", "Filter customers by a specific app version")
	customersLsCmd.Flags().BoolVar(&includeTest, "include-test", false, "Include test customers in the results")

	return customersLsCmd
}

func (r *runners) listCustomers(cmd *cobra.Command, appVersion string, includeTest bool) error {
	if !r.hasApp() {
		return errors.New("no app specified")
	}

	if appVersion == "" {
		customers, err := r.api.ListCustomers(r.appID, includeTest)
		if err != nil {
			return errors.Wrap(err, "list customers")
		}
		customers = listRows(readListOptions(cmd), customers, func(x types.Customer) listKey { return listKey{name: x.Name, id: x.ID} })
		return print.Customers(r.outputFormat, r.w, customers)
	} else {
		customers, err := r.api.ListCustomersByAppAndVersion(r.appID, appVersion)
		if err != nil && r.outputFormat == "json" {
			return print.CustomersWithInstances(r.outputFormat, r.w, customers)
		} else if err != nil {
			return errors.Wrap(err, "list customers by app and app version")
		}
		customers = listRows(readListOptions(cmd), customers, func(x types.Customer) listKey { return listKey{name: x.Name, id: x.ID} })
		return print.CustomersWithInstances(r.outputFormat, r.w, customers)
	}
}
