---
title: ASP.NET Core Syntax
type: framework
status: draft
confidence: medium
sources:
  - https://learn.microsoft.com/en-us/aspnet/core/
  - https://learn.microsoft.com/en-us/aspnet/core/fundamentals/middleware/
  - https://learn.microsoft.com/en-us/aspnet/core/release-notes/aspnetcore-10.0
tags: [frameworks, csharp, aspnet-core, syntax]
created: 2026-12-23
updated: 2026-12-23
---

# ASP.NET Core syntax

ASP.NET Core is the cross-platform web stack for .NET: Kestrel, a middleware pipeline, routing, built-in DI, configuration/options, model binding, and two endpoint styles (Minimal APIs and MVC controllers). Modern code targets .NET 8/9/10 and leans on async handlers, `TypedResults`, `ProblemDetails`, and primary constructors.

## Brief history

- **2002–2012** — Web Forms (2002), ASP.NET MVC (2009), Web API (2012) on .NET Framework/IIS; MVC and Web API are separate stacks.
- **2016–2019** — ASP.NET Core 1.0 (MIT, cross-platform): Kestrel, middleware, built-in DI; 2.x adds Razor Pages, SignalR, IIS hosting; 3.0 adds gRPC and `System.Text.Json`.
- **2020–2024** — .NET 5 unifies the name; .NET 6 adds Minimal APIs, `WebApplicationBuilder`, Hot Reload; .NET 7 rate limiting/output caching/route groups; .NET 8 `IExceptionHandler`, `ProblemDetails`, Identity API endpoints; .NET 9 built-in OpenAPI (`AddOpenApi`/`MapOpenApi`) and `MapStaticAssets`.
- **2025–today** — .NET 10 LTS: DataAnnotations validation for Minimal APIs (`AddValidation()`), OpenAPI 3.1; annual November releases, even versions LTS.

## Feature overview

**HTTP and endpoints** — Kestrel (HTTP/1.1–3), Minimal APIs, route groups, endpoint filters, typed results, MVC controllers, Razor Pages; route constraints (`{id:guid}`), binding from route/query/header/body/services, static files via `MapStaticAssets`.
**Plumbing** — built-in DI (singleton/scoped/transient, keyed services), layered configuration + options, middleware, authentication/authorization policies, CORS, rate limiting, output/hybrid caching, health checks, built-in OpenAPI.
**Runtime extras** — `IHttpClientFactory`, `ILogger<T>`/OpenTelemetry, `IHostedService`/`BackgroundService`, SignalR, gRPC, NativeAOT/trimming for reflection-light Minimal API services.

## Outline

Bootstrap + Minimal APIs → controllers → DI/config/options → middleware → EF Core persistence → validation/errors → async/streaming/background → testing → cheat sheet → deliberately missing → pitfalls.

## Bootstrap and Minimal API endpoints

```csharp
var builder = WebApplication.CreateBuilder(args);                   // Program.cs, top-level statements
builder.Services.AddDbContext<AppDb>(o => o.UseNpgsql(builder.Configuration.GetConnectionString("db")));
builder.Services.AddScoped<IOrderService, OrderService>();
builder.Services.AddProblemDetails().AddValidation();   // .NET 10: RFC 7807 errors + DataAnnotations validation
builder.Services.AddOpenApi();                          // .NET 9+: built-in OpenAPI document
var app = builder.Build();
app.UseExceptionHandler(); app.UseAuthentication(); app.UseAuthorization(); app.MapOpenApi();
var api = app.MapGroup("/api/v1");                      // route group: shared prefix, filters, auth metadata
api.MapGet("/orders/{id:guid}", async (Guid id, IOrderService s, CancellationToken ct) =>
    await s.FindAsync(id, ct) is { } o ? TypedResults.Ok(o) : TypedResults.NotFound());
api.MapPost("/orders", async (CreateOrderRequest r, IOrderService s, CancellationToken ct) =>
    TypedResults.Created($"/api/v1/orders/{(await s.CreateAsync(r, ct)).Id}", r)).RequireAuthorization("orders:write");
app.Run();
public partial class Program;   // exposes Program to WebApplicationFactory
```

## Controllers

```csharp
[ApiController, Route("api/v1/[controller]")]
public sealed class OrdersController(IOrderService service) : ControllerBase   // primary constructor
{
    [HttpGet("{id:guid}")] public async Task<ActionResult<OrderResponse>> Get(Guid id, CancellationToken ct)
        => await service.FindAsync(id, ct) is { } o ? Ok(o) : NotFound();
    [HttpPost]
    public async Task<ActionResult<OrderResponse>> Create([FromBody] CreateOrderRequest req, CancellationToken ct)
    {
        var o = await service.CreateAsync(req, ct);
        return CreatedAtAction(nameof(Get), new { id = o.Id }, o);   // 201 + Location header
    }
}
```

## DI, configuration, and options

```csharp
builder.Services.AddSingleton<IClock, SystemClock>();              // app lifetime
builder.Services.AddScoped<IOrderService, OrderService>();        // one per request
builder.Services.AddTransient<IEmailSender, SmtpEmailSender>();   // per resolve
builder.Services.Configure<PaymentOptions>(builder.Configuration.GetSection("Payments"));
public sealed class PaymentOptions { public required string ApiKey { get; init; } public int Retries { get; init; } = 3; }
public sealed class PaymentService(IOptions<PaymentOptions> options) { private readonly PaymentOptions _opts = options.Value; }
// Last wins: appsettings.json -> appsettings.{Env}.json -> user secrets -> env vars -> args
```

## Middleware pipeline

```csharp
app.Use(async (ctx, next) =>
{
    ctx.Response.Headers["X-Request-Id"] = ctx.TraceIdentifier; await next(ctx);   // call the next middleware
    app.Logger.LogInformation("{Method} {Path} -> {Status}", ctx.Request.Method, ctx.Request.Path, ctx.Response.StatusCode);
});
builder.Services.AddRateLimiter(o => o.AddFixedWindowLimiter("api", l => { l.PermitLimit = 100; l.Window = TimeSpan.FromMinutes(1); }));
app.UseRateLimiter();   // endpoints opt in with .RequireRateLimiting("api")
// Order is behavior: exception handler -> HTTPS/CORS -> authN -> authZ -> rate limit -> endpoints
```

## Persistence with EF Core

```csharp
public sealed class AppDb(DbContextOptions<AppDb> options) : DbContext(options)
{
    public DbSet<Order> Orders => Set<Order>();
    protected override void OnModelCreating(ModelBuilder m) => m.Entity<Order>().HasQueryFilter("SoftDelete", o => !o.IsDeleted);
}
public sealed class OrderService(AppDb db) : IOrderService
{
    public Task<Order?> FindAsync(Guid id, CancellationToken ct) => db.Orders.AsNoTracking().FirstOrDefaultAsync(o => o.Id == id, ct);
    public async Task<Order> CreateAsync(CreateOrderRequest r, CancellationToken ct)
    {
        var o = new Order { Id = Guid.NewGuid(), Customer = r.Customer, Total = r.Total };
        db.Orders.Add(o); await db.SaveChangesAsync(ct); return o;      // one unit of work
    }
}
// dotnet ef migrations add InitialCreate && dotnet ef database update
```

## Validation and error handling

```csharp
public sealed record CreateOrderRequest([Required, StringLength(80)] string Customer, [Range(0.01, 1_000_000)] decimal Total);
// .NET 10 AddValidation() returns 400 ValidationProblemDetails with an "errors" map; FluentValidation uses an endpoint filter.
builder.Services.AddExceptionHandler<DomainExceptionHandler>(); app.UseExceptionHandler();
public sealed class DomainExceptionHandler(IProblemDetailsService problemDetails) : IExceptionHandler
{
    public async ValueTask<bool> TryHandleAsync(HttpContext ctx, Exception ex, CancellationToken ct)
    {
        if (ex is not OrderNotFoundException) return false;
        ctx.Response.StatusCode = StatusCodes.Status404NotFound;
        return await problemDetails.TryWriteAsync(new ProblemDetailsContext { HttpContext = ctx,
            ProblemDetails = { Title = "Order not found", Status = 404 } });
    }
}
// Inline: TypedResults.Problem(statusCode: 409, title: "Already shipped") or Results.ValidationProblem(errors).
```

## Async, streaming, and background work

```csharp
g.MapGet("/orders/stream", (AppDb db, CancellationToken ct) =>
    db.Orders.AsNoTracking().OrderBy(o => o.CreatedAt).AsAsyncEnumerable());   // streamed JSON; no full list in memory
await Task.WhenAll(ids.Select(id => FetchAsync(http, id, ct)));             // parallel I/O; never share a DbContext across tasks
public sealed class OutboxWorker(IServiceScopeFactory scopes, Channel<Guid> queue) : BackgroundService
{
    protected override async Task ExecuteAsync(CancellationToken ct)
    {
        await foreach (var id in queue.Reader.ReadAllAsync(ct))
        {
            await using var scope = scopes.CreateAsyncScope();                  // scoped services inside a singleton
            var db = scope.ServiceProvider.GetRequiredService<AppDb>();
            await db.Orders.Where(o => o.Id == id).ExecuteUpdateAsync(s => s.SetProperty(o => o.Synced, true), ct);  // set-based update
        }
    }
}
```

## Testing

```csharp
public sealed class OrdersApiTests(WebApplicationFactory<Program> f) : IClassFixture<WebApplicationFactory<Program>>
{
    [Fact]
    public async Task Get_missing_order_returns_404()
    {
        var client = f.WithWebHostBuilder(b => b.ConfigureServices(s => s.AddScoped<IOrderService, FakeOrderService>())).CreateClient();
        Assert.Equal(HttpStatusCode.NotFound, (await client.GetAsync($"/api/v1/orders/{Guid.NewGuid()}")).StatusCode);
    }
}
// Real DB: Testcontainers Postgres (PostgreSqlBuilder) — one container per collection, migrations applied once.
```

## Unique-syntax / API cheat sheet

| Feature | Syntax | Note |
|---|---|---|
| Minimal API | `app.MapGet("/orders/{id:guid}", handler)` | handler params are bound/DI-resolved automatically |
| Typed result | `TypedResults.Ok(x)` / `TypedResults.Problem(...)` | compile-time response types for OpenAPI |
| Binding source | `[FromBody]`, `[FromQuery]`, `[FromHeader]`, `[FromServices]`, `[AsParameters]` | complex types default to body |
| DI registration | `services.AddScoped<IFoo, Foo>()` | singleton/scoped/transient; keyed `AddKeyedScoped` |
| Middleware | `app.Use(async (ctx, next) => { await next(ctx); })` | runs in registration order |
| Auth policy | `.RequireAuthorization("orders:write")` | attaches policy to endpoint/group |
| ProblemDetails | `AddProblemDetails()` + `IExceptionHandler` | RFC 7807 errors (.NET 8+) |
| Validation / OpenAPI | DataAnnotations + `AddValidation()`; `AddOpenApi()`/`MapOpenApi()` | Minimal APIs (.NET 10) / built in since .NET 9 |
| Background work / test host | `class Worker : BackgroundService` / `WebApplicationFactory<Program>` | `AddHostedService<T>()`; in-memory server with the real pipeline |

## Deliberately missing

- No built-in message broker or durable job scheduler (`BackgroundService` is not a queue); no automatic assembly scanning for services, validators, or handlers (use Scrutor or explicit calls).
- No entity/database layer in the box; EF Core is a separate package.
- No SPA framework or client-side validation mirror for Minimal APIs; no built-in feature flags, multi-tenancy, or audit trail.

## Pitfalls worth internalizing

- **Middleware order is functional** — `UseAuthentication` before `UseAuthorization`, exception handler first, `Map*` last; wrong order silently breaks auth or error shapes.
- **Captive dependencies** — a scoped service injected into a singleton lives for the app; use `IServiceScopeFactory` in background services.
- **`DbContext` is not thread-safe** — never run parallel queries on one context; create a scope per background operation.
- **Sync-over-async** — `.Result`/`.Wait()` can deadlock or starve the thread pool; keep handlers `async Task`.
- **N+1 queries** — lazy loading is opt-in; missing `Include` or projection leaks one query per row.
- **Binding surprises** — multiple complex Minimal API parameters need `[FromServices]`/`[AsParameters]`; the runtime throws at startup otherwise.
- **`UseExceptionHandler()` without `AddProblemDetails()`** — errors fall back to an empty 500; **`public partial class Program`** is required for `WebApplicationFactory<Program>` with top-level statements.
- **Secrets and validation** — user secrets are Development-only; server-side DataAnnotations do not replace client validation.
