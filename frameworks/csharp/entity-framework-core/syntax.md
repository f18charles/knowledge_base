---
title: Entity Framework Core Syntax
type: framework
status: draft
confidence: medium
sources:
  - https://learn.microsoft.com/en-us/ef/core/
  - https://learn.microsoft.com/en-us/ef/core/modeling/
  - https://learn.microsoft.com/en-us/ef/core/what-is-new/ef-core-10.0/whatsnew
tags: [frameworks, csharp, entity-framework-core, syntax]
created: 2026-12-23
updated: 2026-12-23
---

# Entity Framework Core syntax

Entity Framework Core (EF Core) is the main ORM for .NET: a `DbContext` exposes `DbSet<T>` queries over LINQ, tracks changes to entities, and saves them as SQL through a database provider. It is a data-access library, not a web framework — ASP.NET Core, Blazor, workers, and console apps all use the same API. Modern code targets EF Core 9/10 with async queries, compiled queries, set-based `ExecuteUpdate`/`ExecuteDelete`, and named query filters.

## Brief history

- **2008–2013** — EF 1 ships with .NET Framework 3.5 SP1; EF 4 adds POCO + code-first, EF 4.3 adds migrations, EF 5/6 add enums, spatial types, async (EF 6).
- **2016** — EF Core 1.0: a new, lightweight, cross-platform ORM for .NET Core with pluggable providers (SQL Server, SQLite, PostgreSQL via Npgsql).
- **2017–2019** — 2.x adds table splitting, owned types, lazy-loading proxies; 3.0 restricts client-side evaluation and adds Cosmos DB.
- **2020–2022** — 5.0 many-to-many without a join entity, split queries, filtered includes; 6.0 compiled models, temporal tables; 7.0 `ExecuteUpdate`/`ExecuteDelete` and JSON columns.
- **2023–2024** — 8.0 complex types, primitive collections, JSON improvements, compiled-model/AOT progress; 9.0 query and model-building improvements, better AOT/trimming.
- **2025–today** — 10.0 (with .NET 10 LTS): named query filters, `LeftJoin` in LINQ, vector search for SQL Server 2025/Azure SQL, JSON and complex-type improvements.

## Feature overview

- **Model** — conventions, DataAnnotations, fluent API, `IEntityTypeConfiguration<T>`, relationships, owned/complex types, inheritance (TPH/TPT/TPC), value converters, keyless types, shadow properties, query filters, concurrency tokens.
- **Queries** — LINQ translated to SQL, projections, `Include`/`ThenInclude`, `AsNoTracking`, split queries, raw SQL (`FromSql`/`SqlQuery`), `ExecuteUpdate`/`ExecuteDelete`, compiled queries, `ToQueryString()`.
- **Persistence** — change tracker, `SaveChanges`/`SaveChangesAsync`, transactions, optimistic concurrency, interceptors, migrations (`dotnet ef`), `HasData` seeding, `IDbContextFactory`, pooling.
- **Providers** — SQL Server, PostgreSQL (Npgsql), SQLite, MySQL (Pomelo), Oracle, Cosmos DB; each provider owns SQL translation, types, and migrations.

## Outline

Context and model → entity configuration/relationships → migrations and DI → querying → writes/transactions/concurrency → validation/errors → async/concurrency → testing → cheat sheet → deliberately missing → pitfalls.

## Context and model

```csharp
public sealed class AppDb(DbContextOptions<AppDb> options) : DbContext(options)
{
    public DbSet<Order> Orders => Set<Order>();
    public DbSet<Customer> Customers => Set<Customer>();
    protected override void OnModelCreating(ModelBuilder m)
    {
        m.ApplyConfigurationsFromAssembly(typeof(AppDb).Assembly);             // scan IEntityTypeConfiguration<T>
        m.Entity<Order>().HasQueryFilter("SoftDelete", o => !o.IsDeleted);     // EF 10: named filter
        m.Entity<OrderStatus>().HasData(new OrderStatus(1, "Open"), new OrderStatus(2, "Shipped")); // seed
    }
}
```

## Entity configuration and relationships

```csharp
public sealed class OrderConfiguration : IEntityTypeConfiguration<Order>
{
    public void Configure(EntityTypeBuilder<Order> b)
    {
        b.ToTable("orders"); b.HasKey(o => o.Id);
        b.Property(o => o.CustomerName).HasMaxLength(80).IsRequired();
        b.Property(o => o.Total).HasPrecision(18, 2);
        b.Property(o => o.Status).HasConversion<string>().HasMaxLength(20);        // enum stored as text
        b.Property(o => o.Version).IsRowVersion();                                 // optimistic concurrency token
        b.HasOne(o => o.Customer).WithMany(c => c.Orders).HasForeignKey(o => o.CustomerId).OnDelete(DeleteBehavior.Restrict);
        b.HasMany(o => o.Lines).WithOne(l => l.Order).HasForeignKey(l => l.OrderId);
    }
}
```

## Migrations and DI registration

```csharp
builder.Services.AddDbContext<AppDb>(o => o.UseNpgsql(cs));               // per-request scope (API)
builder.Services.AddDbContextFactory<AppDb>(o => o.UseNpgsql(cs));        // singleton-friendly (Blazor, workers, functions)
// dotnet ef migrations add InitialCreate --project src/Orders.Infra --startup-project src/Orders.Api
// dotnet ef migrations script --idempotent -o migrate.sql (review in CI/CD); has-pending-model-changes (EF 8+)
```

For design-time commands, implement `IDesignTimeDbContextFactory<AppDb>` when the startup project cannot supply configuration; never call `Database.Migrate()` from every replica at startup — run migrations as a deploy step or init job.

## Querying

```csharp
var page = await db.Orders.AsNoTracking()                       // read-only: no change tracking, no identity map cost
    .Where(o => o.CustomerName == name && o.Status == OrderStatus.Open)
    .OrderBy(o => o.CreatedAt).Skip(pageIndex * 20).Take(20)
    .Select(o => new OrderSummary(o.Id, o.CustomerName, o.Total, o.Lines.Count))   // projection: only needed columns
    .ToListAsync(ct);
var sql = page.ToQueryString();                                  // inspect the generated SQL
var order = await db.Orders.Include(o => o.Lines).AsSplitQuery() // separate SQL per collection: no cartesian explosion
    .FirstOrDefaultAsync(o => o.Id == id, ct);
var big = await db.Orders.FromSqlInterpolated($"SELECT * FROM orders WHERE total > {min}").AsNoTracking().ToListAsync(ct);
```

## Writes, transactions, and concurrency

```csharp
db.Orders.Add(new Order { Id = Guid.NewGuid(), CustomerName = req.CustomerName, Total = req.Total });
await db.SaveChangesAsync(ct);                                   // inserts tracked entities in one implicit transaction

await using var tx = await db.Database.BeginTransactionAsync(ct); // explicit transaction across SaveChanges calls
await db.Orders.Where(o => o.Status == OrderStatus.Open)
    .ExecuteUpdateAsync(s => s.SetProperty(o => o.Status, OrderStatus.Archived), ct);   // set-based; bypasses tracker
await tx.CommitAsync(ct);
try { await db.SaveChangesAsync(ct); }
catch (DbUpdateConcurrencyException) { return Results.Conflict("Order was modified by someone else"); }
```

`ExecuteUpdate`/`ExecuteDelete` run immediately and do not update tracked entities; `Update(entity)` on a detached graph marks every property modified, so prefer loading and mutating tracked entities.

## Validation and errors

```csharp
// EF Core maps DataAnnotations into schema but does NOT validate them on SaveChanges;
// request validation belongs to the application layer (DataAnnotations/FluentValidation in ASP.NET Core).
try { await db.SaveChangesAsync(ct); }
catch (DbUpdateException ex) when (ex.InnerException is PostgresException { SqlState: "23505" } pg)
{ return Results.Conflict(new { error = "duplicate", constraint = pg.ConstraintName }); }   // unique violation -> 409
catch (DbUpdateException ex) when (ex.InnerException is PostgresException { SqlState: "23503" })
{ return Results.BadRequest(new { error = "referenced row is missing" }); }                 // FK violation -> 400
// A query the provider cannot translate throws InvalidOperationException; check ToQueryString() and simplify the LINQ.
```

Provider error codes differ (SQL Server 2601/2627, SQLite 19); translate them in one error-handling layer instead of scattering provider-specific catches. `FindAsync`/`Find` return `null` for missing rows; `SingleAsync` throws when absent.

## Async and concurrency

```csharp
// One DbContext = one unit of work. Never share a context across parallel tasks.
var tasks = ids.Select(async id =>
{
    await using var scope = scopeFactory.CreateAsyncScope();               // scope per background operation
    var db = scope.ServiceProvider.GetRequiredService<AppDb>();
    return await db.Orders.FindAsync([id], ct);
});
var orders = await Task.WhenAll(tasks);
await foreach (var o in db.Orders.AsNoTracking().AsAsyncEnumerable().WithCancellation(ct)) { /* stream rows */ }
private static readonly Func<AppDb, Guid, CancellationToken, Task<Order?>> GetOrder =   // compiled query
    EF.CompileAsyncQuery((AppDb db, Guid id, CancellationToken ct) => db.Orders.FirstOrDefault(o => o.Id == id));
```

Concurrency control is optimistic: mark a rowversion/`IsConcurrencyToken` column, and on `DbUpdateConcurrencyException` reload the current row, merge or reject, and return `409 Conflict` instead of overwriting another user's change.

## Testing

```csharp
// Integration: real PostgreSQL via Testcontainers, one container per collection, migrations applied once.
public sealed class OrdersRepositoryTests(PostgresFixture pg) : IClassFixture<PostgresFixture>
{
    private AppDb NewDb() => new(new DbContextOptionsBuilder<AppDb>().UseNpgsql(pg.ConnectionString).Options);
    [Fact]
    public async Task Save_then_query_round_trips()
    {
        await using var db = NewDb();
        await db.Database.MigrateAsync();                           // real schema, constraints, converters
        var order = new Order { Id = Guid.NewGuid(), CustomerName = "Ada", Total = 10m };
        db.Orders.Add(order); await db.SaveChangesAsync();
        await using var read = NewDb();
        Assert.Equal("Ada", (await read.Orders.SingleAsync(o => o.Id == order.Id)).CustomerName);
    }
}
```
Use SQLite in-memory (with an open connection) for fast relational tests; avoid `UseInMemoryDatabase` for anything that depends on SQL translation, constraints, or transactions — it enforces none of them.

## Unique-syntax / API cheat sheet

| Feature | Syntax | Note |
|---|---|---|
| Context | `class AppDb : DbContext` + `DbSet<T> Orders => Set<Order>()` | one context type per database/unit of work |
| Relationship | `b.HasOne(o => o.Customer).WithMany(c => c.Orders).HasForeignKey(...)` | also `HasMany`/`WithOne`, owned, complex types |
| Query filter | `HasQueryFilter("SoftDelete", o => !o.IsDeleted)` | named since EF 10; `IgnoreQueryFilters(["SoftDelete"])` |
| Projection | `.Select(o => new OrderSummary(...))` | server-side projection; fewer columns, no tracking |
| Eager load | `.Include(o => o.Lines)` / `.ThenInclude(...)` | `AsSplitQuery()` for multiple collections |
| No tracking | `.AsNoTracking()` | read queries; `AsNoTrackingWithIdentityResolution` for graphs |
| Raw SQL | `FromSqlInterpolated($"... WHERE id = {id}")` | parameterized; never concatenate user input |
| Concurrency | `.IsRowVersion()` / `IsConcurrencyToken()` + `DbUpdateConcurrencyException` | detect lost updates, return 409 |
| Migrations | `dotnet ef migrations add X` / `database update` / `migrations bundle` | review SQL before production |

## Deliberately missing

- No automatic validation of DataAnnotations or business rules on `SaveChanges`; EF maps schema rules, it does not enforce them in the app.
- No lazy loading by default (the `Proxies` package is opt-in), and no built-in second-level cache.
- No multi-tenancy, audit trail, or soft-delete implementation beyond query filters/interceptors you write yourself.
- No migration conflict resolution or schema-diff approval workflow; team branches still collide in migrations.
- No distributed transactions or outbox pattern; use a broker/outbox library with `SaveChanges` in one local transaction.
- `UseInMemoryDatabase` is a testing stub, not a relational database.

## Pitfalls worth internalizing

- **N+1 queries** — lazy-loading proxies or walking navigation properties in a loop fire one query per row; use `Include` or projection, and `AsSplitQuery()` for multiple collections.
- **Tracking surprises** — read queries are tracked by default; `AsNoTracking()` for reads, and remember `ExecuteUpdate`/`ExecuteDelete` leave tracked entities stale.
- **`DbContext` is not thread-safe** — parallel operations on one context throw or corrupt state; use `IDbContextFactory<T>`/scopes.
- **Silent client evaluation is gone for filters** — untranslatable predicates throw `InvalidOperationException`; only top-level projections may evaluate client-side. Check `ToQueryString()`.
- **Graph updates and migrations** — `Update()` marks every property modified and can overwrite concurrent changes; renames/removals in migrations can drop data, so review `migrations script` and never run `Migrate()` from every pod at startup.
- **Types and precision** — use UTC (`DateTimeOffset`/UTC `DateTime`), set `HasPrecision` for decimals and lengths for strings; `HasMaxLength` is not enforced by SQL Server.
- **Global filters and `IgnoreQueryFilters`** — filters apply to included navigations too; before EF 10 ignoring was all-or-nothing (now named).
- **Concurrency tokens are opt-in** — without one, the last `SaveChanges` silently wins.
