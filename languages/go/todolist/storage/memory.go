package storage

import "todolist/todo"

// MemStorage is an in-memory Storage, for tests and demos. It
// satisfies the same interface as FileStorage — no shared code, no
// base class — showing how cheap test doubles are in Go: about ten
// lines, and the interface is satisfied implicitly (structural
// typing).
type MemStorage struct {
	Snapshot *todo.TodoList
}

// NewMemStorage returns a store seeded with an empty list.
func NewMemStorage() *MemStorage {
	return &MemStorage{Snapshot: todo.NewTodoList()}
}

// Save is a no-op: the snapshot is shared in place, which is all a
// test needs (there is no real durability to worry about).
func (m *MemStorage) Save(_ *todo.TodoList) error { return nil }

// Load returns the stored snapshot, bootstrapping an empty list if
// none was seeded yet.
func (m *MemStorage) Load() (*todo.TodoList, error) {
	if m.Snapshot == nil {
		m.Snapshot = todo.NewTodoList()
	}
	return m.Snapshot, nil
}
