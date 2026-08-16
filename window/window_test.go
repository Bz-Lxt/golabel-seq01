package window

import (
	"reflect"
	"testing"
)

func TestLastReturnsIndependentCopy(t *testing.T) {
	events := []string{"open", "match", "settle", "close"}
	got := Last(events, 2)
	if want := []string{"settle", "close"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("Last() = %v, want %v", got, want)
	}
	got[0] = "mutated"
	if events[2] != "settle" {
		t.Fatalf("window shares backing array with input: %v", events)
	}
}

func TestLastReturnsAllWhenWindowExceedsSequence(t *testing.T) {
	events := []int{1, 2, 3}
	got := Last(events, 10)
	if !reflect.DeepEqual(got, events) {
		t.Fatalf("Last() = %v, want %v", got, events)
	}
}

func TestLastNegativeWindowIsAll(t *testing.T) {
	events := []string{"only"}
	if got, want := Last(events, -1), []string{"only"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("Last() = %v, want %v", got, want)
	}
}

func TestFirstReturnsIndependentCopy(t *testing.T) {
	events := []string{"open", "match", "settle", "close"}
	got := First(events, 2)
	if want := []string{"open", "match"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("First() = %v, want %v", got, want)
	}
	got[0] = "mutated"
	if events[0] != "open" {
		t.Fatalf("window shares backing array with input: %v", events)
	}
}

func TestFirstReturnsAllWhenWindowExceedsSequence(t *testing.T) {
	events := []int{1, 2, 3}
	got := First(events, 10)
	if !reflect.DeepEqual(got, events) {
		t.Fatalf("First() = %v, want %v", got, events)
	}
}

func TestFirstNegativeWindowIsAll(t *testing.T) {
	events := []string{"only"}
	if got, want := First(events, -1), []string{"only"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("First() = %v, want %v", got, want)
	}
}

func TestFirstZeroWindowIsEmpty(t *testing.T) {
	events := []string{"only"}
	if got := First(events, 0); len(got) != 0 {
		t.Fatalf("First() = %v, want empty", got)
	}
}
