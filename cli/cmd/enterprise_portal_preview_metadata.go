package cmd

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"reflect"
	"sync"
	"time"

	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/pkg/kotsclient"
	"github.com/replicatedhq/replicated/pkg/platformclient"
)

const maxPreviewMetadataBytes = 96 * 1024

// One request per customer can be slow for a long customer list, so the
// preview starts with whatever loaded in this time.
const previewMetadataTimeout = 30 * time.Second

type previewMetadataCustomer struct {
	ID             string   `json:"id"`
	Status         string   `json:"status"`
	Error          string   `json:"error,omitempty"`
	Labels         []string `json:"labels"`
	ChannelID      string   `json:"channelId,omitempty"`
	PinnedSequence *int64   `json:"pinnedSequence,omitempty"`
}

type previewMetadataSnapshot struct {
	Version       int                                             `json:"version"`
	CapturedAt    string                                          `json:"capturedAt"`
	AppID         string                                          `json:"appId"`
	HideUnmatched bool                                            `json:"hideUnmatched"`
	Branches      []string                                        `json:"branches"`
	Pins          []kotsclient.EnterprisePortalPreviewMetadataPin `json:"pins"`
	Customers     []previewMetadataCustomer                       `json:"customers"`
}

func buildPreviewMetadataEnv(ctx context.Context, appID string, customerIDs []string, token string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, previewMetadataTimeout)
	defer cancel()
	client := &kotsclient.VendorV3Client{HTTPClient: *platformclient.NewHTTPClient(platformOrigin, token)}
	return collectPreviewMetadata(ctx, client, appID, customerIDs, os.Stderr)
}

// collectPreviewMetadata builds the snapshot for EP_PREVIEW_METADATA_JSON. A
// customer whose metadata fails to load, is still loading when ctx reaches its
// deadline, or does not fit in the environment variable is marked unavailable,
// so the preview still starts with the customers that did load.
func collectPreviewMetadata(ctx context.Context, client *kotsclient.VendorV3Client, appID string, customerIDs []string, warn io.Writer) (string, error) {
	results := make([]*kotsclient.EnterprisePortalPreviewMetadata, len(customerIDs))
	lookupErrors := make([]error, len(customerIDs))
	limit := make(chan struct{}, 4)
	var pending sync.WaitGroup
	for i, customerID := range customerIDs {
		pending.Add(1)
		go func() {
			defer pending.Done()
			select {
			case limit <- struct{}{}:
				defer func() { <-limit }()
			case <-ctx.Done():
				lookupErrors[i] = ctx.Err()
				return
			}
			results[i], lookupErrors[i] = client.GetEnterprisePortalPreviewMetadata(ctx, appID, customerID)
		}()
	}
	pending.Wait()
	if err := ctx.Err(); errors.Is(err, context.Canceled) {
		return "", errors.Wrap(err, "collect preview metadata")
	}

	snapshot := previewMetadataSnapshot{
		Version:    1,
		CapturedAt: time.Now().UTC().Format(time.RFC3339Nano),
		AppID:      appID,
		Customers:  make([]previewMetadataCustomer, 0, len(customerIDs)),
	}
	sharedSet := false
	timedOut := 0
	for i, customerID := range customerIDs {
		result := results[i]
		if errors.Is(lookupErrors[i], context.DeadlineExceeded) {
			timedOut++
		}
		if lookupErrors[i] != nil || result.Version != 1 || result.AppID != appID || result.Customer.ID != customerID || result.Customer.Status != "ok" || result.Customer.Labels == nil {
			snapshot.Customers = append(snapshot.Customers, previewMetadataCustomer{ID: customerID, Status: "error", Error: "metadata unavailable"})
			continue
		}
		if sharedSet && (snapshot.HideUnmatched != result.HideUnmatched || !reflect.DeepEqual(snapshot.Branches, result.Branches) || !reflect.DeepEqual(snapshot.Pins, result.Pins)) {
			snapshot.Customers = append(snapshot.Customers, previewMetadataCustomer{ID: customerID, Status: "error", Error: "metadata changed during capture"})
			continue
		}
		if !sharedSet {
			snapshot.HideUnmatched = result.HideUnmatched
			snapshot.Branches = result.Branches
			snapshot.Pins = result.Pins
			sharedSet = true
		}
		snapshot.Customers = append(snapshot.Customers, previewMetadataCustomer{
			ID:             result.Customer.ID,
			Status:         result.Customer.Status,
			Labels:         result.Customer.Labels,
			ChannelID:      result.Customer.ChannelID,
			PinnedSequence: result.Customer.PinnedSequence,
		})
	}

	raw, err := json.Marshal(snapshot)
	if err != nil {
		return "", errors.Wrap(err, "encode preview metadata")
	}
	// Linux rejects an environment string over 128 KiB, so drop release labels
	// from the end of the customer list until the snapshot fits. Each change
	// shrinks the snapshot by exactly that entry's size difference, so the
	// snapshot is only encoded once more.
	entrySize := func(customer previewMetadataCustomer) int {
		entry, _ := json.Marshal(customer) // cannot fail: the snapshot holding it just encoded
		return len(entry)
	}
	size := len(raw)
	omitted := 0
	for i := len(snapshot.Customers) - 1; i >= 0 && base64.StdEncoding.EncodedLen(size) > maxPreviewMetadataBytes; i-- {
		if snapshot.Customers[i].Status != "ok" {
			continue
		}
		unavailable := previewMetadataCustomer{ID: snapshot.Customers[i].ID, Status: "error", Error: "metadata unavailable"}
		size -= entrySize(snapshot.Customers[i]) - entrySize(unavailable)
		snapshot.Customers[i] = unavailable
		omitted++
	}
	if omitted > 0 {
		raw, err = json.Marshal(snapshot)
		if err != nil {
			return "", errors.Wrap(err, "encode preview metadata")
		}
	}
	if base64.StdEncoding.EncodedLen(len(raw)) > maxPreviewMetadataBytes {
		return "", errors.Errorf("preview metadata for %d customers exceeds the %d byte environment limit", len(customerIDs), maxPreviewMetadataBytes)
	}
	if timedOut > 0 {
		fmt.Fprintf(warn, "Warning: release metadata did not load within %s for %d of %d customers; the preview shows no releases for them\n", previewMetadataTimeout, timedOut, len(customerIDs))
	}
	if omitted > 0 {
		fmt.Fprintf(warn, "Warning: release metadata is too large to pass to the preview; the preview shows no releases for %d of %d customers\n", omitted, len(customerIDs))
	}
	return base64.StdEncoding.EncodeToString(raw), nil
}
