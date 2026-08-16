package account

import (
	"errors"
	"strings"
	"testing"
)

func TestStoreGetFoundAccount(t *testing.T) {
	store := NewStoreWith(Account{ID: "A1", Name: "Alpha", Balance: 12})
	got, err := store.Get("A1")
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if got.Name != "Alpha" || got.Balance != 12 {
		t.Fatalf("Get() = %+v", got)
	}
}

func TestStoreGetMissingAccountIsExplicit(t *testing.T) {
	store := NewStore()
	_, err := store.Get("missing")
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("Get() error = %v, want ErrNotFound", err)
	}
}

func TestStoreRegisterReplacesExisting(t *testing.T) {
	store := NewStoreWith(Account{ID: "A1", Balance: 1})
	store.Register(Account{ID: "A1", Name: "Beta", Balance: 2})
	got, err := store.Get("A1")
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if got.Name != "Beta" || got.Balance != 2 {
		t.Fatalf("Get() = %+v", got)
	}
}

func TestStoreAllReturnsSnapshotInIDOrder(t *testing.T) {
	store := NewStoreWith(
		Account{ID: "B2", Name: "Bravo"},
		Account{ID: "A1", Name: "Alpha"},
		Account{ID: "C3", Name: "Charlie"},
	)
	got := store.All()
	want := []Account{
		{ID: "A1", Name: "Alpha"},
		{ID: "B2", Name: "Bravo"},
		{ID: "C3", Name: "Charlie"},
	}
	if len(got) != len(want) {
		t.Fatalf("All() length = %d, want %d", len(got), len(want))
	}
	for i, account := range got {
		if account != want[i] {
			t.Fatalf("All()[%d] = %+v, want %+v", i, account, want[i])
		}
	}

	got[0].Name = "changed"
	stored, err := store.Get("A1")
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if stored.Name != "Alpha" {
		t.Fatalf("All() mutated stored account: %+v", stored)
	}
}

func TestStoreAllEmpty(t *testing.T) {
	store := NewStore()
	if got := store.All(); len(got) != 0 {
		t.Fatalf("All() = %v, want empty", got)
	}
}

func TestStoreRemoveExistingAccount(t *testing.T) {
	store := NewStoreWith(
		Account{ID: "A1", Name: "Alpha"},
		Account{ID: "B2", Name: "Bravo"},
	)
	if !store.Remove("A1") {
		t.Fatal("Remove(A1) = false for stored account")
	}
	if _, err := store.Get("A1"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Get(A1) error = %v, want ErrNotFound", err)
	}
	got := store.All()
	if len(got) != 1 || got[0].ID != "B2" {
		t.Fatalf("All() = %v, want only B2", got)
	}
}

func TestStoreRemoveMissingAccount(t *testing.T) {
	store := NewStoreWith(Account{ID: "A1", Name: "Alpha"})
	if store.Remove("missing") {
		t.Fatal("Remove(missing) = true for unknown id")
	}
	if got := store.All(); len(got) != 1 {
		t.Fatalf("All() = %v, want the original account untouched", got)
	}
}

func TestAccountValidateAcceptsSettledAccount(t *testing.T) {
	if err := (Account{ID: "A1", Balance: 100}).Validate(); err != nil {
		t.Fatalf("Validate() error = %v", err)
	}
	if err := (Account{ID: "A2", Balance: 0}).Validate(); err != nil {
		t.Fatalf("Validate() error = %v for zero balance", err)
	}
}

func TestAccountValidateRejectsMissingID(t *testing.T) {
	err := (Account{Balance: 5}).Validate()
	if err == nil || !strings.Contains(err.Error(), "id is required") {
		t.Fatalf("Validate() error = %v", err)
	}
}

func TestAccountValidateRejectsNegativeBalance(t *testing.T) {
	err := (Account{ID: "A1", Balance: -1}).Validate()
	if err == nil || !strings.Contains(err.Error(), "negative balance") {
		t.Fatalf("Validate() error = %v", err)
	}
}

func TestStoreTotalSumsBalances(t *testing.T) {
	store := NewStoreWith(
		Account{ID: "A1", Balance: 100},
		Account{ID: "B2", Balance: 250},
		Account{ID: "C3"},
	)
	if got := store.Total(); got != 350 {
		t.Fatalf("Total() = %d, want 350", got)
	}
}

func TestStoreTotalTracksRegisterAndRemove(t *testing.T) {
	store := NewStoreWith(Account{ID: "A1", Balance: 100})
	store.Register(Account{ID: "A1", Balance: 40})
	store.Register(Account{ID: "B2", Balance: 10})
	if got := store.Total(); got != 50 {
		t.Fatalf("Total() = %d, want 50 after replacement", got)
	}
	store.Remove("A1")
	if got := store.Total(); got != 10 {
		t.Fatalf("Total() = %d, want 10 after removal", got)
	}
}

func TestStoreTotalEmptyIsZero(t *testing.T) {
	store := NewStore()
	if got := store.Total(); got != 0 {
		t.Fatalf("Total() = %d, want 0", got)
	}
}
