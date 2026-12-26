package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/replicatedhq/replicated/pkg/types"
)

func (c *Client) GetNetworkReport(ctx context.Context, id string) (*types.NetworkReport, error) {
	return c.GetNetworkReportAfter(ctx, id, nil)
}

func (c *Client) GetNetworkReportAfter(ctx context.Context, id string, after *time.Time) (*types.NetworkReport, error) {
	urlPath := fmt.Sprintf("/v3/network/%s/report", id)
	v := url.Values{}
	if after != nil {
		v.Set("after", after.Format(time.RFC3339Nano))
	}
	if len(v) > 0 {
		urlPath = fmt.Sprintf("%s?%s", urlPath, v.Encode())
	}

	// Get raw response as map
	var rawResponse map[string]interface{}
	err := c.DoJSON(ctx, "GET", urlPath, http.StatusOK, nil, &rawResponse)
	if err != nil {
		return nil, err
	}

	// Extract events array
	eventsRaw, ok := rawResponse["events"].([]interface{})
	if !ok {
		return &types.NetworkReport{Events: []*types.NetworkEventData{}}, nil
	}

	// Parse each event using json.Unmarshal
	var events []*types.NetworkEventData
	for _, eventRaw := range eventsRaw {
		// Convert to JSON bytes
		eventBytes, err := json.Marshal(eventRaw)
		if err != nil {
			continue // Skip malformed events
		}

		// Unmarshal into NetworkEventData
		var eventData types.NetworkEventData
		if err := json.Unmarshal(eventBytes, &eventData); err != nil {
			continue // Skip malformed events
		}

		events = append(events, &eventData)
	}

	return &types.NetworkReport{Events: events}, nil
}

func (c *Client) GetNetworkReportSummary(ctx context.Context, id string) (*types.NetworkReportSummary, error) {
	urlPath := fmt.Sprintf("/v3/network/%s/report/summary", id)

	type summaryResp struct {
		*types.NetworkReportSummary
		Error string `json:"error,omitempty"`
	}
	resp := &summaryResp{}
	if err := c.DoJSON(ctx, "GET", urlPath, http.StatusOK, nil, resp); err != nil {
		return nil, err
	}

	if resp.Error != "" {
		return nil, fmt.Errorf("error from api: %v", resp.Error)
	}

	return resp.NetworkReportSummary, nil
}
