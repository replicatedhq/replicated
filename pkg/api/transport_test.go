package api

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestGetFeaturesRespectsCanceledContext(t *testing.T) {
	originalHTTPClient := httpClient
	defer func() {
		httpClient = originalHTTPClient
	}()

	httpClient = &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			select {
			case <-r.Context().Done():
				return nil, r.Context().Err()
			case <-time.After(20 * time.Millisecond):
				return nil, errors.New("request context was not canceled")
			}
		}),
	}

	client := New("https://example.test", "test-api-key")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := client.GetFeatures(ctx)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled error, got %v", err)
	}
}

func TestDoJSONWithoutUnmarshalRespectsCanceledContext(t *testing.T) {
	originalHTTPClient := httpClient
	defer func() {
		httpClient = originalHTTPClient
	}()

	httpClient = &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			select {
			case <-r.Context().Done():
				return nil, r.Context().Err()
			case <-time.After(20 * time.Millisecond):
				return nil, errors.New("request context was not canceled")
			}
		}),
	}

	client := New("https://example.test", "test-api-key")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := client.DoJSONWithoutUnmarshal(ctx, "GET", "/v3/apps", "")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled error, got %v", err)
	}
}

func TestDoJSONWithoutUnmarshalErrorHandlingAndHeaders(t *testing.T) {
	originalHTTPClient := httpClient
	defer func() {
		httpClient = originalHTTPClient
	}()

	tests := []struct {
		name           string
		statusCode     int
		body           string
		wantErrIs      error
		wantForbidden  bool
		wantAPIError   bool
		wantStatusCode int
	}{
		{
			name:       "not found",
			statusCode: http.StatusNotFound,
			body:       `{"message":"missing"}`,
			wantErrIs:  ErrNotFound,
		},
		{
			name:          "forbidden",
			statusCode:    http.StatusForbidden,
			body:          `{"error":{"message":"no access"}}`,
			wantForbidden: true,
		},
		{
			name:           "other error",
			statusCode:     http.StatusBadRequest,
			body:           `{"message":"bad request"}`,
			wantAPIError:   true,
			wantStatusCode: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var gotReq *http.Request
			httpClient = &http.Client{
				Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
					gotReq = r
					return &http.Response{
						StatusCode: tt.statusCode,
						Body:       io.NopCloser(bytes.NewBufferString(tt.body)),
						Header:     make(http.Header),
					}, nil
				}),
			}

			client := New("https://example.test", "test-api-key")
			_, err := client.DoJSONWithoutUnmarshal(context.Background(), "GET", "/v3/apps", "")
			if err == nil {
				t.Fatal("expected error, got nil")
			}

			if gotReq == nil {
				t.Fatal("request was not made")
			}
			if gotReq.Header.Get("Authorization") != "test-api-key" {
				t.Fatalf("expected Authorization header, got %q", gotReq.Header.Get("Authorization"))
			}
			if !strings.HasPrefix(gotReq.Header.Get("User-Agent"), "Replicated/") {
				t.Fatalf("expected User-Agent header, got %q", gotReq.Header.Get("User-Agent"))
			}

			if tt.wantErrIs != nil && !errors.Is(err, tt.wantErrIs) {
				t.Fatalf("expected error %v, got %v", tt.wantErrIs, err)
			}
			if tt.wantForbidden {
				var forbiddenErr ForbiddenError
				if !errors.As(err, &forbiddenErr) {
					t.Fatalf("expected ForbiddenError, got %T: %v", err, err)
				}
				if !errors.Is(err, ErrForbidden) {
					t.Fatalf("expected ErrForbidden unwrap, got %v", err)
				}
			}
			if tt.wantAPIError {
				var apiErr APIError
				if !errors.As(err, &apiErr) {
					t.Fatalf("expected APIError, got %T: %v", err, err)
				}
				if apiErr.StatusCode != tt.wantStatusCode {
					t.Fatalf("expected status %d, got %d", tt.wantStatusCode, apiErr.StatusCode)
				}
			}
		})
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestResponseBodyToErrorMessage(t *testing.T) {
	tests := []struct {
		name string
		body string
		want string
	}{
		{
			name: "v3 error key surfaces its message",
			body: `{"error":"A release sequence conflict occurred. It is safe to retry this request."}`,
			want: "A release sequence conflict occurred. It is safe to retry this request.",
		},
		{
			name: "message key still wins over error key",
			body: `{"message":"the message","error":"the error"}`,
			want: "the message",
		},
		{
			name: "known error code maps to its friendly message",
			body: `{"error_code":"CUSTOMER_CHANNEL_ERROR"}`,
			want: knownErrorCodes["CUSTOMER_CHANNEL_ERROR"],
		},
		{
			name: "non-JSON body passes through",
			body: "gateway timeout",
			want: "gateway timeout",
		},
		{
			name: "JSON without a recognized key passes through",
			body: `{"foo":"bar"}`,
			want: `{"foo":"bar"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, responseBodyToErrorMessage([]byte(tt.body)))
		})
	}
}

func TestVendorRequestsUseConfiguredOriginAndAuthorization(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.Header.Get("Authorization") != "test-token" {
			t.Error("missing or unexpected Authorization header")
		}
		switch req.URL.Path {
		case "/vendor/v1/user/features", "/vendor/v3/apps", "/vendor/v3/vm/xyz":
			fmt.Fprint(w, "{}")
		default:
			t.Errorf("unexpected path %q", req.URL.Path)
			http.NotFound(w, req)
		}
	}))
	defer server.Close()
	client := New(server.URL+"/vendor", "test-token")
	_, err := client.GetFeatures(t.Context())
	require.NoError(t, err)
	_, err = client.DoJSONWithoutUnmarshal(t.Context(), http.MethodGet, "/v3/apps", "")
	require.NoError(t, err)
	_, err = client.GetVM(t.Context(), "xyz")
	require.NoError(t, err)
}

func TestCommandRequestCancellation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer server.Close()
	c := New(server.URL, "token")
	c.LinterOrigin = server.URL
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	_, err := c.GetVM(ctx, "vm")
	require.ErrorIs(t, err, context.Canceled)
	_, err = c.LintRelease(ctx, nil, false, "application/yaml")
	require.ErrorIs(t, err, context.Canceled)
	_, err = c.LintRelease(t.Context(), nil, false, "application/yaml")
	require.ErrorContains(t, err, "503")
}

func TestRegistryRequestsKeepCredentialsScopedToOrigin(t *testing.T) {
	newClient := func(token string) *Client {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			if req.URL.Path != "/vendor/v3/external_registries" || req.Header.Get("Authorization") != token {
				t.Error("registry request used the wrong origin or credentials")
				http.Error(w, "unexpected request", http.StatusForbidden)
				return
			}
			fmt.Fprint(w, `{"external_registries":[]}`)
		}))
		t.Cleanup(server.Close)
		return New(server.URL+"/vendor", token)
	}
	a, b := newClient("first"), newClient("second")
	for _, client := range []*Client{a, b, a} {
		_, err := client.ListRegistries(t.Context())
		require.NoError(t, err)
	}
}
