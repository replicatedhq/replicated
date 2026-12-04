package kotsclient

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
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
	hash := sha256.Sum256(cbom)
	wantDigest := hex.EncodeToString(hash[:])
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
