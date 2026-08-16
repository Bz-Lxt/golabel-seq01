package errcls

import (
	"errors"
	"strings"
	"testing"
)

func TestExpiredThroughWrappers(t *testing.T) {
	err := errors.Join(ErrExpired, errors.New("timeout"))
	if !Expired(err) {
		t.Fatal("Expired() = false for wrapped sentinel")
	}
	if Rejected(err) {
		t.Fatal("Rejected() = true for expired error")
	}
}

func TestRejectedThroughWrappers(t *testing.T) {
	err := MarkRejected(errors.New("counterparty declined"))
	if !Rejected(err) {
		t.Fatal("Rejected() = false for marked error")
	}
	if Expired(err) {
		t.Fatal("Expired() = true for rejected error")
	}
}

func TestAnnotateAddsComment(t *testing.T) {
	base := MarkExpired(errors.New("queue lag"))
	err := Annotate(base, "retry after market open")
	if Comment(err) != "retry after market open" {
		t.Fatalf("Comment() = %q", Comment(err))
	}
	if !Expired(err) {
		t.Fatal("classification lost after annotation")
	}
	if !strings.Contains(err.Error(), "market open") {
		t.Fatalf("Error() = %q", err.Error())
	}
}

func TestAnnotatePreservesUnrelatedCause(t *testing.T) {
	cause := errors.New("bad value")
	err := Annotate(cause, "see ticket 41")
	if Comment(err) != "see ticket 41" {
		t.Fatalf("Comment() = %q", Comment(err))
	}
	var wrapped *codedError
	if !errors.As(err, &wrapped) {
		t.Fatal("annotated foreign error is not wrapped")
	}
	if wrapped.cause != cause {
		t.Fatal("annotation dropped the original cause")
	}
}

func TestConstructors(t *testing.T) {
	if !Expired(NewExpired("past cutoff")) {
		t.Fatal("NewExpired is not recognized")
	}
	if !Rejected(NewRejected("limit held")) {
		t.Fatal("NewRejected is not recognized")
	}
}
