---
title: Fiber Syntax
type: framework
status: draft
confidence: medium
sources:
  - https://docs.gofiber.io/
  - https://pkg.go.dev/github.com/gofiber/fiber/v2
  - https://docs.gofiber.io/next/ (v3)
tags: [frameworks, go, fiber, syntax]
created: 2026-12-23
updated: 2026-12-23
---

# Fiber syntax

Fiber is an **Express-inspired** Go web framework built on `valyala/fasthttp` instead of `net/http`. That shapes its syntax and limits: handlers are `func(c *fiber.Ctx) error` in v2 (`fiber.Ctx` interface in v3), the context is pooled and must not be kept after the handler returns, `net/http` middleware/`http.Handler` are not directly compatible, and anything touching `fasthttp` internals behaves differently from the standard library. Fiber v2 (`github.com/gofiber/fiber/v2`) is the long-supported line; Fiber v3 (`github.com/gofiber/fiber/v3`, stable in 2025) keeps the Express-like shape but changes the handler type and context API. Examples use **v2**; a v3 delta list follows.

## Brief history / versions

- **2020** — Fenny (Vic Shostak) and contributors release Fiber as an Express-style framework on `fasthttp`, aiming for low allocations.
- **2021 — v2.0** — Go modules, `*fiber.Ctx` handlers, groups, `app.Test`, large middleware suite, `fiber.Config`.
- **2022–2024 — v2.4x–v2.52** — `StructValidator` + `c.Validate`, `c.UserContext()`, `ShutdownWithTimeout`, `Immutable`, prefork, `contrib` modules (WebSocket, OpenTelemetry, etc.).
- **2025 — v3.0 stable** — module path `/v3`, handlers take `fiber.Ctx`, `c.Context()` exposes standard `context.Context`, updated config/middleware/hooks.
- **Today** — v2 is widely deployed; v3 is the current major. Bindings and middleware stay inside Fiber's context model.

## Feature overview

- **Routing & handlers:** `fiber.New(fiber.Config{...})`, `app.Get/Post/Put/Patch/Delete/Options/Head/All`, `app.Group("/api/v1")`, `app.Use(...)`, `app.Route("/chain")`; params `:id`, optional `:id?`, wildcards `*`/`+`; `c.Params("id")`, `c.ParamsInt("id")`, `c.Query("limit", "20")`; `fiber.Handler` returns `error`.
- **Context & body:** `c.BodyParser(&req)` (JSON/XML/form/msgpack by content type), `c.Validate(&req)` via `StructValidator`; `c.JSON`, `c.Status(code).JSON`, `c.SendString`, `c.SendFile`, `c.Download`, `c.Redirect`, cookies; `c.Get`/`c.Set` headers, `c.Locals`, `c.IP()`, `c.Protocol()`.
- **Middleware & errors:** built-ins `logger`, `recover`, `requestid`, `cors`, `csrf`, `limiter`, `compress`, `cache`, `helmet`, `etag`, `filesystem`, `static`, `pprof`, `timeout`, `keyauth`, `basicauth`, `session`, `jwt`, `adaptor`; `fiber.NewError(status, message)` + custom `ErrorHandler`; `c.Next()` continues the chain.
- **Runtime & ops:** `app.Listen(":8080")`, `ListenTLS`, `Prefork: true` (Linux/macOS), `app.Shutdown`/`ShutdownWithTimeout`; `fiber.Config{Immutable: true, BodyLimit, ReadTimeout, WriteTimeout, IdleTimeout, ErrorHandler, StructValidator}`; `app.Test(req)`; WebSocket via `gofiber/contrib/websocket`.

## Outline

- Bootstrap and routing · Wiring and config · Middleware and auth · Persistence · Binding/validation/errors · Concurrency and shutdown · Testing · v3 deltas · Cheat sheet · Missing · Pitfalls

## Bootstrap and routing (Fiber v2)

```go
package main

import (
	"errors"
	"log"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/fiber/v2/middleware/requestid"
)

type OrderHandler struct{ store OrderStore }

func main() {
	app := fiber.New(fiber.Config{
		AppName:         "shop",
		BodyLimit:       1 * 1024 * 1024, // 1 MB request bodies (default 4 MB)
		ReadTimeout:     5 * time.Second,
		WriteTimeout:    10 * time.Second,
		IdleTimeout:     60 * time.Second,
		StructValidator: NewValidator(),  // enables c.Validate; go-playground/validator adapter
		ErrorHandler:    ErrorEnvelope,   // every returned error passes through here
	})

	app.Use(requestid.New())              // X-Request-ID and c.Locals(requestid.ConfigDefault.ContextKey)
	app.Use(logger.New())
	app.Use(recover.New())                // panics become errors -> ErrorHandler

	h := &OrderHandler{store: NewPgOrderStore(mustPool())}
	api := app.Group("/api/v1")
	api.Get("/orders", h.List)
	api.Get("/orders/:id", h.Get)         // :id = one segment
	api.Post("/orders", h.Create)
	api.Get("/files/*", h.File)           // * = catch-all

	log.Fatal(app.Listen(":8080"))        // blocks; returns error on shutdown/bind failure
}

func (h *OrderHandler) Get(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id") // parses :id; error if missing/non-numeric
	if err != nil { return fiber.NewError(fiber.StatusBadRequest, "id must be an integer") }
	order, err := h.store.Find(c.UserContext(), int64(id)) // v2: standard context via c.UserContext()
	if errors.Is(err, ErrNotFound) { return fiber.NewError(fiber.StatusNotFound, "order not found") }
	if err != nil { return err }                           // unknown error -> 500 in ErrorHandler
	return c.JSON(order)                                   // returns error
}

func (h *OrderHandler) List(c *fiber.Ctx) error {
	orders, err := h.store.List(c.UserContext(), c.QueryInt("limit", 20)) // ?limit=50 ; default 20
	if err != nil { return err }
	return c.JSON(orders)
}
```

## Wiring and configuration

```go
type ShopConfig struct { Addr, DatabaseURL, AdminToken string }

func LoadConfig() ShopConfig {
	return ShopConfig{Addr: envOr("ADDR", ":8080"), DatabaseURL: mustEnv("DATABASE_URL"), AdminToken: mustEnv("ADMIN_TOKEN")}
}

func newApp(cfg ShopConfig, store OrderStore) *fiber.App {
	app := fiber.New(fiber.Config{AppName: "shop", Immutable: true, ErrorHandler: ErrorEnvelope, StructValidator: NewValidator()})
	app.Use(recover.New(), requestid.New())
	h := &OrderHandler{store: store}
	api := app.Group("/api/v1")
	api.Get("/orders/:id", h.Get)
	admin := api.Group("/admin", RequireToken(cfg.AdminToken)) // group-level middleware
	admin.Get("/orders", h.List)
	return app
}

func envOr(k, def string) string { if v := os.Getenv(k); v != "" { return v }; return def }
func mustEnv(k string) string {
	v := os.Getenv(k)
	if v == "" { log.Fatalf("missing env %s", k) }
	return v
}
```

Fiber has no DI or config-file loader: dependencies are wired into handler structs in `main`, configuration comes from env/flags or a third-party loader.

## Middleware and auth

```go
// Middleware is fiber.Handler; return c.Next() to continue, or an error to stop and run ErrorHandler.
func RequireToken(token string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		if c.Get("Authorization") != "Bearer "+token { // c.Get reads a request header
			return fiber.NewError(fiber.StatusUnauthorized, "missing or invalid token")
		}
		return c.Next() // continue to the next handler/route
	}
}

// Custom middleware with post-processing: code after c.Next() runs on the way out.
func Timing() fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()
		err := c.Next()                                      // handler's return value (may be an error)
		c.Set("X-Response-Time", time.Since(start).String()) // response header before it is sent
		return err
	}
}
// Built-ins: app.Use(cors.New(...)), app.Use(limiter.New(limiter.Config{Max: 60, Expiration: time.Minute})), app.Use(compress.New())
// Per-route middleware: api.Get("/admin/orders", RequireToken(cfg.AdminToken), h.List)
```

## Persistence (bring your own store)

```go
// Fiber ships no ORM. Common choices: pgx/v5, database/sql, sqlc, GORM, ent, bun.
type pgOrderStore struct{ db *pgxpool.Pool }

func (s *pgOrderStore) Find(ctx context.Context, id int64) (Order, error) {
	var o Order
	err := s.db.QueryRow(ctx, `SELECT id, customer_id, status FROM orders WHERE id = $1`, id).
		Scan(&o.ID, &o.CustomerID, &o.Status)
	if errors.Is(err, pgx.ErrNoRows) { return Order{}, ErrNotFound }
	return o, err
}

func (s *pgOrderStore) Create(ctx context.Context, customerID string, lines []OrderLine) (Order, error) {
	tx, err := s.db.Begin(ctx) // explicit transaction on one pooled connection
	if err != nil { return Order{}, err }
	defer tx.Rollback(ctx)     // no-op after Commit
	var o Order
	if err := tx.QueryRow(ctx,
		`INSERT INTO orders (customer_id, status) VALUES ($1, 'PENDING') RETURNING id, customer_id, status`,
		customerID).Scan(&o.ID, &o.CustomerID, &o.Status); err != nil {
		return Order{}, err
	}
	for _, l := range lines {
		if _, err := tx.Exec(ctx, `INSERT INTO order_lines (order_id, sku, qty) VALUES ($1, $2, $3)`, o.ID, l.SKU, l.Qty); err != nil {
			return Order{}, err
		}
	}
	return o, tx.Commit(ctx)
}
```

Migrations (goose, golang-migrate, Atlas) and schema choices remain external; Fiber only owns HTTP handling.

## Binding, validation, and errors

```go
type CreateOrderRequest struct {
	CustomerID string      `json:"customer_id" validate:"required"`
	Lines      []OrderLine `json:"lines" validate:"required,min=1,dive"`
}
type OrderLine struct { SKU string `json:"sku" validate:"required"`; Qty int `json:"qty" validate:"required,min=1"` }

// Adapter for fiber.Config.StructValidator (validator v10). Engine() exposes the underlying *validator.Validate.
type structValidator struct{ validate *validator.Validate }
func NewValidator() *structValidator { return &structValidator{validate: validator.New()} }
func (v *structValidator) Engine() any { return v.validate }
func (v *structValidator) Validate(out any) error { return v.validate.Struct(out) }

type AppError struct { Status int; Code, Message string }
func (e *AppError) Error() string { return e.Message }

// ErrorHandler: all handler errors and panics (via recover middleware) end up here.
func ErrorEnvelope(c *fiber.Ctx, err error) error {
	status, code, message := fiber.StatusInternalServerError, "INTERNAL_ERROR", "unexpected failure"
	var appErr *AppError
	var fiberErr *fiber.Error
	switch {
	case errors.As(err, &appErr): status, code, message = appErr.Status, appErr.Code, appErr.Message
	case errors.As(err, &fiberErr): status, code, message = fiberErr.Code, "HTTP_ERROR", fiberErr.Message
	default: log.Printf("unhandled error on %s %s: %v", c.Method(), c.Path(), err) // log, don't leak details
	}
	if c.Response().Committed() { return nil } // response already sent; avoid a double write
	return c.Status(status).JSON(fiber.Map{"code": code, "message": message})
}

func (h *OrderHandler) Create(c *fiber.Ctx) error {
	var req CreateOrderRequest
	if err := c.BodyParser(&req); err != nil { // JSON/form/XML by Content-Type; malformed -> error
		return &AppError{Status: fiber.StatusBadRequest, Code: "INVALID_REQUEST", Message: "malformed request body"}
	}
	if err := c.Validate(&req); err != nil { // runs StructValidator; errors are validator.ValidationErrors
		return &AppError{Status: fiber.StatusUnprocessableEntity, Code: "VALIDATION_FAILED", Message: err.Error()}
	}
	order, err := h.store.Create(c.UserContext(), req.CustomerID, req.Lines)
	if err != nil { return err }
	return c.Status(fiber.StatusCreated).JSON(order)
}
```

`BodyParser` does not validate; `c.Validate` does not parse. Call both, and map both errors to a stable `AppError` code.

## Concurrency, background work, graceful shutdown

```go
func (h *OrderHandler) CreateAndNotify(c *fiber.Ctx) error {
	var req CreateOrderRequest
	if err := c.BodyParser(&req); err != nil { return fiber.NewError(fiber.StatusBadRequest, "malformed request body") }
	order, err := h.store.Create(c.UserContext(), req.CustomerID, req.Lines)
	if err != nil { return err }
	// *fiber.Ctx is pooled and reused after the handler returns. Copy before a goroutine, and set
	// fiber.Config{Immutable: true} so values are not backed by reusable fasthttp buffers.
	cc := c.Copy()
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second); defer cancel()
		if err := h.notifier.SendReceipt(ctx, order.ID, cc.Get("X-Request-Id")); err != nil {
			log.Printf("receipt failed: %v", err)
		}
	}()
	return c.Status(fiber.StatusAccepted).JSON(order)
}

func Run(app *fiber.App, addr string) error {
	go func() { if err := app.Listen(addr); err != nil { log.Fatal(err) } }()
	sig := make(chan os.Signal, 1); signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	<-sig
	return app.ShutdownWithTimeout(10 * time.Second) // stop accepting, wait for in-flight requests
}
```

fasthttp serves each request on its own goroutine, so handlers run concurrently; shared state must be synchronized. `fiber.Config{Prefork: true}` forks multiple processes on Linux/macOS for multi-core throughput (not on Windows).

## Testing

```go
func newTestApp(store OrderStore) *fiber.App {
	app := fiber.New(fiber.Config{ErrorHandler: ErrorEnvelope, StructValidator: NewValidator()})
	h := &OrderHandler{store: store}
	app.Get("/api/v1/orders/:id", h.Get)
	app.Post("/api/v1/orders", h.Create)
	return app
}

func TestGetOrder(t *testing.T) {
	app := newTestApp(&fakeOrderStore{orders: map[int64]Order{42: {ID: 42, Status: "PENDING"}}})
	req := httptest.NewRequest(http.MethodGet, "/api/v1/orders/42", nil) // net/http request, served by fasthttp
	resp, err := app.Test(req, -1)                                        // default timeout is 1s; -1 disables it for DB tests
	if err != nil { t.Fatal(err) }
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK { t.Fatalf("status = %d", resp.StatusCode) }
	var got Order
	if err := json.NewDecoder(resp.Body).Decode(&got); err != nil { t.Fatal(err) }
	if got.ID != 42 { t.Fatalf("id = %d", got.ID) }
}

func TestNotFound(t *testing.T) {
	app := newTestApp(&fakeOrderStore{})
	resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/api/v1/orders/999", nil), -1)
	if err != nil { t.Fatal(err) }
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound { t.Fatalf("status = %d", resp.StatusCode) }
}
```

`app.Test(req, msTimeout...)` runs the request in-process without binding a port and returns an `*http.Response`; pass `-1` when handlers touch a real database or slow dependency.

## Fiber v3 deltas

- **Module path:** `github.com/gofiber/fiber/v3`; middleware moves to `github.com/gofiber/fiber/v3/middleware/...`.
- **Handlers take `fiber.Ctx`**, not `*fiber.Ctx`: `func(c fiber.Ctx) error`, `func(c fiber.Ctx, err error) error` for `ErrorHandler`, `fiber.Handler` = `func(fiber.Ctx) error`.
- **Standard context:** `c.Context()` returns `context.Context` (v2's `c.UserContext()`/`SetUserContext` are gone).
- **Errors:** `app.Listen` and `app.Test` return errors; check the migration guide for renamed `Config` fields (`TrustProxy`, proxy checks, `EnablePrintRoutes`, ...).
- **Middleware configs** were renamed/reshaped in places (`logger.Config`, `cors.Config`, `limiter.Config`, session stores); copy config from the `/next` docs, not v2 examples.
- **Context copying:** the context is still reused; use the v3 copying API or set `Immutable` before keeping values in goroutines.

## Unique-syntax / API cheat sheet

| Feature | Syntax (v2) | Note |
|---|---|---|
| App | `fiber.New(fiber.Config{...})` | `AppName`, `BodyLimit`, timeouts, `ErrorHandler`, `StructValidator` |
| Route | `app.Get("/orders/:id", h.Get)` | Express-style verbs, `Group`, `Route` |
| Handler | `func(c *fiber.Ctx) error` | returns error; `ErrorHandler` renders it |
| Path param | `c.ParamsInt("id")` / `c.Params("id")` | `(int, error)` for the typed version |
| Query default | `c.QueryInt("limit", 20)` | also `c.Query("q", "def")` |
| Body | `c.BodyParser(&req)` | content-type aware; no validation |
| Validate | `c.Validate(&req)` | needs `StructValidator` in config |
| Response | `return c.Status(201).JSON(obj)` | returns `error` |
| Locals | `c.Locals("user", u)` / `c.Locals("user")` | per-request `any` store |
| Error | `fiber.NewError(404, "msg")` or custom error | classified in `ErrorHandler` |
| Middleware | `func(c *fiber.Ctx) error { return c.Next() }` | `app.Use` global, extra args per route |
| Context in goroutine | `cc := c.Copy()` + `Immutable: true` | `c` is pooled and reused |
| Shutdown | `app.ShutdownWithTimeout(10 * time.Second)` | call on SIGTERM/SIGINT |
| Test | `app.Test(req, -1)` | in-process; default 1s timeout |
| v3 | `func(c fiber.Ctx) error`, `c.Context()` | module `/v3` |

## Deliberately missing

- **No `net/http` compatibility.** `fiber.Ctx` is fasthttp-based; `http.Handler` and `net/http` middleware are not directly usable (`adaptor` bridges specific cases). No standard `http.Server` tuning, `httptest.NewServer(app)`, or HTTP/2.
- **No DI, config loader, ORM, or migrations.** Fiber is Express for Go's HTTP layer; everything else is separate libraries.
- **No built-in validation library.** `StructValidator` is an interface; you add go-playground/validator (or another) and call `c.Validate`.
- **No error pipeline beyond `ErrorHandler`.** No error collector; handlers return errors and one `ErrorHandler` decides the response.
- **No automatic graceful shutdown.** `app.Listen` blocks; you handle signals and call `Shutdown*`.
- **No WebSocket in core.** Support lives in `gofiber/contrib/websocket` with an upgrade-check middleware.
- **No structured logging or OpenAPI by default.** `logger` prints text; docs/OpenAPI come from external packages (`swaggo`, `contrib/swagger`).

## Pitfalls worth internalizing

- **Keeping `*fiber.Ctx` after the handler returns.** It is pooled and reused; using it in a goroutine or storing it causes data races and corrupted responses. Use `c.Copy()` and `Immutable: true`, or extract plain values before returning.
- **Strings, headers, and params are backed by reusable buffers.** Without `Immutable: true`, retaining `c.Params("id")`, `c.Get(...)`, or body bytes past the handler can silently change.
- **`BodyParser` does not validate and `Validate` does not parse.** Call both; handle `BodyParser` errors (malformed JSON, empty body) as 400/422 rather than 500.
- **`app.Test` default timeout is 1 second.** Tests that hit a real database or slow handler fail with "timeout" unless you pass `-1` (or a larger ms value).
- **`recover` middleware is not automatic.** Without `recover.New()`, a panic in a handler crashes the process instead of producing a 500.
- **ErrorHandler double-writes.** If a handler already wrote a response and also returns an error, check `c.Response().Committed()` before writing.
- **Middleware must return `c.Next()` or an error.** Forgetting to return `c.Next()` stops the chain and can yield an empty 200; forgetting to return an error swallows failures.
- **No `net/http` ecosystem.** Don't expect `http.Handler` middleware, `httptest.NewServer(app)`, `http2`, or `net/http` request parsing semantics to behave the same with fasthttp.
- **Request body memory.** fasthttp buffers the whole body in memory up to `BodyLimit` (default 4 MB); large uploads need `BodyLimit` tuning or `c.Request().BodyStream()`.
- **`app.Listen` error ignored.** `Listen` returns an error (port in use, permission denied); ignoring it causes silent exit under process managers.
- **v2 vs v3 code mixing.** Most tutorials still target v2 (`*fiber.Ctx`); v3 code (`fiber.Ctx`, `c.Context()`) will not compile against v2 and vice versa.
