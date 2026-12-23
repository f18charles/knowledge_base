---
title: Elixir Syntax
type: language
status: draft
confidence: medium
sources:
  - https://hexdocs.pm/elixir/
  - https://elixir-lang.org/getting-started/introduction.html
  - https://hexdocs.pm/elixir/patterns-and-guards.html
tags: [languages, elixir, syntax]
created: 2026-12-23
updated: 2026-12-23
---

# Elixir syntax

Elixir is a dynamically typed, functional, concurrent language running on the Erlang VM (BEAM). Everything is immutable, code is organized into modules and functions (no classes), and the syntax leans on pattern matching, pipes, and the `|>` operator. Its distinctive features are language-level processes (`spawn`, `send`/`receive`), OTP behaviours (GenServer, Supervisor), and metaprogramming via macros.

## Brief history

- **1986** — Erlang is created at Ericsson by Joe Armstrong, Robert Virding, and Mike Williams for telecom switches: concurrency, fault tolerance, hot upgrades.
- **1998** — Erlang becomes open source; OTP (Open Telecom Platform) grows into a mature framework of behaviours and libraries.
- **2011–2012** — José Valim (Rails core contributor) creates Elixir to bring a modern, Ruby-ish syntax and tooling to the BEAM. Elixir 1.0 ships in 2014.
- **2014–2018** — Mix build tool, Hex package manager, Phoenix framework (2014), Ecto ORM; Elixir 1.3+ adds calendar types, `with`; OTP 21/22 improve schedulers.
- **2019–2021** — Phoenix LiveView (2019) makes realtime server-rendered UIs mainstream; Elixir 1.12 adds `step`/`introspection`, `mix release`; OTP 24 JIT.
- **2022–2023** — Elixir 1.14 adds `dbg`, `Kernel.then`; 1.15 `Inspect`/duration; OTP 26/27 improve performance and observability; set-theoretic type system work begins (Elixir 1.17/1.18 type inference).
- **2024–2025** — Elixir 1.17/1.18: gradual type checking with warnings, built-in JSON module, `Duration`; Phoenix 1.7/1.8, LiveView 1.0 (2024); Nx/Bumblebee for numerical/AI.
- **Today** — annual-ish releases; strong adoption in realtime/fintech/IoT startups; the BEAM remains the runtime.

## Feature overview

What Elixir hands you, grouped. Each item is shown syntactically in the sections below.

**Values and types**
- Immutable primitives: integers, floats, atoms (`:ok`), strings/booleans, tuples, lists, maps, structs, ranges, regexes
- Pattern matching as assignment: `{:ok, x} = result`
- Modules and functions; `def`/`defp` (public/private); arities matter (`foo/1`, `foo/2`)
- Protocols (ad-hoc polymorphism) and behaviours (interfaces + implementations)

**Functions and control**
- Pipes `x |> f() |> g()`, anonymous functions `fn x -> x * 2 end`, captures `&(&1 * 2)`
- `if`/`unless`, `case`, `cond`, `with` (chained happy-path matching)
- Recursion instead of loops; `Enum`/`Stream`/`List`/`Map` modules
- Exceptions via `raise`/`rescue`, but "let it crash" prefers exits and supervisors

**Concurrency and OTP**
- `spawn`, `send`, `receive`; `Task`, `Agent`, `GenServer`, `Supervisor`, `Registry`
- `Task.async_stream`, `Flow`/`Broadway` for data pipelines
- ETS (in-memory tables), `:persistent_term`, distributed nodes

**Tooling**
- `mix` (new, deps, test, format, release), `iex`, ExUnit, `mix dialyzer`, LiveDashboard
- Phoenix (web), Ecto (DB), Oban (jobs), LiveView (realtime UI), Nx (numerical)

**Deliberately missing**
- No mutable state (immutable data; mutation via processes/ETS), no loops in the C sense (use recursion/comprehensions)
- No classes/objects/inheritance (modules, structs, protocols, behaviours instead)
- No method overloading by name (same-name functions differ by arity)
- No traditional static typing (gradual type checking is rolling out as warnings); no `null` (use `nil`/`{:ok, _}`/`{:error, _}`)

## Outline

- Modules and Mix projects
- Values, tuples, lists, maps, structs
- Pattern matching and `case`
- Functions, pipes, `with`
- Modules and functions (arity)
- Structs, protocols, behaviours
- Concurrency and OTP
- Unique-syntax cheat sheet
- Pitfalls

## Modules and Mix projects

```elixir
defmodule Shop.Orders do
  @moduledoc "Order operations"

  alias Shop.Repo.Order            # local alias
  import Enum, only: [map: 2]      # selective import

  @tax 0.2                         # module attribute (compile-time constant)

  def tax_rate, do: @tax
end

# mix new shop  -> lib/shop.ex, test/, mix.exs
# mix deps.get; mix test; mix format; iex -S mix
```

## Values, tuples, lists, maps, structs

```elixir
x = 5                              # immutable binding; rebinding creates a new value
name = "Ada"
ok = :ok                           # atom (interned, like a keyword)

tuple = {:ok, 42}                  # tuples: fixed-size, fast access
[1, 2, 3]                          # list: linked list, O(1) prepend, O(n) index
[head | tail] = [1, 2, 3]          # cons pattern: head=1, tail=[2, 3]

map = %{"name" => "Ada", age: 36}  # string keys and atom keys
map.age                            # 36; map[:missing] -> nil; map.missing raises
%{map | age: 37}                   # update (shallow copy; original unchanged)

defmodule User do
  defstruct name: "", age: 0, admin: false   # struct = map with fixed keys
end
%User{name: "Ada"}                 # struct literal; fields default
user = %{user | age: 37}

for n <- 1..3, rem(n, 2) == 1, do: n * 2   # comprehension -> [2, 6]
```

## Pattern matching and `case`

```elixir
{:ok, value} = {:ok, 42}           # match: fails with MatchError if shape differs
# {:error, reason} = {:ok, 42}     # MatchError

case File.read("x.txt") do
  {:ok, content} -> content        # match value + bind
  {:error, :enoent} -> "missing"
  {:error, reason} -> "error: #{reason}"
end

cond do
  score >= 90 -> "A"
  score >= 80 -> "B"
  true -> "F"                      # cond requires a truthy fallback branch
end

if ok, do: "yes", else: "no"       # do/else keyword form
unless done, do: work()            # if not
```

## Functions, pipes, `with`

```elixir
defmodule Math do
  def add(a, b), do: a + b         # single-expression function
  def square(x), do: x * x

  defp helper(x), do: x * 2        # private
end

# pipe: first arg threads through
result = 5 |> Math.square() |> Math.add(1)   # (5*5)+1 = 26

# anonymous functions and capture shorthand
double = fn x -> x * 2 end
double.(3)                          # 6 — note the dot to call a closure
Enum.map([1, 2, 3], &(&1 * 2))      # &1 is the first argument
Enum.map([1, 2, 3], &Math.square/1) # capture named function

# with: chain pattern matches, short-circuit on the first failure
def signup(params) do
  with {:ok, email} <- fetch_email(params),
       {:ok, user} <- create_user(email),
       {:ok, _} <- send_welcome(user) do
    {:ok, user}
  else
    {:error, reason} -> {:error, reason}
  end
end

# recursion instead of loops
def sum([]), do: 0                  # multiple clauses matched by pattern
def sum([h | t]), do: h + sum(t)

# guards: refine matches with allowed expressions
def classify(n) when is_integer(n) and n > 0, do: :positive
def classify(0), do: :zero
def classify(_), do: :other
```

## Structs, protocols, behaviours

```elixir
# protocol: polymorphic dispatch by data type (like interfaces for values)
defprotocol Printable do
  def print(value)
end

defimpl Printable, for: User do
  def print(user), do: "#{user.name} <#{user.age}>"
end

defimpl Printable, for: Integer do
  def print(n), do: Integer.to_string(n)
end

# behaviour: contract for modules (callbacks), implemented with @impl
defmodule Store do
  @callback get(id :: term()) :: {:ok, term()} | :error
end

defmodule MemoryStore do
  @behaviour Store
  @impl true
  def get(_id), do: :error
end
```

## Concurrency and OTP

```elixir
# lightweight process + message passing
pid = spawn(fn ->
  receive do
    {:greet, from, name} -> send(from, {:hello, name})
  end
end)
send(pid, {:greet, self(), "Ada"})
receive do
  msg -> IO.inspect(msg)             # {:hello, "Ada"}
after
  1000 -> :timeout
end

# Task: fire concurrent work and await
task = Task.async(fn -> expensive() end)
result = Task.await(task, 5_000)

results = [1, 2, 3]
  |> Task.async_stream(&(&1 * 2), max_concurrency: 10)
  |> Enum.map(fn {:ok, v} -> v end)

# GenServer: the standard stateful server behaviour
defmodule Counter do
  use GenServer
  def start_link(_), do: GenServer.start_link(__MODULE__, 0, name: Counter)
  @impl true
  def init(n), do: {:ok, n}
  @impl true
  def handle_call(:get, _from, n), do: {:reply, n, n}
  @impl true
  def handle_cast({:inc, by}, n), do: {:noreply, n + by}
end

# Supervisor: restart policy tree (children restart on crash)
defmodule App do
  use Supervisor
  def start_link(_), do: Supervisor.start_link(__MODULE__, :ok, name: __MODULE__)
  @impl true
  def init(:ok) do
    Supervisor.init([Counter], strategy: :one_for_one)
  end
end
```

## Unique-syntax cheat sheet

| Feature | Syntax | Note |
|---|---|---|
| Atom | `:ok`, `:error` | interned constant; keys in maps |
| Tuple | `{:ok, value}` | fixed-size; convention for results |
| Cons pattern | `[h \| t] = list` | decompose lists inside match |
| Map update | `%{map \| key: v}` | copies with changed key |
| Struct | `%User{name: "A"}` | map with defined schema |
| Pipe | `x \|> f() \|> g()` | thread first argument |
| Capture | `&(&1 * 2)` / `&Foo.bar/1` | shorthand anonymous fn |
| `with` | `with {:ok, x} <- f() do` | chained happy-path match |
| Guard | `def f(n) when n > 0` | restrict clause matching |
| Function clauses | `def sum([]), do: 0` | pattern match per clause |
| Arity overloading | `foo/1` vs `foo/2` | same name, different arity |
| Module attribute | `@tax 0.2` | compile-time constant |
| Process | `spawn`, `send`, `receive` | BEAM lightweight processes |
| Protocol | `defprotocol` / `defimpl` | polymorphic dispatch |
| Behaviour | `@callback` + `@impl` | module contract/interface |
| Sigil | `~r/regex/`, `~w[a b]`, `~s()` | literal helpers |
| `dbg()` | `dbg(x)` | debug-print with pipeline labels |

## Things Elixir does NOT have

- No mutable data — values are immutable; state lives in processes, ETS, or databases.
- No classes, objects, or inheritance; modules + structs + protocols + behaviours.
- No for/while loops in the imperative sense; use recursion, `Enum`, comprehensions.
- No method overloading by name/params; functions differ by name+arity, clauses by pattern.
- No shared-memory threads; concurrency is message-passing processes.
- No `null`/exceptions-as-flow: use `nil`, tuples `{:ok, _}`, or crash and supervise.
- No traditional static type system yet — gradual type checking is arriving as compiler warnings (1.17+ with set-theoretic types).
- No built-in JIT to native code: BEAM interprets/compiles to bytecode with a JIT; NIFs (C/Rust) are the escape hatch for native speed.

## Pitfalls worth internalizing

- **No `return` early exit** — functions return their last expression; use `with`, `case`, or helper clauses, not imperative early returns.
- **`=` is match, not assignment** — `{:ok, x} = call()` raises `MatchError` on mismatch; use `case`/`with` for expected failures.
- **Same-name functions with different arity are different functions** — `foo/1` and `foo/2` don't overload; forgetting an argument can be a silent compile-time unknown-function error.
- **Keyword list vs map** — `[a: 1]` is a keyword list, `%{a: 1}` is a map; APIs pick one; dot access works on maps/structs, not keyword lists.
- **String vs charlist** — `"abc"` is a UTF-8 binary; `'abc'` is a charlist (rarely wanted in modern code).
- **Atom exhaustion** — atoms are not garbage collected; never create atoms from untrusted input (`String.to_atom/1`); use `String.to_existing_atom/1`.
- **Process leaks** — unsupervised `spawn` processes leak; use `Task`/GenServer under supervisors, and link/monitor.
- **Immutability cost** — repeated `map = put_in(map, ...)` rebuilds structures; use comprehensions or proper data shapes.
- **Lists vs maps performance** — list append is O(n), prepend O(1); maps are near-O(1) but structs/updates copy shallowly.
- **NIFs crash the VM** — a buggy native extension takes down the whole node; prefer safe libraries or isolate work.
- **`receive` with no timeout can hang** — add `after` clauses; unmatched messages stay in the mailbox forever (mailbox growth).
