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
	"testing"
	"time"

	"github.com/replicatedhq/replicated/pkg/kotsclient"
	"github.com/replicatedhq/replicated/pkg/platformclient"
	"github.com/stretchr/testify/require"
)

func previewMetadataResult(customerIDs []string) *kotsclient.EnterprisePortalPreviewMetadata {
	result := &kotsclient.EnterprisePortalPreviewMetadata{
		Version: 1, AppID: "app", Branches: []string{"main"}, Pins: []kotsclient.EnterprisePortalPreviewMetadataPin{},
	}
	for _, customerID := range customerIDs {
		result.Customers = append(result.Customers, kotsclient.EnterprisePortalPreviewMetadataCustomer{ID: customerID, Status: "ok", Labels: []string{"1.2.3"}, ChannelID: "stable"})
	}
	return result
}

// previewMetadataClient serves respond's result for each request's customers,
// or a 500 when respond returns nil.
func previewMetadataClient(t *testing.T, respond func(customerIDs []string) *kotsclient.EnterprisePortalPreviewMetadata) *kotsclient.VendorV3Client {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		result := respond(r.URL.Query()["customer_id"])
		if result == nil {
			http.Error(w, "private API error", http.StatusInternalServerError)
			return
		}
		_ = json.NewEncoder(w).Encode(result)
	}))
	t.Cleanup(server.Close)
	return &kotsclient.VendorV3Client{HTTPClient: *platformclient.NewHTTPClient(server.URL, "test-token")}
}

func previewMetadataCustomerIDs(count int) []string {
	ids := make([]string, count)
	for i := range ids {
		ids[i] = fmt.Sprintf("customer-%03d", i)
	}
	return ids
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
	client := previewMetadataClient(t, func(customerIDs []string) *kotsclient.EnterprisePortalPreviewMetadata {
		result := previewMetadataResult(customerIDs)
		result.Customers[1] = kotsclient.EnterprisePortalPreviewMetadataCustomer{ID: "b", Status: "error"}
		result.Customers = result.Customers[:3]
		return result
	})
	encoded, err := collectPreviewMetadata(context.Background(), client, "app", []string{"a", "b", "c", "missing"}, io.Discard)
	require.NoError(t, err)
	snapshot := decodePreviewMetadataEnv(t, encoded)
	require.Equal(t, 1, snapshot.Version)
	require.Equal(t, "app", snapshot.AppID)
	require.NotEmpty(t, snapshot.CapturedAt)
	require.Equal(t, []string{"main"}, snapshot.Branches)
	require.Equal(t, []string{"a", "b", "c", "missing"}, []string{snapshot.Customers[0].ID, snapshot.Customers[1].ID, snapshot.Customers[2].ID, snapshot.Customers[3].ID})
	require.Equal(t, "ok", snapshot.Customers[0].Status)
	require.Equal(t, "error", snapshot.Customers[1].Status)
	require.Nil(t, snapshot.Customers[1].Labels)
	require.Equal(t, "ok", snapshot.Customers[2].Status)
	require.Equal(t, "error", snapshot.Customers[3].Status)
}

// The preview container rejects the whole snapshot when an ok customer has no
// labels key, so a customer on an empty channel must still encode "labels":[].
func TestCollectPreviewMetadataKeepsEmptyLabelsForOkCustomers(t *testing.T) {
	client := previewMetadataClient(t, func(customerIDs []string) *kotsclient.EnterprisePortalPreviewMetadata {
		result := previewMetadataResult(customerIDs)
		result.Customers[1].Labels = []string{}
		result.Customers[2] = kotsclient.EnterprisePortalPreviewMetadataCustomer{ID: "failed", Status: "error"}
		return result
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

// A long customer list is sent in batches. A batch that fails, or whose
// branches disagree with the first batch, only loses its own customers.
func TestCollectPreviewMetadataBatchesCustomers(t *testing.T) {
	ids := previewMetadataCustomerIDs(3*previewMetadataBatchSize + 50)
	var batchSizes []int
	client := previewMetadataClient(t, func(customerIDs []string) *kotsclient.EnterprisePortalPreviewMetadata {
		batchSizes = append(batchSizes, len(customerIDs))
		switch len(batchSizes) {
		case 2:
			return nil
		case 3:
			result := previewMetadataResult(customerIDs)
			result.Branches = []string{"other"}
			return result
		default:
			return previewMetadataResult(customerIDs)
		}
	})
	encoded, err := collectPreviewMetadata(context.Background(), client, "app", ids, io.Discard)
	require.NoError(t, err)
	require.Equal(t, []int{previewMetadataBatchSize, previewMetadataBatchSize, previewMetadataBatchSize, 50}, batchSizes)
	raw, err := base64.StdEncoding.DecodeString(encoded)
	require.NoError(t, err)
	require.NotContains(t, string(raw), "private API error")
	snapshot := decodePreviewMetadataEnv(t, encoded)
	require.Equal(t, []string{"main"}, snapshot.Branches)
	require.Len(t, snapshot.Customers, len(ids))
	for i, customer := range snapshot.Customers {
		require.Equal(t, ids[i], customer.ID)
		want := "ok"
		if i >= previewMetadataBatchSize && i < 3*previewMetadataBatchSize {
			want = "error"
		}
		require.Equal(t, want, customer.Status, "customer %d", i)
	}
}

func TestCollectPreviewMetadataKeepsLoadedCustomersAtDeadline(t *testing.T) {
	ids := previewMetadataCustomerIDs(previewMetadataBatchSize + 1)
	release := make(chan struct{})
	defer close(release)
	client := previewMetadataClient(t, func(customerIDs []string) *kotsclient.EnterprisePortalPreviewMetadata {
		if len(customerIDs) == 1 {
			<-release
		}
		return previewMetadataResult(customerIDs)
	})
	ctx, cancel := context.WithTimeout(context.Background(), 250*time.Millisecond)
	defer cancel()
	var warn bytes.Buffer
	encoded, err := collectPreviewMetadata(ctx, client, "app", ids, &warn)
	require.NoError(t, err)
	snapshot := decodePreviewMetadataEnv(t, encoded)
	require.Equal(t, "ok", snapshot.Customers[0].Status)
	require.Equal(t, "error", snapshot.Customers[previewMetadataBatchSize].Status)
	require.Contains(t, warn.String(), fmt.Sprintf("for 1 of %d customers", len(ids)))
}

func TestCollectPreviewMetadataFailsWhenCanceled(t *testing.T) {
	client := previewMetadataClient(t, previewMetadataResult)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := collectPreviewMetadata(ctx, client, "app", []string{"a"}, io.Discard)
	require.ErrorIs(t, err, context.Canceled)
}

func TestCollectPreviewMetadataOmitsLabelsThatDoNotFit(t *testing.T) {
	client := previewMetadataClient(t, func(customerIDs []string) *kotsclient.EnterprisePortalPreviewMetadata {
		result := previewMetadataResult(customerIDs)
		for i := range result.Customers {
			result.Customers[i].Labels = []string{strings.Repeat("x", 40*1024)}
		}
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
	client := previewMetadataClient(t, func([]string) *kotsclient.EnterprisePortalPreviewMetadata { return nil })
	_, err := collectPreviewMetadata(context.Background(), client, "app", ids, io.Discard)
	require.ErrorContains(t, err, "environment limit")
}
