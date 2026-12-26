package api

import (
	"context"
	"fmt"
	"net/http"
)

func (c *Client) DeletePolicy(ctx context.Context, id string) error {
	endpoint := fmt.Sprintf("/v3/policy/%s", id)
	return c.DoJSON(ctx, "DELETE", endpoint, http.StatusOK, nil, nil)
}
