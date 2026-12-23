package todo

import (
	"errors"
	"strings"
	"testing"
	"time"
)

// --- Task / TodoList CRUD -------------------------------------------------

func TestNewTaskRejectsBadTitles(t *testing.T) {
	if _, err := NewTask(1, "   "); err == nil {
		t.Error("blank title should fail")
	}
	long := strings.Repeat("x", MaxTitle+1)
	if _, err := NewTask(2, long); err == nil {
		t.Error("oversized title should fail")
	}
	task, err := NewTask(3, "ok")
	if err != nil {
		t.Fatal(err)
	}
	if task.Priority != PriorityMedium || task.Status != StatusPending {
		t.Errorf("defaults wrong: %+v", task)
	}
}

func TestAddAssignsIncreasingIDs(t *testing.T) {
	list := NewTodoList()
	for i := 0; i < 3; i++ {
		if _, err := list.Add("task"); err != nil {
			t.Fatal(err)
		}
	}
	if got := list.Count(); got != 3 {
		t.Errorf("Count = %d, want 3", got)
	}
	got, ok := list.Get(3)
	if !ok || got.ID != 3 {
		t.Errorf("ids should start at 1 and increase, got %d (found=%v)", got.ID, ok)
	}
}

func TestGetMissingID(t *testing.T) {
	list := NewTodoList()
	if _, ok := list.Get(99); ok {
		t.Error("a missing id should not report found")
	}
}

func TestCompleteAndUndo(t *testing.T) {
	list := NewTodoList()
	if _, err := list.Add("task"); err != nil {
		t.Fatal(err)
	}
	before := time.Now()
	if err := list.Complete(1); err != nil {
		t.Fatal(err)
	}
	done, ok := list.Get(1)
	if !ok || done.Status != StatusDone || done.CompletedAt == nil || done.CompletedAt.Before(before) {
		t.Errorf("completion not recorded: %+v", done)
	}
	if err := list.Undo(1); err != nil {
		t.Fatal(err)
	}
	undone, _ := list.Get(1)
	if undone.Status != StatusPending || undone.CompletedAt != nil {
		t.Errorf("undo did not clear state: %+v", undone)
	}
}

func TestMutators(t *testing.T) {
	list := NewTodoList()
	due := time.Now().AddDate(0, 0, 7)
	task, err := list.Add("coffee", WithNote("oat milk"), WithPriority(PriorityHigh), WithDueAt(due))
	if err != nil {
		t.Fatal(err)
	}
	if task.Note != "oat milk" || task.Priority != PriorityHigh || task.DueAt == nil || !task.DueAt.Equal(due) {
		t.Errorf("mutators not applied: %+v", task)
	}
}

func TestRemoveKeepsIDsMonotonic(t *testing.T) {
	list := NewTodoList()
	for _, title := range []string{"a", "b", "c"} {
		if _, err := list.Add(title); err != nil {
			t.Fatal(err)
		}
	}
	if err := list.Remove(2); err != nil {
		t.Fatal(err)
	}
	// The freed id is never reused: ids stay stable.
	task, err := list.Add("d")
	if err != nil {
		t.Fatal(err)
	}
	if task.ID != 4 {
		t.Errorf("ids must never be reused, got %d", task.ID)
	}
	// Wrapping the sentinel keeps errors.Is working while adding context.
	if err := list.Remove(2); !errors.Is(err, ErrTaskNotFound) {
		t.Errorf("removing a missing id should wrap ErrTaskNotFound, got %v", err)
	}
}

func TestFilterReturnsCopies(t *testing.T) {
	list := NewTodoList()
	if _, err := list.Add("x"); err != nil {
		t.Fatal(err)
	}
	pending := list.Filter(StatusPending)
	pending[0].Title = "mutated"
	if got, _ := list.Get(1); got.Title != "x" {
		t.Error("Filter returned a live view; internal state was mutated")
	}
	if len(list.Filter(StatusDone)) != 0 {
		t.Error("expected no done tasks")
	}
}
