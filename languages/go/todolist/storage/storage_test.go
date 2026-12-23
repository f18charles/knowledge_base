package storage

import (
	"path/filepath"
	"testing"
	"time"

	"todolist/todo"
)

func TestFileStorageRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "todos.json")
	store := NewFileStorage(path)

	list := todo.NewTodoList()
	due := time.Now()
	if _, err := list.Add("write", todo.WithPriority(todo.PriorityHigh), todo.WithDueAt(due)); err != nil {
		t.Fatal(err)
	}
	if err := store.Save(list); err != nil {
		t.Fatal(err)
	}

	loaded, err := NewFileStorage(path).Load()
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Count() != 1 {
		t.Fatalf("Count = %d, want 1", loaded.Count())
	}
	task, _ := loaded.Get(1)
	if task.Priority != todo.PriorityHigh || task.DueAt == nil || !task.DueAt.Equal(due) {
		t.Errorf("round trip lost fields: %+v", task)
	}
	// nextID must survive the round trip so ids stay monotonic.
	next, err := loaded.Add("more")
	if err != nil {
		t.Fatal(err)
	}
	if next.ID != 2 {
		t.Errorf("nextID not preserved, got %d", next.ID)
	}
}

func TestFileStorageMissingFileIsEmpty(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nope.json")
	list, err := NewFileStorage(path).Load()
	if err != nil {
		t.Fatalf("a missing file must not be an error: %v", err)
	}
	if list.Count() != 0 {
		t.Errorf("expected an empty list, got %d tasks", list.Count())
	}
}

// TestMemStorage exercises the test double: the same Storage
// interface, in memory, no disk involved.
func TestMemStorage(t *testing.T) {
	s := NewMemStorage()
	loaded, err := s.Load()
	if err != nil || loaded == nil {
		t.Fatalf("Load should bootstrap a list: %v", err)
	}
	if _, err := loaded.Add("a"); err != nil {
		t.Fatal(err)
	}
	if s.Snapshot.Count() != 1 {
		t.Error("Load should have seeded the in-memory snapshot")
	}
}
