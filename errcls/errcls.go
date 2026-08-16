// Package errcls classifies expired and rejected errors through wrapping and
// supports attaching human-readable notes to any error.
package errcls

import "errors"

var (
	// ErrExpired identifies an operation that became stale.
	ErrExpired = errors.New("clearingdesk: expired")
	// ErrRejected identifies an operation the counterparty declined.
	ErrRejected = errors.New("clearingdesk: rejected")
)

type kind uint8

const (
	kindUnknown kind = iota
	kindExpired
	kindRejected
)

type codedError struct {
	kind    kind
	message string
	cause   error
	note    string
}

func (e *codedError) Error() string {
	msg := e.message
	if e.cause != nil {
		msg += ": " + e.cause.Error()
	}
	if e.note != "" {
		msg += " (" + e.note + ")"
	}
	return msg
}

func (e *codedError) Unwrap() error { return e.cause }

func (e *codedError) Is(target error) bool {
	return target == ErrExpired && e.kind == kindExpired ||
		target == ErrRejected && e.kind == kindRejected
}

// MarkExpired wraps cause so that Expired reports true for it.
func MarkExpired(cause error) error {
	return &codedError{kind: kindExpired, message: "expired", cause: cause}
}

// MarkRejected wraps cause so that Rejected reports true for it.
func MarkRejected(cause error) error {
	return &codedError{kind: kindRejected, message: "rejected", cause: cause}
}

// NewExpired creates an expired error with the given message.
func NewExpired(message string) error {
	return &codedError{kind: kindExpired, message: message}
}

// NewRejected creates a rejected error with the given message.
func NewRejected(message string) error {
	return &codedError{kind: kindRejected, message: message}
}

// Annotate returns err with note attached, preserving its classification and
// wrapper chain. Returning nil when err is nil keeps call sites simple.
func Annotate(err error, note string) error {
	if err == nil {
		return nil
	}
	// Copy rather than mutate: the caller may hand the same error to several
	// annotating call sites, each of which must keep its own note independent.
	// Mutating in place would let a later annotation overwrite an earlier one.
	if coded, ok := err.(*codedError); ok {
		clone := *coded
		clone.note = note
		return &clone
	}
	return &codedError{kind: kindUnknown, message: err.Error(), cause: err, note: note}
}

// Comment returns the note attached by Annotate, or an empty string.
func Comment(err error) string {
	var coded *codedError
	if errors.As(err, &coded) {
		return coded.note
	}
	return ""
}

// Expired reports whether err or anything it wraps is classified as expired.
func Expired(err error) bool {
	return errors.Is(err, ErrExpired)
}

// Rejected reports whether err or anything it wraps is classified as rejected.
func Rejected(err error) bool {
	return errors.Is(err, ErrRejected)
}
