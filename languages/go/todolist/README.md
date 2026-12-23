# todo — a Go CLI todo list

A small but complete CLI, built to show Go's language features in
working code: full CRUD on a todo list persisted as JSON, plus stats
and input validation. Each concern lives in its own package (its own
directory), and the import graph is a clean DAG:

```
main ──> todo    (domain: CRUD)
   └──> storage  (persistence seam) ──> todo
```

No package depends on main; tests replace the leaf (MemStorage,
in-memory lists) and exercise the whole stack from the top.

## Layout

| Package | What it shows |
|---|---|
| `main/` | CLI wiring: command dispatch, hand-rolled flag parsing, output formatting. `run(args, store, w)` is the testable core — dependencies are injected, so tests never touch the disk |
| `todo/` | Structs, pointer receivers, functional options (`TaskMutator`), `*time.Time` for optional fields, sentinel + typed + wrapped errors, the comma-ok idiom |
| `storage/` | An interface with two implementations (atomic JSON file writes, in-memory test double) — dependency injection without a framework, structural typing in practice |
| `*_test.go` | One test suite per package; table-driven tests; the CLI is tested through the injected `Storage` |

## Run it

No dependencies — standard library only.

```sh
cd languages/go/todolist

go run ./main add "Buy milk" --priority=high --note=whole
go run ./main add "Ship the release" --due=2026-01-02
go run ./main list [--status=pending|done|all]
go run ./main show 2
go run ./main done 1
go run ./main undo 1
go run ./main rename 2 "Ship it faster"
go run ./main rm 3
go run ./main stats
```

The list persists to `todos.json` next to where you run it; point
`TODO_LIST_FILE` somewhere else to keep multiple lists. Removed IDs
are never reused (ids stay stable in logs and links).

## Test it

```sh
go test ./...
go vet ./...
```
