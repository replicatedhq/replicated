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

type ListClustersResponse struct {
	Clusters      []*types.Cluster `json:"clusters"`
	TotalClusters int              `json:"totalClusters"`
}

func (c *Client) ListClusters(ctx context.Context, includeTerminated bool, startTime *time.Time, endTime *time.Time) ([]*types.Cluster, error) {
	allClusters := []*types.Cluster{}
	page := 0
	for {
		clusters := ListClustersResponse{}

		v := url.Values{}
		if startTime != nil {
			v.Set("start-time", startTime.Format(time.RFC3339))
		}
		if endTime != nil {
			v.Set("end-time", endTime.Format(time.RFC3339))
		}
		v.Set("currentPage", strconv.Itoa(page))
		v.Set("show-terminated", strconv.FormatBool(includeTerminated))
		url := fmt.Sprintf("/v3/clusters?%s", v.Encode())
		err := c.DoJSON(ctx, "GET", url, http.StatusOK, nil, &clusters)
		if err != nil {
			return nil, errors.Wrapf(err, "list clusters page %d", page)
		}

		allClusters = append(allClusters, clusters.Clusters...)
		if len(clusters.Clusters) == 0 || (clusters.TotalClusters > 0 && len(allClusters) >= clusters.TotalClusters) {
			break
		}
		page = page + 1
	}
	return allClusters, nil
}
