package client

import (
	"github.com/replicatedhq/replicated/pkg/kotsclient"
	"github.com/replicatedhq/replicated/pkg/types"
)

func (c *Client) ListCustomers(appID string, includeTest bool) ([]types.Customer, error) {
	return c.KotsClient.ListCustomers(appID, includeTest)
}

// list customers by app and app version
func (c *Client) ListCustomersByAppAndVersion(appID string, appVersion string) ([]types.Customer, error) {
	return c.KotsClient.ListCustomersByAppAndVersion(appID, appVersion)
}

func (c *Client) CreateCustomer(opts kotsclient.CreateCustomerOpts) (*types.Customer, error) {
	return c.KotsClient.CreateCustomer(opts)
}

func (c *Client) UpdateCustomer(customerID string, opts kotsclient.UpdateCustomerOpts) (*types.Customer, error) {
	return c.KotsClient.UpdateCustomer(customerID, opts)
}

func (c *Client) GetCustomerByNameOrId(appID, nameOrId string) (*types.Customer, error) {
	return c.KotsClient.GetCustomerByNameOrId(appID, nameOrId)
}

func (c *Client) GetCustomerByID(customerID string) (*types.Customer, error) {
	return c.KotsClient.GetCustomerByID(customerID)
}

func (c *Client) GetCustomerByName(app string, name string) (*types.Customer, error) {
	return c.KotsClient.GetCustomerByName(app, name)
}

func (c *Client) GetArchivedCustomerByName(app string, name string) (*types.Customer, error) {
	return c.KotsClient.GetArchivedCustomerByName(app, name)
}

func (c *Client) DownloadLicense(appID string, customerID string) ([]byte, error) {
	return c.KotsClient.DownloadLicense(appID, customerID)
}

func (c *Client) ArchiveCustomer(customerID string) error {
	return c.KotsClient.ArchiveCustomer(customerID)
}

func (c *Client) UnarchiveCustomer(customerID string) error {
	return c.KotsClient.UnarchiveCustomer(customerID)
}
