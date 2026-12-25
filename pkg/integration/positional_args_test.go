package integration

import (
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestUnexpectedArgumentsArePrinted(t *testing.T) {
	for _, args := range [][]string{{"instance", "ls"}, {"release", "create"}, {"cluster", "prepare"}} {
		cmd := getCommand(append(args, "unexpected-value"), &httptest.Server{})
		out, err := cmd.CombinedOutput()
		require.Error(t, err)
		require.Contains(t, string(out), "unexpected-value")
		if args[0] == "cluster" {
			require.Contains(t, string(out), "--name")
		}
	}
}
