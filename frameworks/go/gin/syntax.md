---
title: Gin Syntax
type: framework
status: draft
confidence: medium
sources:
  - https://gin-gonic.com/en/docs/
  - https://pkg.go.dev/github.com/gin-gonic/gin
  - https://gin-gonic.com/en/docs/examples/
tags: [frameworks, go, gin, syntax]
created: 2026-12-23
updated: 2026-12-23
---

# Gin syntax

Gin is Go's most widely used HTTP web framework: a radix-tree router on top of `net/http` with a mutable `*gin.Context` passed to every handler, JSON binding/validation (`go-playground/validator`), and a large middleware ecosystem. Because `*gin.Context` bundles request, response writer, path params, query params, and a per-request key/value store, Gin code reads compactly — at the cost of not being usable as a `context.Context` and of being pooled/recycled after the handler returns. Current line is v1.10/v1.11 (Go 1.21+ recommended).

## Brief history / versions

- **2014** — Manu Martínez-Almeida releases Gin, borrowing `httprouter`'s fast radix tree and adding middleware and JSON helpers.
- **2015–2019** — v1.x becomes the de facto Go microservice framework; `gin.H`, binding tags, `ShouldBind*`, `Engine.Group`.
- **2020 — 1.7** — Go modules, `c.Request.Context()`; **2023 — 1.9** — Go 1.20+, improved binding, `SetTrustedProxies` guidance.
- **2024 — 1.10** — Go 1.20+ baseline, validator upgrade, `ContextWithFallback`; **1.11** continues the 1.x line on Go 1.23+.
- **Today** — Gin remains the default choice when people say "Go web framework", with middleware, `swaggo` docs, and templates.

## Feature overview

- **Routing & handlers:** `gin.New()` (bare) or `gin.Default()` (Logger + Recovery); `r.GET/POST/PUT/PATCH/DELETE/Any/Handle`; params `:id`, wildcard `*action`; `r.Group("/api/v1")`, `r.Use(...)`; handler `func(c *gin.Context)` returns nothing — write the response yourself.
- **Context & binding:** `c.Param`, `c.Query`, `c.DefaultQuery`, `c.PostForm`, `c.GetHeader`, `c.ClientIP`, `c.Set`/`c.Get`/`c.MustGet`; `c.ShouldBindJSON`, `ShouldBindQuery`, `ShouldBindUri`, `ShouldBind`, `binding:"required,min=1"`; `c.JSON`, `c.XML`, `c.String`, `c.File`, `c.Stream`, `c.Redirect`.
- **Middleware & errors:** middleware is `gin.HandlerFunc`; `c.Next()`, `c.Abort()`, `c.AbortWithStatusJSON()`, `c.AbortWithError()`; `c.Error(err)` collects errors; no built-in exception handler — a final middleware turns `c.Errors` into JSON.
- **Operations:** `gin.SetMode(gin.ReleaseMode)`, `r.SetTrustedProxies(nil)`, `http.Server` with `r` as handler for timeouts/graceful shutdown, `gin.CreateTestContext`/`httptest`.

## Outline

- Bootstrap and routing · Wiring and config · Middleware and auth · Persistence · Binding/validation/errors · Concurrency and shutdown · Testing · Cheat sheet · Missing · Pitfalls

## Bootstrap and routing

```go
package main

import (
	"errors"
	"log"
	"net/http"
	"github.com/gin-gonic/gin"
)

type OrderHandler struct{ store OrderStore } // plain dependencies, no container

func main() {
	gin.SetMode(gin.ReleaseMode)              // no debug warnings in production logs
	r := gin.New()                             // bare engine: add only the middleware you want
	r.Use(gin.Logger(), gin.Recovery())        // Default() is just New() + these two
	_ = r.SetTrustedProxies(nil)               // trust no proxy headers unless behind a known LB

	h := &OrderHandler{store: NewPostgresOrderStore(mustDB())}
	api := r.Group("/api/v1")
	{
		api.GET("/orders", h.List)             // GET /api/v1/orders
		api.GET("/orders/:id", h.Get)          // :id = one path segment
		api.POST("/orders", h.Create)
		api.GET("/files/*path", h.File)        // *path = catch-all including slashes
	}
	if err := r.Run(":8080"); err != nil { log.Fatal(err) } // shorthand for http.ListenAndServe
}

func (h *OrderHandler) Get(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": "INVALID_ID", "message": "id must be an integer"}); return
	}
	order, err := h.store.Find(c.Request.Context(), id) // stdlib context comes from c.Request
	if errors.Is(err, ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"code": "ORDER_NOT_FOUND", "message": "order not found"}); return
	}
	if err != nil { c.Error(err); c.Abort(); return } // recorded; error middleware logs/writes the 500
	c.JSON(http.StatusOK, order)
}

func (h *OrderHandler) List(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20")) // ?limit=50
	orders, err := h.store.List(c.Request.Context(), limit)
	if err != nil { c.Error(err); c.Abort(); return }
	c.JSON(http.StatusOK, orders)
}
```

## Dependency wiring and config

```go
// Gin has no DI container: construct dependencies in main and pass them via handler structs or closures.
type ShopConfig struct { Addr, DatabaseURL, AdminToken string }

func LoadConfig() ShopConfig {
	return ShopConfig{Addr: envOr("ADDR", ":8080"), DatabaseURL: mustEnv("DATABASE_URL"), AdminToken: mustEnv("ADMIN_TOKEN")}
}

func registerRoutes(r *gin.Engine, cfg ShopConfig, store OrderStore) {
	h := &OrderHandler{store: store}
	r.GET("/api/v1/orders/:id", h.Get)
	r.GET("/api/v1/admin/orders", AdminOnly(cfg.AdminToken), h.List) // per-route middleware via argument
}

func envOr(k, def string) string { if v := os.Getenv(k); v != "" { return v }; return def }
func mustEnv(k string) string {
	v := os.Getenv(k)
	if v == "" { log.Fatalf("missing env %s", k) }
	return v
}
```

Gin does not load `.env` or YAML files; use environment variables, flags, or a library such as `viper`/`envconfig`.

## Middleware and auth

```go
// Middleware is any gin.HandlerFunc that calls c.Next() to continue (or c.Abort() to stop).
func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.GetHeader("X-Request-Id")
		if id == "" { id = uuid.NewString() }
		c.Set("requestId", id) // per-request store, read with c.GetString("requestId")
		c.Writer.Header().Set("X-Request-Id", id)
		c.Next()               // run the remaining handlers/endpoint
	}
}

func AdminOnly(token string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.GetHeader("Authorization") != "Bearer "+token {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"code": "UNAUTHORIZED"}); return // stop the chain
		}
		c.Next()
	}
}

// Catch-all error middleware: registered before routes, checked after c.Next().
func ErrorEnvelope(logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
		if len(c.Errors) == 0 || c.Writer.Written() { return } // handler already responded
		for _, e := range c.Errors { logger.Error("request failed", "path", c.FullPath(), "err", e.Error()) }
		c.JSON(http.StatusInternalServerError, gin.H{"code": "INTERNAL_ERROR", "message": "unexpected failure"})
	}
}
```

`r.Group("/api/v1")` returns a `*gin.RouterGroup`; `api.Use(auth)` applies middleware to routes added to that group afterwards.

## Persistence (bring your own store)

```go
// Gin ships no ORM. The common choices are database/sql + pgx, sqlc, GORM, or ent.
type OrderStore interface {
	Find(ctx context.Context, id int64) (Order, error)
	Create(ctx context.Context, customerID string, lines []OrderLine) (Order, error)
}
type pgOrderStore struct{ db *sql.DB } // driver: github.com/jackc/pgx/v5/stdlib

func (s *pgOrderStore) Find(ctx context.Context, id int64) (Order, error) {
	var o Order
	err := s.db.QueryRowContext(ctx, `SELECT id, customer_id, status FROM orders WHERE id = $1`, id).
		Scan(&o.ID, &o.CustomerID, &o.Status) // Postgres placeholders: $1, $2...
	if errors.Is(err, sql.ErrNoRows) { return Order{}, ErrNotFound }
	return o, err
}

func (s *pgOrderStore) Create(ctx context.Context, customerID string, lines []OrderLine) (Order, error) {
	tx, err := s.db.BeginTx(ctx, nil) // explicit transaction; rollback if anything fails
	if err != nil { return Order{}, err }
	defer tx.Rollback()               // no-op after Commit
	var o Order
	if err := tx.QueryRowContext(ctx,
		`INSERT INTO orders (customer_id, status) VALUES ($1, 'PENDING') RETURNING id, customer_id, status`,
		customerID).Scan(&o.ID, &o.CustomerID, &o.Status); err != nil {
		return Order{}, err
	}
	for _, l := range lines {
		if _, err := tx.ExecContext(ctx, `INSERT INTO order_lines (order_id, sku, qty) VALUES ($1, $2, $3)`, o.ID, l.SKU, l.Qty); err != nil {
			return Order{}, err
		}
	}
	return o, tx.Commit()
}
```

Schema management (goose, golang-migrate, Atlas) is also your choice — Gin has no migration tooling.

## Binding, validation, and errors

```go
type CreateOrderRequest struct {
	CustomerID string      `json:"customer_id" binding:"required"`      // validator v10 rules in `binding`
	Lines      []OrderLine `json:"lines" binding:"required,min=1,dive"` // dive validates each element
}
type OrderLine struct {
	SKU string `json:"sku" binding:"required"`
	Qty int    `json:"qty" binding:"required,min=1"` // int + required rejects 0
}

func (h *OrderHandler) Create(c *gin.Context) {
	var req CreateOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		// validator.ValidationErrors for tag failures, json errors for bad JSON
		c.JSON(http.StatusBadRequest, gin.H{"code": "VALIDATION_FAILED", "message": err.Error()}); return
	}
	order, err := h.store.Create(c.Request.Context(), req.CustomerID, req.Lines)
	if err != nil { c.Error(err); c.Abort(); return }
	c.JSON(http.StatusCreated, order) // 201 + body
}
```

For per-field errors, type-assert `validator.ValidationErrors` and build a `map[string]string`; custom rules are registered on `binding.Validator.Engine().(*validator.Validate)`.

## Concurrency, background work, graceful shutdown

```go
func (h *OrderHandler) CreateAsync(c *gin.Context) {
	var req CreateOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil { c.JSON(http.StatusBadRequest, gin.H{"code": "VALIDATION_FAILED"}); return }
	order, err := h.store.Create(c.Request.Context(), req.CustomerID, req.Lines)
	if err != nil { c.Error(err); c.Abort(); return }

	// goroutine outlives the handler: copy the context first. Using c after the handler returns is a data race.
	cc := c.Copy()
	go func() {
		if err := h.notifier.SendReceipt(cc.Request.Context(), order.ID); err != nil {
			slog.Error("receipt failed", "order", order.ID, "err", err)
		}
	}()
	c.JSON(http.StatusAccepted, order) // net/http runs each request in its own goroutine; handlers are concurrent
}

func runServer(r *gin.Engine) error {
	srv := &http.Server{Addr: ":8080", Handler: r, ReadHeaderTimeout: 5 * time.Second} // r.Run() sets no timeouts
	go func() { if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) { log.Fatal(err) } }()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM); defer stop()
	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second); defer cancel()
	return srv.Shutdown(shutdownCtx) // stop accepting, wait for in-flight requests
}
```

Gin handlers run concurrently on `net/http` goroutines; shared handler state (maps, counters, caches) must be goroutine-safe (`sync.Mutex`, `sync.Map`, channels).

## Testing

```go
func TestGetOrder(t *testing.T) {
	gin.SetMode(gin.TestMode) // same mode as production, quiet logs
	store := &fakeOrderStore{orders: map[int64]Order{42: {ID: 42, Status: "PENDING"}}}
	r := gin.New()
	r.GET("/api/v1/orders/:id", (&OrderHandler{store: store}).Get)

	// Router-level test, no network: request directly through the engine
	req := httptest.NewRequest(http.MethodGet, "/api/v1/orders/42", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK { t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String()) }
	var got Order
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil { t.Fatal(err) }
	if got.ID != 42 { t.Fatalf("id = %d", got.ID) }
}

// Handler-only test with a hand-made context
func TestHandlerUsesParam(t *testing.T) {
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodGet, "/orders/7", nil)
	c.Params = gin.Params{{Key: "id", Value: "7"}}
	(&OrderHandler{store: fake}).Get(c)
	if rec.Code != http.StatusOK { t.Fatalf("status %d", rec.Code) }
}
```

For real HTTP client behaviour use `httptest.NewServer(r)` and point your client at `ts.URL`; Testcontainers + pgx covers database integration.

## Unique-syntax / API cheat sheet

| Feature | Syntax | Note |
|---|---|---|
| Engine | `gin.New()` / `gin.Default()` | `Default` = logger + recovery |
| Route | `r.GET("/orders/:id", h.Get)` | radix tree; no regex |
| Wildcard | `/files/*path` | `c.Param("path")` includes leading slash |
| Group | `api := r.Group("/api/v1")` | `api.Use(mw)` applies to that group |
| Path param | `c.Param("id")` | string; parse yourself |
| Query default | `c.DefaultQuery("limit", "20")` | also `c.Query` |
| Bind + validate | `c.ShouldBindJSON(&req)` | `binding:"required,min=1,dive"` |
| Response | `c.JSON(200, gin.H{"ok": true})` | writes status + JSON |
| Middleware | `func(c *gin.Context) { c.Next() }` | `c.Abort()` to stop |
| Abort with JSON | `c.AbortWithStatusJSON(401, gin.H{...})` | no exception mechanism |
| Collect error | `c.Error(err)` | read back from `c.Errors` |
| Per-request value | `c.Set("k", v)` / `c.GetString("k")` | not `context.Context` |
| Copy for goroutine | `cc := c.Copy()` | never reuse `c` after the handler returns |
| Test | `r.ServeHTTP(rec, req)` / `httptest.NewServer(r)` | standard library testing |

## Deliberately missing

- **No DI container, config loader, ORM, or migrations.** Everything outside HTTP routing/binding is a library choice.
- **No `context.Context` implementation in `*gin.Context`.** Cancellation/deadlines come from `c.Request.Context()`; handler values live in `c.Set`/`c.Get`.
- **No built-in error handler or exception mapping.** You call `c.Error`/`c.Abort` and write the response; a catch-all middleware is a pattern, not a feature.
- **No graceful shutdown, timeouts, or server tuning in `r.Run`.** Build an `http.Server` and call `Shutdown` yourself.
- **No OpenAPI generation in core.** Use `swaggo/swag` + `gin-swagger`, or hand-write the spec.
- **No regex routes.** Params are `:segment` and `*wildcard`; validate/parse inside the handler.

## Pitfalls worth internalizing

- **Using `c` in a goroutine after the handler returns.** `*gin.Context` is pooled and reset; Gin will race or serve the wrong data. Use `c.Copy()` and pass plain values out of `c`.
- **`ShouldBindJSON` tags and zero values.** `binding:"required"` fails on zero values (`0`, `false`, `""`) even when legitimately provided; use pointers (`*int`) or `omitempty` for optional-but-zero fields.
- **Trusted proxies.** Gin trusts `X-Forwarded-For` from all proxies by default, so `c.ClientIP()` is spoofable; call `r.SetTrustedProxies(...)` with your LB ranges or `nil`.
- **`r.Run()` has no timeouts.** The default `http.Server` has none; slowloris and stuck connections exhaust resources. Use `http.Server{ReadHeaderTimeout: ..., ReadTimeout: ..., WriteTimeout: ..., IdleTimeout: ...}`.
- **Middleware must call `c.Next()` or abort.** A middleware that returns without either stops the chain silently (response may be empty 200).
- **Responses after abort.** `c.Abort()` only stops later handlers; it does not write a response. Pair it with `AbortWithStatusJSON` or write it yourself, and check `c.Writer.Written()` in error middleware.
- **Shared handler state is concurrent.** Handler structs are singletons; mutable fields or global maps need a mutex/atomic/channel.
- **Debug mode and default logger in production.** `gin.Default()` logs every request to stdout and mode defaults to debug; set release mode and use structured logging.
- **`ShouldBindJSON` does not reject unknown fields.** Use `json.Decoder` with `DisallowUnknownFields` or a custom binding when strict payloads matter.
- **Route conflicts at startup.** The radix tree panics on conflicting param/wildcard definitions when the router is built — keep route setup in a testable function.
