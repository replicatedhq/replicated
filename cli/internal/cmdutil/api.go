package cmdutil

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/pkg/api"
)

// normalizeAPIPath ensures the path starts with "/" and returns the version
// segment (v1/v2/v3) for validation.
func normalizeAPIPath(raw string) (path string, version string, err error) {
	path = strings.TrimSpace(raw)
	if path == "" {
		return "", "", errors.New("path is required")
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}

	parts := strings.Split(path, "/")
	// Drop empty segments from leading/trailing slashes.
	cleaned := make([]string, 0, len(parts))
	for _, p := range parts {
		if p != "" {
			cleaned = append(cleaned, p)
		}
	}
	if len(cleaned) == 0 {
		return "", "", errors.New("path is required")
	}

	version = cleaned[0]
	switch version {
	case "v1", "v2", "v3":
		return path, version, nil
	default:
		return "", "", errors.Errorf("unsupported API version %q; path must start with /v1, /v2, or /v3 (got %q)", version, path)
	}
}

// DoAPIRequest performs a raw JSON HTTP call against the vendor API origin and
// writes the response body to stdout. Supports v1, v2, and v3 paths.
func DoAPIRequest(ctx context.Context, client *api.Client, out io.Writer, method, rawPath, body string) error {
	path, _, err := normalizeAPIPath(rawPath)
	if err != nil {
		return err
	}

	if client == nil {
		return errors.New("API client is not configured")
	}

	response, err := client.DoJSONWithoutUnmarshal(ctx, method, path, body)
	if err != nil {
		return err
	}

	_, err = fmt.Fprintf(out, "%s", response)
	return err
}
