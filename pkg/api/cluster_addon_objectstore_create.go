package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"errors"

	"github.com/replicatedhq/replicated/pkg/types"
)

type CreateClusterAddonObjectStoreOpts struct {
	ClusterID string
	Bucket    string
	DryRun    bool
}

type CreateClusterAddonObjectStoreRequest struct {
	Bucket string `json:"bucket"`
}

type CreateClusterAddonObjectStoreResponse struct {
	Addon *types.ClusterAddon `json:"addon"`
}

type CreateClusterAddonErrorResponse struct {
	Message string `json:"message"`
}

func (c *Client) CreateClusterAddonObjectStore(ctx context.Context, opts CreateClusterAddonObjectStoreOpts) (*types.ClusterAddon, error) {
	req := CreateClusterAddonObjectStoreRequest{
		Bucket: opts.Bucket,
	}
	return c.doCreateClusterAddonObjectStoreRequest(ctx, opts.ClusterID, req, opts.DryRun)
}

func (c *Client) doCreateClusterAddonObjectStoreRequest(ctx context.Context, clusterID string, req CreateClusterAddonObjectStoreRequest, dryRun bool) (*types.ClusterAddon, error) {
	resp := CreateClusterAddonObjectStoreResponse{}
	endpoint := fmt.Sprintf("/v3/cluster/%s/addons/objectstore", clusterID)
	if dryRun {
		endpoint = fmt.Sprintf("%s?dry-run=true", endpoint)
	}
	err := c.DoJSON(ctx, "POST", endpoint, http.StatusCreated, req, &resp)
	if err != nil {
		// if err is APIError and the status code is 400, then we have a validation error
		// and we can return the validation error
		var apiErr APIError
		if errors.As(err, &apiErr) {
			if apiErr.StatusCode == http.StatusBadRequest {
				errResp := &CreateClusterAddonErrorResponse{}
				if jsonErr := json.Unmarshal(apiErr.Body, errResp); jsonErr != nil {
					return nil, fmt.Errorf("unmarshal error response: %w", err)
				}
				return nil, errors.New(errResp.Message)
			}
		}

		return nil, err
	}

	return resp.Addon, nil
}
