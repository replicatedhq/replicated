package poll

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/require"
)

func TestUntil(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		n := 0
		check := func(context.Context) (bool, error) { n++; return n == 3, nil }
		require.NoError(t, Until(t.Context(), time.Minute, time.Second, check))
		require.Equal(t, 3, n)
		n = 0
		require.ErrorIs(t, Until(t.Context(), time.Second, time.Minute, check), ErrTimeout)
		require.Equal(t, 1, n)
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		require.ErrorIs(t, Until(ctx, time.Minute, time.Second, check), context.Canceled)
		require.Equal(t, 1, n)
		failed := errors.New("provisioning failed")
		require.ErrorIs(t, Until(t.Context(), time.Minute, time.Second, func(context.Context) (bool, error) { return false, failed }), failed)
	})
}

func TestResultAtDeadline(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		failed := errors.New("failed")
		for _, tc := range []struct {
			done         bool
			result, want error
		}{
			{true, nil, nil}, {false, failed, failed}, {false, context.DeadlineExceeded, ErrTimeout}, {false, nil, ErrTimeout},
		} {
			err := Until(t.Context(), time.Second, time.Second, func(ctx context.Context) (bool, error) {
				<-ctx.Done()
				return tc.done, tc.result
			})
			require.ErrorIs(t, err, tc.want)
		}
	})
}
