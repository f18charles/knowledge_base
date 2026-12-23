---
title: ASP.NET Core Purpose and Work
type: framework
status: draft
confidence: medium
sources:
  - https://learn.microsoft.com/en-us/aspnet/core/
  - https://learn.microsoft.com/en-us/aspnet/core/fundamentals/
  - https://learn.microsoft.com/en-us/aspnet/core/fundamentals/dependency-injection
tags: [frameworks, csharp, aspnet-core, purpose]
created: 2026-12-23
updated: 2026-12-23
---

# ASP.NET Core — purpose and work

## What it is / purpose

ASP.NET Core is the web application framework for .NET: it hosts HTTP endpoints on Kestrel, routes requests through a middleware pipeline, resolves handler dependencies from a built-in container, binds and validates input, and serializes responses. It covers APIs (Minimal APIs, controllers), server-rendered pages (Razor Pages, MVC views), real-time (SignalR), and RPC (gRPC) on one runtime.

It exists to give .NET a modern, cross-platform, open-source web stack — replacing the IIS-bound `System.Web` era — without forcing an external DI container, router, or config system. EF Core, Blazor, and Identity plug into the same host rather than living beside it.

## How it works

### Architecture

- **Host** — `WebApplicationBuilder` builds configuration, logging, and the service container; `WebApplication` is the host plus the middleware pipeline. The same `IHost` model runs console workers and tests.
- **Server** — Kestrel listens on sockets and produces `HttpContext` (request, response, user, `RequestServices`). IIS and reverse proxies sit in front via the ASP.NET Core Module or forwarding headers.
- **Middleware** — an ordered chain of `RequestDelegate`s (`app.Use(...)`). Each can short-circuit or call `next(ctx)`. Routing, authentication, CORS, rate limiting, and static files are middleware.
- **Endpoints** — routing matches a request to an endpoint (Minimal API delegate or MVC action) plus its metadata (auth, filters, rate limits, OpenAPI). MVC adds controllers, model binding, filters, and formatters on top of the same routing layer.
- **DI container** — built-in `IServiceProvider`; controllers, endpoint handlers, middleware constructors, and `IHostedService`s are resolved from it. `RequestServices` is a per-request scope.
- **Configuration + options** — layered providers collapse into `IConfiguration`; the options pattern binds sections to typed classes with validation and reload support.
- **Persistence boundary** — EF Core (or Dapper/another ORM) registers as scoped services and is not part of the core pipeline.

### Request lifecycle

1. Kestrel accepts the connection and creates an `HttpContext` with a fresh DI scope.
2. Middleware runs in registration order: exception handler → HTTPS/CORS → authentication → authorization → rate limiting → routing.
3. Routing selects an endpoint using the URL, HTTP method, and constraints.
4. Endpoint filters or MVC filters run before the handler; model binding fills parameters from route, query, headers, body, form, or services.
5. The handler executes — typically async, with a `CancellationToken` that fires on client disconnect.
6. Validation and exception handling run (DataAnnotations in .NET 10, FluentValidation filters, or `IExceptionHandler` → `ProblemDetails`).
7. The result is executed: `TypedResults`/`IActionResult` sets status, headers, and the formatted body (`System.Text.Json` by default, or the negotiated formatter).
8. Response middleware unwinds in reverse order, then the scope is disposed. Status-code pages and logging run last.

### Core building blocks

| Block | Role in the pipeline |
|---|---|
| `WebApplication` / `WebApplicationBuilder` | Composition root for services, config, logging, and middleware |
| Kestrel | HTTP server that owns sockets and connection handling |
| Middleware (`app.Use*`) | Ordered request/response interception and short-circuiting |
| Routing (`Map*`, `UseRouting`) | URL/method matching to endpoints and route constraints |
| Minimal APIs | Delegate endpoints with parameter binding and typed results |
| MVC controllers / Razor Pages | Class-based endpoints with model binding, filters, views |
| DI container | Service lifetimes, options, and per-request scopes |
| `ILogger<T>` / OpenTelemetry | Structured logging, metrics, traces |
| Auth middleware + policies | Authenticate schemes, authorize endpoints with policies/roles |
| `IExceptionHandler` + `ProblemDetails` | Consistent RFC 7807 error responses |
| Hosted services | Background workers sharing the same host and DI scope factory |

## Key concepts

- **Minimal APIs vs controllers** — Minimal APIs are delegate-based and fast to read; controllers add filters, model state, conventions, and `CreatedAtAction`-style helpers for larger domains. Both use the same routing and DI.
- **Middleware is code, order is design** — every request passes each middleware in registration order; placing auth after authorization or exception handling after endpoints is a common bug.
- **Lifetimes** — singleton (app), scoped (request), transient (per resolve). Background services are singletons, so they must create scopes to touch `DbContext`.
- **Options pattern** — `IOptions<T>` is singleton and static; `IOptionsSnapshot<T>`/`IOptionsMonitor<T>` support reload/request-scoped values.
- **Endpoint metadata** — `.RequireAuthorization()`, `.RequireRateLimiting()`, `.WithTags()`, `.WithOpenApi()` attach behavior that filters and OpenAPI read.
- **Configuration layering** — JSON → environment-specific JSON → user secrets → env vars → command line, last wins.
- **Hosting model** — in-process Kestrel behind a reverse proxy is the cloud-native default; IIS hosting uses the ASP.NET Core Module.

## Typical stack & ecosystem

- **Data** — EF Core (SQL Server, PostgreSQL via Npgsql, SQLite, MySQL), Dapper, Marten; migrations with `dotnet ef`.
- **Auth** — ASP.NET Core Identity, JWT Bearer, Microsoft Entra ID/OpenID Connect, Duende IdentityServer; policies and claims-based authorization.
- **Docs** — Built-in OpenAPI (.NET 9+) plus Scalar, Swagger UI, or NSwag; Source generators for AOT-friendly JSON.
- **Resilience** — `Microsoft.Extensions.Http.Resilience` (Polly), rate limiting, output caching, hybrid cache, health checks.
- **Messaging** — MassTransit, NServiceBus, RabbitMQ/Kafka clients, `System.Threading.Channels` for in-process work.
- **Real-time/RPC** — SignalR, gRPC, `System.Text.Json` JSON or MessagePack/protobuf.
- **Observability** — `ILogger`, Azure Monitor/Application Insights, OpenTelemetry, Serilog, health checks.
- **Testing** — xUnit/NUnit/MSTest, `WebApplicationFactory`, Testcontainers, WireMock.Net, Verify.

## Deployment / runtime model

- Build with `dotnet publish -c Release`; deploy a framework-dependent DLL or a self-contained/`PublishAot` binary (AOT is best for trimmed Minimal API apps; EF Core and reflection-heavy libraries need care).
- Run on Kestrel directly (Linux container, systemd, Azure App Service, AWS ECS) behind a load balancer or ingress.
- LTS releases (.NET 8, .NET 10) are supported for three years; STS releases for 18 months. Containers typically use `mcr.microsoft.com/dotnet/aspnet` runtime images with a chiselled/distroless variant available.
- Rear proxies terminate TLS and forward headers (`UseForwardedHeaders`); health probes map to `MapHealthChecks("/health")` and `/health/ready`.
- Migrations run out-of-process (CI step, init container, or `dotnet ef database update`) rather than on app startup in production.

## How it compares to siblings

Against **ServiceStack**, ASP.NET Core is the open-source, Microsoft-maintained general platform: you compose auth, validation, ORM, and serialization yourself, and Minimal APIs/controllers are familiar to the widest .NET hiring pool. ServiceStack is a message-first, licensed all-in-one that wins on built-in typed services, AutoQuery, and OrmLite but ties you to its conventions and license. Against PHP's Laravel/Symfony, ASP.NET Core is closer to Symfony in explicitness and DI-first design, but it ships in one coherent framework with no Composer/PSR assembly step. Against Blazor, ASP.NET Core is the host and backbone; Blazor is the optional interactive UI layer on top.

## Dependencies and machine requirements

- **Runtime/toolchain** — .NET SDK 8.0, 9.0, or 10.0 (LTS: 8 and 10; 9 is STS) with the `dotnet` CLI and MSBuild; target `net8.0`/`net9.0`/`net10.0`. Visual Studio 2022/2026, JetBrains Rider, or VS Code (C# Dev Kit) are optional editors; `dotnet watch` ships with the SDK.
- **Framework packages** — `Microsoft.AspNetCore.App` shared framework (Kestrel, DI, config, logging, routing, auth) comes with the SDK/runtime. Add NuGet packages only for extras: `Microsoft.AspNetCore.OpenApi` for the .NET 9/10 `AddOpenApi`, an EF Core provider (`Npgsql.EntityFrameworkCore.PostgreSQL`, `Microsoft.EntityFrameworkCore.SqlServer`/`.Sqlite`), `Microsoft.Extensions.Http.Resilience`, and test packages (`Microsoft.AspNetCore.Mvc.Testing`, xUnit/NUnit, Testcontainers).
- **External services** — none for a hello-world API. Typical production: SQL Server 2019+/Azure SQL, PostgreSQL 13+, or SQLite; Redis/Azure Cache optional for distributed cache, data-protection keys, or SignalR backplanes; RabbitMQ/Kafka/Azure Service Bus only if you add MassTransit/NServiceBus; a reverse proxy/ingress for TLS.
- **Dev machine (guidance, workload-dependent)** — 8 GB RAM minimum, 16 GB recommended with an IDE and local databases/containers; 4+ GB free disk for the SDK (~1–2 GB), NuGet cache, and repo; medium solution builds use 2–4 GB+ RAM.
- **Production sizing (guidance)** — a small Kestrel service typically runs in 256–512 MB RAM (process RSS roughly 50–150 MB before load), 0.5–1 vCPU; runtime container images are ~110–220 MB and published apps 20–100 MB. Scale horizontally and leave GC headroom.
- **OS/architecture** — Windows 10/11, macOS 12+ (x64/ARM64), Linux (glibc; Alpine/musl works with caveats); x64/ARM64. Host on Kestrel directly (systemd/container), IIS via the ASP.NET Core Module, or Nginx/Apache/Caddy as a reverse proxy; Docker, Azure App Service, and Container Apps are common.
- **Linux/build prerequisites** — install ICU (`libicu`) unless using `InvariantGlobalization`; OpenSSL/zlib for HTTPS and NativeAOT. NativeAOT needs a C/C++ toolchain (clang, zlib headers) and is viable only for trimming-safe apps: EF Core, validation libraries, and reflection-heavy DI need compiled models/source generation or must stay JIT.

## Related notes

- `frameworks/csharp/aspnet-core/syntax.md` — endpoints, middleware, DI, validation, and testing idioms.
- `frameworks/csharp/aspnet-core/strengths-and-weaknesses.md` — when the platform fits and what hurts.
- `frameworks/csharp/entity-framework-core/purpose-and-work.md` — the default data access layer.
- `frameworks/csharp/servicestack/purpose-and-work.md` — the licensed message-first alternative.
- `languages/csharp/syntax.md` — language-level idioms used above.
