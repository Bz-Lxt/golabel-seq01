package closers

import (
	"errors"
	"io"
	"testing"
)

type fakeCloser struct {
	calls int
	err   error
}

func (f *fakeCloser) Close() error {
	f.calls++
	return f.err
}

func TestDrainClosesInOrder(t *testing.T) {
	var order []string
	one := &orderingCloser{name: "one", order: &order}
	two := &orderingCloser{name: "two", order: &order}
	if err := Drain(one, nil, two); err != nil {
		t.Fatalf("Drain() error = %v", err)
	}
	if len(order) != 2 || order[0] != "one" || order[1] != "two" {
		t.Fatalf("close order = %v", order)
	}
}

type orderingCloser struct {
	name  string
	order *[]string
}

func (c *orderingCloser) Close() error {
	*c.order = append(*c.order, c.name)
	return nil
}

func TestDrainStopsAtFirstError(t *testing.T) {
	first := fakeCloser{err: errors.New("first failed")}
	second := fakeCloser{}
	err := Drain(&first, &second)
	if err == nil || err.Error() != "first failed" {
		t.Fatalf("Drain() error = %v", err)
	}
	if second.calls != 0 {
		t.Fatal("Drain() closed resources after first error")
	}
}

func TestDrainImmediatelyCloses(t *testing.T) {
	closer := fakeCloser{}
	if err := Drain(io.Closer(&closer)); err != nil {
		t.Fatalf("Drain() error = %v", err)
	}
	if closer.calls != 1 {
		t.Fatalf("Close() calls = %d", closer.calls)
	}
}
