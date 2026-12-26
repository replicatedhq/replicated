package api

import (
	"context"
	"fmt"
	"net/http"
	"net/url"

	"github.com/replicatedhq/replicated/pkg/types"
)

type KOTSRegistryLogsResponse struct {
	RegistryLogs []types.RegistryLog `json:"logs"`
}

func (c *Client) LogsRegistry(ctx context.Context, hostname string) ([]types.RegistryLog, error) {
	resp := KOTSRegistryLogsResponse{}
	err := c.DoJSON(ctx, "GET", fmt.Sprintf(`/v3/external_registry/logs?endpoint=%s`, url.QueryEscape(hostname)), http.StatusOK, nil, &resp)
	if err != nil {
		return nil, err
	}
	return resp.RegistryLogs, nil
}
