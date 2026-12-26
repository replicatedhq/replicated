package api

import (
	"context"
	"fmt"
	"net/http"

	"github.com/replicatedhq/replicated/pkg/types"
)

type ListClusterPortsResponse struct {
	Ports []*types.ClusterPort `json:"ports"`
}

func (c *Client) ListClusterPorts(ctx context.Context, clusterID string) ([]*types.ClusterPort, error) {
	resp := ListClusterPortsResponse{}
	err := c.DoJSON(ctx, "GET", fmt.Sprintf("/v3/cluster/%s/ports", clusterID), http.StatusOK, nil, &resp)
	if err != nil {
		return nil, err
	}

	return resp.Ports, nil
}
