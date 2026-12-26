package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"errors"

	"github.com/replicatedhq/replicated/pkg/types"
)

type UpgradeClusterRequest struct {
	KubernetesVersion string `json:"kubernetes_version"`
}

type UpgradeClusterResponse struct {
	Cluster                *types.Cluster    `json:"cluster"`
	Errors                 []string          `json:"errors"`
	SupportedDistributions map[string]string `json:"supported_distributions"`
}

type UpgradeClusterOpts struct {
	KubernetesVersion string
	DryRun            bool
}

func (c *Client) UpgradeCluster(ctx context.Context, clusterID string, opts UpgradeClusterOpts) (*types.Cluster, *ClusterValidationError, error) {
	req := UpgradeClusterRequest{
		KubernetesVersion: opts.KubernetesVersion,
	}

	if opts.DryRun {
		ve, err := c.doUpgradeClusterDryRunRequest(ctx, clusterID, req)
		return nil, ve, err
	}
	return c.doUpgradeClusterRequest(ctx, clusterID, req)
}

func (c *Client) doUpgradeClusterRequest(ctx context.Context, clusterID string, req UpgradeClusterRequest) (*types.Cluster, *ClusterValidationError, error) {
	resp := UpgradeClusterResponse{}
	endpoint := fmt.Sprintf("/v3/cluster/%s/upgrade", clusterID)
	err := c.DoJSON(ctx, "POST", endpoint, http.StatusOK, req, &resp)
	if err != nil {
		// if err is APIError and the status code is 400, then we have a validation error
		// and we can return the validation error
		var apiErr APIError
		if errors.As(err, &apiErr) {
			if apiErr.StatusCode == http.StatusBadRequest {
				veResp := &ClusterValidationError{}
				if jsonErr := json.Unmarshal(apiErr.Body, veResp); jsonErr != nil {
					return nil, nil, fmt.Errorf("unmarshal validation error response: %w", err)
				}
				return nil, veResp, nil
			}
		}
		return nil, nil, err
	}

	return resp.Cluster, nil, nil
}

func (c *Client) doUpgradeClusterDryRunRequest(ctx context.Context, clusterID string, req UpgradeClusterRequest) (*ClusterValidationError, error) {
	resp := ClusterValidationError{}
	endpoint := fmt.Sprintf("/v3/cluster/%s/upgrade?dry-run=true", clusterID)
	err := c.DoJSON(ctx, "POST", endpoint, http.StatusOK, req, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}
