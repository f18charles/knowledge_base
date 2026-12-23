---
title: Beego Purpose and Work
type: framework
status: draft
confidence: medium
sources:
  - https://github.com/beego/beego
  - https://github.com/beego/beedoc
  - https://pkg.go.dev/github.com/beego/beego/v2/server/web
tags: [frameworks, go, beego, purpose]
created: 2026-12-23
updated: 2026-12-23
---

# Beego — purpose and work

## What it is / purpose

Beego is a **full-stack web framework for Go** in the MVC tradition, inspired by Tornado, Sinatra, and Flask. It is the closest thing Go has to Django/Rails: routing and controllers, its own ORM (`client/orm`), configuration (`conf/app.conf`), logs, sessions, cache, i18n, task schedules, filters, an optional admin/metrics service, and the `bee` CLI for scaffolding, running, and packaging. Beego v2 (2021+) is modular, so you can pull in only the `server/web` package for HTTP or add `client/orm` and friends as needed.

**Choose it when:** you want a batteries-included Go framework with MVC controllers, an ORM, config files, sessions, and an admin service in one ecosystem; you are building a traditional server-rendered web app + JSON API in Go; your team likes Spring/Django-style structure; or you are maintaining an existing Beego v1/v2 codebase (common in China and in older Go shops).

**Don't choose it when:** you want minimal, stdlib-first routing (chi, Go 1.22 `ServeMux`), framework-idiomatic Go with `http.Handler` and explicit helpers (Gin/Echo/chi), maximum throughput (Fiber), or a modern convention-driven DI/AOT framework. Beego's global state, custom controller flow, and smaller modern ecosystem make it a niche default in 2026 outside legacy or MVC-style projects.

## How it works

1. **Global app object.** Importing `server/web` initializes `web.BeeApp` (an `*HttpServer`), `web.BConfig` (server/web settings), `web.AppConfig` (loaded from `conf/app.conf`), and global route/filter registries. Registration happens in `init()` functions and `main`.
2. **Configuration.** `web.AppConfig` reads `conf/app.conf` (key=value, INI-style) and environment overrides; `web.BConfig` holds runtime server settings (`Listen.HTTPPort`, `CopyRequestBody`, `RunMode`, `Listen.Graceful`, `Listen.EnableAdmin`, session, logs). `web.Run()` (optionally with an addr) reads the port and starts the server.
3. **Routing.** Beego has several routers: functional (`web.Get(path, FilterFunc)`), controller (`web.Router(path, &Controller{}, "get:Get;post:Create")`), annotation (`// @router /path [get]` + `web.Include`), method-expression (`web.CtrlGet`), auto-router, and namespaces (`web.NewNamespace`). Patterns support `:id`, `:id:int`, regex `:id([0-9]+)`, and `*` splats. Routes are matched in a tree; the matched handler is either a `FilterFunc` or a controller method.
4. **Request flow.** `BeeApp.Handlers` (a `ControllerRegister`) runs filters at fixed positions: `BeforeStatic` → `BeforeRouter` → router lookup → `BeforeExec` → controller/handler execution → `AfterExec` → `FinishRouter`. A classic controller runs `Prepare()` then the method matching the verb (`Get`, `Post`, ...) or the mapped method name. `c.Ctx` is Beego's `*context.Context` wrapping the `http.Request`/`ResponseWriter` and an `Input`/`Output` pair.
5. **Context and pooling.** Beego's `context.Context` is pooled; `ctx.Input` provides params (`Param(":id")`), query, headers, session, and `RequestBody` (when `CopyRequestBody` is on); `ctx.Output` provides `Body`, `JSON`, `Header`, `SetStatus`, `Redirect`. It is not a `context.Context`; use `ctx.Request.Context()` for cancellation.
6. **Controllers and responses.** A controller embeds `web.Controller`; responses commonly go through `c.Data["json"] = v; c.ServeJSON()` (or `c.ServeJSONP`, `c.Render` for templates). `ServeJSON` writes the response but does not stop execution, so handlers return explicitly.
7. **ORM.** `client/orm` uses registered models (`orm.RegisterModel`) and named databases (`orm.RegisterDataBase("default", ...)`). `orm.NewOrm()` returns a stateless, thread-safe `Ormer` for reads/writes/queries; transactions use `tx, err := o.Begin()` returning a stateful `TxOrm` that must be committed or rolled back. `QueryTable(new(Order)).Filter(...)`, `Insert`, `Read`, `Update`, `Delete` cover CRUD; `RunSyncdb` creates/alters tables in dev.
8. **Lifecycle.** `web.Run()` blocks; with `web.BConfig.Listen.Graceful = true`, Beego handles SIGINT/SIGTERM and waits for in-flight requests (there is a `GracefulTimeout` setting). Setting `EnableAdmin` starts a separate admin HTTP service (default port 8088) exposing health checks, metrics, and profiler endpoints.

## Key concepts

| Concept | What it is | Where you meet it |
|---|---|---|
| `web.BeeApp` | Global `*HttpServer` with the handler registry | tests: `web.BeeApp.Handlers.ServeHTTP(...)` |
| `web.BConfig` | Global server/web config struct | `CopyRequestBody`, `Listen.Graceful`, `RunMode`, `EnableAdmin` |
| `web.AppConfig` | Accessor for `conf/app.conf` keys | `web.AppConfig.DefaultString("dburl", "")` |
| `FilterFunc` | `func(*context.Context)`; handler and filter type | functional routes, `InsertFilter` |
| `web.Controller` | Base struct for MVC controllers; embed it | `c.Data["json"]`, `c.ServeJSON()`, `c.Ctx` |
| `context.Context` (Beego) | Pooled per-request context with `Input`/`Output` | `ctx.Input.Param(":id")`, `ctx.Output.JSON(...)` |
| Router kinds | Functional, controller, annotation, method-expression, auto, namespace | `web.Get`, `web.Router`, `web.Include`, `web.CtrlGet`, `web.NewNamespace` |
| Filter positions | `BeforeStatic`, `BeforeRouter`, `BeforeExec`, `AfterExec`, `FinishRouter` | `web.InsertFilter(pattern, pos, fn, opts...)` |
| Filter chain | Around-filter with `next(ctx)` | `web.InsertFilterChain("/*", func(next FilterFunc) FilterFunc { ... })` |
| `Ormer` | Stateless, thread-safe ORM handle | `orm.NewOrm()`, `QueryTable`, `Insert`, `Read` |
| `TxOrm` | Stateful transaction handle | `tx, err := o.Begin()`, `tx.Commit()`, `tx.Rollback()` |
| `bee` CLI | Project scaffolding, run, pack, generate | `bee new`, `bee api`, `bee run`, `bee pack` |
| Admin service | Separate port with health/metrics/profiler when enabled | `web.BConfig.Listen.EnableAdmin = true` (port 8088) |
| Auto docs | Beego's docs generation feature from annotations/controllers | `EnableDocs` config, `/docs` |

## Typical stack & ecosystem

- **Core web:** `github.com/beego/beego/v2/server/web`, `server/web/context`, `server/web/filter/*` (prometheus, opentracing, auth), `server/web/session`.
- **Data:** `github.com/beego/beego/v2/client/orm` (MySQL, PostgreSQL via `lib/pq`, SQLite3 via `mattn/go-sqlite3`, TiDB); `client/cache` (memory, redis, memcache, file, etcd).
- **Config/logs/validation/i18n:** `core/config`, `core/logs`, `core/validation`, `core/i18n`.
- **Async/tasks:** `task` (cron-style task scheduling), goroutines; `web.InsertFilterChain` for tracing/metrics around requests.
- **Tooling:** `github.com/beego/bee/v2` CLI for `new`, `api`, `run`, `pack`, `generate`, `migrate` (from v1 heritage), `version`.
- **Templates:** Go `html/template` through Beego's view engine (`c.TplName`, `c.Data`, auto-render), plus `views/` directory in `bee new` projects.
- **Testing:** standard `testing` + `httptest` against `web.BeeApp.Handlers`; no Beego-specific test harness.

## Deployment / runtime model

A Beego app compiles to a single Go binary; `bee pack` produces a deployable tarball containing the binary, `conf/app.conf`, and static/view files, or you build a container image yourself. Configuration lives in `conf/app.conf` (relative to the working directory unless overridden) with `runmode = prod|dev|test`; `web.Run()` starts the HTTP server (and admin service if enabled). Runtime is standard `net/http` goroutine-per-request; there is no event loop. Graceful shutdown is built in when `Listen.Graceful = true`. The optional admin service (8088) should stay private. Auto docs and dev mode (`runmode = dev`) expose debugging aids that should be off in production.

## How it compares to siblings

Against **Gin**, **Echo**, and **chi**, Beego is the full-stack option: it includes an ORM, config files, controllers, sessions, filters, logs, i18n, and an admin service, while those frameworks are HTTP layers where you pick persistence/config/validation libraries. Beego also brings more framework-specific ceremony (embedded controllers, `Data["json"]` + `ServeJSON`, package-level globals, filter positions) and a smaller modern ecosystem. Against **Fiber**, Beego uses `net/http` (and is slower than fasthttp-based frameworks) but offers MVC/ORM rather than raw throughput. Against **Go 1.22 `ServeMux`/chi**, Beego is a different category: a framework with opinions and tooling, not a router. Within the Go world, Beego is closest in spirit to a Spring/Django-style MVC stack; in 2026 it is mainly chosen for MVC/enterprise-style Go apps and for maintaining existing Beego codebases.

## Dependencies and machine requirements

- **Runtime / build:** Go with modules. Beego v2.0 required Go 1.16+; recent v2.3.x releases target newer toolchains (check `go.mod`; Go 1.21+ recommended). Build with `go build`; the `bee` CLI (`github.com/beego/bee/v2`) is optional scaffolding/dev tooling, not a build requirement.
- **Framework pieces:** `github.com/beego/beego/v2` (import `server/web`, `client/orm`, `core/...` as needed). ORM drivers are separate: `github.com/lib/pq` (PostgreSQL), `go-sql-driver/mysql`, or `mattn/go-sqlite3` (which needs cgo and a C compiler). `core/validation`, `core/logs`, cache/session modules ship with Beego; Prometheus/OpenTracing filters are built in.
- **External services:** none required by the framework itself; without a registered database it serves HTTP only. A typical stack adds PostgreSQL or MySQL, optionally Redis/memcache for `client/cache` and a session backend.
- **Machine (dev):** 1–2 GB RAM (2–4 GB comfortable with IDE and a database container); disk: shared Go module cache plus a ~15–30 MB binary, plus `conf/app.conf` and view/static files in the deployment folder.
- **Machine (prod):** 20–80 MB RSS typical for a small app, 64–256 MB containers, 0.25–1 vCPU; ORM/reflection/dispatch overhead is higher than Gin/Echo/chi. Ship the binary alongside `conf/app.conf` (and `views/` if templating).
- **OS / arch:** cross-compiles to Linux, macOS, Windows (x64/arm64) when pure Go. SQLite via `mattn/go-sqlite3` requires cgo, so those builds need a C toolchain and target OS-specific compilation. Annotation routers (`web.Include`) read Go source at runtime — keep source files or avoid them in slim containers.

## Related notes

- `frameworks/go/beego/syntax.md` — routing, controllers, ORM, filters, testing, pitfalls.
- `frameworks/go/beego/strengths-and-weaknesses.md` — trade-offs and fit.
- `frameworks/go/gin/purpose-and-work.md` — net/http router/framework alternative.
- `frameworks/go/echo/purpose-and-work.md` — net/http framework alternative with central error handling.
- `frameworks/go/chi/purpose-and-work.md` — stdlib-first alternative.
- `languages/go/syntax.md` — struct tags, interfaces, goroutines, errors.
