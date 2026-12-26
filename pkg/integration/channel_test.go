package integration

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/gorilla/mux"
	"github.com/replicatedhq/replicated/pkg/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestChannelReleases(t *testing.T) {
	tests := []struct {
		name        string
		cliArgs     []string
		channels    []map[string]interface{}
		releases    interface{}
		wantFormat  format
		wantLines   int
		wantOutput  string            // when set, asserted exactly
		wantContain []string          // substrings the output must contain
		wantQuery   map[string]string // query params asserted on the releases request
		wantExit    int               // expected non-zero exit; 0 means must succeed
		assertJSON  func(t *testing.T, raw []byte)
	}{
		{
			name:    "kots channel releases by ID, table, with demoted state",
			cliArgs: []string{"channel", "releases", "chan-1"},
			channels: []map[string]interface{}{
				{"id": "chan-1", "name": "Stable", "channelSlug": "stable"},
			},
			releases: []map[string]interface{}{
				{"channelSequence": 5, "sequence": 12, "semver": "1.2.0", "isDemoted": false},
				{"channelSequence": 4, "sequence": 11, "semver": "1.1.0", "isDemoted": true, "demotedAt": "2026-05-01T00:00:00Z"},
			},
			wantFormat: FormatTable,
			wantContain: []string{
				"CHANNEL_SEQUENCE", "RELEASE_SEQUENCE", "VERSION", "STATE",
				"1.2.0", "active",
				"1.1.0", "demoted",
			},
		},
		{
			// Exercises GetChannelByName's fallthrough: GET /v3/app/.../channel/Stable
			// returns 404 (not an ID), then GET /v3/app/.../channels?channelName=Stable
			// returns the list, and we match by name.
			name:    "kots channel releases by name resolves through ListChannels",
			cliArgs: []string{"channel", "releases", "Stable"},
			channels: []map[string]interface{}{
				{"id": "chan-1", "name": "Stable", "channelSlug": "stable"},
			},
			releases: []map[string]interface{}{
				{"channelSequence": 1, "sequence": 1, "semver": "1.0.0"},
			},
			wantFormat:  FormatTable,
			wantContain: []string{"1.0.0", "active"},
		},
		{
			name:     "filter and sort before taking the requested page",
			cliArgs:  []string{"channel", "releases", "chan-1", "--filter", "1.", "--sort", "version", "--page", "1", "--page-size", "1", "--output", "json"},
			channels: []map[string]interface{}{{"id": "chan-1", "name": "Stable"}},
			releases: []map[string]interface{}{
				{"semver": "1.10.0"}, {"semver": "0.2.0"}, {"semver": "1.9.0"},
			},
			wantFormat: FormatJSON,
			assertJSON: func(t *testing.T, raw []byte) {
				var got []*types.ChannelRelease
				require.NoError(t, json.Unmarshal(raw, &got))
				require.Len(t, got, 1)
				assert.Equal(t, "1.10.0", got[0].Semver)
			},
		},
		{
			name:    "--page without --page-size errors",
			cliArgs: []string{"channel", "releases", "chan-1", "--page", "2"},
			channels: []map[string]interface{}{
				{"id": "chan-1", "name": "Stable", "channelSlug": "stable"},
			},
			releases:    []map[string]interface{}{},
			wantExit:    1,
			wantContain: []string{"--page requires --page-size"},
		},
		{
			name:    "kots channel releases JSON includes isDemoted/demotedAt",
			cliArgs: []string{"channel", "releases", "chan-1", "--output", "json"},
			channels: []map[string]interface{}{
				{"id": "chan-1", "name": "Stable", "channelSlug": "stable"},
			},
			releases: []map[string]interface{}{
				{"channelSequence": 4, "sequence": 11, "semver": "1.1.0", "isDemoted": true, "demotedAt": "2026-05-01T00:00:00Z"},
			},
			wantFormat: FormatJSON,
			assertJSON: func(t *testing.T, raw []byte) {
				var got []*types.ChannelRelease
				require.NoError(t, json.Unmarshal(raw, &got))
				require.Len(t, got, 1)
				assert.Equal(t, "1.1.0", got[0].Semver)
				assert.True(t, got[0].IsDemoted)
				require.NotNil(t, got[0].DemotedAt)
			},
		},
		{
			name:    "kots channel releases pagination sends currentPage=0 explicitly",
			cliArgs: []string{"channel", "releases", "chan-1", "--page", "0", "--page-size", "5"},
			channels: []map[string]interface{}{
				{"id": "chan-1", "name": "Stable", "channelSlug": "stable"},
			},
			releases: []map[string]interface{}{
				{"channelSequence": 5, "sequence": 12, "semver": "1.2.0"},
			},
			wantQuery: map[string]string{
				"currentPage": "0",
				"pageSize":    "5",
			},
			wantFormat:  FormatTable,
			wantContain: []string{"1.2.0", "active"},
		},
		{
			name:    "kots channel releases empty channel",
			cliArgs: []string{"channel", "releases", "chan-1"},
			channels: []map[string]interface{}{
				{"id": "chan-1", "name": "Stable", "channelSlug": "stable"},
			},
			releases:   []map[string]interface{}{},
			wantFormat: FormatTable,
			wantOutput: "No releases in channel\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var capturedQuery sync.Map
			server := setupChannelTestServer(t, tt.channels, tt.releases, &capturedQuery)
			defer server.Close()

			cmd := getCommand(tt.cliArgs, server)
			// Per-test HOME so the app cache from one case doesn't bleed into the next
			// (getCommand defaults HOME to os.TempDir(), which is shared across cases).
			cmd.Env = append(cmd.Env, "REPLICATED_APP=test-app", "HOME="+t.TempDir())

			out, err := cmd.CombinedOutput()
			if tt.wantExit != 0 {
				assert.Error(t, err, "expected non-zero exit; output:\n%s", string(out))
				for _, want := range tt.wantContain {
					assert.Contains(t, string(out), want)
				}
				return
			}
			assert.NoError(t, err, "cli failed: %s", string(out))

			if tt.wantOutput != "" {
				require.Equal(t, tt.wantOutput, string(out))
				return
			}

			if tt.wantFormat == FormatJSON && tt.assertJSON != nil {
				tt.assertJSON(t, out)
				return
			}

			for _, want := range tt.wantContain {
				assert.Contains(t, string(out), want, "missing %q in output:\n%s", want, out)
			}

			if tt.wantQuery != nil {
				for k, v := range tt.wantQuery {
					got, ok := capturedQuery.Load(k)
					assert.True(t, ok, "expected query param %q not sent", k)
					assert.Equal(t, v, got, "query param %q mismatch", k)
				}
			}
		})
	}
}

// setupChannelTestServer wires the minimum endpoints needed to drive
// `replicated channel releases` end-to-end.
func setupChannelTestServer(t *testing.T, channels []map[string]interface{}, releases interface{}, capturedQuery *sync.Map) *httptest.Server {
	t.Helper()
	r := mux.NewRouter()

	r.Methods(http.MethodGet).Path("/v3/apps").HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"apps":[{"id":"app-123","name":"Test App","slug":"test-app"}]}`))
	})

	// GetChannelByName first tries GetChannel by ID. Returns the channel if the
	// arg matches a known ID, else 404 to trigger the ListChannels fallthrough.
	r.Methods(http.MethodGet).Path("/v3/app/{appID}/channel/{channelID}").HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		vars := mux.Vars(req)
		for _, c := range channels {
			if c["id"] == vars["channelID"] {
				body, _ := json.Marshal(map[string]interface{}{"channel": c})
				w.WriteHeader(http.StatusOK)
				w.Write(body)
				return
			}
		}
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"error":"not found"}`))
	})

	// ListChannels — fallthrough path when GetChannel-by-ID returned 404 because
	// the arg was actually a name.
	r.Methods(http.MethodGet).Path("/v3/app/{appID}/channels").HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		body, _ := json.Marshal(map[string]interface{}{"channels": channels})
		w.WriteHeader(http.StatusOK)
		w.Write(body)
	})

	r.Methods(http.MethodGet).Path("/v3/app/{appID}/channel/{channelID}/releases").HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		for k, v := range req.URL.Query() {
			if len(v) > 0 {
				capturedQuery.Store(k, v[0])
			}
		}
		body, _ := json.Marshal(map[string]interface{}{"releases": releases})
		w.WriteHeader(http.StatusOK)
		w.Write(body)
	})

	r.Methods(http.MethodPatch).Path("/v3/app/app-123/channel/chan-1").HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		var patch types.PatchChannelRequest
		assert.NoError(t, json.NewDecoder(req.Body).Decode(&patch))
		capturedQuery.Store("semverRequired", patch.SemverRequired)
		w.Write([]byte(`{}`))
	})

	// Catch-all to surface unexpected calls in test output.
	r.PathPrefix("/").HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		t.Errorf("unexpected %s %s?%s", req.Method, req.URL.Path, req.URL.RawQuery)
		http.NotFound(w, req)
	})

	return httptest.NewServer(r)
}

func TestChannelSemanticVersioningResolvesSelector(t *testing.T) {
	for _, tc := range []struct {
		verb, selector string
		enabled        bool
	}{
		{"enable-semantic-versioning", "Stable", true},
		{"disable-semantic-versioning", "stable", false},
	} {
		t.Run(tc.verb, func(t *testing.T) {
			var captured sync.Map
			server := setupChannelTestServer(t, []map[string]interface{}{
				{"id": "chan-1", "name": "Stable", "channelSlug": "stable"},
			}, nil, &captured)
			defer server.Close()
			cmd := getCommand([]string{"channel", tc.verb, tc.selector}, server)
			cmd.Env = append(cmd.Env, "REPLICATED_APP=test-app", "HOME="+t.TempDir())
			out, err := cmd.CombinedOutput()
			require.NoError(t, err, "%s", out)
			value, ok := captured.Load("semverRequired")
			require.True(t, ok)
			require.Equal(t, &tc.enabled, value)
		})
	}
}
