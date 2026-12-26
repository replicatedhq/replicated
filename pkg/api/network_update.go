package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"errors"

	"github.com/replicatedhq/replicated/pkg/types"
)

type UpdateNetworkRequest struct {
	Policy        string `json:"policy"`
	CollectReport *bool  `json:"collect_report,omitempty"`
}

type UpdateNetworkResponse struct {
	Network *types.Network `json:"network"`
	Errors  []string       `json:"errors"`
}

type UpdateNetworkOpts struct {
	Policy        string `json:"policy"`
	CollectReport *bool  `json:"collect_report,omitempty"`
}

type UpdateNetworkErrorResponse struct {
	Error struct {
		Message string `json:"message"`
	}
}

// UpdateNetworkPolicy updates a network's policy setting
func (c *Client) UpdateNetwork(ctx context.Context, networkID string, opts UpdateNetworkOpts) (*types.Network, error) {
	req := UpdateNetworkRequest{
		Policy:        opts.Policy,
		CollectReport: opts.CollectReport,
	}
	return c.doUpdateNetworkRequest(ctx, networkID, req)
}

func (c *Client) doUpdateNetworkRequest(ctx context.Context, networkID string, req UpdateNetworkRequest) (*types.Network, error) {
	resp := UpdateNetworkResponse{}
	endpoint := fmt.Sprintf("/v3/network/%s/update", networkID)
	err := c.DoJSON(ctx, "PUT", endpoint, http.StatusOK, req, &resp)
	if err != nil {
		var apiErr APIError
		if errors.As(err, &apiErr) {
			if apiErr.StatusCode == http.StatusBadRequest {
				errResp := &UpdateNetworkErrorResponse{}
				if jsonErr := json.Unmarshal(apiErr.Body, errResp); jsonErr != nil {
					return nil, fmt.Errorf("unmarshal error response: %w", err)
				}
				return nil, errors.New(errResp.Error.Message)
			}
		}
		return nil, err
	}

	return resp.Network, nil
}
