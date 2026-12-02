package cmd

import (
	"archive/tar"
	"bytes"
	"io"
	"path"
	"strings"
	"testing"

	"github.com/replicatedhq/replicated/pkg/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCustomerToPreviewLicense_HelmInstallEnabled(t *testing.T) {
	app := &types.App{
		ID:   "app_abc",
		Name: "Test App",
	}

	tests := []struct {
		name     string
		customer types.Customer
		want     bool
	}{
		{
			name: "IsHelmInstallEnabled true is mapped",
			customer: types.Customer{
				ID:                   "cust_abc",
				Name:                 "Helm Customer",
				IsHelmInstallEnabled: true,
			},
			want: true,
		},
		{
			name: "IsHelmInstallEnabled false is mapped",
			customer: types.Customer{
				ID:                   "cust_def",
				Name:                 "No Helm Customer",
				IsHelmInstallEnabled: false,
			},
			want: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pl := customerToPreviewLicense(app, tt.customer)
			assert.Equal(t, tt.want, pl.IsHelmInstallEnabled)
		})
	}
}

func TestCustomerToPreviewLicense_KurlInstallEnabled(t *testing.T) {
	app := &types.App{
		ID:   "app_abc",
		Name: "Test App",
	}

	tests := []struct {
		name     string
		customer types.Customer
		want     bool
	}{
		{
			name: "IsKurlInstallEnabled true is mapped",
			customer: types.Customer{
				ID:                   "cust_abc",
				Name:                 "Kurl Customer",
				IsKurlInstallEnabled: true,
			},
			want: true,
		},
		{
			name: "IsKurlInstallEnabled false is mapped",
			customer: types.Customer{
				ID:                   "cust_def",
				Name:                 "No Kurl Customer",
				IsKurlInstallEnabled: false,
			},
			want: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pl := customerToPreviewLicense(app, tt.customer)
			assert.Equal(t, tt.want, pl.IsKurlInstallEnabled)
		})
	}
}

func TestCustomerToPreviewLicense_HelmAirgapEnabled(t *testing.T) {
	app := &types.App{
		ID:   "app_abc",
		Name: "Test App",
	}

	tests := []struct {
		name     string
		customer types.Customer
		want     bool
	}{
		{
			name: "IsHelmAirgapEnabled true is mapped",
			customer: types.Customer{
				ID:                  "cust_abc",
				Name:                "Airgap Customer",
				IsHelmAirgapEnabled: true,
			},
			want: true,
		},
		{
			name: "IsHelmAirgapEnabled false is mapped",
			customer: types.Customer{
				ID:   "cust_def",
				Name: "No Airgap Customer",
			},
			want: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pl := customerToPreviewLicense(app, tt.customer)
			assert.Equal(t, tt.want, pl.IsHelmAirgapEnabled)
		})
	}
}

func TestCustomerToPreviewLicense_AllCapabilities(t *testing.T) {
	app := &types.App{
		ID:   "app_abc",
		Name: "Test App",
	}

	cust := types.Customer{
		ID:                                "cust_full",
		Name:                              "Full Customer",
		Email:                             "full@example.com",
		InstallationID:                    "inst_123",
		IsAirgapEnabled:                   true,
		IsGitopsSupported:                 true,
		IsIdentityServiceSupported:        true,
		IsGeoaxisSupported:                true,
		IsSnapshotSupported:               true,
		IsSupportBundleUploadEnabled:      true,
		IsEmbeddedClusterDownloadEnabled:  true,
		IsEmbeddedClusterMultinodeEnabled: true,
		IsKotsInstallEnabled:              true,
		IsHelmInstallEnabled:              true,
		IsKurlInstallEnabled:              true,
		IsHelmAirgapEnabled:               true,
	}

	pl := customerToPreviewLicense(app, cust)

	assert.Equal(t, "inst_123", pl.ID)
	assert.Equal(t, app.ID, pl.AppID)
	assert.Equal(t, app.Name, pl.AppName)
	assert.Equal(t, "cust_full", pl.CustomerID)
	assert.Equal(t, "Full Customer", pl.CustomerName)
	assert.Equal(t, "full@example.com", pl.CustomerEmail)

	assert.True(t, pl.IsAirgapSupported)
	assert.True(t, pl.IsGitopsSupported)
	assert.True(t, pl.IsIdentityServiceSupported)
	assert.True(t, pl.IsGeoaxisSupported)
	assert.True(t, pl.IsSnapshotSupported)
	assert.True(t, pl.IsSupportBundleUploadSupported)
	assert.True(t, pl.IsEmbeddedClusterDownloadEnabled)
	assert.True(t, pl.IsEmbeddedClusterMultiNodeEnabled)
	assert.True(t, pl.IsKotsInstallEnabled)
	assert.True(t, pl.IsHelmInstallEnabled)
	assert.True(t, pl.IsKurlInstallEnabled)
	assert.True(t, pl.IsHelmAirgapEnabled)
}

func TestComposeArgs(t *testing.T) {
	// Images without the label get the original single `up`, unchanged.
	assert.Equal(t, []string{"compose", "-f", "c.yml", "up", "--pull", "always"}, legacyComposeUpArgs("c.yml", true))
	assert.Equal(t, []string{"compose", "-f", "c.yml", "up"}, legacyComposeUpArgs("c.yml", false))
	// --force-recreate keeps a previous run's copied customers out of a run
	// without customers (no token, or the fetch failed).
	assert.Equal(t, []string{"compose", "-f", "c.yml", "create", "--force-recreate"}, composeCreateArgs("c.yml"))
	assert.Equal(t, []string{"compose", "-f", "c.yml", "up"}, composeUpArgs("c.yml"))
}

func TestCustomersFileLabelSet(t *testing.T) {
	tests := []struct {
		name   string
		labels string
		want   bool
	}{
		{name: "label at the copied path", labels: `{"` + previewCustomersLabel + `":"` + previewCustomersPath + `"}`, want: true},
		{name: "older image without labels", labels: `null`},
		{name: "other labels only", labels: `{"org.opencontainers.image.version":"1"}`},
		{name: "label at another path", labels: `{"` + previewCustomersLabel + `":"/elsewhere.json"}`},
		{name: "unparseable inspect output", labels: `<no value>`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, customersFileLabelSet([]byte(tt.labels)))
		})
	}
}

func TestPreviewEnvSetsComposeVariables(t *testing.T) {
	env := previewEnv("tok", "abc")
	assert.Contains(t, env, "REPLICATED_API_TOKEN=tok")
	assert.Contains(t, env, "EP_PREVIEW_CUSTOMERS_JSON=abc")
}

// A list far beyond the 128 KiB single-env-string limit must survive the
// archive intact, at the path the preview image reads.
func TestPreviewCustomersTar(t *testing.T) {
	payload := []byte(`[{"customerId":"` + strings.Repeat("x", 300*1024) + `"}]`)
	archive, err := previewCustomersTar(payload)
	require.NoError(t, err)

	tr := tar.NewReader(bytes.NewReader(archive))
	dir, err := tr.Next()
	require.NoError(t, err)
	assert.Equal(t, byte(tar.TypeDir), dir.Typeflag)
	assert.Equal(t, "ep-preview/", dir.Name)

	file, err := tr.Next()
	require.NoError(t, err)
	assert.Equal(t, "ep-preview/customers.json", file.Name)
	assert.Equal(t, "/run/ep-preview/customers.json", path.Join(previewCustomersRoot, file.Name))
	got, err := io.ReadAll(tr)
	require.NoError(t, err)
	assert.Equal(t, payload, got)

	_, err = tr.Next()
	assert.Equal(t, io.EOF, err)
}
