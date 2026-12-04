package kotsclient

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/replicatedhq/replicated/pkg/platformclient"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAttachReleaseCBOMPreservesOriginalBytes(t *testing.T) {
	cbom := []byte("{\n  \"bomFormat\": \"CycloneDX\",\n  \"specVersion\": \"1.6\"\n}\n")
	const wantDigest = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, "/v3/app/test-app/release/42/pqc/cbom", r.URL.Path)
		assert.Equal(t, "backend", r.URL.Query().Get("service"))
		assert.Equal(t, "test-token", r.Header.Get("Authorization"))
		body, err := io.ReadAll(r.Body)
		assert.NoError(t, err)
		assert.Equal(t, cbom, body)
		w.WriteHeader(http.StatusCreated)
		fmt.Fprintf(w, `{"sha256":%q}`, wantDigest)
	}))
	defer server.Close()
	client := &VendorV3Client{HTTPClient: *platformclient.NewHTTPClient(server.URL, "test-token")}
	digest, err := client.AttachReleaseCBOM(t.Context(), "test-app", 42, "backend", bytes.NewReader(cbom))
	require.NoError(t, err)
	require.Equal(t, wantDigest, digest)
}

func TestAttachReleaseCBOMRejectsMissingReceiptDigest(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, "{}")
	}))
	defer server.Close()
	client := &VendorV3Client{HTTPClient: *platformclient.NewHTTPClient(server.URL, "test-token")}

	digest, err := client.AttachReleaseCBOM(t.Context(), "test-app", 42, "backend", bytes.NewReader(nil))
	require.ErrorContains(t, err, "missing a SHA-256 digest")
	require.Empty(t, digest)
}

func TestAttachReleaseCBOMPreservesAPIError(t *testing.T) {
	tests := []struct {
		status int
		verify func(*testing.T, error)
	}{
		{http.StatusNotFound, func(t *testing.T, err error) {
			require.ErrorIs(t, err, platformclient.ErrNotFound)
		}},
		{http.StatusForbidden, func(t *testing.T, err error) {
			var denied platformclient.ForbiddenError
			require.ErrorAs(t, err, &denied)
			require.Equal(t, "attachment rejected", denied.Message)
		}},
		{http.StatusInternalServerError, func(t *testing.T, err error) {
			var failure platformclient.APIError
			require.ErrorAs(t, err, &failure)
			require.Equal(t, http.StatusInternalServerError, failure.StatusCode)
		}},
	}
	for _, tt := range tests {
		t.Run(http.StatusText(tt.status), func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tt.status)
				fmt.Fprint(w, `{"error":{"message":"attachment rejected"}}`)
			}))
			defer server.Close()
			client := &VendorV3Client{HTTPClient: *platformclient.NewHTTPClient(server.URL, "test-token")}

			receipt, err := client.AttachReleaseCBOM(t.Context(), "test-app", 42, "backend", bytes.NewReader(nil))
			require.Empty(t, receipt)
			tt.verify(t, err)
		})
	}
}
