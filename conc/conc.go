// Package conc provides a goroutine-safe key/value dictionary.
package conc

import "sync"

// Dict is a concurrency-safe map with immutable keys.
type Dict[K comparable, V any] struct {
	mu   sync.RWMutex
	data map[K]V
}

// New returns an empty, ready-to-use Dict.
func New[K comparable, V any]() *Dict[K, V] {
	return &Dict[K, V]{data: make(map[K]V)}
}

// Get returns the value stored for key and whether it is present.
func (d *Dict[K, V]) Get(key K) (V, bool) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	value, ok := d.data[key]
	return value, ok
}

// Set stores value under key.
func (d *Dict[K, V]) Set(key K, value V) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.data[key] = value
}

// Keys returns a snapshot of all keys currently stored.
func (d *Dict[K, V]) Keys() []K {
	d.mu.RLock()
	defer d.mu.RUnlock()
	keys := make([]K, 0, len(d.data))
	for key := range d.data {
		keys = append(keys, key)
	}
	return keys
}

// Values returns a snapshot of all values currently stored, in no particular
// order. Mutating the result does not affect the Dict.
func (d *Dict[K, V]) Values() []V {
	d.mu.RLock()
	defer d.mu.RUnlock()
	values := make([]V, 0, len(d.data))
	for _, value := range d.data {
		values = append(values, value)
	}
	return values
}

// Len returns the number of stored entries.
func (d *Dict[K, V]) Len() int {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return len(d.data)
}

// Delete removes the entry for key and reports whether it was present.
func (d *Dict[K, V]) Delete(key K) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	_, ok := d.data[key]
	delete(d.data, key)
	return ok
}

// Pop removes the entry for key and returns its value, reporting whether the
// key was present. The lookup and removal happen under a single lock, so a
// concurrent Set cannot interleave between them.
func (d *Dict[K, V]) Pop(key K) (V, bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	value, ok := d.data[key]
	delete(d.data, key)
	return value, ok
}

// Clear removes every entry, leaving the Dict empty and ready to reuse.
func (d *Dict[K, V]) Clear() {
	d.mu.Lock()
	defer d.mu.Unlock()
	clear(d.data)
}
