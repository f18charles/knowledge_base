---
title: Go Syntax
type: language
status: draft
confidence: medium
sources:
  - https://go.dev/doc/effective_go
  - https://go.dev/ref/spec
  - https://pkg.go.dev/tour
tags: [languages, go, syntax]
created: 2026-12-23
updated: 2026-12-23
---

# Go syntax

Go is deliberately small: ~45 keywords, no inheritance, no operator overloading. What it gains in consistency it spends elsewhere — the language features that are genuinely *unique* to Go are marked with comments throughout this note.

## Brief history

- **Pre-2007** — Rob Pike (Bell Labs, Plan 9, *The Practice of Programming*) spent decades fighting C: slow compiles, the preprocessor, no memory management. The idea of a "fun C" kept resurfacing.
- **2007** — Go is started at Google by Rob Pike, Robert Griesemer, and Ken Thompson, designed for Google-scale software: thousands of developers, distributed systems, fast iteration.
- **2009** — The project is announced. "Go" is a play on "fun" (hence the Gopher mascot).
- **2012** — Go 1: the language is frozen for backwards compatibility — "slow is fast": old code keeps compiling, and it still does.
- **2015** — Go 1.5: the compiler itself is rewritten in Go; GOMAXPROCS defaults to all cores.
- **2018** — Go 1.11: Go modules (`go.mod`) replace the GOPATH era.
- **2022** — Go 1.18: generics — the first major type-system change in the language's history.
- **2024** — Go 1.21 adds `min`/`max` builtins; 1.22 adds per-iteration loop variables and `for range 10`; 1.23 adds range-over-func iterators.

The through-line: a deliberate "fewer features" philosophy — a feature must earn its keep in readability, or it does not ship.

## Feature overview

What Go hands you, grouped. Each item is shown syntactically in the sections below.

**Types and memory**
- Statically typed, with type inference (`var x = 1` is an int)
- Structs with methods, pointer vs value receivers
- Interfaces with *structural* typing — nothing to declare
- Generics with type parameters and constraints (1.18+)
- Slices, maps, arrays, pointers; GC; every type has a usable zero value
- Struct tags — reflection-readable metadata (`json:"x"`), no codegen

**Functions and control**
- Functions are values: pass them, return them, store them (closures)
- `defer` — LIFO cleanup registered at call time, unique to Go
- `panic`/`recover` — for truly fatal bugs, never control flow
- Multiple return values; no exceptions, no default args, no operator overloading
- No fall-through in `switch`; labels break nested loops

**Concurrency (language-level, not a library)**
- `go` statement — spawn a ~2KB-stack goroutine
- Channels (`chan T`) — typed pipes, the CSP model
- `select` — a switch over channel operations
- `context` — cancellation and deadlines (stdlib)

**Standard library (first-class)**
- `net/http` — a real server in ~10 lines
- `testing` — table-driven tests, benchmarks, fuzzing, `t.TempDir`
- `encoding/json` + reflection — no codegen
- `os`/`io`/`time`/`slices`/`maps`/`cmp` — the boring parts just work

**Tooling (one toolchain, zero config)**
- `gofmt` (one formatting opinion), `go vet`, `go test -race`, `go mod`, `gopls`
- Single static binary out — no runtime, no installer

**Deliberately missing (features, not gaps)**
- No inheritance, no abstract classes, no operator overloading, no null, no exceptions, no default arguments
- ~45 keywords total; if a feature doesn't earn its readability cost, it stays out

## Outline

- Package model
- Declarations and types
- Control flow
- Structs and interfaces
- Functions and `defer`
- Generics
- Concurrency
- Unique-syntax cheat sheet
- Pitfalls

## Package model

```go
package main // every file in a directory shares one package; no namespaces, no modules-as-namespaces

import (
    "fmt"
    "os"
) // group imports; the compiler errors on anything unused (import or variable)

func main() { fmt.Println("hello") }
```

The compiler rejecting unused imports/variables is a tooling feature, not a style one: `goimports`/`gopls` enforce it, and it keeps the codebase free of dead weight.

## Declarations and types

```go
var x int = 5
var y, z = 1, "two"        // multi-assignment: swap with a, b = b, a
const MaxRetry = 3
var ratios = []float64{0.1, 0.2} // composite literals everywhere

const (
    mon = iota // iota = loop counter: 0 here
    tue        // 1
    wed        // 2
) // unique: iota auto-increments inside const blocks

_ = os.Args // the blank identifier discards: _ = value, func returns, unused params
```

## Control flow

```go
if ok, err := f(); ok {  // unique: no parens; the init statement (v := x) is required and scoped to the if
    // ...
} else if x > 1 {
} else {
}

for i := 0; i < 3; i++ {}       // classic C-style
for range 10 {}                 // range over an int (Go 1.22): just the index
for k, v := range m {}          // range over maps/slices
for true { if stop() { break } } // bare `for` = infinite loop; while-loops are spelled `for cond {}`

break outer      // unique: labels — you can break out of nested loops by name
continue outer
```

There is no `switch` on expressions falling through: Go's `switch` *never* falls through and requires an explicit `case` per value.

## Structs, tags, embedding

```go
type Task struct {
    ID       int
    Title    string
    Created  time.Time    `json:"created"`        // unique: struct tags are reflection-readable metadata
    Due      *time.Time   `json:"due,omitempty"`  // (json/xml/orm) — drives marshaling, no codegen
}

type FileStorage struct {
    StoragePath string
} // embedding: `type S struct { T }` promotes T's fields and methods — composition, NOT inheritance
// S has no "is-a" T relationship; the type system treats it as a plain nested struct you dereference.
```

## Interfaces — structural typing

```go
type Evaluator interface {
    Evaluate(string) (float64, error)
}

// unique: no `implements` keyword, no declaration anywhere.
// Anything with the right method set satisfies the interface — structural typing.
type Calc struct{ Mode AngleMode }
func (c *Calc) Evaluate(expr string) (float64, error) { /* ... */ }
// Calc now satisfies Evaluator implicitly.

type Thing interface{} // the empty interface: the Go answer to "any type"; `any` is its alias
v := 42
if s, ok := v.(string); ok { /* v held a string */ } // type assertion: x.(T), with comma-ok form
switch x := v.(type) {
case int:    fmt.Println(x + 1)
case string: fmt.Println(x + "!")
} // type switch: branch on the dynamic type
```

The `comma-ok` form never panics — it's the idiomatic safe assertion.

## Functions and `defer`

```go
func sum(a, b int) (int, bool) { return a + b, true } // multiple returns: no tuples, no out-params
func readAll() (data []byte, err error) { // named returns can be assigned and returned bare
    data, err = os.ReadFile("x")
    return
}

func add(xs ...int) int { // variadic: a slice under the hood
    s := 0
    for _, v := range xs { s += v }
    return s
}

func retry(f func() error) error {
    for i := 0; i < 3; i++ {
        if err := f(); err == nil { return nil }
    }
    return errors.New("gave up")
}
func retryTwice() { retry(func() error { return nil }) } // function values + closures

// defer: register a call to run when the enclosing function returns — LIFO, always runs,
// even on panic. Unique to Go; no try/finally equivalent, no `finally` keyword.
func f() {
    defer fmt.Println("second")
    defer fmt.Println("first") // defers unwind in reverse (last-registered runs first)
}
```

`defer` is the backbone of resource management in Go — replacing `using`, `try-with-resources`, and RAII destructors in one keyword.

## Generics (1.18+)

```go
type Option[T any] struct {
    value T
    set   bool
}
func Some[T any](v T) Option[T] { return Option[T]{v, true} }
func (o Option[T]) Map(f func(T) T) Option[T] { // methods on generic types: T is captured at instantiation
    if !o.set { return None[T]() }
    return Some(f(o.value))
}
type Stack[T any] struct{ items []T } // a type that works for ints, strings, structs — no interface{} juggling
```

Constraints use interface sets: `T int | float64` (union), `T fmt.Stringer` (named), `T any` (everything). No method constraints before 1.18.

## Concurrency — the most distinctive part of the language

```go
// Go statement: run f in its own goroutine. A goroutine is a ~2KB-stack thread
// multiplexed by the runtime — you can spawn tens of thousands.
go doWork()

ch := make(chan int, 2) // channels: typed, can be buffered; the pipe in Go's concurrency model
ch <- 42                // send
x, ok := <-ch           // receive with comma-ok: ok=false if the channel is closed AND drained
close(ch)               // close signals "no more values" — receivers see zero value + ok=false

select {                // a concurrency-ready switch; pick the first ready case
case v := <-a:
    _ = v
case <-ctx.Done():     // the idiomatic cancellation signal: the context's Done channel closes
    _ = ctx.Err()
case <-time.After(time.Second):
}

var wg sync.WaitGroup
for i := 0; i < n; i++ {
    wg.Add(1)
    go func(i int) { defer wg.Done(); /* ... */ }(i) // loop vars were shared before 1.22; pass them as params
}
wg.Wait() // join all
```

The `go` statement, channels, and `select` are *syntactic* — not library features. That's the big syntactic break from C#/Java.

## Unique-syntax cheat sheet

| Feature | Syntax | Note |
|---|---|---|
| Goroutine | `go f()` | statement, not a keyword in a library |
| Channel ops | `ch <- v` / `<-ch` | send/receive arrows, comma-ok receive |
| `select` | `select { case ... }` | like `switch` over channel reads |
| `defer` | `defer f()` | LIFO cleanup; unique to Go |
| Struct tags | `field T \`json:"x"\`` | backticked metadata, reflection-readable |
| Type assertion | `x.(T)` / `v.(T)` with comma-ok | safe dynamic type check |
| `iota` | const-block auto-counter | only in const blocks |
| Blank identifier | `_ = x` / `f() (_ )` | discard values and results |
| `any` | alias for `interface{}` | 1.18+ spelling |
| Range over int | `for range 10` | 1.22+ |

## Things Go does NOT have

- No `++`, no `!`, no ternary `?:` (use `if/else` or a function)
- No operator overloading (no `+` for vectors/strings)
- No default function arguments (use functional options: `f(x, WithA(1))`)
- No inheritance, no abstract classes, no multiple dispatch
- No exceptions (use error values + `panic`/`recover` for truly fatal bugs)
- No `null` — the zero value of any type is usable; pointers start `nil`
- No anonymous types (every type must be named or a named slice/map/func)

## Pitfalls worth internalizing

- **Semicolon insertion** — Go adds `;` where a line ends with a closing token. `{ }` on the same line after `if x { ... }` is legal; breaking it can break the code.
- **No expression-valued `if`** — every `if`/`for`/`switch` head is a statement; `x := f()` must be its own line or an `if`-init.
- **Pointer vs value receivers** — method sets differ; a `*T` receiver means a `T` value has no methods at all. Pick pointer receivers when you mutate or return addressable state.
- **`defer` in a loop** — every iteration registers a defer; they all run at function exit, not loop iteration. Use a helper function to scope them.
