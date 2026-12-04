package kotsclient

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

// AttachReleaseCBOM uploads a CBOM without changing its original bytes.
func (c *VendorV3Client) AttachReleaseCBOM(ctx context.Context, appID string, sequence int64, service string, cbom io.Reader) (string, error) {
	path := releaseCBOMPath(appID, sequence) + cbomServiceQuery(service)
	body, err := c.DoRawJSON(ctx, http.MethodPost, path, cbom)
	if err != nil {
		return "", err
	}
	var response struct {
		SHA256 string `json:"sha256"`
	}
	if err := json.Unmarshal(body, &response); err != nil {
		return "", fmt.Errorf("decode CBOM attachment receipt: %w", err)
	}
	if response.SHA256 == "" {
		return "", fmt.Errorf("CBOM attachment receipt is missing a SHA-256 digest")
	}
	return response.SHA256, nil
}

type PQCCheckInput struct {
	Repository string `json:"repository"`
	Commit     string `json:"commit"`
	Diff       string `json:"diff"`
}

type ReleasePQCCheck struct {
	CheckID string         `json:"check_id"`
	Check   PQCCheckResult `json:"check"`
}

type PQCCheckResult struct {
	Category   string       `json:"category"`
	Scope      string       `json:"scope"`
	Repository string       `json:"repository"`
	Commit     string       `json:"commit"`
	Complete   bool         `json:"complete"`
	Files      int          `json:"files_screened"`
	Assessment string       `json:"assessment"`
	Findings   []PQCFinding `json:"findings"`
}

type PQCFinding struct {
	Path     string `json:"path"`
	Line     int    `json:"line"`
	Side     string `json:"side"`
	RuleID   string `json:"rule_id"`
	Outcome  string `json:"outcome"`
	Severity string `json:"severity,omitempty"`
}

func (c *VendorV3Client) CreateReleasePQCCheck(ctx context.Context, appID string, sequence int64, service string, input PQCCheckInput) (ReleasePQCCheck, error) {
	ctx, cancel := context.WithTimeout(ctx, 6*time.Minute)
	defer cancel()
	var result ReleasePQCCheck
	path := releaseCBOMPath(appID, sequence) + "/generate" + cbomServiceQuery(service)
	err := c.DoJSON(ctx, http.MethodPost, path, http.StatusCreated, input, &result)
	return result, err
}

func (c *VendorV3Client) GetReleasePQCCheck(ctx context.Context, appID string, sequence int64, service, checkID string) (ReleasePQCCheck, error) {
	ctx, cancel := context.WithTimeout(ctx, 6*time.Minute)
	defer cancel()
	var result ReleasePQCCheck
	query := url.Values{"service": {service}, "check_id": {checkID}}.Encode()
	path := releaseCBOMPath(appID, sequence) + "/generate?" + query
	err := c.DoJSON(ctx, http.MethodGet, path, http.StatusOK, nil, &result)
	return result, err
}

func releaseCBOMPath(appID string, sequence int64) string {
	return fmt.Sprintf("/v3/app/%s/release/%d/pqc/cbom", url.PathEscape(appID), sequence)
}

func cbomServiceQuery(service string) string {
	return "?" + url.Values{"service": {service}}.Encode()
}
