package kotsclient

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/replicatedhq/replicated/pkg/platformclient"
	"github.com/replicatedhq/replicated/pkg/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetKotsChannelMetadataOmitsReleaseHistory(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/v3/app/app-id/channel/channel-id", r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Query().Get("excludeReleases") == "true" {
			assert.Empty(t, r.URL.Query().Get("includeInstallerImages"))
			_, _ = w.Write([]byte(`{"channel":{"id":"channel-id","channelSequence":42,"chartReleases":[{"name":"example"}],"replicatedRegistryDomain":"registry.example.com","customHostNameOverrides":{"registry":{"hostname":"custom.example.com"}},"releases":[]}}`))
			return
		}
		assert.False(t, r.URL.Query().Has("excludeReleases"))
		assert.Equal(t, "all", r.URL.Query().Get("includeInstallerImages"))
		_, _ = w.Write([]byte(`{"channel":{"id":"channel-id","channelSequence":42,"releases":[{"channelSequence":42}]}}`))
	}))
	defer server.Close()

	api := platformclient.NewHTTPClient(server.URL, "test-token")
	client := VendorV3Client{HTTPClient: *api}

	metadata, err := client.GetKotsChannelMetadata("app-id", "channel-id")
	require.NoError(t, err)
	assert.Equal(t, int32(42), metadata.ChannelSequence)
	assert.Empty(t, metadata.Releases)
	assert.Len(t, metadata.ChartReleases, 1)
	assert.Equal(t, "registry.example.com", metadata.ReplicatedRegistryDomain)
	assert.Equal(t, "custom.example.com", metadata.CustomHostNameOverrides.Registry.Hostname)

	channel, err := client.GetChannel("app-id", "channel-id", "all")
	require.NoError(t, err)
	assert.Equal(t, int64(42), channel.ChannelSequence)

	full, err := client.GetKotsChannel("app-id", "channel-id", "all")
	require.NoError(t, err)
	require.Len(t, full.Releases, 1)
	assert.Equal(t, int32(42), full.Releases[0].ChannelSequence)
}

func TestListChannelReleasesByVersion(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/v3/app/app-id/channel/channel-id/releases", r.URL.Path)
		require.Equal(t, "test-token", r.Header.Get("Authorization"))
		require.Equal(t, "2.17.12", r.URL.Query().Get("versionLabel"))
		require.Equal(t, "20", r.URL.Query().Get("pageSize"))

		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"releases": []types.ChannelRelease{
				{Semver: "2.17.12"},
			},
		})
	}))
	defer server.Close()

	api := platformclient.NewHTTPClient(server.URL, "test-token")
	client := VendorV3Client{HTTPClient: *api}

	releases, err := client.ListChannelReleasesByVersion("app-id", "channel-id", "2.17.12", "")
	require.NoError(t, err)
	require.Len(t, releases, 1)
	require.Equal(t, "2.17.12", releases[0].Semver)
}
