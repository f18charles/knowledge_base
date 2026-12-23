---
title: Echo Syntax
type: framework
status: draft
confidence: medium
sources:
  - https://echo.labstack.com/docs
  - https://pkg.go.dev/github.com/labstack/echo/v4
  - https://github.com/labstack/echo
tags: [frameworks, go, echo, syntax]
created: 2026-12-23
updated: 2026-12-23
---

# Echo syntax

Echo is a Go web framework built on `net/http` with an **interface-based context** (`echo.Context`), handlers that **return `error`**, and one centralized `HTTPErrorHandler`. A handler is `func(c echo.Context) error`; failures are `return echo.NewHTTPError(...)` or any custom error; middleware is `echo.MiddlewareFunc` wrapping the next handler and returning its error. The router supports `:param` segments and `*` wildcards, groups, and per-route middleware; binding uses `json`/`form`/`query`/`param` tags and validation is plugged in through `e.Validator`. Current line is v4 (v4.12/v4.13, Go 1.21+ recommended).

## Brief history / versions

- **2015** — Vishal Rana (LabStack) releases Echo as a fast, minimalist Go framework with a context object and middleware chain.
- **2016–2017 — v2/v3** — Groups, JWT middleware, static/file serving; Echo becomes Gin's main competitor.
- **2019 — v4.0** — Go modules, `echo.Context` becomes an interface, centralized `HTTPErrorHandler`, pluggable binder/validator.
- **2021–2023 — v4.x** — Go 1.18+ in later minors, JWT moves to `echo-jwt`, request ID/CORS/rate-limiter/body-limit/timeout middlewares.
- **2024/25 — v4.12+** — Go 1.20/1.21+ baseline, security fixes and middleware additions; Echo stays on 4.x with interface compatibility as a core promise.

## Feature overview

- **Routing & handlers:** `e.GET/POST/PUT/PATCH/DELETE/Any/Match/Add` with `:id` params and `*` wildcards; trailing-slash and method-not-allowed handling; `echo.HandlerFunc` = `func(c echo.Context) error`; `e.Group("/api/v1")`, `g.Use(...)`; `e.Pre(...)` for pre-routing middleware (`RemoveTrailingSlash`).
- **Context & binding:** `c.Param`, `c.QueryParam`, `c.FormValue`, `c.Bind(&req)` (JSON/XML/form/path/query by method + content type), `c.Validate(&req)`; `c.JSON`, `c.XML`, `c.HTML`, `c.String`, `c.Blob`, `c.File`, `c.Stream`, `c.Redirect`, `c.NoContent`; `c.Set`/`c.Get`, `c.Logger()`, `c.Response()`/`c.Request()`, cookies.
- **Middleware & errors:** built-ins `Logger`, `Recover`, `RequestID`, `CORS`, `CSRF`, `BodyLimit`, `Gzip`, `Static`, `Secure`, `RateLimiter`, `Timeout`, `KeyAuth`, `BasicAuth`; `e.HTTPErrorHandler = func(err error, c echo.Context)`; `echo.NewHTTPError(status, msg)`; custom validator via `echo.Validator`.
- **Operations:** `e.Server` is an `*http.Server` (set timeouts); `e.Start(addr)`/`e.Shutdown(ctx)`; `e.HideBanner`, `e.HidePort`, `e.Debug = true`; `e.Renderer`; `e.AutoTLSManager`.

## Outline

- Bootstrap and routing · Wiring and config · Middleware and errors · Persistence · Binding and validation · Graceful shutdown · Testing · Cheat sheet · Missing · Pitfalls

## Bootstrap and routing

```go
package main

import (
	"errors"
	"log"
	"net/http"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

type OrderHandler struct{ store OrderStore }

func main() {
	e := echo.New()
	e.HideBanner = true
	e.Use(middleware.RequestID())                  // adds X-Request-ID
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())                    // turns panics into 500s instead of crashing the process

	e.Validator = NewValidator()                   // go-playground/validator adapter; required for c.Validate
	e.HTTPErrorHandler = NewErrorHandler(e.Logger) // one place for every returned error

	h := &OrderHandler{store: NewPostgresOrderStore(mustDB())}
	api := e.Group("/api/v1")
	{
		api.GET("/orders", h.List)                 // GET /api/v1/orders
		api.GET("/orders/:id", h.Get)              // :id = one segment
		api.POST("/orders", h.Create)
		api.GET("/files/*", h.File)                // * = catch-all
	}
	if err := e.Start(":8080"); err != nil && !errors.Is(err, http.ErrServerClosed) { log.Fatal(err) }
}

// Handler signature: input echo.Context, output error. Returned errors go to HTTPErrorHandler.
func (h *OrderHandler) Get(c echo.Context) error {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil { return echo.NewHTTPError(http.StatusBadRequest, "id must be an integer") }
	order, err := h.store.Find(c.Request().Context(), id) // standard ctx from the request
	if errors.Is(err, ErrNotFound) { return echo.NewHTTPError(http.StatusNotFound, "order not found") }
	if err != nil { return err }                           // unknown errors become 500 in HTTPErrorHandler
	return c.JSON(http.StatusOK, order)                    // c.JSON returns error (write failure)
}

func (h *OrderHandler) List(c echo.Context) error {
	limit, _ := strconv.Atoi(c.QueryParam("limit"))
	if limit <= 0 { limit = 20 }
	orders, err := h.store.List(c.Request().Context(), limit)
	if err != nil { return err }
	return c.JSON(http.StatusOK, orders)
}
```

`e.Pre(...)` middleware runs before routing (good for `middleware.RemoveTrailingSlash()`); `e.Use(...)` runs after a route matched.

## Wiring and config

```go
type Config struct {
	Addr, DatabaseURL, JWTSecret string
	ReadTimeout, WriteTimeout    time.Duration
}

func LoadConfig() Config {
	return Config{Addr: envOr("ADDR", ":8080"), DatabaseURL: mustEnv("DATABASE_URL"), JWTSecret: mustEnv("JWT_SECRET"),
		ReadTimeout: 5 * time.Second, WriteTimeout: 10 * time.Second}
}

func NewServer(cfg Config, store OrderStore) *echo.Echo {
	e := echo.New()
	e.Server.ReadTimeout = cfg.ReadTimeout // e.Server is the underlying *http.Server
	e.Server.WriteTimeout = cfg.WriteTimeout
	e.Server.IdleTimeout = 60 * time.Second
	e.Use(middleware.Recover())
	e.GET("/api/v1/orders/:id", (&OrderHandler{store: store}).Get)
	return e
}

func mustEnv(k string) string {
	v := os.Getenv(k)
	if v == "" { log.Fatalf("missing env %s", k) }
	return v
}
```

Echo has no DI or config-file loader: construct dependencies in `main` (or a `NewServer` factory for tests) and read env/flags yourself.

## Middleware, auth, and error handling

```go
// Custom middleware: echo.MiddlewareFunc wraps the next HandlerFunc; errors flow back up the chain.
func RequestLogger(logger *slog.Logger) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			start := time.Now()
			err := next(c) // handler result, including returned errors
			logger.Info("request", "method", c.Request().Method, "path", c.Request().URL.Path,
				"status", c.Response().Status, "duration", time.Since(start), "err", err)
			return err
		}
	}
}

// Auth middleware: short-circuit by returning a 401 error, which HTTPErrorHandler renders.
func RequireToken(secret string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			if c.Request().Header.Get("Authorization") != "Bearer "+secret {
				return echo.NewHTTPError(http.StatusUnauthorized, "missing or invalid token")
			}
			return next(c)
		}
	}
}
// JWT: v4 moved JWT support to github.com/labstack/echo-jwt/v4
// e.Use(echojwt.WithConfig(echojwt.Config{SigningKey: []byte(cfg.JWTSecret)}))
// Token in a handler: tok, ok := c.Get("user").(*jwt.Token)

type AppError struct { Status int; Code, Message string; Fields map[string]string }
func (e *AppError) Error() string { return e.Message }

// Central error handler: every returned error, NewHTTPError, or panic (via Recover) ends here.
func NewErrorHandler(logger echo.Logger) echo.HTTPErrorHandler {
	return func(err error, c echo.Context) {
		if c.Response().Committed { return } // response already written; nothing to do
		status, code, message := http.StatusInternalServerError, "INTERNAL_ERROR", "unexpected failure"
		var fields map[string]string
		var appErr *AppError
		var httpErr *echo.HTTPError
		switch {
		case errors.As(err, &appErr):
			status, code, message, fields = appErr.Status, appErr.Code, appErr.Message, appErr.Fields
		case errors.As(err, &httpErr):
			status, code, message = httpErr.Code, "HTTP_ERROR", fmt.Sprint(httpErr.Message)
		default:
			logger.Error("unhandled error", "path", c.Request().URL.Path, "err", err) // log 500s, don't leak them
		}
		body := map[string]any{"code": code, "message": message}
		if fields != nil { body["fields"] = fields }
		if c.Request().Method == http.MethodHead { _ = c.NoContent(status); return }
		if err := c.JSON(status, body); err != nil { logger.Error("writing error response failed", "err", err) }
	}
}
```

Per-route middleware: `e.GET("/admin", handler, RequireToken(cfg.JWTSecret))`; group middleware: `admin := e.Group("/admin", RequireToken(cfg.JWTSecret))`.

## Persistence (bring your own store)

```go
// Echo ships no ORM. Use database/sql with pgx, sqlc, GORM, ent, or bun; migrations with goose/golang-migrate.
type OrderStore interface {
	Find(ctx context.Context, id int64) (Order, error)
	Create(ctx context.Context, customerID string, lines []OrderLine) (Order, error)
}
type pgOrderStore struct{ db *sql.DB } // driver: github.com/jackc/pgx/v5/stdlib

func (s *pgOrderStore) Find(ctx context.Context, id int64) (Order, error) {
	var o Order
	err := s.db.QueryRowContext(ctx, `SELECT id, customer_id, status FROM orders WHERE id = $1`, id).
		Scan(&o.ID, &o.CustomerID, &o.Status)
	if errors.Is(err, sql.ErrNoRows) { return Order{}, ErrNotFound }
	return o, err
}

func (s *pgOrderStore) Create(ctx context.Context, customerID string, lines []OrderLine) (Order, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil { return Order{}, err }
	defer tx.Rollback()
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

Because handlers return `error`, store errors can be returned directly and classified in `HTTPErrorHandler` via `errors.Is`/`errors.As`; service-layer translation to `*AppError` keeps handlers clean.

## Binding and validation

```go
type CreateOrderRequest struct {
	CustomerID string      `json:"customer_id" form:"customer_id" query:"customer_id" validate:"required"`
	Lines      []OrderLine `json:"lines" form:"lines" validate:"required,min=1,dive"`
}
type OrderLine struct { SKU string `json:"sku" validate:"required"`; Qty int `json:"qty" validate:"required,min=1"` }

// Adapter implementing echo.Validator (github.com/go-playground/validator/v10)
type Validator struct{ v *validator.Validate }
func NewValidator() *Validator { return &Validator{v: validator.New()} }
func (cv *Validator) Validate(i any) error { return cv.v.Struct(i) }

func (h *OrderHandler) Create(c echo.Context) error {
	var req CreateOrderRequest
	if err := c.Bind(&req); err != nil { // JSON body for POST; query/path for GET/DELETE
		return &AppError{Status: http.StatusBadRequest, Code: "INVALID_REQUEST", Message: err.Error()}
	}
	if err := c.Validate(&req); err != nil { // returns validator.ValidationErrors
		var ve validator.ValidationErrors
		fields := map[string]string{}
		if errors.As(err, &ve) {
			for _, fe := range ve { fields[fe.Field()] = fe.Tag() } // map to API field names in real code
		}
		return &AppError{Status: http.StatusBadRequest, Code: "VALIDATION_FAILED", Message: "invalid order", Fields: fields}
	}
	order, err := h.store.Create(c.Request().Context(), req.CustomerID, req.Lines)
	if err != nil { return err }
	return c.JSON(http.StatusCreated, order)
}
```

A handler serving both `GET` and `POST` with `c.Bind` gets query binding for GET and JSON/form binding for POST automatically; use `c.BindBody`/`json.NewDecoder` when you want only the body.

## Concurrency and graceful shutdown

```go
func Run(e *echo.Echo, addr string) error {
	go func() { if err := e.Start(addr); err != nil && !errors.Is(err, http.ErrServerClosed) { e.Logger.Fatal(err) } }()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM); defer stop()
	<-ctx.Done() // SIGINT/SIGTERM
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second); defer cancel()
	return e.Shutdown(shutdownCtx) // closes listener, waits for active handlers
}

func (h *OrderHandler) CreateAndNotify(c echo.Context) error {
	var req CreateOrderRequest
	if err := c.Bind(&req); err != nil { return err }
	order, err := h.store.Create(c.Request().Context(), req.CustomerID, req.Lines)
	if err != nil { return err }
	// Do not capture c in the goroutine: it is tied to the request lifecycle (response may be committed/reset).
	orderID := order.ID
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second); defer cancel()
		if err := h.notifier.SendReceipt(ctx, orderID); err != nil { slog.Error("receipt failed", "err", err) }
	}()
	return c.JSON(http.StatusAccepted, order)
}
```

Echo's `middleware.Timeout(timeout)` / `TimeoutWithConfig` can bound slow handlers; client cancellation arrives via `c.Request().Context()`.

## Testing

```go
func newTestServer(store OrderStore) *echo.Echo {
	e := echo.New()
	e.Validator = NewValidator()
	e.HTTPErrorHandler = NewErrorHandler(e.Logger)
	h := &OrderHandler{store: store}
	e.GET("/api/v1/orders/:id", h.Get)
	e.POST("/api/v1/orders", h.Create)
	return e
}

func TestGetOrder(t *testing.T) {
	e := newTestServer(&fakeOrderStore{orders: map[int64]Order{42: {ID: 42, Status: "PENDING"}}})
	req := httptest.NewRequest(http.MethodGet, "/api/v1/orders/42", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req) // no network, full router + middleware + error handler
	if rec.Code != http.StatusOK { t.Fatalf("status = %d body = %s", rec.Code, rec.Body.String()) }
}

func TestGetOrderNotFound(t *testing.T) {
	e := newTestServer(&fakeOrderStore{})
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/orders/999", nil))
	if rec.Code != http.StatusNotFound { t.Fatalf("status = %d", rec.Code) }
}

// Handler-only test: construct a context with params, no routing
func TestHandlerParams(t *testing.T) {
	e := echo.New()
	rec := httptest.NewRecorder()
	c := e.NewContext(httptest.NewRequest(http.MethodGet, "/api/v1/orders/7", nil), rec)
	c.SetParamNames("id"); c.SetParamValues("7")
	if err := (&OrderHandler{store: fake}).Get(c); err != nil { t.Fatal(err) }
}
```

Use `e.ServeHTTP` for route-level tests and `e.NewContext` for handler units; `httptest.NewServer(e)` when you need a real client, HTTP/2, or TLS behaviour.

## Unique-syntax / API cheat sheet

| Feature | Syntax | Note |
|---|---|---|
| Server | `e := echo.New()` | `e.Server` is `*http.Server` for timeouts |
| Route | `e.GET("/orders/:id", h.Get)` | `:id` one segment, `*` catch-all |
| Handler | `func(c echo.Context) error` | return errors, don't write them |
| Group | `g := e.Group("/api/v1")`, `g.Use(mw)` | group middleware applies to children |
| Pre middleware | `e.Pre(middleware.RemoveTrailingSlash())` | runs before routing |
| Path/query | `c.Param("id")`, `c.QueryParam("limit")` | strings; parse yourself |
| Bind | `c.Bind(&req)` | JSON/form/query/path by method + content type |
| Validate | `e.Validator = ...`; `c.Validate(&req)` | adapter to validator v10 |
| Response | `return c.JSON(200, obj)` | returns `error` from write |
| Error | `return echo.NewHTTPError(404, "msg")` | rendered by `HTTPErrorHandler` |
| Custom error | `return &AppError{...}` + `errors.As` in handler | one envelope for everything |
| Middleware | `func(next echo.HandlerFunc) echo.HandlerFunc` | returns `echo.MiddlewareFunc` |
| Per-request values | `c.Set("k", v)` / `c.Get("k")` | typed assertion needed |
| Start/shutdown | `e.Start(addr)`, `e.Shutdown(ctx)` | start in goroutine on SIGTERM |
| Test | `e.ServeHTTP(rec, req)` / `e.NewContext(req, rec)` | stdlib `httptest` |

## Deliberately missing

- **No DI, config loader, ORM, or migrations.** Echo is an HTTP layer; persistence and wiring are your choices.
- **No built-in validator.** `e.Validator` is an interface; you supply go-playground/validator (or anything else) and call `c.Validate`.
- **No automatic error envelope.** Echo renders `HTTPError` as `{"message": "..."}` by default; a custom `HTTPErrorHandler` is required for `code`/`fields`.
- **No automatic graceful shutdown.** `e.Start` blocks; you write the signal handling and call `e.Shutdown`.
- **No JWT/OAuth in core.** JWT lives in `echo-jwt/v4`; OAuth2 and sessions are separate modules or your own middleware.
- **No OpenAPI generation in core.** `echo-swagger` and annotation tools are community add-ons.
- **No structured logger by default.** `middleware.Logger()` prints a text line; structured logging is custom middleware with `slog`/`zap`.

## Pitfalls worth internalizing

- **Returning `nil` without writing a response.** A handler that returns `nil` after only setting a status (or nothing) leaves Echo to commit a default 200 empty body; always return the result of `c.JSON`/`c.NoContent`/etc.
- **Writing directly and returning an error.** Setting `c.JSON(500, ...)` manually and also returning an error makes `HTTPErrorHandler` write a second response; either return the error or check `c.Response().Committed`.
- **`c.Bind` on GET vs POST.** `Bind` binds query/path for GET/DELETE and the body for POST/PUT/PATCH; one handler shared by both can silently ignore the JSON body for GET or the query for POST.
- **Validator field names in errors.** `validator.ValidationErrors` reports Go field names (`CustomerID`), not JSON names (`customer_id`); register a tag-name func on the validator.
- **Missing `middleware.Recover()`.** A panic with no Recover middleware drops the connection instead of returning 500.
- **`e.Start` error check.** After `Shutdown`, `Start` returns `http.ErrServerClosed`; treating it as fatal logs noise on every deploy.
- **Timeout middleware does not cancel handlers.** `middleware.Timeout` writes a timeout response but the handler goroutine keeps running unless it respects `c.Request().Context()`.
- **Middleware order.** `Logger` outside `Recover` logs panics as 500s; `RequestID` before logging; `BodyLimit` before handlers reading bodies.
- **Bind errors are generic.** `c.Bind` returns a plain error for bad JSON; wrap it in your `AppError` for a stable machine-readable code.
- **JWT module path.** Recent Echo v4 guides use `github.com/labstack/echo-jwt/v4`; older `middleware.JWT` snippets are removed and won't compile.
