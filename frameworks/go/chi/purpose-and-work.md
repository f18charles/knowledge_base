---
title: Chi Purpose and Work
type: framework
status: draft
confidence: medium
sources:
  - https://go-chi.io/#/pages/getting_started
  - https://pkg.go.dev/github.com/go-chi/chi/v5
  - https://github.com/go-chi/chi
tags: [frameworks, go, chi, purpose]
created: 2026-12-23
updated: 2026-12-23
---

# Chi — purpose and work

## What it is / purpose

Chi (pronounced "kite") is a **lightweight, idiomatic HTTP router and middleware library for Go's `net/http`**. It is not a framework: there is no chi-specific handler signature, context type, binder, validator, or error handler. Its purpose is to add what `net/http` historically lacked — path parameters, subrouters, route groups, and composable middleware chains — while staying 100% compatible with the standard library, so every `http.Handler`, middleware, test helper, and tool in the Go ecosystem just works. It has zero dependencies outside the standard library.

**Choose it when:** you want a small, stdlib-first Go service with clean routing and middleware, you value `http.Handler` compatibility (OpenTelemetry, Prometheus, CORS, `httptest.NewServer`, gRPC-gateway handlers, static file servers), or you want to bring your own JSON/validation/persistence helpers. It is the natural choice for teams that find Gin/Echo too framework-like and Go 1.22 `ServeMux` too bare for subrouters/middleware/regex params.

**Don't choose it when:** you want binding/validation/JSON helpers out of the box (Gin/Echo), you need maximum raw HTTP throughput (Fiber), or you want an MVC + ORM + config suite (Beego). If you're happy with `http.ServeMux` in Go 1.22+ (method+pattern routing, `r.PathValue`), chi adds little for a handful of routes.

## How it works

1. **Router construction.** `chi.NewRouter()` returns a `*chi.Mux` implementing `chi.Router` and `http.Handler`. Routes are registered on it (`r.Get`, `r.Post`, `r.Route`, `r.Mount`, `r.Group`, `r.With`). The radix tree is compiled lazily on the first request; conflicting patterns panic at registration/compile time.
2. **Request dispatch.** On each request `ServeHTTP` walks the routing tree for the method+path, builds a route context containing URL params and route patterns, stores it in the request context, and calls the matched handler wrapped in the accumulated middleware chain. `chi.URLParam(r, "id")` reads from that route context.
3. **Middleware chain.** Middleware is `func(http.Handler) http.Handler`. `r.Use(mw)` appends to the router's stack for routes registered afterward; `r.Group`/`r.With` create inline routers with extra middleware. `r.Mount` attaches a sub-`http.Handler` at a prefix. There is no framework context — middleware passes values via `context.WithValue` on `r.Context()` (chi's built-ins provide `middleware.GetReqID(ctx)`).
4. **Standard handlers.** A chi handler is `http.HandlerFunc`. It reads path/query params, decodes the body, writes status and body directly. Errors are handled with normal Go control flow — no centralized error pipeline.
5. **Standard server.** `chi.Router` is passed to `http.Server` (timeouts, TLS, HTTP/2) and to `httptest` for tests. Graceful shutdown is `srv.Shutdown(ctx)` on SIGTERM. Request contexts carry client cancellation and `middleware.Timeout` deadlines.
6. **Sub-modules.** `render` (JSON/XML/HTML/plain responses + `DecodeJSON`), `cors`, `httprate`, `jwtauth`, `middleware` live in separate `go-chi/*` repositories, each imported independently. `middleware.Profiler()` mounts `net/http/pprof`.

## Key concepts

| Concept | What it is | Where you meet it |
|---|---|---|
| `chi.Router` | Interface for routers (`*chi.Mux` implements it) | `chi.NewRouter()`, function params `func(r chi.Router)` |
| `chi.Mux` | Concrete radix-tree router implementing `http.Handler` | `r := chi.NewRouter()` |
| Route pattern | `{id}` param, `{id:regex}`, `*` wildcard | `r.Get("/orders/{id}", h)` |
| `chi.URLParam` | Read a param from the request's route context | `chi.URLParam(r, "id")` |
| `Route` | Nested path group with a subrouter | `r.Route("/api/v1", func(r chi.Router) { ... })` |
| `Mount` | Attach any `http.Handler` at a prefix | `r.Mount("/admin", adminHandler)` |
| `Group` | Inline routes with additional middleware | `r.Group(func(r chi.Router) { r.Use(auth); ... })` |
| `With` | Middleware for one route (or a chain of inline routes) | `r.With(mw).Get("/x", h)` |
| Middleware | `func(http.Handler) http.Handler` | `r.Use(middleware.Recoverer)` |
| `middleware.*` | Built-in mw: RequestID, RealIP, Logger, Recoverer, Timeout, Throttle, Compress, Profiler, Heartbeat, RequestSize | `github.com/go-chi/chi/v5/middleware` |
| `chi.Walk` | Iterate registered routes for debugging/docs | `chi.Walk(r, func(method, route string, ...) error { ... })` |

## Typical stack & ecosystem

- **Core:** `github.com/go-chi/chi/v5`; middleware in `chi/v5/middleware`.
- **Sibling modules (`github.com/go-chi/*`):** `render` (JSON/XML/HTML/plain responses, `DecodeJSON`), `cors`, `httprate` (rate limiting), `jwtauth` (JWT), `middleware` (in core ), `docgen` (route docs).
- **Any `net/http` middleware:** `rs/cors`, `go-chi/httprate`, `otelhttp` (OpenTelemetry), Prometheus `promhttp` instrumentation, `gorilla/handlers`, `unrolled/secure`, `justinas/alice` (middleware chaining), `casbin`.
- **JSON / validation:** `encoding/json` (or `jsoniter`/`sonic`), `go-playground/validator`, `go-chi/render` for response helpers.
- **Config:** env vars + `viper`/`envconfig`/`koanf`; no built-in loader.
- **Persistence:** `database/sql` + pgx, `pgxpool`, `sqlc`, `GORM`, `ent`, `bun`; migrations via goose/golang-migrate/Atlas.
- **Observability:** `otelhttp` wraps chi handlers/middleware directly, `promhttp` for metrics, `middleware.Logger` or custom `slog` middleware, `net/http/pprof` via `middleware.Profiler`.
- **Testing:** `net/http/httptest` (`NewRequest`+`NewRecorder` or `NewServer`), standard `testing`; no chi-specific helpers needed.
- **Docs:** hand-written OpenAPI or `swaggo`; `chi.Walk`/`docgen` can list routes but do not generate a spec.

## Deployment / runtime model

Chi services are ordinary Go `net/http` servers compiled to a single static binary. You configure an `http.Server` (`Addr`, `Handler: r`, `ReadHeaderTimeout`, `ReadTimeout`, `WriteTimeout`, `IdleTimeout`), start it in a goroutine, and call `Shutdown(ctx)` on SIGTERM/SIGINT. Deployment is a container with the binary, often behind a TLS-terminating proxy; health endpoints are ordinary routes. Since it uses `net/http`, HTTP/2 over TLS works through the standard server, `httptest` works for tests, and any standard middleware (OpenTelemetry, Prometheus, pprof, CORS) can wrap the router. Startup is milliseconds, memory is a few MB plus application workload; there is no runtime or framework overhead.

## How it compares to siblings

Against **Gin** and **Echo**, chi is the minimal, stdlib-first option: no binding, validation, JSON helpers, or error handler, but handlers are plain `http.HandlerFunc`, middleware is standard, and every `net/http` library composes directly. Gin/Echo win on built-in ergonomics and ecosystem; chi wins on compatibility, transparency, and lack of framework lock-in. Against **Fiber**, chi uses `net/http` (getting `http.Handler`, HTTP/2, `httptest`, streaming) while Fiber uses fasthttp for raw speed. Against **Beego**, chi is just HTTP routing, not MVC/ORM/config. Against **Go 1.22+ `http.ServeMux`**, chi adds subrouters, groups, mounting, regex params, wildcard handling, `chi.Walk`, and a middleware package; for simple method+pattern APIs the standard mux is now sufficient on its own.

## Adoption checklist

- Build a small shared `httpx` package for `writeJSON`, `writeError`, strict `decodeJSON` (`MaxBytesReader` + `DisallowUnknownFields`), and validation error mapping.
- Register middleware before routes: `RequestID` → structured logger → `Recoverer` → `Timeout`; use `Group`/`With` for auth boundaries.
- Configure `http.Server` timeouts and `Shutdown(ctx)`; make handlers respect `r.Context()` so timeouts and disconnects actually cancel work.
- Wrap observability with `otelhttp`/`promhttp` directly; mount `middleware.Profiler()` only behind admin auth.
- Test with `httptest.NewRequest` + `NewRecorder` for handlers and `httptest.NewServer` for client behaviour.

## Dependencies and machine requirements

- **Runtime / build:** Go with modules. Current chi v5.2.x releases require Go 1.20+ (older v5 minors supported earlier Go versions — check `go.mod`); Go 1.22+ recommended. Standard `go build`/`go test`; no code generation, no cgo.
- **Framework pieces:** `github.com/go-chi/chi/v5` alone has zero external dependencies; `chi/v5/middleware` ships with it. Typical additions: `go-chi/render` for JSON/XML responders, `go-playground/validator`, `otelhttp`/`promhttp` for observability, and any data toolkit (`pgx`, `sqlc`, GORM) or `goose`/`golang-migrate` for migrations.
- **External services:** none required by chi itself. A typical stack adds PostgreSQL/MySQL; caches and brokers are optional application choices.
- **Machine (dev):** 1–2 GB RAM; disk: shared Go module cache plus an ~8–15 MB binary.
- **Machine (prod):** the lightest Go profile here: ~10–40 MB RSS idle, 32–128 MB typical under load, 0.1–0.25 vCPU for a small API; 32–64 MB containers are realistic. Pure-Go static binary (`CGO_ENABLED=0`).
- **OS / arch:** cross-compiles to Linux, macOS, Windows (x64/arm64); scratch/distroless containers work. No platform-specific features; HTTP/2 over TLS comes from the standard library.

## Related notes

- `frameworks/go/chi/syntax.md` — routing, middleware, helpers, graceful shutdown, tests, pitfalls.
- `frameworks/go/chi/strengths-and-weaknesses.md` — trade-offs and fit.
- `frameworks/go/gin/purpose-and-work.md` — batteries-included `net/http` framework.
- `frameworks/go/echo/purpose-and-work.md` — error-centric `net/http` framework.
- `frameworks/go/fiber/purpose-and-work.md` — fasthttp alternative.
- `languages/go/syntax.md` — `net/http`, interfaces, struct tags, `context`.
