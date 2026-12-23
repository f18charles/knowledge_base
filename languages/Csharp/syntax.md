---
title: C# Syntax
type: language
status: draft
confidence: medium
sources:
  - https://learn.microsoft.com/en-us/dotnet/csharp/language-reference/
  - https://learn.microsoft.com/en-us/dotnet/csharp/whats-new/
  - https://learn.microsoft.com/en-us/dotnet/csharp/fundamentals/types/records
tags: [languages, csharp, syntax]
created: 2026-12-23
updated: 2026-12-23
---

# C# syntax

C# is a statically typed, object-oriented, multi-paradigm language on the .NET runtime (CLR, garbage-collected, JIT/AOT). It has evolved aggressively: modern C# (10–14) is very different from C# 5 — records, pattern matching, nullable reference types, primary constructors, collection expressions, and `async`/`await` are now everyday syntax.

## Brief history

- **2000–2002** — Anders Hejlsberg designs C# at Microsoft as part of .NET; C# 1.0 ships with .NET Framework 1.0 (2002): classes, structs, interfaces, delegates, `using`, `foreach`.
- **2005** — C# 2 generic types (reified generics on the CLR), nullable value types, iterators (`yield`), anonymous methods.
- **2007–2010** — C# 3 LINQ, lambdas, extension methods, `var`, auto-properties, object initializers. C# 4 dynamic, covariance/contravariance, optional/named parameters.
- **2012** — C# 5 `async`/`await` — the feature that defined modern C# backend code.
- **2014–2019** — Roslyn compiler as a service; C# 6 string interpolation, nameof; C# 7 tuples, pattern matching, out vars; C# 8 nullable reference types, switch expressions, async streams, ranges.
- **2020–2022** — C# 9 records, init-only, top-level statements; C# 10 file-scoped namespaces, global usings, record structs; C# 11 raw string literals, required members, generic math.
- **2023–2025** — C# 12 primary constructors, collection expressions, inline arrays; C# 13 `params` collections, `ref` improvements; C# 14 extension members/`field` keyword; .NET 8/9/10 LTS annual cadence.
- **Today** — annual November releases; .NET is cross-platform and open-source (MIT); ASP.NET Core, EF Core, and Minimal APIs are the modern backend default.

## Feature overview

What C# hands you, grouped. Each item is shown syntactically in the sections below.

**Types and data**
- Classes, structs, records (`record class`/`record struct`), interfaces, enums, delegates
- Generics reified at runtime; constraints (`where T : class, new()`)
- Nullable reference types (`string?` vs `string`) with compiler flow analysis
- `var` inference, tuples, `ValueTuple`; `Span<T>`/`Memory<T>` for zero-copy slices
- Properties, indexers, events, `init`-only setters, `required` members

**Functional style**
- Lambdas `x => x * 2`, method groups, local functions
- LINQ: `Where`/`Select`/`GroupBy`/`Join`/`OrderBy`, query syntax, deferred execution
- Pattern matching: `is` patterns, property patterns, switch expressions, relational/list patterns
- Extension methods — add methods to existing types without inheritance

**Async and concurrency**
- `async`/`await` over `Task`/`ValueTask`, `CancellationToken`, `IAsyncEnumerable<T>`
- `Parallel.ForEachAsync`, `Channel<T>`, `System.Threading.Channels`
- `lock`, `Monitor`, `SemaphoreSlim`, `Interlocked`, `ConcurrentDictionary`, `ImmutableCollections`

**Tooling and platform**
- `dotnet` CLI, MSBuild, NuGet; Visual Studio / Rider / VS Code
- ASP.NET Core: minimal APIs, controllers, DI, middleware, SignalR, gRPC
- EF Core ORM, NativeAOT, `System.Text.Json`, source generators

**Deliberately missing**
- No multiple inheritance of implementation (interfaces only, with default interface methods).
- No checked exceptions; exceptions are unchecked at compile time.
- No destructive moves/ownership (GC only); no `defer` (but `using`).

## Outline

- Namespaces and projects
- Variables, types, records
- Properties and classes
- Pattern matching
- LINQ and lambdas
- Async and concurrency
- ASP.NET Core shape
- Unique-syntax cheat sheet
- Pitfalls

## Namespaces and projects

```csharp
// file-scoped namespace + global usings (C# 10+) keep boilerplate low
namespace Shop.Orders;

using static System.Math;

public class Program
{
    public static async Task Main()
    {
        Console.WriteLine($"pi ≈ {PI:F2}");
        await Task.Delay(1);
    }
}
```

## Variables, types, records

```csharp
int x = 5;                       // value type
var name = "Ada";                // inferred string (reference type)
string? maybe = null;            // nullable reference type: compiler warns when dereferenced
int? count = null;               // Nullable<int> for value types

var point = (X: 1, Y: 2);        // tuple
var (a, b) = point;              // deconstruct

const double Tax = 0.2;
readonly string id = Guid.NewGuid().ToString();

record Point(int X, int Y);      // positional record: ctor, properties, equality, ToString
record struct Money(decimal Amount, string Currency); // value-type record
class Order
{
    public required string Id { get; init; }      // required + init-only
    public string? Note { get; set; } = null;     // nullable reference
}

// collection expressions (C# 12)
int[] numbers = [1, 2, 3];
List<string> tags = ["a", "b"];
```

## Properties and classes

```csharp
public class Account(string owner)               // primary constructor (C# 12)
{
    private decimal balance;                     // field
    public string Owner { get; } = owner;        // get-only property
    public decimal Balance => balance;           // expression-bodied property

    public void Deposit(decimal amount) => balance += amount;

    public event Action<decimal>? Deposited;     // events for observers
}

public interface IRepository<T> where T : class
{
    Task<T?> FindAsync(Guid id, CancellationToken ct = default);
    Task AddAsync(T entity, CancellationToken ct = default);
}

// default interface methods, static abstract members, and extension methods
public static class StringExtensions
{
    public static bool IsBlank(this string s) => string.IsNullOrWhiteSpace(s);
}
"  ".IsBlank(); // true
```

## Pattern matching

```csharp
static double Area(Shape s) => s switch       // switch expression (C# 8+)
{
    Circle { Radius: var r } => Math.PI * r * r,        // property pattern
    Rectangle { Width: var w, Height: var h } => w * h,
    Triangle { Sides: [var a, var b, var c] } => (a + b + c) / 2, // list pattern (C# 11)
    null => 0,
    _ => throw new ArgumentException("unknown shape"),
};

object? value = "hello";
if (value is string { Length: > 3 } text)      // type + property pattern with binding
    Console.WriteLine(text);

if (value is not null and not int) { }          // relational/logical patterns (&&, ||, not)
```

## LINQ and lambdas

```csharp
List<Order> orders = GetOrders();

var top = orders
    .Where(o => o.Total > 100)                   // lambda, deferred execution
    .OrderByDescending(o => o.Total)
    .Select(o => new { o.Id, o.Customer })
    .Take(10)
    .ToList();                                   // materialize once

var grouped = orders.GroupBy(o => o.Customer)
                    .ToDictionary(g => g.Key, g => g.Sum(o => o.Total));

// query syntax compiles to the same calls
var cheap = from o in orders
            where o.Total < 50
            select o.Id;

// local function + closure
int CountBig(IEnumerable<Order> xs) => xs.Count(o => o.Total > 1000);
```

## Async and concurrency

```csharp
public async Task<string> FetchAsync(HttpClient http, string url, CancellationToken ct)
{
    using var res = await http.GetAsync(url, ct);   // using: Dispose at scope end
    res.EnsureSuccessStatusCode();
    return await res.Content.ReadAsStringAsync(ct);
}

var tasks = orders.Select(o => ProcessAsync(o, ct));
var results = await Task.WhenAll(tasks);             // parallel I/O, all complete or throw

await foreach (var item in StreamAsync(ct))          // IAsyncEnumerable (C# 8+)
    Console.WriteLine(item);

async IAsyncEnumerable<int> StreamAsync([EnumeratorCancellation] CancellationToken ct = default)
{
    for (var i = 0; i < 3; i++) { await Task.Delay(10, ct); yield return i; }
}

// shared mutable state: locks and channels
private readonly object gate = new();
lock (gate) { balance += 1; }                        // Monitor-based mutual exclusion

var channel = Channel.CreateBounded<int>(64);
await channel.Writer.WriteAsync(42);
var v = await channel.Reader.ReadAsync();
```

## ASP.NET Core shape

```csharp
var builder = WebApplication.CreateBuilder(args);
builder.Services.AddDbContext<AppDb>(o => o.UseNpgsql(builder.Configuration.GetConnectionString("db")));
builder.Services.AddScoped<IOrderService, OrderService>();

var app = builder.Build();

app.MapGet("/api/orders/{id:guid}", async (Guid id, IOrderService svc, CancellationToken ct) =>
    await svc.FindAsync(id, ct) is { } order ? Results.Ok(order) : Results.NotFound());

app.Run();
```

## Unique-syntax cheat sheet

| Feature | Syntax | Note |
|---|---|---|
| Nullable reference | `string? name` | compiler flow analysis, not runtime |
| Record | `record Point(int X, int Y)` | value equality + generated members |
| Primary constructor | `class Svc(ILogger log)` | C# 12, captures params |
| Switch expression | `x switch { 1 => "a", _ => "b" }` | exhaustive-ish, expression-valued |
| Pattern | `is { Length: > 3 } s` | property, type, list, relational |
| `using` declaration | `using var f = Open();` | disposes at end of scope |
| `yield return` | iterator / `IEnumerable<T>` | lazy sequences |
| `async`/`await` | `await Task.Delay(1)` | compiler-built state machine |
| `IAsyncEnumerable` | `await foreach (var x in xs)` | async streams |
| `init` / `required` | `public string Id { get; init; }` | immutability + required init |
| Collection expression | `int[] a = [1, 2];` | C# 12 |
| Extension method | `this string s => ...` | first param `this` |
| `nameof(x)` | `nameof(order)` | compile-time name string |
| `??` / `?.` | `x ?? y`, `a?.B` | null-coalescing / conditional access |
| Raw string | `"""multi-line"""` | C# 11, no escaping |
| `Span<T>` | `text.AsSpan(0, 5)` | allocation-free slice |

## Things C# does NOT have

- No checked exceptions; exceptions are unchecked at compile time.
- No multiple inheritance of classes (default interface methods exist, but no instance fields on interfaces).
- No true ownership/move semantics; GC manages memory (though `IDisposable`/`using` handle unmanaged resources).
- Operator overloading does exist (`operator +`), unlike Java; optional parameters with defaults exist (but no named-argument-only syntax like Python's keyword args).
- No `defer`; `using`/`try`/`finally` cover cleanup.
- No stable struct layout guarantees by default (`StructLayout(LayoutKind.Sequential)` for interop).
- No dynamic dispatch surprise from `var` — it's still static typing.
- No default `async` runtime without `Task`/runtime (there is no green-thread-per-request model like Go's goroutines; use `Task` or await `Parallel`/channels).

## Pitfalls worth internalizing

- **`async void` is fire-and-forget** — use `async Task`; `async void` exceptions crash or vanish.
- **Don't block on async** — `.Result`/`.Wait()` can deadlock (classic ASP.NET sync-over-async).
- **`Task` vs `ValueTask`** — don't await a `ValueTask` twice; use `Task` in public APIs unless allocation profiling justifies it.
- **LINQ is deferred** — a query executes when enumerated; materialize with `ToList` before disposing the `DbContext`.
- **EF Core change tracking** — entities outside the context throw on lazy loads; use `AsNoTracking()` for reads.
- **Nullable reference warnings are not runtime guards** — `!` only silences the compiler; validate at boundaries.
- **`string` vs `StringBuilder`** — strings are immutable; concatenation in loops allocates.
- **Struct copies** — large structs are copied by value; use `in`/`ref`/`readonly struct`.
- **DI lifetimes** — singleton holding a scoped service causes captured-dependency bugs (use `IServiceScopeFactory`).
- **Culture-sensitive parsing** — `double.Parse` uses current culture; use `InvariantCulture` for data formats.
