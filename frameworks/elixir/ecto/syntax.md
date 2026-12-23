---
title: Ecto Syntax
type: framework
status: draft
confidence: medium
sources:
  - https://hexdocs.pm/ecto/
  - https://hexdocs.pm/ecto_sql/
  - https://hexdocs.pm/ecto/Ecto.html
tags: [frameworks, elixir, ecto, syntax]
created: 2026-12-23
updated: 2026-12-23
---

# Ecto syntax

Ecto is Elixir's database framework: a library for mapping Elixir data to database tables, composing queries, validating changes, and managing schema migrations. It is not an ORM in the ActiveRecord sense — it has no "model" class that both queries and saves itself. Instead it separates concerns into **schemas** (data shape), **changesets** (validation and casting), **queries** (composable `Ecto.Query` expressions), **repos** (`Ecto.Repo`, the transaction and persistence boundary), and **migrations** (`Ecto.Migration`). `ecto` is the database-agnostic core; `ecto_sql` adds SQL adapters (Postgres, MySQL, SQLite, TDS) and `ecto_sqlite3`/`postgrex`/`myxql` are the drivers. Ecto is pure data — no process state is attached to a schema struct, which makes it safe to use across BEAM processes.

## Brief history and versions

- **2014–2015** — José Valim starts Ecto during the Phoenix effort; Ecto 1.0 ships in 2015 with schemas, changesets, and repos.
- **2016–2017** — Ecto 2.0 splits `ecto` and `ecto_sql`, introduces `Ecto.Multi` for multi-step transactions, `Repo.stream/2`, and many-to-many `has_many :through` improvements.
- **2018–2019** — Ecto 3.0 rebuilds the query planner (`Ecto.Query`), drops `Ecto.Model`-era callbacks, adds `Repo.exists?/2`, `Repo.reload/2`, and better preloading.
- **2020–2023** — Ecto 3.2 adds `Ecto.Enum`, embedded schemas with `embeds_many`, `Ecto.Adapters.SQL.Sandbox` improvements; 3.5–3.10 add `Repo.transaction` nested options, `dynamic`/`keyword`/`fragment` query tools, `Ecto.Repo` telemetry refinements, `:prefix` multi-tenancy, and `Ecto.ParameterizedType`.
- **2024–2025** — Ecto 3.12/3.13 (Ecto 3.13 shipped with Phoenix 1.8 generators) add `Repo.transact/2` for composable multi-step transactions and continued SQL adapter improvements.

## Feature overview

**Schema and data modelling**
- `Ecto.Schema`: `schema`, `field`, `belongs_to`, `has_many`, `has_one`, `many_to_many`, `embeds_one`, `embeds_many`
- `Ecto.Enum`, `Ecto.UUID`, `:decimal`, `:utc_datetime`, `:map`, `:array`, custom `Ecto.Type`
- Embedded schemas (`embedded_schema do ... end`), virtual fields, `@derive` for JSON encoders

**Changesets and validation**
- `cast/4` with `:required`/`:optional`, `validate_required`, `validate_format`, `validate_length`, `validate_inclusion`, `validate_unique`, `validate_assoc`
- `prepare_changes`, `unsafe_validate_unique`, `apply_changes`, `Ecto.Changeset.traverse_errors/2`
- Constraints mapped to friendly errors: `unique_constraint`, `foreign_key_constraint`, `check_constraint`, `no_assoc_constraint`

**Queries and repo**
- `Ecto.Query` with `from`, `where`, `select`, `join`, `preload`, `group_by`, `order_by`, `limit`/`offset`, `distinct`, subqueries, `fragment`, `dynamic`, `^` pinning
- `Repo`: `all`, `get`, `get!`, `fetch`, `one`, `insert`, `update`, `delete`, `insert_all`, `update_all`, `stream`, `transaction`, `transact`, `aggregate`
- `Ecto.Multi` (older) and `Repo.transact/2` (3.13) for multi-step transactions
- `Ecto.Adapters.SQL.Sandbox` for concurrent tests; `Repo.checkout` and `:prefix` for multi-tenancy

## Outline

- Repos, schemas, and configuration
- Repositories and queries
- Data modelling and migrations
- Changesets, validation, and errors
- Transactions and concurrency
- Ecto in the wider stack (Phoenix, Oban, Broadway)
- Testing with the SQL sandbox
- Unique-syntax / API cheat sheet
- Deliberately missing
- Pitfalls worth internalizing

## Repos, schemas, and configuration

```elixir
# lib/my_app/repo.ex — the repo is the boundary to the database
defmodule MyApp.Repo do
  use Ecto.Repo,
    otp_app: :my_app,
    adapter: Ecto.Adapters.Postgres
end

# config/config.exs — adapter, database, pool (compile-time defaults)
config :my_app, MyApp.Repo,
  database: "my_app_dev",
  username: "postgres",
  hostname: "localhost",
  pool_size: 10

# config/runtime.exs — credentials and URLs for releases
config :my_app, MyApp.Repo,
  url: System.fetch_env!("DATABASE_URL"),
  pool_size: String.to_integer(System.get_env("POOL_SIZE", "10"))
```

```elixir
# lib/my_app/sales/order.ex — a schema is a plain data struct with typed fields
defmodule MyApp.Sales.Order do
  use Ecto.Schema
  import Ecto.Changeset

  @derive {Jason.Encoder, only: [:id, :status, :total]}
  schema "orders" do
    field :status, Ecto.Enum, values: [:pending, :paid, :cancelled], default: :pending
    field :total, :decimal, default: 0
    field :note, :string
    belongs_to :user, MyApp.Accounts.User
    has_many :line_items, MyApp.Sales.LineItem
    timestamps(type: :utc_datetime)
  end

  def changeset(order, attrs) do
    order
    |> cast(attrs, [:status, :total, :note, :user_id])
    |> validate_required([:user_id, :total])
    |> validate_number(:total, greater_than_or_equal_to: 0)
  end
end
```

## Repositories and queries

```elixir
import Ecto.Query

# Composable query expressions — pinned values use ^
def pending_orders(min_total) do
  from o in Order,
    where: o.status == :pending and o.total >= ^min_total,
    order_by: [desc: o.inserted_at],
    limit: 50
end

Repo.all(pending_orders(100))
Repo.get(Order, 1)                     # nil if missing
Repo.get!(Order, 1)                    # raises Ecto.NoResultsError
Repo.fetch(Order, 1)                   # {:ok, order} | {:error, :not_found}
Repo.one(from o in Order, where: o.id == ^id)
Repo.exists?(from o in Order, where: o.status == :paid)

# Preloading avoids N+1; select + preload returns nested structs
from(o in Order, where: o.user_id == ^user.id, preload: [:line_items])
|> Repo.all()

# Aggregates, updates, bulk inserts
Repo.aggregate(Order, :sum, :total)
Repo.update_all(from(o in Order, where: o.status == :pending), set: [status: :cancelled])
Repo.insert_all("orders", [%{user_id: 1, total: 0, status: "pending"}])
Repo.stream(pending_orders(0)) |> Enum.each(&process/1)   # lazy, uses a transaction internally
```

## Data modelling and migrations

```elixir
# priv/repo/migrations/20260101000000_create_orders.exs
defmodule MyApp.Repo.Migrations.CreateOrders do
  use Ecto.Migration

  def change do
    create table(:orders) do
      add :status, :string, null: false, default: "pending"
      add :total, :decimal, precision: 12, scale: 2, null: false, default: 0
      add :note, :text
      add :user_id, references(:users, on_delete: :delete_all), null: false
      timestamps(type: :utc_datetime)
    end

    create index(:orders, [:user_id, :status])
    create unique_index(:orders, [:reference], name: :orders_reference_index)
  end
end

# Embedded data (maps/JSON columns) validated with the same changeset tools
defmodule MyApp.Sales.Address do
  use Ecto.Schema
  embedded_schema do
    field :city, :string
    field :zip, :string
  end
end

# Multi-tenancy through Postgres schemas / prefixes
Repo.all(Order, prefix: "tenant_42")
```

## Changesets, validation, and errors

```elixir
defmodule MyApp.Sales.Order do
  use Ecto.Schema
  import Ecto.Changeset

  schema "orders" do
    field :status, Ecto.Enum, values: [:pending, :paid], default: :pending
    field :total, :decimal
    field :email, :string
    field :reference, :string
    timestamps(type: :utc_datetime)
  end

  def create_changeset(order, attrs) do
    order
    |> cast(attrs, [:email, :total, :reference])
    |> validate_required([:email, :total])
    |> validate_format(:email, ~r/^[^\s@]+@[^\s@]+\.[^\s@]+$/)
    |> validate_number(:total, greater_than: 0)
    |> unique_constraint(:reference)              # DB unique index -> changeset error
    |> foreign_key_constraint(:user_id)
  end
end

# Changesets are data; the repo applies them and returns tagged tuples
case Repo.insert(Order.create_changeset(%Order{}, attrs)) do
  {:ok, order} -> order
  {:error, changeset} -> Ecto.Changeset.traverse_errors(changeset, fn {msg, _} -> msg end)
end

# Errors keyed by field: %{email: ["is invalid"], total: ["must be greater than 0"]}
# Use `constraint: :unsafe_validate_unique` (or unique_constraint on insert) for uniqueness.
```

## Transactions and concurrency

```elixir
# Repo.transaction/2 — explicit multi-step transaction with rollback on error
Repo.transaction(fn ->
  {:ok, order} = Repo.insert(changeset)
  {:ok, _} = Repo.insert_all("line_items", line_items_for(order))
  order
end)   # => {:ok, order} | {:error, reason}

# Repo.transact/2 (Ecto 3.13) — composable {:ok, _} / {:error, _} steps
Repo.transact(fn ->
  with {:ok, order} <- Repo.insert(order_changeset),
       {:ok, payment} <- Payments.charge(order) do
    {:ok, %{order: order, payment: payment}}
  end
end)

# Ecto.Multi — explicit named steps (older idiom, still supported)
Multi.new()
|> Multi.insert(:order, order_changeset)
|> Multi.run(:charge, fn _repo, %{order: order} -> Payments.charge(order) end)
|> Repo.transaction()

# Concurrent work from many processes: the repo pool handles connections; each Task gets its own
1..10
|> Task.async_stream(&Repo.get(Order, &1), max_concurrency: 5)
|> Enum.to_list()

# Dynamic repo / runtime repos: MyApp.Repo.put_dynamic_repo(name)
```

## Ecto in the wider stack (Phoenix, Oban, Broadway)

```elixir
# Phoenix contexts expose Ecto; controllers and LiveViews never call Repo directly
defmodule MyApp.Sales do
  alias MyApp.Repo
  alias MyApp.Sales.Order

  def create_order(attrs) do
    %Order{}
    |> Order.create_changeset(attrs)
    |> Repo.insert()
  end
end

# Oban jobs receive ids, not structs; load fresh data inside perform/1
defmodule MyApp.Worker.ChargeOrder do
  use Oban.Worker, queue: :payments, max_attempts: 5
  alias MyApp.{Repo, Sales.Order}

  @impl Oban.Worker
  def perform(%Oban.Job{args: %{"order_id" => id}}) do
    order = Repo.get!(Order, id)
    Payments.charge(order)
  end
end

# Broadway processors use Repo (usually with a dedicated pool) for batched writes
```

## Testing with the SQL sandbox

```elixir
# test/support/data_case.ex — sandbox per test, concurrent-safe via ownership
defmodule MyApp.DataCase do
  use ExUnit.CaseTemplate

  using do
    quote do
      alias MyApp.Repo
      import Ecto.Query
      import MyApp.Factory
    end
  end

  setup tags do
    pid = Ecto.Adapters.SQL.Sandbox.start_owner!(MyApp.Repo, shared: not tags[:async])
    on_exit(fn -> Ecto.Adapters.SQL.Sandbox.stop_owner(pid) end)
    :ok
  end
end

# test/sales/order_test.exs
defmodule MyApp.Sales.OrderTest do
  use MyApp.DataCase, async: true
  alias MyApp.Sales.Order

  test "requires positive total" do
    changeset = Order.create_changeset(%Order{}, %{email: "a@b.co", total: -1})
    refute changeset.valid?
    assert %{total: ["must be greater than 0"]} = errors_on(changeset)
  end
end

# Repo.checkout(fn -> ... end) for tests that need explicit connection control
```

## Unique-syntax / API cheat sheet

| Feature | Syntax | Note |
|---|---|---|
| Schema | `schema "orders" do field :total, :decimal end` | defines a struct + source table |
| Association | `belongs_to :user, MyApp.Accounts.User` | adds `user_id` FK field |
| Enum field | `field :status, Ecto.Enum, values: [:pending, :paid]` | atoms in Elixir, string in DB |
| Changeset | `cast(attrs) \|> validate_required([...])` | returns errors as data |
| DB constraint | `unique_constraint(:reference)` | turns unique violation into changeset error |
| Query | `from o in Order, where: o.status == ^status` | `^` pins Elixir values |
| Preload | `preload: [:line_items]` | avoids N+1 |
| Fetch | `Repo.fetch(Order, id)` | `{:ok, _} \| {:error, :not_found}` |
| Transaction | `Repo.transaction(fn -> ... end)` | rollback on error tuple/raise |
| Composable tx | `Repo.transact(fn -> with ... end)` | Ecto 3.13 `{:ok, _}`/`{:error, _}` |
| Multi | `Multi.new() \|> Multi.insert(:order, cs)` | named transaction steps |
| Migration | `create table(:orders) do add :status, :string end` | `change/0` is reversible |
| Prefix | `Repo.all(Order, prefix: "tenant_42")` | multi-tenancy via schemas |
| Sandbox | `Sandbox.start_owner!(Repo, shared: true)` | concurrent tests with ownership |
| Telemetry | `[:my_app, :repo, :query]` events | durations, query, source |

## Deliberately missing

- No callbacks or lifecycle hooks on schemas — explicitly a design decision; side effects belong in contexts or Phoenix/Oban.
- No "model" object that saves itself — schemas are data; repos and changesets do the work.
- No implicit querying/association lazy loading — associations must be `preload`ed explicitly.
- No built-in migration generator for arbitrary SQL — migrations are Elixir modules (generators are in `phx.gen` or `mix ecto.gen.migration`).
- No schema auto-discovery or convention over table names — `schema "orders"` and `belongs_to` declarations are explicit.
- No cross-database transactions (one repo transaction, one connection).

## Pitfalls worth internalizing

- **N+1 queries are invisible** — accessing an unloaded association raises `Ecto.NotLoadedError` (or triggers a preload); always preload what templates/serializers touch.
- **Unique validation is a race** — `unique_constraint` is the real guard; `unsafe_validate_unique` only improves the user-facing error.
- **`cast` drops unknown keys silently** — only listed fields are accepted; passing atoms from user input is an atom-exhaustion risk (use strings).
- **Changesets are per-action** — `create_changeset` vs `update_changeset`; reusing one with `validate_required` on partial updates breaks forms.
- **Transactions and side effects** — HTTP calls or emails inside `Repo.transaction` hold the connection and cannot be rolled back; use Oban/after-commit patterns.
- **Sandbox ownership in async tests** — spawned processes need `Sandbox.allow/3` (or `start_owner!`), otherwise they time out waiting for a connection.
- **`Repo.stream` requires a transaction context** — it runs inside one for you, but streaming inside an already-open transaction behaves differently.
- **Migrations with data changes** — `change/0` cannot reverse arbitrary `execute`; write `up/0` and `down/0` for data backfills.
- **Ecto.Query is not SQL strings** — pin with `^`; interpolating values with `fragment("... #{x}")` is a SQL injection risk.
