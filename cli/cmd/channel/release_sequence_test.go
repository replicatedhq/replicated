package channel

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"text/tabwriter"

	"github.com/replicatedhq/replicated/cli/internal/cmdutil"
	"github.com/replicatedhq/replicated/pkg/kotsclient"
	"github.com/replicatedhq/replicated/pkg/platformclient"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
)

func TestChannelUsage(t *testing.T) {
	parent := New(&cmdutil.Dependencies{}).Register(&cobra.Command{})
	for _, cmd := range parent.Commands() {
		require.True(t, cmd.SilenceUsage, cmd.Name())
	}
}

func TestChannelReleaseSequence(t *testing.T) {
	for _, action := range []string{"demote", "un-demote"} {
		for _, tc := range []struct{ flags, want, wantErr string }{
			{"--channel-sequence 15 --release-sequence 12", "15", ""},
			{"--channel-sequence 0 --release-sequence 12", "0", ""},
			{"--release-sequence 0", "0", ""},
			{"--release-sequence 12", "20", ""},
			{"--release-sequence 99", "", "not found"},
			{"", "", "is required"},
		} {
			t.Run(action+" "+tc.flags, func(t *testing.T) {
				var output bytes.Buffer
				var posts []string
				var history int
				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if r.Method == http.MethodPost {
						posts = append(posts, r.URL.Path)
						fmt.Fprint(w, `{"release":{}}`)
						return
					}
					if !r.URL.Query().Has("excludeReleases") {
						history++
					}
					fmt.Fprint(w, `{"channel":{"id":"beta","releases":[{"sequence":0,"channelSequence":0},{"sequence":12,"channelSequence":20}]}}`)
				}))
				t.Cleanup(server.Close)
				deps := &cmdutil.Dependencies{AppID: "app", Writer: tabwriter.NewWriter(&output, 0, 0, 1, ' ', 0)}
				deps.API.KotsClient = &kotsclient.VendorV3Client{HTTPClient: *platformclient.NewHTTPClient(server.URL, "test-token")}
				parent := New(deps).Register(&cobra.Command{})
				cmd, _, err := parent.Find([]string{action})
				require.NoError(t, err)
				require.NoError(t, cmd.ParseFlags(strings.Fields(tc.flags)))
				err = cmd.RunE(cmd, []string{"beta"})
				server.Close()
				if tc.wantErr != "" {
					require.ErrorContains(t, err, tc.wantErr)
					require.Empty(t, posts)
					return
				}
				require.NoError(t, err)
				require.Equal(t, []string{"/v3/app/app/channel/beta/release/" + tc.want + "/" + strings.ReplaceAll(action, "-", "")}, posts)
				if cmd.Flags().Changed("channel-sequence") {
					require.Zero(t, history)
					require.Contains(t, output.String(), "Using --channel-sequence "+tc.want)
				}
			})
		}
	}
}
