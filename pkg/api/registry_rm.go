package api

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
)

func (c *Client) RemoveKOTSRegistry(ctx context.Context, endpoint string) error {
	err := c.DoJSON(ctx, "DELETE", fmt.Sprintf(`/v3/external_registry/%s`, url.QueryEscape(endpoint)), http.StatusNoContent, nil, nil)
	if err != nil {
		return err
	}
	return nil
}
