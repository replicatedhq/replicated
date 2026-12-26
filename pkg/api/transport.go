// Package api provides the shared HTTP transport for the Replicated Vendor API.
package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/pkg/version"
)

var (
	ErrForbidden = errors.New("the action is not allowed for the current user or team")
)

// httpClient is a custom HTTP client that handles .localhost domains properly.
// Go's default DNS resolver doesn't handle .localhost domains like browsers do
// (per RFC 6761), so we need custom logic to resolve them to 127.0.0.1.
// This is a singleton that's reused for all requests to avoid leaking connections.
var httpClient = &http.Client{
	Transport: &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			// Check if the address is a .localhost domain
			host, port, err := net.SplitHostPort(addr)
			if err != nil {
				// If there's no port, just use the address as host
				host = addr
				port = ""
			}

			// If the host ends with .localhost, replace it with 127.0.0.1
			if strings.HasSuffix(host, ".localhost") {
				if port != "" {
					addr = net.JoinHostPort("127.0.0.1", port)
				} else {
					addr = "127.0.0.1"
				}
			}

			dialer := &net.Dialer{
				Timeout:   30 * time.Second,
				KeepAlive: 30 * time.Second,
			}
			return dialer.DialContext(ctx, network, addr)
		},
		MaxIdleConns:          100,
		MaxIdleConnsPerHost:   10,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
	},
}

type APIError struct {
	Method     string
	Endpoint   string
	StatusCode int
	Message    string
	Body       []byte
}

func (e APIError) Error() string {
	return fmt.Sprintf("%s %s %d: %s", e.Method, e.Endpoint, e.StatusCode, e.Message)
}

type ForbiddenError struct {
	Code    string
	Message string
	Body    []byte
}

func (e ForbiddenError) Error() string {
	if strings.TrimSpace(e.Message) != "" {
		return e.Message
	}
	return ErrForbidden.Error()
}

// AccessDenied identifies RBAC responses. Older API versions only send
// a text message, so keep their compatibility check at the transport boundary.
func (e ForbiddenError) AccessDenied() bool {
	switch strings.ToLower(strings.TrimSpace(e.Code)) {
	case "rbac_denied", "access_denied", "permission_denied":
		return true
	}
	message := strings.ToLower(strings.TrimSpace(e.Message))
	return strings.HasPrefix(message, "access to ") && strings.HasSuffix(message, " is denied")
}

func (e ForbiddenError) Cause() error {
	return ErrForbidden
}

func (e ForbiddenError) Unwrap() error {
	return ErrForbidden
}

// Client communicates with the Replicated vendor API.
type Client struct {
	LinterOrigin string
	DebugWriter  io.Writer
	apiKey       string
	apiOrigin    string
}

// New returns a client for a vendor API origin.
func New(origin, apiKey string) *Client {
	return &Client{apiKey: apiKey, apiOrigin: origin}
}

// GetOrigin returns the API origin this client is configured to use
func (c *Client) GetOrigin() string {
	return c.apiOrigin
}

func (c *Client) DoJSONWithoutUnmarshal(ctx context.Context, method string, path string, reqBody string) ([]byte, error) {
	return c.DoRawJSON(ctx, method, path, strings.NewReader(reqBody))
}

// DoRawJSON sends a JSON body and returns the response without unmarshaling it.
func (c *Client) DoRawJSON(ctx context.Context, method string, path string, reqBody io.Reader) ([]byte, error) {
	endpoint := fmt.Sprintf("%s%s", c.apiOrigin, path)
	if ctx == nil {
		ctx = context.Background()
	}
	req, err := http.NewRequestWithContext(ctx, method, endpoint, reqBody)
	if err != nil {
		return nil, err
	}

	if err := c.setCommonHeaders(req); err != nil {
		return nil, err
	}

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, errors.Wrap(err, "read body")
	}

	if resp.StatusCode == http.StatusNotFound {
		return nil, ErrNotFound
	}
	// Accept any 2xx so callers can use this helper without knowing the exact success code.
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		if resp.StatusCode == http.StatusForbidden {
			return nil, parseForbiddenError(bodyBytes)
		}
		return nil, APIError{
			Method:     method,
			Endpoint:   endpoint,
			StatusCode: resp.StatusCode,
			Message:    responseBodyToErrorMessage(bodyBytes),
			Body:       bodyBytes,
		}
	}

	return bodyBytes, nil
}

// DoJSON makes the request, and respBody is a pointer to the struct that we should unmarshal the response into
func (c *Client) DoJSON(ctx context.Context, method string, path string, successStatus int, reqBody interface{}, respBody interface{}) error {
	endpoint := fmt.Sprintf("%s%s", c.apiOrigin, path)
	var buf bytes.Buffer
	if reqBody != nil {
		if err := json.NewEncoder(&buf).Encode(reqBody); err != nil {
			return err
		}
	}
	if ctx == nil {
		ctx = context.Background()
	}
	req, err := http.NewRequestWithContext(ctx, method, endpoint, &buf)
	if err != nil {
		return err
	}

	if err := c.setCommonHeaders(req); err != nil {
		return err
	}

	resp, err := httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return ErrNotFound
	}
	if resp.StatusCode != successStatus {
		if resp.StatusCode == http.StatusForbidden {
			body, err := io.ReadAll(resp.Body)
			if err != nil {
				return ErrForbidden
			}

			return parseForbiddenError(body)
		}
		body, _ := io.ReadAll(resp.Body)
		return APIError{
			Method:     method,
			Endpoint:   endpoint,
			StatusCode: resp.StatusCode,
			Message:    responseBodyToErrorMessage(body),
			Body:       body,
		}
	}
	if respBody != nil {
		bodyBytes, err := io.ReadAll(resp.Body)
		if err != nil {
			return errors.Wrap(err, "read body")
		}

		if err := json.NewDecoder(bytes.NewReader(bodyBytes)).Decode(respBody); err != nil {
			return fmt.Errorf("%s %s response decoding: %w", method, endpoint, err)
		}
	}

	return nil
}

func (c *Client) setCommonHeaders(req *http.Request) error {
	req.Header.Set("Authorization", c.apiKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", fmt.Sprintf("Replicated/%s", version.Version()))

	if _, ok := os.LookupEnv("CI"); ok {
		req.Header.Set("X-Replicated-CI", os.Getenv("CI"))
	}

	if err := addGitHubActionsHeaders(req); err != nil {
		return errors.Wrap(err, "add github actions headers")
	}

	return nil
}

func parseForbiddenError(body []byte) error {
	type forbiddenResponse struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}

	var fr forbiddenResponse
	if err := json.Unmarshal(body, &fr); err == nil && (strings.TrimSpace(fr.Error.Code) != "" || strings.TrimSpace(fr.Error.Message) != "") {
		return ForbiddenError{
			Code:    fr.Error.Code,
			Message: fr.Error.Message,
			Body:    body,
		}
	}

	if message := strings.TrimSpace(string(body)); message != "" {
		return ForbiddenError{
			Message: message,
			Body:    body,
		}
	}

	return ErrForbidden
}

func addGitHubActionsHeaders(req *http.Request) error {
	// anyone can set this to false to disable this behavior
	if os.Getenv("CI") != "true" {
		return nil
	}

	// the following params are used to link CMX runs back to the workflow
	req.Header.Set("X-Replicated-CI", "true")
	if os.Getenv("GITHUB_RUN_ID") != "" {
		req.Header.Set("X-Replicated-GitHubRunID", os.Getenv("GITHUB_RUN_ID"))
	}
	if os.Getenv("GITHUB_RUN_NUMBER") != "" {
		req.Header.Set("X-Replicated-GitHubRunNumber", os.Getenv("GITHUB_RUN_NUMBER"))
	}
	if os.Getenv("GITHUB_SERVER_URL") != "" {
		req.Header.Set("X-Replicated-GitHubServerURL", os.Getenv("GITHUB_SERVER_URL"))
	}
	if os.Getenv("GITHUB_REPOSITORY") != "" {
		req.Header.Set("X-Replicated-GitHubRepository", os.Getenv("GITHUB_REPOSITORY"))
	}

	return nil
}

// Minimal, simplified version of DoJSON for GET requests, just returns bytes
func (c *Client) HTTPGet(ctx context.Context, path string, successStatus int) ([]byte, error) {

	endpoint := fmt.Sprintf("%s%s", c.apiOrigin, path)

	req, err := http.NewRequestWithContext(ctx, "GET", endpoint, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", c.apiKey)
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return nil, ErrNotFound
	}
	if resp.StatusCode != successStatus {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("GET %s %d: %s", endpoint, resp.StatusCode, body)
	}

	return io.ReadAll(resp.Body)
}

var knownErrorCodes = map[string]string{
	"CUSTOMER_CHANNEL_ERROR": `You are attempting to assign a KOTS-enabled customer to a channel with a Helm-only head release. To resolve this, you can either

1. Disable KOTS installations for this customer by passing the --kots-install=false flag
2. Assign this customer to a different channel that includes a KOTS-capable release
3. Promote a release containing KOTS manifests to this channel (it will still be installable with the Helm CLI as long as it contains a helm chart)`,
}

func responseBodyToErrorMessage(body []byte) string {
	u := map[string]interface{}{}
	if err := json.Unmarshal(body, &u); err != nil {
		return string(body)
	}

	if code, ok := u["error_code"].(string); ok && code != "" {
		m := knownErrorCodes[code]
		if m != "" {
			return m
		}
	}

	if m, ok := u["message"].(string); ok && m != "" {
		return m
	}

	// The v3 vendor API reports errors as {"error": "..."}.
	if m, ok := u["error"].(string); ok && m != "" {
		return m
	}

	return string(body)
}
