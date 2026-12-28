package api

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestListsStopAtReportedTotal(t *testing.T) {
	var calls atomic.Int32
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.URL.Query().Get("currentPage") != "0" {
			http.Error(w, "redundant page", 400)
			return
		}
		fmt.Fprint(w, `{"totalClusters":1,"clusters":[{}],"totalVMs":1,"vms":[{}],"totalNetworks":1,"networks":[{}],"totalCustomers":1,"customers":[{}]}`)
	}))
	defer s.Close()
	c := New(s.URL, "token")
	a, err := c.ListClusters(t.Context(), false, nil, nil)
	require.NoError(t, err)
	require.Len(t, a, 1)
	b, err := c.ListNetworks(t.Context(), false, nil, nil)
	require.NoError(t, err)
	require.Len(t, b, 1)
	d, err := c.ListVMs(t.Context(), false, nil, nil)
	require.NoError(t, err)
	require.Len(t, d, 1)
	_, err = c.ListCustomersByAppAndVersion(t.Context(), "app", "absent")
	require.ErrorContains(t, err, "no matching")
	require.EqualValues(t, 4, calls.Load())
}
