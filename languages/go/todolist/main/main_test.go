package main

import (
	"strings"
	"testing"
	"time"

	"todolist/storage"
)

// --- CLI dispatch ---------------------------------------------------------

// newMemStore builds an in-memory storage with a seeded list, so CLI
// tests never touch the disk.
func newMemStore() *storage.MemStorage {
	return storage.NewMemStorage()
}

// runCmd runs one subcommand against an in-memory store and captures
// its output and exit code.
func runCmd(t *testing.T, store *storage.MemStorage, args ...string) (string, int) {
	t.Helper()
	var out strings.Builder
	code := run(args, store, &out)
	return out.String(), code
}

func TestAddAndList(t *testing.T) {
	store := newMemStore()
	out, code := runCmd(t, store, "add", "Buy milk", "--priority=high", "--note=whole")
	if code != 0 {
		t.Fatalf("add exited %d: %s", code, out)
	}
	if !strings.Contains(out, "added #1") {
		t.Errorf("add output = %q", out)
	}
	out, code = runCmd(t, store, "list")
	if code != 0 {
		t.Fatalf("list exited %d: %s", code, out)
	}
	for _, want := range []string{"#1", "high", "Buy milk", "whole"} {
		if !strings.Contains(out, want) {
			t.Errorf("list output missing %q:\n%s", want, out)
		}
	}
}

func TestAddRejectsBadFlags(t *testing.T) {
	if _, code := runCmd(t, newMemStore(), "add", "x", "--priority=urgent"); code != 1 {
		t.Errorf("unknown priority should exit 1, got %d", code)
	}
	if _, code := runCmd(t, newMemStore(), "add", "x", "--due=never"); code != 1 {
		t.Errorf("bad --due should exit 1, got %d", code)
	}
	if _, code := runCmd(t, newMemStore(), "add", ""); code != 1 {
		t.Errorf("blank title should exit 1, got %d", code)
	}
}

func TestRenameRemoveStats(t *testing.T) {
	store := newMemStore()
	if _, code := runCmd(t, store, "add", "first"); code != 0 {
		t.Fatalf("add first: %d", code)
	}
	if _, code := runCmd(t, store, "add", "second"); code != 0 {
		t.Fatalf("add second: %d", code)
	}
	out, code := runCmd(t, store, "rename", "1", "first v2")
	if code != 0 {
		t.Fatalf("rename exited %d: %s", code, out)
	}
	out, code = runCmd(t, store, "rm", "2")
	if code != 0 {
		t.Fatalf("rm exited %d: %s", code, out)
	}
	if !strings.Contains(out, "removed #2") {
		t.Errorf("rm output = %q", out)
	}
	out, code = runCmd(t, store, "list")
	if !strings.Contains(out, "first v2") || strings.Contains(out, "second") {
		t.Errorf("list after rename+rm = %q", out)
	}
	out, code = runCmd(t, store, "stats")
	if code != 0 || !strings.Contains(out, "total 1") {
		t.Errorf("stats = %q (code %d)", out, code)
	}
}

func TestDoneAndUndo(t *testing.T) {
	store := newMemStore()
	runCmd(t, store, "add", "ship it")
	out, code := runCmd(t, store, "done", "1")
	if code != 0 || !strings.Contains(out, "done #1") {
		t.Fatalf("done: %q (code %d)", out, code)
	}
	out, code = runCmd(t, store, "list", "--status=pending")
	if !strings.Contains(out, "(no tasks)") {
		t.Errorf("no pending tasks expected: %q", out)
	}
	out, code = runCmd(t, store, "undo", "1")
	if code != 0 || !strings.Contains(out, "reopened #1") {
		t.Fatalf("undo: %q (code %d)", out, code)
	}
	out, code = runCmd(t, store, "list", "--status=pending")
	if !strings.Contains(out, "#1") {
		t.Errorf("task should be pending again: %q", out)
	}
}

func TestUnknownIDExits1(t *testing.T) {
	store := newMemStore()
	for _, cmd := range [][]string{
		{"done", "99"},
		{"undo", "99"},
		{"rm", "99"},
		{"show", "99"},
	} {
		if _, code := runCmd(t, store, cmd...); code != 1 {
			t.Errorf("%v on a missing id should exit 1, got %d", cmd, code)
		}
	}
}

func TestStatsOverdue(t *testing.T) {
	store := newMemStore()
	yesterday := time.Now().AddDate(0, 0, -1).Format("2006-01-02")
	runCmd(t, store, "add", "late", "--due="+yesterday)
	runCmd(t, store, "add", "on time")
	out, code := runCmd(t, store, "stats")
	if code != 0 {
		t.Fatalf("stats exited %d: %s", code, out)
	}
	for _, want := range []string{"total 2", "pending 2", "done 0", "overdue 1"} {
		if !strings.Contains(out, want) {
			t.Errorf("stats missing %q:\n%s", want, out)
		}
	}
}

// --- flag parsing ----------------------------------------------------------

func TestParseFlags(t *testing.T) {
	cases := []struct {
		name string
		args []string
		want map[string]string
		pos  []string
	}{
		{"eq form", []string{"a", "--b=c", "d"}, map[string]string{"b": "c"}, []string{"a", "d"}},
		{"space form", []string{"a", "--b", "c"}, map[string]string{"b": "c"}, []string{"a"}},
		{"bare flag is true", []string{"5", "--dry"}, map[string]string{"dry": "true"}, []string{"5"}},
		{"bare -- is positional", []string{"--", "x"}, nil, []string{"--", "x"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			vals := map[string]string{}
			pos := parseFlags(tc.args, vals)
			for k, want := range tc.want {
				if got := vals[k]; got != want {
					t.Errorf("vals[%q] = %q, want %q", k, got, want)
				}
			}
			if len(pos) != len(tc.pos) {
				t.Fatalf("pos = %v, want %v", pos, tc.pos)
			}
			for i := range pos {
				if pos[i] != tc.pos[i] {
					t.Errorf("pos[%d] = %q, want %q", i, pos[i], tc.pos[i])
				}
			}
		})
	}
}
