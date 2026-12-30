package tasks

import (
	"errors"
	"path/filepath"
	"sync"
	"testing"
)

func TestStoreLifecycle(t *testing.T) {
	store := NewStore()

	if _, err := store.Create("   "); !errors.Is(err, ErrInvalidTitle) {
		t.Fatalf("Create blank title err = %v, want ErrInvalidTitle", err)
	}
	if _, err := store.Get("task-9999"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Get missing err = %v, want ErrNotFound", err)
	}
	if _, err := store.Complete("task-9999"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Complete missing err = %v, want ErrNotFound", err)
	}

	first, err := store.Create("  Ship tasksvc  ")
	if err != nil {
		t.Fatalf("Create first: %v", err)
	}
	if first.ID != "task-0001" || first.Title != "Ship tasksvc" || first.Done || first.CreatedAt.IsZero() {
		t.Fatalf("unexpected first task: %+v", first)
	}

	second, err := store.Create("Write tests")
	if err != nil {
		t.Fatalf("Create second: %v", err)
	}
	if second.ID != "task-0002" {
		t.Fatalf("second ID = %q, want task-0002", second.ID)
	}

	got, err := store.Get(first.ID)
	if err != nil || got.Title != first.Title {
		t.Fatalf("Get(%q) = (%+v, %v)", first.ID, got, err)
	}

	done, err := store.Complete(first.ID)
	if err != nil || !done.Done {
		t.Fatalf("Complete(%q) = (%+v, %v)", first.ID, done, err)
	}

	list := store.List()
	if len(list) != 2 || !list[0].Done || list[1].Done {
		t.Fatalf("unexpected list: %+v", list)
	}
	list[0].Title = "mutated"
	again, err := store.Get(first.ID)
	if err != nil || again.Title != "Ship tasksvc" {
		t.Fatalf("List exposed internal slice: %+v (err=%v)", again, err)
	}
}

func TestStoreSaveAndLoadFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "tasks.json")

	empty, err := LoadFile(path)
	if err != nil {
		t.Fatalf("LoadFile missing: %v", err)
	}
	if len(empty.List()) != 0 {
		t.Fatalf("expected empty store, got %+v", empty.List())
	}

	created, err := empty.Create("Persist me")
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if _, err := empty.Complete(created.ID); err != nil {
		t.Fatalf("Complete: %v", err)
	}
	if err := empty.SaveFile(path); err != nil {
		t.Fatalf("SaveFile: %v", err)
	}

	loaded, err := LoadFile(path)
	if err != nil {
		t.Fatalf("LoadFile saved: %v", err)
	}
	items := loaded.List()
	if len(items) != 1 || items[0].ID != "task-0001" || !items[0].Done {
		t.Fatalf("loaded items = %+v", items)
	}

	next, err := loaded.Create("Next after reload")
	if err != nil {
		t.Fatalf("Create after reload: %v", err)
	}
	if next.ID != "task-0002" {
		t.Fatalf("next ID after reload = %q, want task-0002", next.ID)
	}
}

func TestStoreConcurrentCreates(t *testing.T) {
	store := NewStore()
	const count = 32
	var wg sync.WaitGroup
	wg.Add(count)
	for range count {
		go func() {
			defer wg.Done()
			if _, err := store.Create("parallel"); err != nil {
				t.Errorf("Create: %v", err)
			}
		}()
	}
	wg.Wait()

	items := store.List()
	if len(items) != count {
		t.Fatalf("len(List()) = %d, want %d", len(items), count)
	}
	seen := make(map[string]bool, count)
	for _, item := range items {
		if seen[item.ID] {
			t.Fatalf("duplicate task ID %q", item.ID)
		}
		seen[item.ID] = true
	}
}
