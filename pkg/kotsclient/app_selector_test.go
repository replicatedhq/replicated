package kotsclient

import (
	"github.com/replicatedhq/replicated/pkg/platformclient"
	"github.com/stretchr/testify/require"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAppSelector(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"apps":[{"id":"a","name":"First App","slug":"first"},{"id":"b","name":"first","slug":"second"}]}`))
	}))
	defer srv.Close()
	c := VendorV3Client{HTTPClient: *platformclient.NewHTTPClient(srv.URL, "test")}
	for _, key := range []string{"First App", "a"} {
		app, err := c.GetApp(t.Context(), key, true)
		require.NoError(t, err)
		require.Equal(t, "a", app.ID)
	}
	_, err := c.GetApp(t.Context(), "first", true)
	require.ErrorContains(t, err, "ambiguous")
}
