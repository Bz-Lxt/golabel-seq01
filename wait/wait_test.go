package wait

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestForReturnsNilAfterDuration(t *testing.T) {
	start := time.Now()
	if err := For(context.Background(), 10*time.Millisecond); err != nil {
		t.Fatalf("For() error = %v", err)
	}
	if time.Since(start) < 10*time.Millisecond {
		t.Fatal("For() returned before duration elapsed")
	}
}

func TestForCancellationReturnsImmediately(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	start := time.Now()
	err := For(ctx, 5*time.Second)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("For() error = %v, want context.Canceled", err)
	}
	if time.Since(start) > 200*time.Millisecond {
		t.Fatalf("For() did not cancel immediately: %s", time.Since(start))
	}
}
