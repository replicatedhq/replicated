package api

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
)

func (c *Client) ArchiveCustomer(customerID string) error {
	err := c.DoJSON(context.TODO(), "POST", fmt.Sprintf(`/v3/customer/%s/archive`, url.QueryEscape(customerID)), http.StatusNoContent, nil, nil)
	if err != nil {
		return err
	}
	return nil
}

func (c *Client) UnarchiveCustomer(customerID string) error {
	err := c.DoJSON(context.TODO(), "POST", fmt.Sprintf(`/v3/customer/%s/unarchive`, url.QueryEscape(customerID)), http.StatusNoContent, nil, nil)
	if err != nil {
		return err
	}
	return nil
}
