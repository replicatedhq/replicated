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

type ListVMsResponse struct {
	VMs      []*types.VM `json:"vms"`
	TotalVMs int         `json:"totalVMs"`
}

func (c *Client) ListVMs(ctx context.Context, includeTerminated bool, startTime *time.Time, endTime *time.Time) ([]*types.VM, error) {
	allVMs := []*types.VM{}
	page := 0
	for {
		vms := ListVMsResponse{}

		v := url.Values{}
		if startTime != nil {
			v.Set("start-time", startTime.Format(time.RFC3339))
		}
		if endTime != nil {
			v.Set("end-time", endTime.Format(time.RFC3339))
		}
		v.Set("currentPage", strconv.Itoa(page))
		v.Set("show-terminated", strconv.FormatBool(includeTerminated))
		url := fmt.Sprintf("/v3/vms?%s", v.Encode())
		err := c.DoJSON(ctx, "GET", url, http.StatusOK, nil, &vms)
		if err != nil {
			return nil, errors.Wrapf(err, "list vms page %d", page)
		}

		allVMs = append(allVMs, vms.VMs...)
		if len(vms.VMs) == 0 || (vms.TotalVMs > 0 && len(allVMs) >= vms.TotalVMs) {
			break
		}
		page = page + 1
	}
	return allVMs, nil
}
