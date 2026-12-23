// Package todo is the domain model of the CLI: a small task list with
// full CRUD. It depends on nothing else in this module — the other
// packages build on top of it, never the other way around.
package todo

import (
	"fmt"
	"strings"
	"time"
)

// MaxTitle caps task titles so storage and display stay sane.
const MaxTitle = 60

// Status is the lifecycle state of a task. A string-based type means
// it marshals to JSON as a readable word instead of a bare int.
type Status string

const (
	StatusPending Status = "pending"
	StatusDone    Status = "done"
	StatusAll     Status = "" // sentinel for "no filter"
)

// Priority is a string-based type; String() gives it a printable
// representation without any external formatter.
type Priority string

const (
	PriorityLow    Priority = "low"
	PriorityMedium Priority = "medium"
	PriorityHigh   Priority = "high"
)

func (p Priority) String() string { return string(p) }

// Task is a single todo item.
//
// Pointers where the zero value means "absent": DueAt and CompletedAt
// are *time.Time so "no due date" and "a zero-year timestamp" are
// expressible as distinct states.
type Task struct {
	ID          int
	Title       string
	Note        string
	Priority    Priority
	Status      Status
	CreatedAt   time.Time
	DueAt       *time.Time
	CompletedAt *time.Time
}

// NewTask validates and builds a task. IDs are owned by TodoList, not
// by tasks, so they are passed in explicitly.
func NewTask(id int, title string) (*Task, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return nil, &InvalidTitleError{Title: title}
	}
	if len(title) > MaxTitle {
		return nil, &InvalidTitleError{Title: title, Max: MaxTitle}
	}
	return &Task{
		ID:        id,
		Title:     title,
		Priority:  PriorityMedium,
		Status:    StatusPending,
		CreatedAt: time.Now(),
	}, nil
}

// TaskMutator is a functional option: a function that configures a
// task under construction. Go has no default arguments, so "add a task
// with some optional extras" is the canonical use case.
//
//	list.Add("Buy milk", todo.WithPriority(todo.PriorityHigh), todo.WithDueAt(t))
type TaskMutator func(*Task)

// WithNote sets the task note.
func WithNote(note string) TaskMutator {
	return func(t *Task) { t.Note = strings.TrimSpace(note) }
}

// WithPriority overrides the default medium priority.
func WithPriority(p Priority) TaskMutator {
	return func(t *Task) { t.Priority = p }
}

// WithDueAt stamps a due date on the task.
func WithDueAt(d time.Time) TaskMutator {
	return func(t *Task) { t.DueAt = &d }
}

// TodoList is the in-memory store. Every method that hands out a task
// returns a copy, never a pointer into the slice — callers cannot
// mutate list state through return values.
type TodoList struct {
	tasks  []Task
	nextID int // IDs only increase; removed IDs are never reused
}

// NewTodoList returns an empty list.
func NewTodoList() *TodoList {
	return &TodoList{nextID: 1}
}

// Add creates a task, assigns it the next ID and appends it. The
// returned pointer is a fresh allocation, not a reference into the
// internal slice, so the caller cannot corrupt list state.
func (l *TodoList) Add(title string, mutators ...TaskMutator) (*Task, error) {
	t, err := NewTask(l.nextID, title)
	if err != nil {
		return nil, err
	}
	for _, m := range mutators {
		m(t)
	}
	l.tasks = append(l.tasks, *t)
	l.nextID++
	return t, nil
}

// Get returns the task with the given ID, and whether it was found.
//
// This is the classic comma-ok idiom — the same trick as map lookups
// and channel receives, just with a value instead of a channel: the
// second return says whether the first one is usable.
func (l *TodoList) Get(id int) (Task, bool) {
	if i := l.indexOf(id); i >= 0 {
		return l.tasks[i], true
	}
	var zero Task
	return zero, false
}

// indexOf is the single place that does the linear scan, so the "ids
// are stable" rule lives in one spot.
func (l *TodoList) indexOf(id int) int {
	for i := range l.tasks {
		if l.tasks[i].ID == id {
			return i
		}
	}
	return -1
}

// Filter returns a copy of all tasks with the given status.
// StatusAll means "no filter". The copy is deliberate: returning the
// internal slice would let callers mutate list state.
func (l *TodoList) Filter(status Status) []Task {
	var out []Task
	for i := range l.tasks {
		if status == StatusAll || l.tasks[i].Status == status {
			out = append(out, l.tasks[i])
		}
	}
	return out
}

// Count returns the number of tasks.
func (l *TodoList) Count() int { return len(l.tasks) }

// Tasks returns a copy of the stored tasks. storage uses it to
// serialize the list without the list itself knowing how.
func (l *TodoList) Tasks() []Task {
	return append([]Task(nil), l.tasks...)
}

// NextID returns the id the next Add will assign. storage persists it
// so ids stay monotonic across runs.
func (l *TodoList) NextID() int { return l.nextID }

// SetStatus changes a task's status and maintains CompletedAt. It
// wraps ErrTaskNotFound with the ID, so errors.Is still matches the
// sentinel while the wrapped error keeps the context.
func (l *TodoList) SetStatus(id int, s Status) error {
	i := l.indexOf(id)
	if i < 0 {
		return fmt.Errorf("%w: %d", ErrTaskNotFound, id)
	}
	l.tasks[i].Status = s
	if s == StatusDone {
		now := time.Now()
		l.tasks[i].CompletedAt = &now
	} else {
		l.tasks[i].CompletedAt = nil
	}
	return nil
}

// Complete marks a task done.
func (l *TodoList) Complete(id int) error { return l.SetStatus(id, StatusDone) }

// Undo reverts a done task to pending.
func (l *TodoList) Undo(id int) error { return l.SetStatus(id, StatusPending) }

// Rename replaces a task's title, with the same validation as Add.
func (l *TodoList) Rename(id int, newTitle string) error {
	i := l.indexOf(id)
	if i < 0 {
		return fmt.Errorf("%w: %d", ErrTaskNotFound, id)
	}
	if err := validateTitle(newTitle); err != nil {
		return err
	}
	l.tasks[i].Title = strings.TrimSpace(newTitle)
	return nil
}

// validateTitle is the validation shared by Add and Rename.
func validateTitle(title string) error {
	title = strings.TrimSpace(title)
	if title == "" {
		return &InvalidTitleError{Title: title}
	}
	if len(title) > MaxTitle {
		return &InvalidTitleError{Title: title, Max: MaxTitle}
	}
	return nil
}

// Remove deletes a task by ID. The freed ID is never handed out
// again: IDs are stable identifiers (safe in logs and links), not
// indexes.
func (l *TodoList) Remove(id int) error {
	i := l.indexOf(id)
	if i < 0 {
		return fmt.Errorf("%w: %d", ErrTaskNotFound, id)
	}
	l.tasks = append(l.tasks[:i], l.tasks[i+1:]...)
	return nil
}

// SetNextID is used when restoring persisted state; nextID must be
// one past the highest stored ID.
func (l *TodoList) SetNextID(n int) { l.nextID = n }

// SetTasks replaces the list content (used on Load).
func (l *TodoList) SetTasks(tasks []Task) {
	l.tasks = append([]Task(nil), tasks...)
}

// Stats summarizes the list for the stats command.
type Stats struct {
	Total   int
	Pending int
	Done    int
	Overdue int
}

// ComputeStats walks the list once.
func (l *TodoList) ComputeStats(now time.Time) Stats {
	s := Stats{Total: len(l.tasks)}
	for i := range l.tasks {
		switch l.tasks[i].Status {
		case StatusDone:
			s.Done++
		default:
			s.Pending++
		}
		if l.tasks[i].Status != StatusDone && l.tasks[i].DueAt != nil && l.tasks[i].DueAt.Before(now) {
			s.Overdue++
		}
	}
	return s
}
