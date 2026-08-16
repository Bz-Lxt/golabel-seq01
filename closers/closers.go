// Package closers drains a sequence of resources in order.
package closers

import (
	"errors"
	"io"
)

// Drain closes each closer in order and stops at the first error, which is
// returned directly. Nil closers are ignored.
func Drain(closers ...io.Closer) error {
	for _, closer := range closers {
		if closer == nil {
			continue
		}
		if err := closer.Close(); err != nil {
			return err
		}
	}
	return nil
}

// DrainAll closes every closer in order, even after a failure, and returns
// the collected errors joined together. Nil closers are ignored. It returns
// nil when every close succeeds.
func DrainAll(closers ...io.Closer) error {
	var errs []error
	for _, closer := range closers {
		if closer == nil {
			continue
		}
		if err := closer.Close(); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}
