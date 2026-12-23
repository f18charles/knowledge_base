// Command todolist is a small CLI: a persisted todo list with full
// CRUD. All real work lives in the sibling packages (todo, storage);
// this package is only wiring: argument parsing, command dispatch,
// output formatting.
package main

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"

	"todolist/storage"
	"todolist/todo"
)

func main() {
	// main is deliberately tiny: all real work is in run(), which takes
	// its dependencies (storage, output) as parameters. That is what
	// makes the whole CLI unit-testable without touching the disk.
	code := run(os.Args[1:], newStorage(), os.Stdout)
	if code != 0 {
		os.Exit(code)
	}
}

// newStorage builds the production persistence backend. The location
// can be overridden with TODO_LIST_FILE so several lists can live
// side by side on one machine.
func newStorage() storage.Storage {
	path := os.Getenv("TODO_LIST_FILE")
	if path == "" {
		path = "todos.json"
	}
	return storage.NewFileStorage(path)
}

// run is the testable core of the CLI: everything it writes goes to
// w, everything it persists goes through store.
func run(args []string, store storage.Storage, w io.Writer) int {
	if len(args) == 0 {
		if err := printHelp(w); err != nil {
			return 1
		}
		return 2
	}
	cmd, rest := args[0], args[1:]
	switch cmd {
	case "add":
		return addTask(rest, store, w)
	case "list":
		return listTasks(rest, store, w)
	case "show":
		return showTask(rest, store, w)
	case "done":
		return setStatus(rest, store, w, true)
	case "undo":
		return setStatus(rest, store, w, false)
	case "rm":
		return removeTask(rest, store, w)
	case "rename":
		return renameTask(rest, store, w)
	case "stats":
		return stats(store, w)
	case "help", "-h", "--help":
		err := printHelp(w)
		if err != nil {
			return 1
		}
		return 0
	}
	fmt.Fprintf(w, "unknown command %q\n\n", cmd)
	if err := printHelp(w); err != nil {
		return 1
	}
	return 2
}

const helpText = `todo — a small CLI todo list, persisted to JSON

usage:
  todo add <title> [--note=text] [--due=YYYY-MM-DD] [--priority=low|medium|high]
  todo list [--status=pending|done|all]
  todo show <id>
  todo done <id>
  todo undo <id>
  todo rename <id> <new title>
  todo rm <id>
  todo stats
  todo help

the list is stored in todos.json (override with TODO_LIST_FILE).
exit codes: 0 ok, 1 runtime error, 2 usage error
`

// printHelp writes the help text; it is an error only when the
// output sink fails.
func printHelp(w io.Writer) error {
	_, err := io.WriteString(w, helpText)
	return err
}

// fail prints err and returns the runtime exit code.
func fail(w io.Writer, err error) int {
	if err != nil {
		fmt.Fprintf(w, "error: %v\n", err)
	}
	return 1
}

func addTask(args []string, store storage.Storage, w io.Writer) int {
	vals := map[string]string{"note": "", "due": "", "priority": "medium"}
	pos := parseFlags(args, vals)
	if len(pos) == 0 {
		return fail(w, fmt.Errorf("usage: add <title> [--note=text] [--due=YYYY-MM-DD] [--priority=low|medium|high]"))
	}
	list, err := store.Load()
	if err != nil {
		return fail(w, err)
	}

	var mutators []todo.TaskMutator
	if vals["note"] != "" {
		mutators = append(mutators, todo.WithNote(vals["note"]))
	}
	if p, err := parsePriority(vals["priority"]); err != nil {
		return fail(w, err)
	} else {
		mutators = append(mutators, todo.WithPriority(p))
	}
	if vals["due"] != "" {
		due, err := time.Parse("2006-01-02", vals["due"])
		if err != nil {
			return fail(w, fmt.Errorf("invalid --due %q (want YYYY-MM-DD)", vals["due"]))
		}
		mutators = append(mutators, todo.WithDueAt(due))
	}

	task, err := list.Add(pos[0], mutators...)
	if err != nil {
		return fail(w, err)
	}
	if err := store.Save(list); err != nil {
		return fail(w, err)
	}
	fmt.Fprintf(w, "added #%d: %s\n", task.ID, task.Title)
	return 0
}

func listTasks(args []string, store storage.Storage, w io.Writer) int {
	vals := map[string]string{"status": "all"}
	parseFlags(args, vals)
	status, err := parseStatus(vals["status"])
	if err != nil {
		return fail(w, err)
	}
	list, err := store.Load()
	if err != nil {
		return fail(w, err)
	}
	tasks := list.Filter(status)
	if len(tasks) == 0 {
		fmt.Fprintln(w, "(no tasks)")
		return 0
	}
	for i := range tasks {
		printTask(w, tasks[i])
	}
	return 0
}

func showTask(args []string, store storage.Storage, w io.Writer) int {
	id, ok := parseID(args)
	if !ok {
		return 2
	}
	list, err := store.Load()
	if err != nil {
		return fail(w, err)
	}
	// Get's comma-ok return is the "maybe a value" idiom in its
	// simplest form: no Option type needed, no sentinel, no error.
	if t, ok := list.Get(id); ok {
		printTask(w, t)
		return 0
	}
	return fail(w, fmt.Errorf("%w: %d", todo.ErrTaskNotFound, id))
}

func setStatus(args []string, store storage.Storage, w io.Writer, done bool) int {
	id, ok := parseID(args)
	if !ok {
		return 2
	}
	list, err := store.Load()
	if err != nil {
		return fail(w, err)
	}
	var task todo.Task
	if done {
		if err := list.Complete(id); err != nil {
			return fail(w, err)
		}
		task, _ = list.Get(id)
	} else {
		if err := list.Undo(id); err != nil {
			return fail(w, err)
		}
	}
	if err := store.Save(list); err != nil {
		return fail(w, err)
	}
	if done {
		fmt.Fprintf(w, "done #%d: %s\n", id, task.Title)
	} else {
		fmt.Fprintf(w, "reopened #%d\n", id)
	}
	return 0
}

func removeTask(args []string, store storage.Storage, w io.Writer) int {
	id, ok := parseID(args)
	if !ok {
		return 2
	}
	list, err := store.Load()
	if err != nil {
		return fail(w, err)
	}
	if err := list.Remove(id); err != nil {
		return fail(w, err)
	}
	if err := store.Save(list); err != nil {
		return fail(w, err)
	}
	fmt.Fprintf(w, "removed #%d\n", id)
	return 0
}

func renameTask(args []string, store storage.Storage, w io.Writer) int {
	vals := map[string]string{}
	pos := parseFlags(args, vals)
	if len(pos) < 2 {
		return fail(w, fmt.Errorf("usage: rename <id> <new title>"))
	}
	id, err := strconv.Atoi(pos[0])
	if err != nil {
		return fail(w, fmt.Errorf("invalid task id %q", pos[0]))
	}
	list, err := store.Load()
	if err != nil {
		return fail(w, err)
	}
	if err := list.Rename(id, strings.Join(pos[1:], " ")); err != nil {
		return fail(w, err)
	}
	if err := store.Save(list); err != nil {
		return fail(w, err)
	}
	fmt.Fprintf(w, "renamed #%d\n", id)
	return 0
}

func stats(store storage.Storage, w io.Writer) int {
	list, err := store.Load()
	if err != nil {
		return fail(w, err)
	}
	s := list.ComputeStats(time.Now())
	fmt.Fprintf(w, "total %d | pending %d | done %d | overdue %d\n", s.Total, s.Pending, s.Done, s.Overdue)
	return 0
}

// parseID reads the first positional argument as a task id and
// reports whether it parsed.
func parseID(args []string) (int, bool) {
	if len(args) == 0 {
		fmt.Println("usage: a task id is required")
		return 0, false
	}
	id, err := strconv.Atoi(args[0])
	if err != nil {
		fmt.Printf("invalid task id %q\n", args[0])
		return 0, false
	}
	return id, true
}

// printTask renders one task line.
func printTask(w io.Writer, t todo.Task) {
	var sb strings.Builder
	fmt.Fprintf(&sb, "#%-2d [%-6s] [%-6s] %s", t.ID, t.Status, t.Priority.String(), t.Title)
	if t.DueAt != nil {
		fmt.Fprintf(&sb, " (due %s)", t.DueAt.Format("2006-01-02"))
	}
	if t.Note != "" {
		fmt.Fprintf(&sb, " — %s", t.Note)
	}
	fmt.Fprintln(w, sb.String())
}

// parsePriority validates a --priority value.
func parsePriority(s string) (todo.Priority, error) {
	switch todo.Priority(s) {
	case todo.PriorityLow, todo.PriorityMedium, todo.PriorityHigh:
		return todo.Priority(s), nil
	}
	return "", fmt.Errorf("unknown priority %q (want low|medium|high)", s)
}

// parseStatus validates a --status value. The CLI word "all" maps to
// StatusAll, which is the zero value: "no filter".
func parseStatus(s string) (todo.Status, error) {
	switch s {
	case "pending":
		return todo.StatusPending, nil
	case "done":
		return todo.StatusDone, nil
	case "all", "":
		return todo.StatusAll, nil
	}
	return "", fmt.Errorf("unknown status %q (want pending|done|all)", s)
}

// parseFlags pulls flag pairs out of args, writing them into vals
// (whose keys the caller pre-seeds with defaults), and returns the
// remaining positional args in order.
//
//	--k=v   value is v
//	--k v   value is the next arg (unless it looks like another flag)
//	--k     value is "true" (bare flag)
func parseFlags(args []string, vals map[string]string) []string {
	var pos []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if !strings.HasPrefix(a, "--") {
			pos = append(pos, a)
			continue
		}
		key, val, hasVal := strings.Cut(a[2:], "=")
		if key == "" {
			pos = append(pos, a) // a bare "--" is a positional
			continue
		}
		if !hasVal {
			if i+1 < len(args) && !strings.HasPrefix(args[i+1], "--") {
				val, hasVal = args[i+1], true
				i++
			} else {
				val, hasVal = "true", true
			}
		}
		vals[key] = val
	}
	return pos
}
