package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"errors"

	"github.com/replicatedhq/replicated/pkg/types"
)

type CreateNetworkRequest struct {
	Name   string `json:"name"`
	TTL    string `json:"ttl"`
	Policy string `json:"policy,omitempty"`
}

type CreateNetworkResponse struct {
	Network *types.Network `json:"network"`
	Errors  []string       `json:"errors"`
}

type CreateNetworkDryRunResponse struct {
	TTL   *string                 `json:"ttl"`
	Error CreateNetworkErrorError `json:"error"`
}

type CreateNetworkOpts struct {
	Name   string
	TTL    string
	Policy string
	DryRun bool
}

type CreateNetworkErrorResponse struct {
	Error CreateNetworkErrorError `json:"error"`
}

type CreateNetworkErrorError struct {
	Message string `json:"message"`
}

func (c *Client) CreateNetwork(ctx context.Context, opts CreateNetworkOpts) (*types.Network, *CreateNetworkErrorError, error) {
	req := CreateNetworkRequest{
		Name:   opts.Name,
		TTL:    opts.TTL,
		Policy: opts.Policy,
	}

	if opts.DryRun {
		return c.doCreateNetworkDryRunRequest(ctx, req)
	}
	return c.doCreateNetworkRequest(ctx, req)
}

func (c *Client) doCreateNetworkRequest(ctx context.Context, req CreateNetworkRequest) (*types.Network, *CreateNetworkErrorError, error) {
	resp := CreateNetworkResponse{}
	endpoint := "/v3/network"
	err := c.DoJSON(ctx, "POST", endpoint, http.StatusCreated, req, &resp)
	if err != nil {
		// if err is APIError and the status code is 400, then we have a validation error
		// and we can return the validation error
		var apiErr APIError
		if errors.As(err, &apiErr) {
			if apiErr.StatusCode == http.StatusBadRequest {
				veResp := &CreateNetworkErrorResponse{}
				if jsonErr := json.Unmarshal(apiErr.Body, veResp); jsonErr != nil {
					return nil, nil, fmt.Errorf("unmarshal validation error response: %w", err)
				}
				return nil, &veResp.Error, nil
			}
		}

		return nil, nil, err
	}

	return resp.Network, nil, nil
}

func (c *Client) doCreateNetworkDryRunRequest(ctx context.Context, req CreateNetworkRequest) (*types.Network, *CreateNetworkErrorError, error) {
	resp := CreateNetworkDryRunResponse{}
	endpoint := "/v3/network?dry-run=true"
	err := c.DoJSON(ctx, "POST", endpoint, http.StatusOK, req, &resp)
	if err != nil {
		return nil, nil, err
	}

	if resp.Error.Message != "" {
		return nil, &resp.Error, nil
	}
	return &types.Network{
		TTL: *resp.TTL,
	}, nil, nil
}
