package api

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
)

func (c *Client) ArchiveCustomer(ctx context.Context, customerID string) error {
	err := c.DoJSON(ctx, "POST", fmt.Sprintf(`/v3/customer/%s/archive`, url.QueryEscape(customerID)), http.StatusNoContent, nil, nil)
	if err != nil {
		return err
	}
	return nil
}

func (c *Client) UnarchiveCustomer(ctx context.Context, customerID string) error {
	err := c.DoJSON(ctx, "POST", fmt.Sprintf(`/v3/customer/%s/unarchive`, url.QueryEscape(customerID)), http.StatusNoContent, nil, nil)
	if err != nil {
		return err
	}
	return nil
}
