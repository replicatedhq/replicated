package api

import (
	"context"
	"fmt"
	"net/http"
)

type RemoveClusterRequest struct {
	ID string `json:"id"`
}

type RemoveClusterResponse struct {
	Error string `json:"error"`
}

func (c *Client) RemoveCluster(ctx context.Context, id string) error {
	resp := RemoveClusterResponse{}

	url := fmt.Sprintf("/v3/cluster/%s", id)
	err := c.DoJSON(ctx, "DELETE", url, http.StatusOK, nil, &resp)
	if err != nil {
		return err
	}
	return nil
}
