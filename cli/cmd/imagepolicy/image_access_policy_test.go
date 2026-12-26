package imagepolicy

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/replicatedhq/replicated/cli/cmd/customer"

	"github.com/replicatedhq/replicated/cli/internal/cmdutil"

	"github.com/replicatedhq/replicated/client"
	"github.com/replicatedhq/replicated/pkg/platformclient"
	"github.com/spf13/cobra"
)

func TestImageAccessPolicyWrites(t *testing.T) {
	const policy = "{\n  \"v1\": {\"images\": {\"allowed\": [], \"denied\": []}}\n}\n"
	filename := filepath.Join(t.TempDir(), "policy.json")
	if err := os.WriteFile(filename, []byte(policy), 0600); err != nil {
		t.Fatal(err)
	}

	for _, input := range []struct {
		name     string
		file     string
		customer bool
		clear    bool
	}{
		{name: "app file", file: filename},
		{name: "app stdin", file: "-"},
		{name: "customer file", file: filename, customer: true},
		{name: "customer stdin", file: "-", customer: true},
		{name: "customer clear", customer: true, clear: true},
	} {
		t.Run(input.name, func(t *testing.T) {
			received := make(chan json.RawMessage, 1)
			method, path, field := http.MethodPut, "/v3/app/test-app/image_access_policy", "policy"
			if input.customer {
				method, path, field = http.MethodPatch, "/v3/customer/test-customer", "image_access_policy"
			}
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				if input.customer && req.Method == http.MethodGet &&
					(req.URL.Path == "/v3/customer/test-customer" || req.URL.Path == "/v3/app/test-app/customer/test-customer") {
					w.Header().Set("Content-Type", "application/json")
					_, _ = w.Write([]byte(`{"customer":{"id":"test-customer"}}`))
					return
				}
				if req.Method != method || req.URL.Path != path {
					http.NotFound(w, req)
					return
				}
				var body map[string]json.RawMessage
				if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
					http.Error(w, err.Error(), http.StatusBadRequest)
					return
				}
				received <- body[field]
				w.WriteHeader(http.StatusNoContent)
			}))
			defer server.Close()

			r := New(&cmdutil.Dependencies{
				Stdout:      io.Discard,
				AppID:       "test-app",
				PlatformAPI: platformclient.NewHTTPClient(server.URL, "test-token"),
			})
			root := &cobra.Command{Use: "replicated"}
			args := []string{"app", "image-access-policy", "set"}
			parent := &cobra.Command{Use: "app"}
			if input.customer {
				r.API = client.NewClient(server.URL, "test-token", server.URL)
				parent = customer.New(r.Dependencies).InitCustomersCommand(root)
				args = []string{"customer", "image-access-policy", "set", "test-customer"}
			} else {
				root.AddCommand(parent)
			}
			if input.customer {
				r.InitCustomerImageAccessPolicyCommand(parent)
			} else {
				r.InitAppImageAccessPolicyCommand(parent)
			}
			root.SetIn(strings.NewReader(policy))
			if input.clear {
				root.SetArgs([]string{"customer", "image-access-policy", "clear", "test-customer"})
			} else {
				root.SetArgs(append(args, "--file", input.file))
			}
			if err := root.Execute(); err != nil {
				t.Fatal(err)
			}
			select {
			case got := <-received:
				if input.clear {
					if string(got) != "null" {
						t.Fatalf("policy = %s, want null", got)
					}
					return
				}
				var text string
				if err := json.Unmarshal(got, &text); err != nil {
					t.Fatal(err)
				}
				if text != policy {
					t.Fatalf("policy = %q, want %q", text, policy)
				}
			default:
				t.Fatal("policy was not sent")
			}
		})
	}
}

func TestImageAccessPolicyGetPrintsPolicyText(t *testing.T) {
	const policy = "{\n  \"v1\": {\"images\": {\"allowed\": [\"**/*\"], \"denied\": []}}\n}"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.Method != http.MethodGet {
			http.NotFound(w, req)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch req.URL.Path {
		case "/v3/app/test-app/image_access_policy":
			_ = json.NewEncoder(w).Encode(map[string]string{"policy": policy})
		case "/v3/customer/test-customer":
			_, _ = w.Write([]byte(`{"customer":{"id":"test-customer"}}`))
		case "/v3/app/test-app/customer/test-customer":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"customer": map[string]any{"imageAccessPolicy": policy, "isImageAccessPolicySet": false},
			})
		default:
			http.NotFound(w, req)
		}
	}))
	defer server.Close()

	r := New(&cmdutil.Dependencies{
		Stdout:      io.Discard,
		AppID:       "test-app",
		API:         client.NewClient(server.URL, "test-token", server.URL),
		PlatformAPI: platformclient.NewHTTPClient(server.URL, "test-token"),
	})
	for _, command := range []struct {
		name string
		args []string
	}{
		{name: "app", args: []string{"app", "image-access-policy", "get"}},
		{name: "customer", args: []string{"customer", "image-access-policy", "get", "test-customer"}},
	} {
		t.Run(command.name, func(t *testing.T) {
			root := &cobra.Command{Use: "replicated"}
			app := &cobra.Command{Use: "app"}
			root.AddCommand(app)
			r.InitAppImageAccessPolicyCommand(app)
			r.InitCustomerImageAccessPolicyCommand(customer.New(r.Dependencies).InitCustomersCommand(root))
			var output bytes.Buffer
			root.SetOut(&output)
			root.SetArgs(command.args)
			if err := root.Execute(); err != nil {
				t.Fatal(err)
			}
			if got := output.String(); got != policy+"\n" {
				t.Fatalf("policy = %q, want %q", got, policy+"\n")
			}
		})
	}
}

func TestImageAccessPolicySetExplainsPositionalFileMigration(t *testing.T) {
	for _, args := range [][]string{
		{"app", "image-access-policy", "set", "policy.json"},
		{"customer", "image-access-policy", "set", "test-customer", "policy.json"},
	} {
		t.Run(args[0], func(t *testing.T) {
			r := New(&cmdutil.Dependencies{})
			root := &cobra.Command{Use: "replicated", SilenceErrors: true}
			app := &cobra.Command{Use: "app"}
			root.AddCommand(app)
			r.InitAppImageAccessPolicyCommand(app)
			r.InitCustomerImageAccessPolicyCommand(customer.New(r.Dependencies).InitCustomersCommand(root))
			root.SetArgs(args)
			err := root.Execute()
			if err == nil || !strings.Contains(err.Error(), `--file "policy.json"`) {
				t.Fatalf("expected migration guidance, got %v", err)
			}
		})
	}
}

func TestAppImageAccessPolicyGetRejectsUnexpectedResponse(t *testing.T) {
	for _, body := range []string{`{"v1":{"images":{"allowed":[],"denied":[]}}}`, `{"policy":null}`, `{"policy":""}`} {
		t.Run(body, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				_, _ = w.Write([]byte(body))
			}))
			defer server.Close()
			r := New(&cmdutil.Dependencies{
				Stdout:      io.Discard,
				AppID:       "test-app",
				PlatformAPI: platformclient.NewHTTPClient(server.URL, "test-token"),
			})
			app := &cobra.Command{Use: "app", SilenceErrors: true}
			r.InitAppImageAccessPolicyCommand(app)
			var output bytes.Buffer
			app.SetOut(&output)
			app.SetArgs([]string{"image-access-policy", "get"})
			err := app.Execute()
			if err == nil || !strings.Contains(err.Error(), "missing a non-empty policy field") {
				t.Fatalf("expected a response error, got %v", err)
			}
			if output.Len() != 0 {
				t.Fatalf("expected no policy output, got %q", output.String())
			}
		})
	}
}
