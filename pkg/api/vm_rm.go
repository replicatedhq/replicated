package api

import (
	"context"
	"fmt"
	"net/http"
)

type RemoveVMRequest struct {
	ID string `json:"id"`
}

type RemoveVMResponse struct {
	Error string `json:"error"`
}

func (c *Client) RemoveVM(ctx context.Context, id string) error {
	resp := RemoveClusterResponse{}

	url := fmt.Sprintf("/v3/vm/%s", id)
	err := c.DoJSON(ctx, "DELETE", url, http.StatusOK, nil, &resp)
	if err != nil {
		return err
	}
	return nil
}
