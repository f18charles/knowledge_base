---
title: Entity Framework Core Purpose and Work
type: framework
status: draft
confidence: medium
sources:
  - https://learn.microsoft.com/en-us/ef/core/
  - https://learn.microsoft.com/en-us/ef/core/change-tracking/
  - https://learn.microsoft.com/en-us/ef/core/managing-schemas/migrations/
tags: [frameworks, csharp, entity-framework-core, purpose]
created: 2026-12-23
updated: 2026-12-23
---

# Entity Framework Core — purpose and work

## What it is / purpose

EF Core is .NET's object-relational mapper: it maps C# classes to relational tables (or Cosmos DB documents), translates LINQ queries into provider SQL, tracks changes to loaded entities, and persists them in a unit of work. It also owns schema evolution through migrations.

Its purpose is to let application code work with typed domain objects instead of hand-written SQL and row mapping, while still allowing raw SQL, projections, and set-based operations where the ORM abstraction gets in the way. It is **not a web framework**: ASP.NET Core, Blazor, worker services, and console apps all use the same `DbContext` and provider packages.

The alternative for teams is usually Dapper (micro-ORM, hand-written SQL) or plain ADO.NET. EF Core trades SQL control for productivity, change tracking, and migration tooling.

## How it works

### Architecture

- **Model** — the `DbContext` plus entity types, conventions, DataAnnotations, fluent configuration, and `IEntityTypeConfiguration<T>` classes define tables, columns, keys, relationships, converters, query filters, and concurrency tokens. `OnModelCreating` builds this metadata once per context type and caches it.
- **Provider** — the database provider (SQL Server, Npgsql, SQLite, Pomelo MySQL, Oracle, Cosmos) supplies SQL generation, type mapping, migrations services, and provider-specific functions. The same LINQ query can translate differently per provider.
- **Query pipeline** — LINQ expression trees are parsed into a query model, translated to SQL, parameterized, executed through ADO.NET, and materialized into entities, projections, or anonymous/DTO types. Untranslatable server queries fail instead of silently evaluating on the client.
- **Change tracker** — when tracking is on, loaded entities are recorded with their original and current values. `DetectChanges` compares current values, `SaveChanges` orders inserts/updates/deletes by foreign keys, wraps them in a transaction, and executes them through the provider. `SaveChanges` also runs interceptors and concurrency checks.
- **Migrations** — the model is compared to a snapshot of the previous migration (`ModelSnapshot`); the difference becomes a migration class with `Up`/`Down` operations, which are translated to provider-specific DDL and recorded in the `__EFMigrationsHistory` table.

### Typical operation lifecycle

1. Resolve a `DbContext` from DI (scoped per request, or via `IDbContextFactory<T>` in singletons/background work) with a provider and connection string.
2. Build a query with `DbSet<T>` + LINQ; compose filters, ordering, paging, `Include`, or projections.
3. EF translates the query to SQL, executes it asynchronously (if using async operators), and materializes entities or DTOs. With tracking, entities enter the identity map and change tracker.
4. Mutate tracked entities, add new ones, or remove them; call `SaveChangesAsync`.
5. EF detects changes, validates concurrency tokens, starts a transaction if none is open, sends batched commands, and commits. Provider errors surface as `DbUpdateException`/`DbUpdateConcurrencyException`.
6. Dispose the context (end of request/scope). Schema changes are applied separately via `dotnet ef database update`, a migration bundle, or a SQL script.

### Core building blocks

| Block | Role |
|---|---|
| `DbContext` / `DbSet<T>` | Unit-of-work + identity map and query entry points for each table |
| Entity + configuration | POCO classes plus fluent/attribute/`IEntityTypeConfiguration` mapping |
| Provider | SQL dialect, type mapping, execution, migrations |
| Query translation | LINQ → query model → parameterized SQL |
| Change tracker | Tracks loaded entities, detects changes, orders `SaveChanges` |
| Migrations | Versioned schema changes with model snapshot and history table |
| Interceptors + concurrency tokens | Cross-cutting hooks; optimistic concurrency checks |
| `IDbContextFactory<T>` | Creates short-lived contexts in singleton services and background work |

## Key concepts

- **Tracking vs no-tracking** — tracked queries return the same instance for the same key (identity map) and are needed for updates; `AsNoTracking()` is the default choice for reads.
- **Unit of work** — `SaveChanges` applies all pending changes in one transaction; `ExecuteUpdate`/`ExecuteDelete` bypass tracking and run immediately.
- **Projections over `Include`** — select DTOs for read models; use `Include` only when you need the graph, and `AsSplitQuery` when loading several collections.
- **DbContext lifetime** — scoped per HTTP request, per circuit (too long in Blazor Server, hence `IDbContextFactory<T>`), or per background operation via a scope; never shared across threads.
- **Named query filters (EF 10)** — soft delete and multi-tenancy filters can be named and selectively disabled with `IgnoreQueryFilters([...])`.
- **Migrations are code** — review generated migration SQL; renames/removals need care; run them out-of-process; `has-pending-model-changes` catches drift in CI.
- **Raw SQL stays parameterized** — `FromSqlInterpolated`/`FromSql` compose with LINQ; `FromSqlRaw` only with constant/whitelisted SQL.

## Typical stack & ecosystem

- **Databases** — PostgreSQL (Npgsql), SQL Server/Azure SQL (including EF 10 vector search), SQLite (local/tests), MySQL/MariaDB (Pomelo), Oracle; Cosmos DB provider for document workloads.
- **API layer** — ASP.NET Core Minimal APIs/controllers with `DbContext` registered via `AddDbContext`; Blazor Server and workers use `AddDbContextFactory`.
- **Validation** — DataAnnotations or FluentValidation in the application layer, not EF; `ProblemDetails` mapping for `DbUpdateException`/`DbUpdateConcurrencyException`.
- **Migrations/CI** — `dotnet ef migrations add`, `migrations script --idempotent`, `migrations bundle`, `has-pending-model-changes`; `dotnet-ef` tool version matched to the EF Core packages.
- **Testing** — Testcontainers Postgres (preferred), SQLite in-memory with an open connection (fast relational subset), Respawn for database resets; `UseInMemoryDatabase` only for trivial unit tests.
- **Ecosystem** — Dapper side-by-side for hot SQL, `EFCore.BulkExtensions`/`ExecuteUpdate` for bulk writes, `EFCore.NamingConventions` (snake_case), OpenTelemetry instrumentation, Dapper-style interceptors and query tags.
- **Tooling** — `dotnet ef`, Visual Studio/Rider migrations UI, `dotnet ef dbcontext script`/`ToQueryString()`/`LogTo` for SQL inspection.

## Deployment / runtime model

- EF Core runs in-process in any .NET host; there is no server to deploy. The provider and `dotnet-ef` tooling are NuGet packages.
- **Migrations in production** run as a deployment step: a reviewed SQL script (`migrations script --idempotent`) or a self-contained `migrations bundle`, executed by CI/CD or an init container — not by every app instance at startup.
- **Compiled models** (`dotnet ef dbcontext optimize` / `dotnet ef migrations` compiled model support) reduce startup time and are required for NativeAOT/trimmed scenarios; reflection-heavy model building otherwise needs care.
- **Connection pooling** is handled by the ADO.NET provider; `AddDbContextPool` reuses context instances for high-throughput APIs, and `IDbContextFactory` keeps contexts short-lived elsewhere.
- AOT/trimming works best with compiled models and compiled queries; dynamic LINQ, lazy-loading proxies, and some conventions need trimming configuration.

## How it compares to siblings

Against **Dapper**, EF Core wins on change tracking, relationship loading, migrations, and typed LINQ; Dapper wins on explicit SQL, query shape control, and startup/allocation overhead — many teams use both (EF for writes/CRUD, Dapper for read-heavy reports). Against **ServiceStack's OrmLite**, EF Core is the Microsoft-supported, change-tracking ORM with migrations and a much larger provider ecosystem; OrmLite is lighter, SQL-first, and pairs with ServiceStack's message-first services. Against **Hibernate/JPA** or **Eloquent/Doctrine**, EF Core is closest to Hibernate in unit-of-work/identity-map semantics and to Doctrine in migration workflow, with LINQ instead of JPQL/DQL.

## Related notes

- `frameworks/csharp/entity-framework-core/syntax.md` — modelling, queries, migrations, concurrency, and testing syntax.
- `frameworks/csharp/entity-framework-core/strengths-and-weaknesses.md` — strengths, leaks, and fit.
- `frameworks/csharp/aspnet-core/purpose-and-work.md` — the web host that usually owns the `DbContext` scope.
- `frameworks/csharp/servicestack/purpose-and-work.md` — OrmLite as the alternative ORM.
- `languages/csharp/syntax.md` — C# LINQ and async syntax used in queries.
