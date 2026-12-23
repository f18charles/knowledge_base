---
title: ServiceStack Syntax
type: framework
status: draft
confidence: medium
sources:
  - https://docs.servicestack.net/
  - https://docs.servicestack.net/autoquery
  - https://docs.servicestack.net/net-ioc
tags: [frameworks, csharp, servicestack, syntax]
created: 2026-12-23
updated: 2026-12-23
---

# ServiceStack syntax

ServiceStack is a message-first web services framework for .NET: every API is a Request DTO (with an optional Response DTO), routed by attributes on the DTO and implemented by a `Service` class. Around that core it bundles AutoQuery/AutoGen CRUD generation, OrmLite, validation, auth, ServerEvents, MQ, and typed clients. It targets .NET 8/9/10 as v8.x and runs standalone or as ASP.NET Core middleware.

## Brief history

- **2008–2011** — Demis Bellot creates ServiceStack as an open-source (BSD) alternative to WCF; message-first DTO design, OrmLite, and fast text serializers.
- **2012–2016** — v3/v4 add typed clients, ServerEvents, and .NET Core support; licensing moves to AGPL + commercial with free quotas.
- **2017–2022** — v5/v6: .NET Core/.NET 6, modular startup, free license for individuals/OSS, built-in OpenAPI, MQ maturity, Blazor components; **2023–today** — v8 adds AutoQueryGrid/AutoGen CRUD, Locode, Blazor/React/Tailwind tooling and AI features, .NET 8/9/10 support (v8.10, November 2025), commercial with free quotas for individuals and OSS.

## Feature overview

- **Message-first API** — Request DTO + `[Route]`, `IReturn<T>`/`IReturnVoid`, `Service` handlers (`Get`/`Post`/`Any`), auto-generated metadata and serialization (JSON, JSV, CSV, XML, form data).
- **AutoQuery / AutoGen** — `QueryDb<T>` creates query APIs with implicit conventions; `ICreateDb<T>`/`IUpdateDb<T>`/`IPatchDb<T>`/`IDeleteDb<T>` plus `GenerateCrudServices` create full CRUD; AutoQueryGrid/Locode generate admin UIs.
- **OrmLite + platform** — attribute-mapped POCOs with typed async select/insert/update/delete and raw SQL; `ValidationFeature`, `AuthFeature` (credentials/JWT/OAuth), `[Authenticate]`/`[RequiredRole]`/`[RequiredPermission]`, ServerEvents (SSE), MQ (Redis/RabbitMQ/in-memory), caching, OpenAPI; `JsonApiClient`/`IServiceClient` typed clients and generated TypeScript/JS/Dart clients.

## Outline

Bootstrap/AppHost → Request DTOs and services → AutoQuery/AutoGen → DI/config → filters/auth → OrmLite → validation/errors → async → testing → cheat sheet → deliberately missing → pitfalls.

## Bootstrap and AppHost

```csharp
var builder = WebApplication.CreateBuilder(args);
builder.Services.AddOrmLite(o => o.UseSqlite(builder.Configuration.GetConnectionString("db")));
builder.Services.AddServiceStack(typeof(OrdersServices).Assembly, o =>
{
    o.AddPlugin(new AutoQueryFeature { MaxLimit = 100 });
    o.AddPlugin(new ValidationFeature());
});
var app = builder.Build();
app.UseServiceStack(new AppHost()); app.Run();
public class AppHost() : AppHostBase("Orders", typeof(OrdersServices).Assembly);   // IHostingStartup for extra IOC config
```

## Request DTOs and services

```csharp
[Route("/orders", "GET")]   public class GetOrders : QueryDb<Order> { }          // AutoQuery list API
[Route("/orders/{Id}")]    public class GetOrder : IReturn<Order> { public int Id { get; set; } }
[Route("/orders", "POST")] public class CreateOrder : IReturn<Order>
{
    [ValidateNotEmpty] public string CustomerName { get; set; } = "";
    [ValidateGreaterThan(0)] public decimal Total { get; set; }
}
public class OrdersServices : Service
{
    public async Task<object> Get(GetOrder r) =>
        await Db.SingleByIdAsync<Order>(r.Id) ?? throw HttpError.NotFound($"Order {r.Id} not found");
    public async Task<object> Post(CreateOrder r)
    {
        var o = new Order { CustomerName = r.CustomerName, Total = r.Total };
        o.Id = (int)await Db.InsertAsync(o, selectIdentity: true);
        return o;
    }
}
```

The route lives on the DTO, not the service, so the same contract is used for HTTP, MQ, and typed clients. `IReturn<T>` gives clients a typed result; throwing `HttpError` maps to the matching status code.

## AutoQuery and AutoGen CRUD

```csharp
[Route("/orders")] public class QueryOrders : QueryDb<Order>
{
    public string? CustomerNameContains { get; set; }   // implicit convention -> LIKE
    public int? TotalGreaterThan { get; set; }          // -> total > @p
}
public class CreateOrderDb : ICreateDb<Order>, IReturn<IdResponse> { public string CustomerName { get; set; } = ""; }
// AutoQueryFeature { GenerateCrudServices = new GenerateCrudServices { DbFactory = ormLite.DbFactory } }
// emits Query/Create/Update/Patch/Delete/Save services per table (AutoGen).
```

## DI and configuration

```csharp
builder.Services.AddSingleton<IClock, SystemClock>();          // before Build()
builder.Services.AddServiceStack(typeof(OrdersServices).Assembly);
public class OrdersServices(IClock clock) : Service { /* constructor injection */ }
// App settings: ServiceStack IAppSettings or ASP.NET Core IConfiguration.
```

## Filters, middleware, and auth

```csharp
[Authenticate]                   // requires a session
[RequiredRole("Admin")]          // role after authentication
[CacheResponse(Duration = 60)]   // cache GET responses
public class AdminServices : Service { public object Any(PurgeOrders r) => new PurgeOrdersResponse(); }

// Auth is a plugin:
builder.Services.AddPlugin(new AuthFeature(() => new AuthUserSession(),
    [new CredentialsAuthProvider(), new JwtAuthProviderReader(key)]));
// Cross-cutting filters: implement IRequestFilter/IContentTypeFilterAsync or an IPlugin.
```

## Persistence with OrmLite

```csharp
public class Order
{
    [AutoIncrement] public int Id { get; set; }
    [Index] public string CustomerName { get; set; } = "";
    [DecimalLength(18, 2)] public decimal Total { get; set; }
}
await using var db = await dbFactory.OpenDbConnectionAsync();
db.CreateTableIfNotExists<Order>();                          // prod: migration scripts, not startup DDL
var open = await db.SelectAsync<Order>(o => o.Total > 100);
await db.UpdateAsync(new Order { Id = 1, CustomerName = "Ada", Total = 20 });
await db.DeleteByIdAsync<Order>(1);
var rows = await db.SqlListAsync<Order>("SELECT * FROM Order WHERE Total > @t", new { t = 100 });
```

OrmLite is a typed SQL/micro-ORM, not a change-tracking ORM: you call explicit insert/update/delete methods, and `Select` returns fresh entities. `Service.Db` opens a connection from the registered `IDbConnectionFactory`.

## Validation and errors

```csharp
// Attributes on the DTO validate request shape; FluentValidation validators auto-wire with ValidationFeature.
public class CreateOrderValidator : AbstractValidator<CreateOrder>
{
    public CreateOrderValidator() => RuleFor(x => x.CustomerName).NotEmpty().MaximumLength(80);
}
public async Task<object> Post(CreateOrder r)
{
    if (r.Total > 1_000_000) throw HttpError.BadRequest("Total exceeds the limit");
    var n = await Db.ScalarAsync<int>("SELECT COUNT(*) FROM Order WHERE CustomerName = @n", new { n = r.CustomerName });
    if (n > 0) throw HttpError.Conflict("Order already exists");
    return r;
}
// Errors: { responseStatus: { errorCode, message, errors: [{ fieldName, errorCode, message }] } } with 400/404/409.
```

## Async and concurrency

```csharp
public async Task<object> Get(StreamOrders r) =>
    new StreamOrdersResponse { Results = await Db.SelectAsync<Order>(o => o.Total > 100) };
// Sync and async twins (Insert/InsertAsync, Select/SelectAsync); resolve a fresh connection per parallel task:
var tasks = ids.Select(async id => { await using var db = await dbFactory.OpenDbConnectionAsync();
    return await db.SingleByIdAsync<Order>(id); });
var orders = await Task.WhenAll(tasks);
// ServerEvents push updates over SSE; MQ handlers process the same DTOs off the request thread.
```

## Testing

```csharp
var host = new BasicAppHost(typeof(OrdersServices).Assembly)      // in-process ServiceStackHost
{
    ConfigureAppHost = h => h.Plugins.Add(new ValidationFeature()),
    ConfigureContainer = c => c.Register<IClock>(new FixedClock()),
}.Init();
var svc = host.Container.Resolve<OrdersServices>();
Assert.ThrowsAsync<HttpError>(() => svc.Get(new GetOrder { Id = 42 }));   // NUnit test: 404 for missing order
host.Dispose();
var client = new JsonApiClient("http://localhost:5000");                  // or end-to-end against a running host
var order = await client.GetAsync(new GetOrder { Id = 1 });
```

## Unique-syntax / API cheat sheet

| Feature | Syntax | Note |
|---|---|---|
| Request DTO | `[Route("/orders/{Id}")] class GetOrder : IReturn<Order>` | route lives on the DTO; one contract per message |
| Service handler | `public async Task<object> Get(GetOrder request)` | verb-named methods (`Get`/`Post`/`Put`/`Patch`/`Delete`/`Any`) |
| AutoQuery / AutoGen | `class QueryOrders : QueryDb<Order> { }`; `ICreateDb<Order>`, `IUpdateDb<Order>`, `IPatchDb<Order>`, `IDeleteDb<Order>` | query DTO alone creates the API; CRUD via `GenerateCrudServices` |
| Validation / errors | `[ValidateNotEmpty]`, FluentValidation `AbstractValidator<T>`; `throw HttpError.BadRequest(...)` | `ValidationFeature`; errors become `ResponseStatus` JSON (400/404/409) |
| Auth | `[Authenticate]`, `[RequiredRole]`, `[RequiredPermission]` | `AuthFeature` + providers (credentials, JWT, OAuth) |
| OrmLite | `Db.SelectAsync`, `InsertAsync`, `SingleByIdAsync`, `UpdateAsync`, `DeleteByIdAsync`; `[AutoIncrement]`, `[Index]`, `[DecimalLength]` | explicit SQL-like micro-ORM with async twins; attributes map POCOs |
| Typed client | `new JsonApiClient(baseUrl).GetAsync(new GetOrder { Id = 1 })` | same DTOs as server; codegen for TS/JS |

## Deliberately missing

- No open-source BSD license: commercial use beyond free quotas requires a paid license (AGPL/FLOSS exception or commercial).
- No change-tracking ORM or LINQ-to-SQL provider; OrmLite is explicit SQL-like, and EF Core is not bundled.
- No MVC/Razor Pages controller stack; UI options are Razor/Blazor/React components; no built-in distributed transaction/outbox (MQ and ServerEvents are in-process/broker integrations).

## Pitfalls worth internalizing

- **DTOs are the contract** — changing a Request DTO property changes the public API and generated clients; version by adding DTOs, not repurposing them.
- **Free quota licensing is enforced in production** — plan licensing before launch; the app must carry a valid license key beyond quota limits.
- **Two IOC styles** — v8 can use ASP.NET Core IOC (`AddServiceStack` before `Build()`) or Funq; mixing registrations between `AppHost.Configure()` and `IServiceCollection` is the most common setup bug.
- **OrmLite is not EF Core** — no change tracker, no lazy loading, no LINQ provider; `UpdateAsync` updates the whole row unless you use `UpdateOnlyAsync`/partial updates.
- **Validation needs the plugin** — `[Validate*]` attributes and FluentValidation validators do nothing unless `ValidationFeature` is registered.
- **`HttpError` vs exceptions and route duplication** — unhandled exceptions return a `ResponseStatus` with the exception type (throw `HttpError` to avoid leaking internals); the same path on two DTOs causes ambiguous-route startup failures, and older v4/v5 samples do not map cleanly to v8.
