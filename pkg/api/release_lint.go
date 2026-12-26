package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"os"

	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/pkg/types"
	"github.com/replicatedhq/replicated/pkg/version"
)

func (c *Client) LintRelease(ctx context.Context, data []byte, isBuildersRelease bool, contentType string) ([]types.LintMessage, error) {
	linterOrigin := c.LinterOrigin
	if linterOrigin == "" {
		linterOrigin = os.Getenv("LINTER_API_ORIGIN")
	}
	if linterOrigin == "" {
		linterOrigin = "https://lint.replicated.com"
	}
	url := fmt.Sprintf("%s/v1/lint", linterOrigin)
	if isBuildersRelease {
		url = fmt.Sprintf("%s/v1/builders-lint", linterOrigin)
	}

	reader := bytes.NewReader(data)
	req, err := http.NewRequestWithContext(ctx, "POST", url, reader)
	if err != nil {
		return nil, errors.Wrap(err, "failed to create request")
	}

	req.Header.Set("User-Agent", fmt.Sprintf("Replicated/%s", version.Version()))
	req.Header.Set("Content-Type", contentType)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, errors.Wrap(err, "failed to execute request")
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("linter returned %s", resp.Status)
	}

	msg, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, errors.Wrap(err, "failed to read response")
	}

	type LintResponse struct {
		LintExpressions []types.LintMessage `json:"lintExpressions"`
	}
	br := LintResponse{}

	if err := json.Unmarshal(msg, &br); err != nil {
		return nil, errors.Wrap(err, "failed to unmarshal response")
	}

	return br.LintExpressions, nil
}
