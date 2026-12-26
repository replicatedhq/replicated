package api

import (
	"context"
	"fmt"
	"net/http"
)

func (c *Client) DeleteVMAddon(ctx context.Context, vmID, addonID string) error {
	endpoint := fmt.Sprintf("/v3/vm/%s/addons/%s", vmID, addonID)
	err := c.DoJSON(ctx, "DELETE", endpoint, http.StatusNoContent, nil, nil)
	if err != nil {
		return err
	}

	return nil
}
