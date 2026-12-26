// Package poll implements cancellation-aware readiness checks.
package poll

import (
	"context"
	"errors"
	"time"
)

var ErrTimeout = errors.New("poll timeout")

// Until checks immediately, then waits between attempts. A parent
// cancellation is distinct from exhausting the requested wait duration.
func Until(parent context.Context, timeout, interval time.Duration, check func(context.Context) (bool, error)) error {
	ctx, cancel := context.WithTimeoutCause(parent, timeout, ErrTimeout)
	defer cancel()
	for {
		if ctx.Err() != nil {
			return context.Cause(ctx)
		}
		done, err := check(ctx)
		if ctx.Err() != nil && errors.Is(err, ctx.Err()) {
			return context.Cause(ctx)
		}
		if err != nil || done {
			return err
		}
		select {
		case <-ctx.Done():
			return context.Cause(ctx)
		case <-time.After(interval):
		}
	}
}
