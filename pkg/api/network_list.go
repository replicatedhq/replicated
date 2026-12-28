package api

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/pkg/errors"

	"github.com/replicatedhq/replicated/pkg/types"
)

type ListNetworksResponse struct {
	Networks      []*types.Network `json:"networks"`
	TotalNetworks int              `json:"totalNetworks"`
}

func (c *Client) ListNetworks(ctx context.Context, includeTerminated bool, startTime *time.Time, endTime *time.Time) ([]*types.Network, error) {
	allNetworks := []*types.Network{}
	page := 0
	for {
		networks := ListNetworksResponse{}

		v := url.Values{}
		if startTime != nil {
			v.Set("start-time", startTime.Format(time.RFC3339))
		}
		if endTime != nil {
			v.Set("end-time", endTime.Format(time.RFC3339))
		}
		v.Set("currentPage", strconv.Itoa(page))
		v.Set("show-terminated", strconv.FormatBool(includeTerminated))
		url := fmt.Sprintf("/v3/networks?%s", v.Encode())
		err := c.DoJSON(ctx, "GET", url, http.StatusOK, nil, &networks)
		if err != nil {
			return nil, errors.Wrapf(err, "list networks page %d", page)
		}

		allNetworks = append(allNetworks, networks.Networks...)
		if len(networks.Networks) == 0 || (networks.TotalNetworks > 0 && len(allNetworks) >= networks.TotalNetworks) {
			break
		}
		page = page + 1
	}
	return allNetworks, nil
}
