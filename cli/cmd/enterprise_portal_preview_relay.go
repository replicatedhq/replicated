package cmd

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/pkg/version"
)

// The relay lets the preview container read customers and release metadata
// from vendor-api without ever holding the vendor's token. Images that support
// it carry previewRelayLabel. The CLI runs `ep-preview-server relay` inside the
// container through `docker exec -i`; the preview server writes one HTTP
// request at a time on that pipe, and the CLI sends each allowed request to
// vendor-api with the token and writes the response back.
const (
	previewRelayLabel    = "com.replicated.ep-preview.relay"
	previewService       = "ep-preview"
	previewRelayConns    = 4 // the preview server uses at most four connections
	previewRelayRetry    = time.Second
	maxRelayRequestBytes = 64 << 10
	maxRelayResponse     = 4 << 20 // the preview server reads at most this much
)

// Body fields the preview server sends to POST /v3/customers/search.
var relaySearchFields = map[string]bool{
	"app_id": true, "query": true, "offset": true, "page_size": true,
	"sort_field": true, "sort_direction": true,
	"include_active": true, "include_inactive": true, "include_paid": true,
	"include_trial": true, "include_dev": true, "include_community": true,
}

// previewRelay forwards relay requests for one app to vendor-api.
type previewRelay struct {
	origin string // vendor-api origin, as platformOrigin
	token  string
	appID  string
	client *http.Client
}

// relayUpstream checks a request from the preview server against the relay
// allowlist and returns the vendor-api path and body to send. Every request is
// pinned to r.appID, whatever app the preview server named.
func (r *previewRelay) relayUpstream(req *http.Request, body []byte) (string, []byte, error) {
	parts := strings.Split(strings.TrimPrefix(req.URL.EscapedPath(), "/"), "/")
	switch {
	case req.Method == http.MethodPost && req.URL.EscapedPath() == "/v3/customers/search" && req.URL.RawQuery == "":
		var search map[string]any
		if err := json.Unmarshal(body, &search); err != nil {
			return "", nil, errors.New("invalid search body")
		}
		for field := range search {
			if !relaySearchFields[field] {
				return "", nil, errors.Errorf("search field %q is not allowed", field)
			}
		}
		search["app_id"] = r.appID
		out, err := json.Marshal(search)
		return "/v3/customers/search", out, err

	case req.Method == http.MethodGet && len(parts) == 5 && parts[0] == "v3" && parts[1] == "app" && parts[3] == "customer" && parts[4] != "" && parts[4] != "." && parts[4] != ".." && req.URL.RawQuery == "":
		return fmt.Sprintf("/v3/app/%s/customer/%s", url.PathEscape(r.appID), parts[4]), nil, nil

	case req.Method == http.MethodGet && len(parts) == 5 && parts[0] == "v3" && parts[1] == "app" && parts[3] == "enterprise-portal" && parts[4] == "preview-metadata":
		query := req.URL.Query()
		if len(query) != 1 || len(query["customer_id"]) != 1 || query.Get("customer_id") == "" {
			return "", nil, errors.New("preview-metadata needs exactly one customer_id")
		}
		return fmt.Sprintf("/v3/app/%s/enterprise-portal/preview-metadata?customer_id=%s", url.PathEscape(r.appID), url.QueryEscape(query.Get("customer_id"))), nil, nil
	}
	return "", nil, errors.Errorf("%s %s is not allowed", req.Method, req.URL.EscapedPath())
}

// handle answers one relay request. Refusals and vendor-api failures become
// HTTP error responses so the preview server can report them and keep using
// the connection.
func (r *previewRelay) handle(ctx context.Context, req *http.Request) *http.Response {
	body, err := io.ReadAll(io.LimitReader(req.Body, maxRelayRequestBytes+1))
	if err != nil || len(body) > maxRelayRequestBytes {
		return relayResponse(http.StatusRequestEntityTooLarge, []byte(`{"error":"request too large"}`))
	}
	path, upstreamBody, err := r.relayUpstream(req, body)
	if err != nil {
		msg, _ := json.Marshal(map[string]string{"error": err.Error()})
		return relayResponse(http.StatusForbidden, msg)
	}
	upstream, err := http.NewRequestWithContext(ctx, req.Method, r.origin+path, bytes.NewReader(upstreamBody))
	if err != nil {
		return relayResponse(http.StatusBadGateway, []byte(`{"error":"vendor API request failed"}`))
	}
	upstream.Header.Set("Authorization", r.token)
	upstream.Header.Set("Accept", "application/json")
	upstream.Header.Set("User-Agent", fmt.Sprintf("Replicated/%s", version.Version()))
	if upstreamBody != nil {
		upstream.Header.Set("Content-Type", "application/json")
	}
	resp, err := r.client.Do(upstream)
	if err != nil {
		return relayResponse(http.StatusBadGateway, []byte(`{"error":"vendor API request failed"}`))
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxRelayResponse+1))
	if err != nil || len(data) > maxRelayResponse {
		return relayResponse(http.StatusBadGateway, []byte(`{"error":"vendor API response too large"}`))
	}
	return relayResponse(resp.StatusCode, data)
}

func relayResponse(status int, body []byte) *http.Response {
	return &http.Response{
		StatusCode:    status,
		ProtoMajor:    1,
		ProtoMinor:    1,
		Header:        http.Header{"Content-Type": {"application/json"}},
		Body:          io.NopCloser(bytes.NewReader(body)),
		ContentLength: int64(len(body)),
	}
}

// serve answers requests read from in until it closes, writing each response
// to out.
func (r *previewRelay) serve(ctx context.Context, in io.Reader, out io.Writer) error {
	br := bufio.NewReader(in)
	for {
		req, err := http.ReadRequest(br)
		if err != nil {
			return err
		}
		resp := r.handle(ctx, req)
		req.Body.Close()
		if err := resp.Write(out); err != nil {
			return err
		}
	}
}

// run keeps previewRelayConns relay connections open into the preview
// container until ctx ends. A connection that cannot start yet, because the
// container or its server is still starting, is retried every second.
func (r *previewRelay) run(ctx context.Context, env []string, composePath string) {
	for i := 0; i < previewRelayConns; i++ {
		go func() {
			for ctx.Err() == nil {
				if id := previewContainerID(ctx, env, composePath); id != "" {
					_ = r.exec(ctx, id)
				}
				select {
				case <-ctx.Done():
				case <-time.After(previewRelayRetry):
				}
			}
		}()
	}
}

// exec runs one `ep-preview-server relay` in the container and serves it.
func (r *previewRelay) exec(ctx context.Context, containerID string) error {
	c := exec.CommandContext(ctx, "docker", "exec", "-i", containerID, "ep-preview-server", "relay")
	stdin, err := c.StdinPipe()
	if err != nil {
		return err
	}
	stdout, err := c.StdoutPipe()
	if err != nil {
		return err
	}
	if err := c.Start(); err != nil {
		return err
	}
	err = r.serve(ctx, stdout, stdin)
	stdin.Close()
	_ = c.Wait()
	return err
}

// previewContainerID returns the running preview container's ID, or "".
func previewContainerID(ctx context.Context, env []string, composePath string) string {
	c := exec.CommandContext(ctx, "docker", "compose", "-f", composePath, "ps", "-q", previewService)
	c.Env = env
	out, err := c.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

// previewImageHasRelay pulls the image when the preview would have pulled it,
// then reports whether it supports the relay, and whether `up` still needs to
// pull. Any failure reports no relay and leaves the pull to `up`, so the
// original flow runs and reports the error as it always has.
func previewImageHasRelay(env []string, composePath, image string, pull bool) (relay, needsPull bool) {
	if pull {
		c := exec.Command("docker", "compose", "-f", composePath, "pull")
		c.Env = env
		c.Stdout, c.Stderr = os.Stdout, os.Stderr
		if err := c.Run(); err != nil {
			return false, true
		}
	}
	out, err := exec.Command("docker", "image", "inspect", "--format", "{{json .Config.Labels}}", image).Output()
	if err != nil {
		return false, false
	}
	return relayLabelSet(out), false
}

// relayLabelSet reports whether image labels, as JSON, declare relay support.
func relayLabelSet(labelsJSON []byte) bool {
	var labels map[string]string
	if err := json.Unmarshal(labelsJSON, &labels); err != nil {
		return false
	}
	return labels[previewRelayLabel] == "1"
}
