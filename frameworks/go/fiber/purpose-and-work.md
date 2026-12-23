---
title: Fiber Purpose and Work
type: framework
status: draft
confidence: medium
sources:
  - https://docs.gofiber.io/
  - https://github.com/gofiber/fiber
  - https://docs.gofiber.io/next/
tags: [frameworks, go, fiber, purpose]
created: 2026-12-23
updated: 2026-12-23
---

# Fiber — purpose and work

## What it is / purpose

Fiber is an Express-inspired Go web framework built on **fasthttp**, the high-performance HTTP library that trades `net/http` compatibility for lower allocations and higher raw throughput. Its purpose is to give Go developers the productivity of Express-style routing and middleware (groups, `c.Params`, `c.Query`, `c.BodyParser`, `c.JSON`, a large middleware suite) while keeping Go's deployment model (single static binary) and a very small per-request footprint.

**Choose it when:** raw HTTP throughput and low allocations are a top priority, you like Express-style APIs (`app.Get`, handler returning `error`, middleware calling `c.Next()`), and your service is a straightforward JSON API that does not need `net/http` middleware compatibility. It is popular for high-throughput APIs, webhook endpoints, and teams coming from Node/Fastify/Express.

**Don't choose it when:** you need `net/http` interoperability (`http.Handler` middleware, `httptest.NewServer`, `http2`, streaming bodies, standard `net/http` semantics), you want standard-library-first code (chi), or you need the largest ecosystem and battle-tested ubiquity (Gin/Echo). For typical business APIs the fasthttp performance edge rarely materializes because the database dominates latency, while the compatibility costs are real.

## How it works

1. **fasthttp server.** `fiber.New(...)` builds a `*fiber.App` around a `fasthttp.Server`. `app.Listen(addr)` starts it; fasthttp accepts connections and parses requests with its own zero-allocation parser. Request data lives in reusable byte buffers, not `net/http.Request`.
2. **Routing.** Fiber uses its own radix-tree router with Express-like paths: `/orders/:id`, optional `:id?`, wildcards `*` and `+`, plus `Group`, `Route`, and per-route middleware arguments. Unmatched routes go to the 404 handler; middleware registered with `app.Use` forms a chain around matched routes.
3. **Context pooling.** Each request borrows a `*fiber.Ctx` (v2) from a `sync.Pool`. It points at the current request/response, params, query values, headers, locals (`c.Locals`), and a `UserContext` (v2) or `context.Context` (v3). When the handler returns, the context returns to the pool and its buffers may be overwritten by the next request — hence `c.Copy()` and `Immutable: true`.
4. **Handler flow.** A handler returns `error`. `nil` means the response was written (`c.JSON`, `c.SendString`, ...); any non-nil error stops the chain and is passed to `fiber.Config.ErrorHandler`, which converts `*fiber.Error`, custom errors, or unknown errors into the HTTP response. `recover` middleware catches panics and turns them into errors.
5. **Middleware.** `fiber.Handler` wraps the next handler: pre-processing runs before `c.Next()`, post-processing after it. Global middleware is `app.Use(...)`, group middleware is passed to `app.Group(prefix, handlers...)`, per-route middleware is an extra argument to `app.Get(path, mw, handler)`.
6. **Binding and validation.** `c.BodyParser(&req)` chooses a parser by `Content-Type` (JSON, XML, form, msgpack, etc.); `c.Validate(&req)` calls the `StructValidator` configured in `fiber.Config`, typically an adapter around go-playground/validator.
7. **Shutdown.** `app.Listen` blocks. On SIGTERM you call `app.Shutdown()` / `ShutdownWithTimeout(d)` / `ShutdownWithContext(ctx)`, which stops accepting and waits for in-flight handlers. `Prefork: true` runs multiple processes (SO_REUSEPORT) on Linux/macOS for multi-core scaling.

## Key concepts

| Concept | What it is | Where you meet it |
|---|---|---|
| `fiber.App` | The server; holds config, routes, middleware, shutdown | `fiber.New(fiber.Config{...})`, `app.Listen` |
| `fiber.Ctx` (v2 `*fiber.Ctx`) | Pooled per-request context | handler argument `c` |
| `fiber.Handler` | `func(c *fiber.Ctx) error` (v2) / `func(c fiber.Ctx) error` (v3) | routes, middleware |
| `fiber.Config` | Body limit, timeouts, `ErrorHandler`, `StructValidator`, `Immutable`, `Prefork` | `fiber.New(...)` |
| `fiber.Error` | Status + message error type | `fiber.NewError(404, "...")` |
| `ErrorHandler` | Single error-to-response function | `fiber.Config.ErrorHandler` |
| `StructValidator` | Interface with `Validate(any) error` (+ `Engine() any` in v2) | `c.Validate(&req)` |
| `c.Locals` | Per-request key/value store (`any`) | middleware → handler data |
| `c.Copy()` | Snapshot of the context for use in goroutines | background work |
| `group` | Router with prefix and shared middleware | `api := app.Group("/api/v1")` |
| `app.Test` | In-process request runner | tests |

## Typical stack & ecosystem

- **Core:** `github.com/gofiber/fiber/v2` (or `/v3`).
- **Built-in middleware:** `logger`, `recover`, `requestid`, `cors`, `csrf`, `limiter`, `compress`, `cache`, `helmet`, `etag`, `favicon`, `filesystem`, `static`, `pprof`, `timeout`, `keyauth`, `basicauth`, `session`, `jwt`, `adaptor`.
- **Contrib modules (`github.com/gofiber/contrib/*`):** WebSocket (`contrib/websocket`), OpenTelemetry (`contrib/otelfiber`), Swagger (`contrib/swagger`), Monitor, Casbin, JWT (extended), etcd/redis session stores.
- **Templates:** `github.com/gofiber/template/*` (html, django, handlebars, pug, mustache, jet, amber) via `fiber.Config.Views`/`ViewsLayout`.
- **Validation:** go-playground/validator behind `StructValidator`.
- **Config:** env vars + `viper`/`envconfig`/`koanf`; no built-in loader.
- **Persistence:** `pgx/v5` + `pgxpool`, `database/sql`, `sqlc`, `GORM`, `ent`, `bun`; migrations via goose/golang-migrate/Atlas.
- **Observability:** built-in Prometheus-style metrics via `contrib/monitor` or `middleware/monitor`; OpenTelemetry via `contrib/otelfiber`; structured logs via custom middleware with `slog`/`zap`.
- **Testing:** `app.Test(req, timeoutMs...)` + `httptest.NewRequest`; standard `testing` and `testify`.

## Deployment / runtime model

Fiber builds to a single Go binary and runs as a normal process (no runtime). Container deployments typically set `fiber.Config` timeouts (`ReadTimeout`, `WriteTimeout`, `IdleTimeout`), `BodyLimit`, and `Immutable: true`, run behind a TLS-terminating load balancer (fasthttp's TLS is available via `app.ListenTLS`, but TLS is often offloaded), and handle SIGTERM with `ShutdownWithTimeout`. `Prefork: true` is a common way to use all CPU cores on Linux (multiple processes bound to the same port with `SO_REUSEPORT`), though it complicates in-memory state and graceful shutdown slightly. Graceful restarts, health endpoints (normal routes), and metrics are app-level code. Startup is milliseconds; memory is very low per idle connection because fasthttp reuses buffers. There is no `http.Server` and no built-in HTTP/2 support.

## How it compares to siblings

Against **Gin** and **Echo**, Fiber is the performance-first option: fasthttp gives it an edge in synthetic plaintext benchmarks, but it gives up `net/http` compatibility, `http.Handler` middleware, `httptest.NewServer`, `http2`, and standard server tuning. Both Gin and Echo also ship more third-party middleware and tutorials. Against **Chi** and Go 1.22 `ServeMux`, Fiber is a full Express-style framework (params helpers, body parser, validation adapter, middleware suite) versus a bare `http.Handler` router. Against **Beego**, Fiber is HTTP-only, not MVC + ORM. The honest summary: Fiber's performance advantage matters for proxies/gateways/simple high-throughput endpoints; for database-backed CRUD APIs, Gin/Echo/Chi are usually the safer choices.

## Adoption checklist

- Decide v2 vs v3 first: pick v2 for the largest package ecosystem and tutorial coverage, v3 for the current major and `fiber.Ctx`/`c.Context()` API.
- Set `fiber.Config` explicitly: `BodyLimit`, read/write/idle timeouts, `Immutable: true`, `ErrorHandler`, and a `StructValidator` adapter.
- Add `recover.New()`, request-ID/logger middleware, and a single error envelope that checks `c.Response().Committed()`.
- Keep handler structs and shared state goroutine-safe; copy the context before goroutines and never retain `c` values after returning.
- Test with `app.Test(req, -1)` for integration paths; measure real throughput against Gin/Echo before assuming a performance win.

## Dependencies and machine requirements

- **Runtime / build:** Go with modules. Fiber v2.52 requires Go 1.21+; Fiber v3 requires a newer toolchain (Go 1.24+ — verify the `go` directive of the tag you use). Standard `go build`/`go test`; no code generation.
- **Framework pieces:** `github.com/gofiber/fiber/v2` (or `/v3`) pulls in `valyala/fasthttp`; WebSocket support is a separate module (`github.com/gofiber/contrib/websocket`), templates via `gofiber/template/*`, validation via a `StructValidator` adapter around `go-playground/validator`; middleware ships in-repo under `middleware/*`. No ORM.
- **External services:** none required by Fiber itself. A typical stack adds PostgreSQL/MySQL through `pgx`/GORM; Redis and Kafka only if needed.
- **Machine (dev):** 1–2 GB RAM; disk: shared Go module cache plus a ~15–25 MB binary.
- **Machine (prod):** baseline RSS is low (tens of MB), but fasthttp buffers request/response bodies per connection — size with `BodyLimit`, `Concurrency`, and in-flight connection count in mind; 64–256 MB containers are typical, 0.1–0.5 vCPU for small APIs. `GOMEMLIMIT` helps keep GC within the container limit.
- **OS / arch:** cross-compiles to Linux, macOS, Windows (x64/arm64); static pure-Go builds (`CGO_ENABLED=0`). `Prefork: true` relies on `SO_REUSEPORT`, so it works on Linux/macOS but not Windows; HTTP/2 is not supported by fasthttp.

## Related notes

- `frameworks/go/fiber/syntax.md` — v2 code, v3 deltas, cheat sheet, pitfalls.
- `frameworks/go/fiber/strengths-and-weaknesses.md` — trade-offs and fit.
- `frameworks/go/gin/purpose-and-work.md` — net/http-based alternative.
- `frameworks/go/echo/purpose-and-work.md` — net/http-based alternative with error-returning handlers.
- `frameworks/go/chi/purpose-and-work.md` — minimal stdlib router.
- `languages/go/syntax.md` — goroutines, interfaces, struct tags, errors.
