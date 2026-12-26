package api

import (
	"context"
	"net/http"

	"github.com/pkg/errors"
)

type modelsGetEndpointResponse struct {
	Endpoint string `json:"endpoint"`
}

func (c *Client) GetModelsEndpoint(ctx context.Context) (string, error) {
	var response = modelsGetEndpointResponse{}

	err := c.DoJSON(ctx, "GET", "/v3/models/endpoint", http.StatusOK, nil, &response)
	if err != nil {
		return "", errors.Wrap(err, "get endpoint")
	}

	return response.Endpoint, nil
}
