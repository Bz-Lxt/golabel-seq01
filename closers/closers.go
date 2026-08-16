// Package closers drains a sequence of resources in order.
package closers

import "io"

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
