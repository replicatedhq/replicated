package api

import (
	"context"
	"net/http"

	"github.com/replicatedhq/replicated/pkg/types"
)

type ListVMVersionsResponse struct {
	Versions []*types.VMVersion `json:"vm-versions"`
}

func (c *Client) ListVMVersions(ctx context.Context) ([]*types.VMVersion, error) {
	versions := ListVMVersionsResponse{}
	err := c.DoJSON(ctx, "GET", "/v3/vm/versions", http.StatusOK, nil, &versions)
	if err != nil {
		return nil, err
	}
	return versions.Versions, nil
}
