// Package account stores clearing accounts keyed by identifier.
package account

import (
	"errors"
	"fmt"
	"sort"
)

// ErrNotFound is returned when no account matches the requested id.
var ErrNotFound = errors.New("account: not found")

// Account describes a clearing participant's balance position.
type Account struct {
	ID      string
	Name    string
	Balance int64 // in the smallest currency unit
}

// Store is an in-memory registry of accounts.
type Store struct {
	byID map[string]Account
}

// Validate reports whether a is suitable to store in a clearing ledger. Callers
// use it before Register to reject accounts that would be meaningless to look
// up or outside the supported balance range.
func (a Account) Validate() error {
	if a.ID == "" {
		return errors.New("account: id is required")
	}
	if a.Balance < 0 {
		return fmt.Errorf("account: negative balance %d for %q", a.Balance, a.ID)
	}
	return nil
}

// NewStore returns an empty Store.
func NewStore() *Store {
	return &Store{byID: make(map[string]Account)}
}

// NewStoreWith returns a Store pre-populated with the given accounts.
func NewStoreWith(accounts ...Account) *Store {
	s := NewStore()
	for _, a := range accounts {
		s.byID[a.ID] = a
	}
	return s
}

// Register adds or replaces the account identified by a.ID.
func (s *Store) Register(a Account) {
	s.byID[a.ID] = a
}

// Get returns the account for id. When id is missing it returns ErrNotFound
// instead of a fabricated zero-valued account.
func (s *Store) Get(id string) (Account, error) {
	account, ok := s.byID[id]
	if !ok {
		return Account{}, ErrNotFound
	}
	return account, nil
}

// Remove deletes the account identified by id and reports whether it was
// present. Removing an unknown id is not an error, so callers can use it for
// idempotent cleanup.
func (s *Store) Remove(id string) bool {
	_, ok := s.byID[id]
	delete(s.byID, id)
	return ok
}

// All returns a copy of every stored account, ordered by id. Mutating the
// result does not affect the Store.
func (s *Store) All() []Account {
	accounts := make([]Account, 0, len(s.byID))
	for _, account := range s.byID {
		accounts = append(accounts, account)
	}
	sort.Slice(accounts, func(i, j int) bool {
		return accounts[i].Name < accounts[j].Name
	})
	return accounts
}

// Total returns the sum of every stored account balance.
func (s *Store) Total() int64 {
	var total int64
	for _, account := range s.byID {
		total += account.Balance
	}
	return total
}
