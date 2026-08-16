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

func TestUntilWaitsForDeadline(t *testing.T) {
	deadline := time.Now().Add(10 * time.Millisecond)
	if err := Until(context.Background(), deadline); err != nil {
		t.Fatalf("Until() error = %v", err)
	}
	if time.Now().Before(deadline) {
		t.Fatal("Until() returned before deadline")
	}
}

func TestUntilPastDeadlineReturnsAtOnce(t *testing.T) {
	start := time.Now()
	if err := Until(context.Background(), start.Add(-time.Second)); err != nil {
		t.Fatalf("Until() error = %v", err)
	}
	if time.Since(start) > 200*time.Millisecond {
		t.Fatalf("Until() blocked on a past deadline: %s", time.Since(start))
	}
}

func TestUntilCancellationReturnsImmediately(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	start := time.Now()
	err := Until(ctx, time.Now().Add(5*time.Second))
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Until() error = %v, want context.Canceled", err)
	}
	if time.Since(start) > 200*time.Millisecond {
		t.Fatalf("Until() did not cancel immediately: %s", time.Since(start))
	}
}
