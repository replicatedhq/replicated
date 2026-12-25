package integration

import (
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestReleasePromotePrintsArgumentErrors(t *testing.T) {
	for _, tc := range []struct {
		args    []string
		message string
	}{
		{[]string{"15"}, "--channel is required"},
		{[]string{"15", "Stable", "--channel", "Beta"}, "provide the channel only once"},
	} {
		cmd := getCommand(append([]string{"release", "promote"}, tc.args...), &httptest.Server{})
		out, err := cmd.CombinedOutput()
		require.Error(t, err)
		require.Contains(t, string(out), tc.message)
	}
}
