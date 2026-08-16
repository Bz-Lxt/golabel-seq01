package conc

import (
	"sort"
	"sync"
	"testing"
)

func TestDictConcurrentUse(t *testing.T) {
	d := New[string, int]()
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		i := i
		wg.Add(1)
		go func() {
			defer wg.Done()
			d.Set("key", i)
			d.Get("key")
			_ = d.Keys()
		}()
	}
	wg.Wait()

	got := d.Keys()
	if len(got) != 1 || got[0] != "key" {
		t.Fatalf("Keys() = %v", got)
	}
	if d.Len() != 1 {
		t.Fatalf("Len() = %d", d.Len())
	}
}

func TestDictGetReportsMissing(t *testing.T) {
	d := New[string, int]()
	if _, ok := d.Get("missing"); ok {
		t.Fatal("Get() reported a missing key")
	}
	d.Set("a", 7)
	if value, ok := d.Get("a"); !ok || value != 7 {
		t.Fatalf("Get(a) = %d, %v", value, ok)
	}
}

func TestDictKeysAreSnapshot(t *testing.T) {
	d := New[string, string]()
	d.Set("x", "1")
	d.Set("y", "2")
	keys := d.Keys()
	sort.Strings(keys)
	if len(keys) != 2 || keys[0] != "x" || keys[1] != "y" {
		t.Fatalf("Keys() = %v", keys)
	}
	keys[0] = "z"
	if _, ok := d.Get("z"); ok {
		t.Fatal("snapshot mutation leaked into Dict")
	}
}

func TestDictValuesAreSnapshot(t *testing.T) {
	d := New[string, int]()
	d.Set("x", 1)
	d.Set("y", 2)
	values := d.Values()
	sort.Ints(values)
	if len(values) != 2 || values[0] != 1 || values[1] != 2 {
		t.Fatalf("Values() = %v", values)
	}
	d.Clear()
	if len(values) != 2 {
		t.Fatalf("Values() snapshot changed after Clear(): %v", values)
	}
}

func TestDictDeleteExistingKey(t *testing.T) {
	d := New[string, int]()
	d.Set("x", 10)
	if !d.Delete("x") {
		t.Fatal("Delete() = false for existing key")
	}
	if _, ok := d.Get("x"); ok {
		t.Fatal("key still present after Delete()")
	}
	if d.Len() != 0 {
		t.Fatalf("Len() = %d, want 0", d.Len())
	}
}

func TestDictDeleteMissingKey(t *testing.T) {
	d := New[string, int]()
	if d.Delete("missing") {
		t.Fatal("Delete() = true for missing key")
	}
}

func TestDictPopReturnsAndRemovesValue(t *testing.T) {
	d := New[string, int]()
	d.Set("x", 10)
	value, ok := d.Pop("x")
	if !ok || value != 10 {
		t.Fatalf("Pop(x) = %d, %v", value, ok)
	}
	if _, ok := d.Get("x"); ok {
		t.Fatal("key still present after Pop()")
	}
	if d.Len() != 0 {
		t.Fatalf("Len() = %d, want 0", d.Len())
	}
}

func TestDictPopMissingKey(t *testing.T) {
	d := New[string, int]()
	if value, ok := d.Pop("missing"); ok || value != 0 {
		t.Fatalf("Pop(missing) = %d, %v, want 0, false", value, ok)
	}
}

func TestDictPopAfterReset(t *testing.T) {
	d := New[string, int]()
	d.Set("x", 1)
	d.Pop("x")
	d.Set("x", 2)
	value, ok := d.Pop("x")
	if !ok || value != 2 {
		t.Fatalf("Pop(x) = %d, %v, want 2, true", value, ok)
	}
	if _, ok := d.Pop("x"); ok {
		t.Fatal("Pop() = true for already popped key")
	}
}

func TestDictClear(t *testing.T) {
	d := New[string, int]()
	d.Set("a", 1)
	d.Set("b", 2)
	d.Clear()
	if d.Len() != 0 {
		t.Fatalf("Len() = %d after Clear()", d.Len())
	}
	keys := d.Keys()
	if len(keys) != 0 {
		t.Fatalf("Keys() = %v after Clear()", keys)
	}
}

func TestDictClearIsIndependentSnapshot(t *testing.T) {
	d := New[string, int]()
	d.Set("a", 1)
	keys := d.Keys()
	d.Clear()
	if len(keys) != 1 || keys[0] != "a" {
		t.Fatalf("Keys() snapshot changed after Clear(): %v", keys)
	}
}
