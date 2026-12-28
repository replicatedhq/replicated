package cmdutil

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"testing"

	"github.com/replicatedhq/replicated/pkg/api"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
)

func TestExitCode(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		err  error
		want int
	}{
		{name: "nil", err: nil, want: 0},
		{name: "plain error", err: errors.New("boom"), want: 1},
		{name: "exit 124", err: NewExitError(124, errors.New("wait duration exceeded")), want: 124},
		{name: "wrapped exit 124", err: errors.Join(errors.New("outer"), NewExitError(124, errors.New("timeout"))), want: 124},
		{name: "zero code falls back to 1", err: &ExitError{Code: 0, Err: errors.New("x")}, want: 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := ExitCode(tt.err); got != tt.want {
				t.Fatalf("ExitCode() = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestMatrixError(t *testing.T) {
	for _, denied := range []api.ForbiddenError{
		{Code: "permission_denied", Message: "Operation denied"},
		{Message: "access to resource is denied"},
	} {
		err := fmt.Errorf("wrapped: %w", denied)
		require.ErrorIs(t, MatrixError(err), api.ErrForbidden)
		require.EqualError(t, MatrixError(err), err.Error())
	}
	require.ErrorIs(t, MatrixError(api.ErrForbidden), ErrCompatibilityMatrixTermsNotAccepted)
	require.ErrorIs(t, MatrixError(api.ErrNotFound), api.ErrNotFound)
}

func TestWrappedDiagnostics(t *testing.T) {
	var out bytes.Buffer
	cmd := &cobra.Command{}
	cmd.SetErr(&out)
	PrintIfError(cmd, fmt.Errorf("request: %w", api.APIError{Method: "GET", StatusCode: 502, Message: "unavailable"}))
	require.Contains(t, out.String(), "ERROR: 502")
	require.Contains(t, out.String(), "unavailable")
}

func TestApplicationErrorFormats(t *testing.T) {
	var out bytes.Buffer
	c := &cobra.Command{}
	c.SetErr(&out)
	t.Setenv("REPLICATED_OUTPUT", "table")
	PrintIfError(c, ErrNoApp)
	require.Contains(t, out.String(), "replicated app list")
	out.Reset()
	t.Setenv("REPLICATED_OUTPUT", "json")
	PrintIfError(c, NewExitError(2, ErrNoApp))
	var result map[string]any
	require.NoError(t, json.Unmarshal(out.Bytes(), &result))
	require.Equal(t, float64(2), result["exitCode"])
	require.Contains(t, result["hint"], "--app")
}
