package api

import (
	"context"
	"fmt"
	"net/http"
)

func (c *Client) DeleteCollection(ctx context.Context, collectionID string) error {
	endpoint := fmt.Sprintf("/v3/models/collection?collectionId=%s", collectionID)
	err := c.DoJSON(ctx, "DELETE", endpoint, http.StatusOK, nil, nil)
	if err != nil {
		return err
	}

	return nil
}
