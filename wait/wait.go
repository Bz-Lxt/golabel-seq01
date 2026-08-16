// Package wait coordinates context-aware delays.
package wait

import (
	"context"
	"time"
)

// For blocks until d has elapsed or ctx is cancelled, returning ctx.Err()
// immediately when the caller cancels.
func For(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Until blocks until the wall clock reaches deadline or ctx is cancelled,
// returning ctx.Err() immediately when the caller cancels. A deadline in the
// past returns nil at once.
func Until(ctx context.Context, deadline time.Time) error {
	d := time.Until(deadline)
	if d < 0 {
		d = 0
	}
	return For(ctx, d)
}
