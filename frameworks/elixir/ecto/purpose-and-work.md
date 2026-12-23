---
title: Ecto Purpose and Work
type: framework
status: draft
confidence: medium
sources:
  - https://hexdocs.pm/ecto/
  - https://hexdocs.pm/ecto_sql/
  - https://hexdocs.pm/ecto/Ecto.html
tags: [frameworks, elixir, ecto, purpose]
created: 2026-12-23
updated: 2026-12-23
---

# Ecto — purpose and work

## What it is / purpose

Ecto is Elixir's database toolkit and persistence framework: the layer between Elixir domain code and relational (or other) databases. Its purpose is to make data modelling, validation, querying, transactions, and migrations explicit and composable — schemas describe data, changesets validate it, queries compose, repos execute, migrations version the schema. It is designed around immutability and functional data structures rather than active-record objects, so schema structs are plain values that can be passed between processes, cached, or tested without a database. Ecto is most often used with Phoenix, but it is independent and also underlies Oban, Broadway, and many plain Elixir services.

## How it works

Ecto has two layers. The core `ecto` package defines schemas, changesets, the query AST, and the `Ecto.Repo` behaviour. `ecto_sql` and an adapter (Postgrex, MyXQL, ecto_sqlite3, Tds) implement the repo against a database: connection pooling, query execution, transactions, and migrations. A repo is an OTP process (or pool of processes) started in the supervision tree; application code calls functions on the repo module, which looks up the adapter and pool via ETS/persistent configuration and checks out a connection.

**Query lifecycle**

1. A context calls `Repo.all(query)`, `Repo.insert(changeset)`, or similar.
2. The query is an `Ecto.Query` struct (an AST); `Ecto.Query.Planner` validates it and normalizes it, caching the planned query keyed by the query structure.
3. `Ecto.Repo` resolves the adapter and checks a connection out of the pool (DBConnection).
4. The adapter compiles the query to SQL with parameters (values are not interpolated), executes it, and decodes rows.
5. For writes, the changeset is applied: validations and constraints run, and adapter errors (unique, FK, check) are translated into changeset errors.
6. Rows are loaded into schema structs, associations are loaded only when preloaded, and the result (`{:ok, struct}` / `{:error, changeset}` / list) returns.

**Core building blocks**

| Block | Role |
|---|---|
| `Ecto.Schema` | Defines a struct, table, fields, types, associations |
| `Ecto.Changeset` | Casts params, validates, tracks changes and errors |
| `Ecto.Query` | Composable query DSL compiled to SQL |
| `Ecto.Repo` | Persistence API: get/insert/update/delete/transaction/stream |
| `Ecto.Migration` | Versioned schema changes under `priv/repo/migrations` |
| `Ecto.Adapters.SQL.Sandbox` | Test isolation with ownership for concurrent tests |
| Adapter + driver | `postgrex`, `myxql`, `ecto_sqlite3`, SQL generation |
| Telemetry events | `[:my_app, :repo, :query]` for metrics and logging |

## Key concepts

- **Schemas are data, not objects** — a `%Order{}` struct has no `save/1`; persistence goes through the repo.
- **Changesets are the write path** — every insert/update should pass through a changeset that casts and validates input.
- **Explicit loading** — associations are not lazy; `preload`/`Repo.preload` is required, which prevents accidental N+1s.
- **Composable queries** — functions return `Ecto.Query` structs that can be refined with `where`/`order_by`/`limit` before execution.
- **Constraints are the source of truth** — unique indexes and foreign keys are declared in migrations and mapped to friendly changeset errors.
- **Transactions** — `Repo.transaction/2`, `Repo.transact/2` (3.13), and `Ecto.Multi` group writes atomically on one connection.
- **Migrations are code** — Elixir modules run by `mix ecto.migrate`, versioned in `schema_migrations`.
- **No callbacks** — side effects are explicit in contexts, Phoenix, or Oban jobs rather than schema hooks.
- **Multi-tenancy** — `:prefix` (Postgres schemas), separate repos, or dynamic repos partition data.

## Typical stack and ecosystem

Elixir 1.17+/OTP 27+, Ecto 3.13, `ecto_sql` + Postgrex (most common), MyXQL or ecto_sqlite3 for other databases, Phoenix contexts as the domain boundary, Oban for background jobs that touch the DB, Broadway for batched ingestion, ExMachina/fixtures for test data, `mix ecto.create/migrate/rollback/generate migration`, `Ecto.Adapters.SQL.to_sql` for inspecting generated SQL, LiveDashboard for query metrics, and Telemetry for instrumentation. Ecto is also used standalone in CLI tools, daemons, and Broadway/Nerves backends (SQLite).

## Deployment/runtime model

Ecto runs inside the application's OTP release as part of the supervision tree. Configuration is compile-time defaults in `config/config.exs` plus runtime values (URL, credentials, pool size) in `config/runtime.exs` for releases. Migrations run as a release command (`/app/bin/my_app eval "MyApp.Release.migrate()"`) or via `mix ecto.migrate` in a build/deploy step. The connection pool (DBConnection) is sized per repo with `pool_size`, and each node opens its own pool; read replicas and multi-tenant prefixes are configured per repo or passed per query. In tests, the SQL sandbox wraps each test in a transaction with an owner process so async tests can run concurrently.

## How it compares to siblings

Ecto is not a web framework and does not compete with Phoenix, Nerves, or Broadway; it is the persistence layer those build on. Against ActiveRecord (Rails) and Sequel (Ruby), Ecto is more explicit and functional: schemas are data, changesets separate input validation from persistence, queries are composable ASTs, and there are no callbacks. That removes hidden side effects and N+1 surprises at the cost of more explicit code (contexts, preloads, changesets). Against Prisma/TypeORM it is closer to a query builder + data mapper than a full ORM.

## Dependencies and machine requirements

- **Runtime and toolchain:** Elixir 1.14+ for Ecto 3.13 and ecto_sql 3.13 (mix.exs `~> 1.14`; Ecto 3.12 has the same floor), with a supported Erlang/OTP (OTP 25+ recommended), Mix, Hex, Git.
- **Framework dependencies:** `ecto` pulls `telemetry` and `decimal` (`jason` optional for JSON columns); `ecto_sql` pulls `db_connection` and needs a driver adapter: `postgrex` (PostgreSQL), `myxql` (MySQL), `tds` (SQL Server), or `ecto_sqlite3` (SQLite, via `exqlite`). `ecto_sql` ships no adapter — you choose one per repo.
- **External services:** the database is mandatory. PostgreSQL is the typical and most feature-complete choice (prefixes/multi-tenancy, arrays, JSONB, constraints); MySQL/MariaDB and SQLite are supported with fewer features. No Redis, broker, or HTTP service is involved.
- **Native build prerequisites:** none for pure Ecto; `exqlite` (SQLite) compiles a small C NIF (needs a C compiler/make), while `postgrex`/`myxql` are pure Elixir. The database server must be reachable and client tools available for migrations.
- **Machine requirements (practical, workload-dependent):** the BEAM node running the repo is small (~100–300 MB RSS plus DB connections; default `pool_size` is 10). The database is the main consumer — 2 vCPU / 2–4 GB RAM is a reasonable small PostgreSQL box, with disk sized for data plus WAL. Keep `pool_size` × nodes below Postgres `max_connections`. An 8 GB laptop is comfortable for development.
- **Operating system and architecture:** Elixir/Ecto run on macOS, Linux, and Windows; production is typically a Linux container or `mix release` on amd64/arm64. Migrations run via `mix ecto.migrate` or a release eval; no extra open ports beyond the database and your app.

## Related notes

- `frameworks/elixir/ecto/syntax.md`
- `frameworks/elixir/ecto/strengths-and-weaknesses.md`
- `frameworks/elixir/phoenix/purpose-and-work.md`
- `frameworks/elixir/broadway/purpose-and-work.md`
- `languages/elixir/syntax.md`
- `languages/elixir/strengths-and-weaknesses.md`
