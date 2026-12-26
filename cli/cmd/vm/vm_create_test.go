package vm

import (
	"encoding/json"
	"fmt"
	"github.com/replicatedhq/replicated/pkg/types"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/replicatedhq/replicated/cli/internal/cmdutil"

	"github.com/replicatedhq/replicated/pkg/kotsclient"
	"github.com/replicatedhq/replicated/pkg/platformclient"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
)

func TestCreateAndWaitForVM_ForbiddenErrors(t *testing.T) {
	tests := []struct {
		name          string
		body          string
		contentType   string
		expectedError string
	}{
		{
			name:          "rbac denial returns server message",
			body:          `access to "kots/vm/create" is denied`,
			contentType:   "text/plain",
			expectedError: `access to "kots/vm/create" is denied`,
		},
		{
			name:          "non-rbac forbidden returns compatibility matrix message",
			body:          `{"error":{"message":"You must read and accept the Compatibility Matrix Terms of Service"}}`,
			contentType:   "application/json",
			expectedError: cmdutil.ErrCompatibilityMatrixTermsNotAccepted.Error(),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/v3/vm" || r.Method != http.MethodPost {
					http.NotFound(w, r)
					return
				}

				w.Header().Set("Content-Type", tt.contentType)
				w.WriteHeader(http.StatusForbidden)
				_, _ = w.Write([]byte(tt.body))
			}))
			defer server.Close()

			httpClient := platformclient.NewHTTPClient(server.URL, "fake-api-key")
			runner := &createOptions{Commands: New(&cmdutil.Dependencies{
				KotsAPI: &kotsclient.VendorV3Client{HTTPClient: *httpClient},
			})}

			_, err := runner.createAndWaitForVM(t.Context(), kotsclient.CreateVMOpts{
				Name:         "test-vm",
				Distribution: "ubuntu",
				Version:      "22.04",
				Count:        1,
			})
			require.Error(t, err)
			require.Equal(t, tt.expectedError, err.Error())
		})
	}
}

func TestCreateVMNetworkAndNetworkPolicyAreMutuallyExclusive(t *testing.T) {
	runner := &createOptions{Commands: New(&cmdutil.Dependencies{})}
	runner.Name = "test-vm"
	runner.Distribution = "ubuntu"
	runner.Network = "network-id"
	runner.NetworkPolicy = "airgap"

	err := runner.createVM(&cobra.Command{}, nil)
	require.ErrorContains(t, err, "cannot specify both --network and --network-policy")
}

func TestCreateVM_OverlayFSRequestBody(t *testing.T) {
	tests := []struct {
		name               string
		overlayFS          bool
		expectFieldPresent bool
		expectFieldValue   bool
	}{
		{name: "overlayfs true sends overlayfs:true", overlayFS: true, expectFieldPresent: true, expectFieldValue: true},
		{name: "overlayfs false omits the field", overlayFS: false, expectFieldPresent: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var capturedBody map[string]any
			var handlerErr error

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/v3/vm" || r.Method != http.MethodPost {
					http.NotFound(w, r)
					return
				}

				bodyBytes, err := io.ReadAll(r.Body)
				if err != nil {
					handlerErr = fmt.Errorf("read body: %w", err)
					http.Error(w, handlerErr.Error(), http.StatusInternalServerError)
					return
				}
				if err := json.Unmarshal(bodyBytes, &capturedBody); err != nil {
					handlerErr = fmt.Errorf("unmarshal body: %w", err)
					http.Error(w, handlerErr.Error(), http.StatusInternalServerError)
					return
				}

				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusCreated)
				_, _ = w.Write([]byte(`{"vms":[{"id":"vm-1","status":"assigned"}]}`))
			}))
			defer server.Close()

			httpClient := platformclient.NewHTTPClient(server.URL, "fake-api-key")
			runner := &createOptions{Commands: New(&cmdutil.Dependencies{
				KotsAPI: &kotsclient.VendorV3Client{HTTPClient: *httpClient},
			})}

			_, err := runner.createAndWaitForVM(t.Context(), kotsclient.CreateVMOpts{
				Name:         "test-vm",
				Distribution: "ubuntu",
				Version:      "24.04",
				Count:        1,
				OverlayFS:    tt.overlayFS,
			})
			require.NoError(t, handlerErr, "handler failed to capture request body")
			require.NoError(t, err)

			val, ok := capturedBody["overlayfs"]
			if tt.expectFieldPresent {
				require.True(t, ok, "expected overlayfs field in request body")
				require.Equal(t, tt.expectFieldValue, val)
			} else {
				require.False(t, ok, "expected overlayfs field to be omitted from request body")
			}
		})
	}
}

func TestWaitForVMsChecksFreshStatus(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"vm":{"id":"vm","status":"error"}}`)
	}))
	defer server.Close()
	client := &kotsclient.VendorV3Client{HTTPClient: *platformclient.NewHTTPClient(server.URL, "token")}
	_, err := waitForVMs(t.Context(), client, []*types.VM{{ID: "vm", Status: types.VMStatusQueued}}, time.Second)
	require.ErrorContains(t, err, "failed to provision")
}
