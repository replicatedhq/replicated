package api

import (
	"context"
	"net/http"

	"github.com/replicatedhq/replicated/pkg/types"
)

type ListClusterVersionsResponse struct {
	Clusters []*types.ClusterVersion `json:"cluster-versions"`
}

func (c *Client) ListClusterVersions(ctx context.Context) ([]*types.ClusterVersion, error) {
	clusters := ListClusterVersionsResponse{}
	err := c.DoJSON(ctx, "GET", "/v3/cluster/versions", http.StatusOK, nil, &clusters)
	if err != nil {
		return nil, err
	}
	return clusters.Clusters, nil
}
