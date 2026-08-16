// Package wait coordinates context-aware delays.
package wait

import (
	"context"
	"time"
)

// For blocks until d has elapsed or ctx is cancelled, returning ctx.Err()
// immediately when the caller cancels.
func For(ctx context.Context, d time.Duration) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	<-time.After(d)
	return nil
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
