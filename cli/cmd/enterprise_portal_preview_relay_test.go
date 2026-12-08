package cmd

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"text/template"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newRelayRequest(t *testing.T, method, target, body string) *http.Request {
	t.Helper()
	req, err := http.NewRequest(method, "http://vendor-api"+target, strings.NewReader(body))
	require.NoError(t, err)
	return req
}

func TestRelayUpstreamAllowlist(t *testing.T) {
	r := &previewRelay{appID: "app-own"}
	search := `{"app_id":"app-other","query":"acme","offset":25,"page_size":25,"sort_field":"name","sort_direction":"asc","include_active":true,"include_inactive":true,"include_paid":true,"include_trial":true,"include_dev":true,"include_community":true}`

	tests := []struct {
		name, method, target, body string
		wantPath                   string
		wantApp                    bool // the upstream body's app_id is pinned to app-own
	}{
		{name: "search", method: "POST", target: "/v3/customers/search", body: search, wantPath: "/v3/customers/search", wantApp: true},
		{name: "search without app_id", method: "POST", target: "/v3/customers/search", body: `{"query":"acme"}`, wantPath: "/v3/customers/search", wantApp: true},
		{name: "search with an unknown field", method: "POST", target: "/v3/customers/search", body: `{"query":"acme","team_id":"x"}`},
		{name: "search that is not JSON", method: "POST", target: "/v3/customers/search", body: `nope`},
		{name: "search with a query string", method: "POST", target: "/v3/customers/search?x=1", body: `{}`},
		{name: "customer", method: "GET", target: "/v3/app/app-other/customer/cust-1", wantPath: "/v3/app/app-own/customer/cust-1"},
		{name: "customer with a query string", method: "GET", target: "/v3/app/app-own/customer/cust-1?x=1"},
		{name: "customer dot-dot", method: "GET", target: "/v3/app/app-own/customer/.."},
		{name: "customer with an extra segment", method: "GET", target: "/v3/app/app-own/customer/cust-1/license"},
		{name: "customer by POST", method: "POST", target: "/v3/app/app-own/customer/cust-1", body: `{}`},
		{name: "metadata", method: "GET", target: "/v3/app/app-other/enterprise-portal/preview-metadata?customer_id=cust-1", wantPath: "/v3/app/app-own/enterprise-portal/preview-metadata?customer_id=cust-1"},
		{name: "metadata without customer", method: "GET", target: "/v3/app/app-own/enterprise-portal/preview-metadata"},
		{name: "metadata with two customers", method: "GET", target: "/v3/app/app-own/enterprise-portal/preview-metadata?customer_id=a&customer_id=b"},
		{name: "metadata with another parameter", method: "GET", target: "/v3/app/app-own/enterprise-portal/preview-metadata?customer_id=a&x=1"},
		{name: "anything else", method: "GET", target: "/v3/apps"},
		{name: "a write", method: "DELETE", target: "/v3/app/app-own/customer/cust-1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path, body, err := r.relayUpstream(newRelayRequest(t, tt.method, tt.target, tt.body), []byte(tt.body))
			if tt.wantPath == "" {
				assert.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.wantPath, path)
			if tt.wantApp {
				var got map[string]any
				require.NoError(t, json.Unmarshal(body, &got))
				assert.Equal(t, "app-own", got["app_id"])
			} else {
				assert.Nil(t, body)
			}
		})
	}

	t.Run("search keeps paging and sorting", func(t *testing.T) {
		_, body, err := r.relayUpstream(newRelayRequest(t, "POST", "/v3/customers/search", search), []byte(search))
		require.NoError(t, err)
		var got map[string]any
		require.NoError(t, json.Unmarshal(body, &got))
		assert.EqualValues(t, 25, got["offset"])
		assert.Equal(t, "name", got["sort_field"])
		assert.Equal(t, "asc", got["sort_direction"])
	})
}

// TestRelayServe drives the relay the way the preview server does: requests
// written one at a time on one connection.
func TestRelayServe(t *testing.T) {
	var gotAuth, gotPath, gotBody string
	calls := 0
	vendorAPI := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		calls++
		gotAuth = req.Header.Get("Authorization")
		gotPath = req.URL.RequestURI()
		b, _ := io.ReadAll(req.Body)
		gotBody = string(b)
		if strings.HasSuffix(req.URL.Path, "/missing") {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Write([]byte(`{"total_hits":1}`))
	}))
	defer vendorAPI.Close()

	r := &previewRelay{origin: vendorAPI.URL, token: "vendor-token", appID: "app-own", client: vendorAPI.Client()}
	server, cli := net.Pipe()
	defer server.Close()
	go r.serve(context.Background(), cli, cli)
	br := bufio.NewReader(server)
	send := func(method, target, body string) (*http.Response, string) {
		req := newRelayRequest(t, method, target, body)
		require.NoError(t, req.Write(server))
		resp, err := http.ReadResponse(br, req)
		require.NoError(t, err)
		b, _ := io.ReadAll(resp.Body)
		return resp, string(b)
	}

	resp, body := send("POST", "/v3/customers/search", `{"app_id":"app-other","query":"acme"}`)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Equal(t, `{"total_hits":1}`, body)
	assert.Equal(t, "vendor-token", gotAuth)
	assert.Equal(t, "/v3/customers/search", gotPath)
	assert.JSONEq(t, `{"app_id":"app-own","query":"acme"}`, gotBody)

	// Vendor-api errors pass through, and the connection keeps working.
	resp, _ = send("GET", "/v3/app/app-own/customer/missing", "")
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)

	// A refused request never reaches vendor-api.
	resp, _ = send("GET", "/v3/apps", "")
	assert.Equal(t, http.StatusForbidden, resp.StatusCode)
	assert.Equal(t, 2, calls)

	resp, _ = send("GET", "/v3/app/x/enterprise-portal/preview-metadata?customer_id=c%201", "")
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Equal(t, "/v3/app/app-own/enterprise-portal/preview-metadata?customer_id=c+1", gotPath)
}

func TestRelayVendorAPIUnreachable(t *testing.T) {
	vendorAPI := httptest.NewServer(http.NotFoundHandler())
	vendorAPI.Close()
	r := &previewRelay{origin: vendorAPI.URL, token: "t", appID: "app", client: http.DefaultClient}
	resp := r.handle(context.Background(), newRelayRequest(t, "GET", "/v3/app/app/customer/c", ""))
	assert.Equal(t, http.StatusBadGateway, resp.StatusCode)
}

func TestRelayLabelSet(t *testing.T) {
	assert.True(t, relayLabelSet([]byte(`{"com.replicated.ep-preview.relay":"1"}`)))
	assert.False(t, relayLabelSet([]byte(`{"com.replicated.ep-preview.relay":"2"}`)))
	assert.False(t, relayLabelSet([]byte(`null`)))
	assert.False(t, relayLabelSet([]byte(`{}`)))
}

func TestCheckPreviewCustomersSize(t *testing.T) {
	fits := strings.Repeat("a", maxPreviewEnvBytes-len("EP_PREVIEW_CUSTOMERS_JSON=")-1)
	assert.NoError(t, checkPreviewCustomersSize(fits))
	err := checkPreviewCustomersSize(fits + "a")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "--offline")
}

func TestComposeTemplateKeepsTokenOutOfContainer(t *testing.T) {
	var out bytes.Buffer
	tmpl := template.Must(template.New("compose").Parse(composeTemplate))
	require.NoError(t, tmpl.Execute(&out, composeTemplateData{AppSlug: "app", Port: 3000, AbsPath: "/repo", Image: "img"}))
	assert.NotContains(t, out.String(), "TOKEN")
	assert.Contains(t, out.String(), "EP_PREVIEW_RELAY_APP_ID=${EP_PREVIEW_RELAY_APP_ID}")
}
