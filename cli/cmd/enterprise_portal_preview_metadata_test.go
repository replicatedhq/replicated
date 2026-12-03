package cmd

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/replicatedhq/replicated/pkg/kotsclient"
	"github.com/replicatedhq/replicated/pkg/platformclient"
	"github.com/stretchr/testify/require"
)

func previewMetadataResult(customerID string) *kotsclient.EnterprisePortalPreviewMetadata {
	return &kotsclient.EnterprisePortalPreviewMetadata{
		Version: 1, AppID: "app", Branches: []string{"main"}, Pins: []kotsclient.EnterprisePortalPreviewMetadataPin{},
		Customer: kotsclient.EnterprisePortalPreviewMetadataCustomer{ID: customerID, Status: "ok", Labels: []string{"1.2.3"}, ChannelID: "stable"},
	}
}

// previewMetadataClient serves respond's result for each customer, or a 500
// when respond returns nil.
func previewMetadataClient(t *testing.T, respond func(customerID string) *kotsclient.EnterprisePortalPreviewMetadata) *kotsclient.VendorV3Client {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		result := respond(r.URL.Query().Get("customer_id"))
		if result == nil {
			http.Error(w, "private API error", http.StatusInternalServerError)
			return
		}
		_ = json.NewEncoder(w).Encode(result)
	}))
	t.Cleanup(server.Close)
	return &kotsclient.VendorV3Client{HTTPClient: *platformclient.NewHTTPClient(server.URL, "test-token")}
}

func decodePreviewMetadataEnv(t *testing.T, encoded string) previewMetadataSnapshot {
	t.Helper()
	raw, err := base64.StdEncoding.DecodeString(encoded)
	require.NoError(t, err)
	var snapshot previewMetadataSnapshot
	require.NoError(t, json.Unmarshal(raw, &snapshot))
	return snapshot
}

func TestCollectPreviewMetadataPreservesCustomerFailures(t *testing.T) {
	client := previewMetadataClient(t, func(customerID string) *kotsclient.EnterprisePortalPreviewMetadata {
		if customerID == "b" {
			return nil
		}
		return previewMetadataResult(customerID)
	})
	encoded, err := collectPreviewMetadata(context.Background(), client, "app", []string{"a", "b", "c"}, io.Discard)
	require.NoError(t, err)
	snapshot := decodePreviewMetadataEnv(t, encoded)
	require.Equal(t, 1, snapshot.Version)
	require.Equal(t, "app", snapshot.AppID)
	require.NotEmpty(t, snapshot.CapturedAt)
	require.Equal(t, []string{"main"}, snapshot.Branches)
	require.Equal(t, []string{"a", "b", "c"}, []string{snapshot.Customers[0].ID, snapshot.Customers[1].ID, snapshot.Customers[2].ID})
	require.Equal(t, "ok", snapshot.Customers[0].Status)
	require.Equal(t, "error", snapshot.Customers[1].Status)
	require.Nil(t, snapshot.Customers[1].Labels)
	require.Equal(t, "ok", snapshot.Customers[2].Status)
	raw, err := base64.StdEncoding.DecodeString(encoded)
	require.NoError(t, err)
	require.NotContains(t, string(raw), "private API error")
}

func TestCollectPreviewMetadataRejectsInconsistentSharedData(t *testing.T) {
	client := previewMetadataClient(t, func(customerID string) *kotsclient.EnterprisePortalPreviewMetadata {
		result := previewMetadataResult(customerID)
		if customerID == "b" {
			result.Branches = []string{"other"}
		}
		return result
	})
	encoded, err := collectPreviewMetadata(context.Background(), client, "app", []string{"a", "b"}, io.Discard)
	require.NoError(t, err)
	snapshot := decodePreviewMetadataEnv(t, encoded)
	require.Equal(t, []string{"main"}, snapshot.Branches)
	require.Equal(t, "ok", snapshot.Customers[0].Status)
	require.Equal(t, "error", snapshot.Customers[1].Status)
}

// The preview container rejects the whole snapshot when an ok customer has no
// labels key, so a customer on an empty channel must still encode "labels":[].
func TestCollectPreviewMetadataKeepsEmptyLabelsForOkCustomers(t *testing.T) {
	client := previewMetadataClient(t, func(customerID string) *kotsclient.EnterprisePortalPreviewMetadata {
		switch customerID {
		case "empty":
			result := previewMetadataResult(customerID)
			result.Customer.Labels = []string{}
			return result
		case "failed":
			return nil
		default:
			return previewMetadataResult(customerID)
		}
	})
	encoded, err := collectPreviewMetadata(context.Background(), client, "app", []string{"released", "empty", "failed"}, io.Discard)
	require.NoError(t, err)
	raw, err := base64.StdEncoding.DecodeString(encoded)
	require.NoError(t, err)
	var snapshot struct {
		Customers []map[string]json.RawMessage `json:"customers"`
	}
	require.NoError(t, json.Unmarshal(raw, &snapshot))
	require.Len(t, snapshot.Customers, 3)
	require.JSONEq(t, `["1.2.3"]`, string(snapshot.Customers[0]["labels"]))
	require.JSONEq(t, `"ok"`, string(snapshot.Customers[1]["status"]))
	require.Contains(t, snapshot.Customers[1], "labels")
	require.JSONEq(t, `[]`, string(snapshot.Customers[1]["labels"]))
	require.JSONEq(t, `"error"`, string(snapshot.Customers[2]["status"]))
}

func TestCollectPreviewMetadataBoundsConcurrency(t *testing.T) {
	ids := make([]string, 12)
	for i := range ids {
		ids[i] = string(rune('a' + i))
	}
	var active, peak atomic.Int32
	client := previewMetadataClient(t, func(customerID string) *kotsclient.EnterprisePortalPreviewMetadata {
		current := active.Add(1)
		for old := peak.Load(); current > old && !peak.CompareAndSwap(old, current); old = peak.Load() {
		}
		time.Sleep(5 * time.Millisecond)
		active.Add(-1)
		return previewMetadataResult(customerID)
	})
	encoded, err := collectPreviewMetadata(context.Background(), client, "app", ids, io.Discard)
	require.NoError(t, err)
	require.Len(t, decodePreviewMetadataEnv(t, encoded).Customers, len(ids))
	require.LessOrEqual(t, peak.Load(), int32(4))
}

func TestCollectPreviewMetadataKeepsLoadedCustomersAtDeadline(t *testing.T) {
	release := make(chan struct{})
	defer close(release)
	client := previewMetadataClient(t, func(customerID string) *kotsclient.EnterprisePortalPreviewMetadata {
		if customerID == "slow" {
			<-release
		}
		return previewMetadataResult(customerID)
	})
	ctx, cancel := context.WithTimeout(context.Background(), 250*time.Millisecond)
	defer cancel()
	var warn bytes.Buffer
	encoded, err := collectPreviewMetadata(ctx, client, "app", []string{"fast", "slow"}, &warn)
	require.NoError(t, err)
	snapshot := decodePreviewMetadataEnv(t, encoded)
	require.Equal(t, "ok", snapshot.Customers[0].Status)
	require.Equal(t, "error", snapshot.Customers[1].Status)
	require.Contains(t, warn.String(), "for 1 of 2 customers")
}

func TestCollectPreviewMetadataFailsWhenCanceled(t *testing.T) {
	client := previewMetadataClient(t, previewMetadataResult)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := collectPreviewMetadata(ctx, client, "app", []string{"a"}, io.Discard)
	require.ErrorIs(t, err, context.Canceled)
}

func TestCollectPreviewMetadataOmitsLabelsThatDoNotFit(t *testing.T) {
	client := previewMetadataClient(t, func(customerID string) *kotsclient.EnterprisePortalPreviewMetadata {
		result := previewMetadataResult(customerID)
		result.Customer.Labels = []string{strings.Repeat("x", 40*1024)}
		return result
	})
	var warn bytes.Buffer
	encoded, err := collectPreviewMetadata(context.Background(), client, "app", []string{"a", "b", "c"}, &warn)
	require.NoError(t, err)
	require.LessOrEqual(t, len(encoded), maxPreviewMetadataBytes)
	snapshot := decodePreviewMetadataEnv(t, encoded)
	require.Equal(t, "ok", snapshot.Customers[0].Status)
	require.Equal(t, "error", snapshot.Customers[1].Status)
	require.Equal(t, "error", snapshot.Customers[2].Status)
	require.Contains(t, warn.String(), "for 2 of 3 customers")
}

func TestCollectPreviewMetadataFailsWhenCustomerListDoesNotFit(t *testing.T) {
	ids := make([]string, 400)
	for i := range ids {
		ids[i] = fmt.Sprintf("%0250d", i)
	}
	client := previewMetadataClient(t, func(string) *kotsclient.EnterprisePortalPreviewMetadata { return nil })
	_, err := collectPreviewMetadata(context.Background(), client, "app", ids, io.Discard)
	require.ErrorContains(t, err, "environment limit")
}
