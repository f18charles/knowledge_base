// Package storage persists todo.TodoLists. The CLI works against the
// Storage interface, never a concrete store: tests inject MemStorage,
// production gets FileStorage. That is dependency injection without a
// framework — the interface IS the injection point.
package storage

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"todolist/todo"
)

// Storage is the persistence seam.
type Storage interface {
	Save(list *todo.TodoList) error
	Load() (*todo.TodoList, error)
}

// envelope is what a snapshot file looks like on disk.
type envelope struct {
	NextID int         `json:"nextID"`
	Tasks  []todo.Task `json:"tasks"`
}

// FileStorage persists the list as JSON.
type FileStorage struct {
	path string
}

// NewFileStorage points a FileStorage at path.
func NewFileStorage(path string) *FileStorage {
	return &FileStorage{path: path}
}

// Save writes the list atomically: dump to a temp file in the same
// directory, then rename over the target. Readers (other processes,
// crash recovery) only ever see either the old full file or the new
// full file — never a half-written one.
func (f *FileStorage) Save(list *todo.TodoList) error {
	if err := os.MkdirAll(filepath.Dir(f.path), 0o755); err != nil {
		return fmt.Errorf("create directory: %w", err)
	}
	snap := envelope{NextID: list.NextID(), Tasks: list.Tasks()}
	if snap.Tasks == nil {
		snap.Tasks = []todo.Task{}
	}
	data, err := json.MarshalIndent(&snap, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal: %w", err)
	}
	tmp, err := os.CreateTemp(filepath.Dir(f.path), filepath.Base(f.path)+".tmp-*")
	if err != nil {
		return fmt.Errorf("create temp file: %w", err)
	}
	tmpName := tmp.Name()
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		os.Remove(tmpName)
		return fmt.Errorf("write temp file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpName)
		return fmt.Errorf("close temp file: %w", err)
	}
	if err := os.Rename(tmpName, f.path); err != nil {
		os.Remove(tmpName)
		return fmt.Errorf("rename into place: %w", err)
	}
	return nil
}

// Load reads the list; a missing file is not an error, it is "the
// list doesn't exist yet". This keeps the CLI's first run painless.
func (f *FileStorage) Load() (*todo.TodoList, error) {
	data, err := os.ReadFile(f.path)
	if errors.Is(err, os.ErrNotExist) {
		return todo.NewTodoList(), nil
	}
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", f.path, err)
	}
	var snap envelope
	if err := json.Unmarshal(data, &snap); err != nil {
		return nil, fmt.Errorf("parse %s: %w", f.path, err)
	}
	l := todo.NewTodoList()
	l.SetTasks(snap.Tasks)
	l.SetNextID(snap.NextID)
	if len(snap.Tasks) > 0 && snap.NextID <= snap.Tasks[len(snap.Tasks)-1].ID {
		// Corrupt or hand-edited file: recover by re-deriving nextID.
		l.SetNextID(snap.Tasks[len(snap.Tasks)-1].ID + 1)
	}
	return l, nil
}
