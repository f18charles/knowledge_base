# C# — frameworks

C#/.NET backend development is centered on one framework (ASP.NET Core) with rich first-party layers around it. The others in this folder are either UI (Blazor), the data layer (EF Core), or a commercial all-in-one option (ServiceStack).

## What each framework is mostly for

| Framework | Mostly for | Notes |
|---|---|---|
| ASP.NET Core | Web APIs, microservices, gRPC, realtime (SignalR), server-rendered apps | Kestrel + middleware + DI + model binding + auth; Minimal APIs and MVC controllers |
| Blazor | Interactive web UIs in C# (server or WebAssembly) | Component model over SignalR/WASM; JS interop where browser APIs/JS libs are needed |
| Entity Framework Core | ORM/data access layered under ASP.NET Core and workers | LINQ queries, change tracking, migrations, multiple database providers |
| ServiceStack | Message-first APIs, CRUD-heavy services, typed clients | Commercial (free tier), includes AutoQuery/AutoGen, OrmLite, auth, MQ |

## Popularity and employability

**Ranked (most → least):**

1. **ASP.NET Core** — the overwhelming default for C# backend jobs; nearly every .NET job posting mentions it.
2. **Entity Framework Core** — the default .NET ORM; widely required alongside ASP.NET Core.
3. **Blazor** — growing frontend option with decent job mentions, mostly in Microsoft/.NET shops.
4. **ServiceStack** — niche; used by some companies with existing investments; licensing limits adoption.

## Learning curve (hardest → easiest)

1. **ASP.NET Core** — broad platform: DI lifetimes, middleware order, hosting, auth, EF integration, Minimal APIs vs controllers, performance tuning.
2. **Blazor** — component lifecycle, render modes (Server/WASM/Auto), state and JS interop add a real learning step even for C# devs.
3. **Entity Framework Core** — LINQ plus change tracking, migrations, navigation properties, and N+1/query translation pitfalls take practice.
4. **ServiceStack** — message/DTO architecture is approachable, but its own conventions and commercial tooling add ramp-up.

## Best overall

**ASP.NET Core** — the clear best overall and most chosen. Reasons: it is one framework covering APIs, gRPC, realtime, and web apps with DI, config, logging, auth, validation, and rate limiting built in; performance is top-tier (Kestrel is among the fastest mainstream web servers); it is cross-platform and open source; and it is the number-one employability keyword in C#/.NET.

**Layered picks:** add **Entity Framework Core** for most data access (use Dapper/raw SQL for hot paths); **Blazor** when you want a C#-only front end; **ServiceStack** only if your team wants its message-first CRUD stack and accepts the license.
