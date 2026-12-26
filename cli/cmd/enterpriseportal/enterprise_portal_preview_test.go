package enterpriseportal

import (
	"strings"
	"testing"

	"github.com/replicatedhq/replicated/cli/internal/cmdutil"

	"github.com/stretchr/testify/assert"
)

func TestPreviewEnv(t *testing.T) {
	env := func(vars map[string]string) func(string) string {
		return func(name string) string { return vars[name] }
	}
	base := []string{"REPLICATED_API_TOKEN=tok", "REPLICATED_API_ORIGIN=https://api.test/vendor"}

	tests := []struct {
		name string
		host map[string]string
		want []string
	}{
		{"with no proxy on the host only the loopback exemption is set", map[string]string{},
			append(append([]string{}, base...), "NO_PROXY=localhost,127.0.0.1")},
		{"the vendor's NO_PROXY is kept when no proxy is set", map[string]string{"NO_PROXY": "internal.test"},
			append(append([]string{}, base...), "NO_PROXY=internal.test,localhost,127.0.0.1")},
		{"a proxy is passed on and loopback is kept off it", map[string]string{"HTTPS_PROXY": "http://proxy:3128"},
			append(append([]string{}, base...), "HTTPS_PROXY=http://proxy:3128", "NO_PROXY=localhost,127.0.0.1")},
		{"lowercase names are read and the vendor's NO_PROXY is kept", map[string]string{"https_proxy": "http://s:1", "http_proxy": "http://p:2", "no_proxy": "internal.test"},
			append(append([]string{}, base...), "HTTPS_PROXY=http://s:1", "HTTP_PROXY=http://p:2", "NO_PROXY=internal.test,localhost,127.0.0.1")},
		{"uppercase wins over lowercase", map[string]string{"HTTP_PROXY": "http://upper:1", "http_proxy": "http://lower:1"},
			append(append([]string{}, base...), "HTTP_PROXY=http://upper:1", "NO_PROXY=localhost,127.0.0.1")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, previewEnv("tok", "https://api.test/vendor", env(tt.host)))
		})
	}
}

// Every variable previewEnv can set has to be named in the compose file, or
// docker compose does not pass it into the container.
func TestComposeTemplatePassesPreviewEnv(t *testing.T) {
	all := previewEnv("tok", "origin", func(string) string { return "set" })
	for _, entry := range all {
		name, _, _ := strings.Cut(entry, "=")
		assert.Contains(t, composeTemplate, "      - "+name, name)
	}
	assert.NotContains(t, composeTemplate, "EP_PREVIEW_CUSTOMERS_JSON")
}

func TestPreviewRequiresAPIToken(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("REPLICATED_API_TOKEN", "")
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	r := &previewOptions{Commands: New(&cmdutil.IOStreams{}, &cmdutil.Remote{}, &cmdutil.Application{}, &cmdutil.Auth{})}
	r.AppSelector = "acme"
	err := r.enterprisePortalPreview(nil, []string{t.TempDir()})
	assert.ErrorContains(t, err, "API token")
}
