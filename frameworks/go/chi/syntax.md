---
title: Chi Syntax
type: framework
status: draft
confidence: medium
sources:
  - https://go-chi.io/#/pages/getting_started
  - https://pkg.go.dev/github.com/go-chi/chi/v5
  - https://github.com/go-chi/chi
tags: [frameworks, go, chi, syntax]
created: 2026-12-23
updated: 2026-12-23
---

# Chi syntax

Chi is a **router and middleware library for `net/http`** — not a framework. There is no `chi.Context` parameter, no binding, no JSON helper, no error handler: a chi handler is exactly `http.HandlerFunc` (`func(http.ResponseWriter, *http.Request)`), routes are registered on a `chi.Router` (`chi.NewRouter()`), URL parameters are read with `chi.URLParam(r, "id")`, and middleware is the standard `func(http.Handler) http.Handler`. Everything else — JSON encoding/decoding, validation, error envelopes, persistence — is plain Go you write (or library code you add). Current line is **chi v5** (`github.com/go-chi/chi/v5`, Go 1.20+ recommended), with no dependencies outside the standard library.

## Brief history / versions

- **2015** — Peter Kieltyka (author of Goji) creates chi as a lightweight, idiomatic router for `net/http`.
- **2016–2018 — v1 → v3** — Radix-tree routing, middleware chain, subrouters, `chi.URLParam`; chi becomes a common stdlib-first choice.
- **2020 — v4** — Go modules, `chi.Router` interface refined, expanded middleware package.
- **2021 — v5.0** — Go 1.16+ baseline, router optimizations, `chi.Walk`, `middleware.Heartbeat`, improved `Route`/`Mount`; API stable through 5.2.x.
- **2024/25 — v5.2.x** — Continued maintenance; Go 1.22 `ServeMux` pattern routing exists as an alternative, chi remains the go-to for subrouters/middleware without leaving `net/http`.

## Feature overview

- **Routing:** `chi.NewRouter()` → `chi.Router`; `r.Get/Post/Put/Patch/Delete/Head/Options/Connect/Trace`, `r.Handle`, `r.Method`, `r.MethodFunc`; patterns `/orders/{id}`, regex `/orders/{id:[0-9]+}`, wildcard `/files/*`; `chi.URLParam(r, "id")`; `r.Route("/api/v1", func(r chi.Router) { ... })`, `r.Mount("/admin", sub)`, `r.Group(...)`, `r.With(mw)`; `r.NotFound(...)`, `r.MethodNotAllowed(...)`, `chi.Walk(r, ...)`.
- **Middleware:** stdlib-signature `func(http.Handler) http.Handler`; `r.Use(...)` applies to routes registered afterwards. Built-ins in `chi/v5/middleware`: `RequestID`, `RealIP`, `Logger`, `Recoverer`, `Timeout`, `Throttle`, `Compress`, `GetHead`, `Heartbeat`, `Profiler`, `NoCache`, `AllowContentType`, `CleanPath`, `StripSlashes`, `RedirectSlashes`, `RequestSize`; any third-party `net/http` middleware works.
- **Sibling modules (`go-chi/*`):** `render` (JSON/XML/HTML/plain responders, `DecodeJSON`), `cors`, `httprate`, `jwtauth`, `docgen`.
- **Operations:** `chi.Router` implements `http.Handler`, so `http.Server`, `httptest`, `Shutdown`, TLS/HTTP2, and `otelhttp`/`promhttp` all apply directly. Go 1.22 `http.ServeMux` (`GET /orders/{id}`, `r.PathValue("id")`) is the zero-dependency alternative for simple routing.

## Outline

- Bootstrap and routing · Subrouters, groups, middleware · Wiring and config · Persistence · JSON/validation/error helpers · Timeouts and graceful shutdown · Testing · Cheat sheet · Missing · Pitfalls

## Bootstrap and routing

```go
package main

import (
	"log"
	"net/http"
	"time"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type OrderHandler struct{ store OrderStore; logger *slog.Logger }

func main() {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)                 // adds X-Request-Id and request ID to the context
	r.Use(middleware.RealIP)                    // rewrites RemoteAddr from X-Forwarded-For/X-Real-IP
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)                 // panics -> 500 instead of crashing the process
	r.Use(middleware.Timeout(15 * time.Second)) // cancels r.Context() after 15s; handler must respect it

	h := &OrderHandler{store: NewPgOrderStore(mustDB()), logger: slog.Default()}
	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/orders", h.List)                // GET /api/v1/orders
		r.Post("/orders", h.Create)
		r.Route("/orders/{id}", func(r chi.Router) {
			r.Get("/", h.Get)                   // GET /api/v1/orders/{id}
			r.Delete("/", h.Delete)
		})
		r.Get("/files/*", h.File)               // wildcard: chi.URLParam(r, "*")
	})
	r.NotFound(func(w http.ResponseWriter, r *http.Request) { writeError(w, 404, "NOT_FOUND", "no such endpoint") })

	srv := &http.Server{Addr: ":8080", Handler: r, ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout: 15 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 60 * time.Second}
	log.Fatal(srv.ListenAndServe())             // or use graceful shutdown below
}

// Plain http.HandlerFunc: chi adds nothing to the signature.
func (h *OrderHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64) // "{id}" -> URLParam(r, "id")
	if err != nil { writeError(w, 400, "INVALID_ID", "id must be an integer"); return }
	order, err := h.store.Find(r.Context(), id) // request context carries cancellation/timeout
	if errors.Is(err, ErrNotFound) { writeError(w, 404, "ORDER_NOT_FOUND", "order not found"); return }
	if err != nil {
		h.logger.Error("find order", "id", id, "err", err)
		writeError(w, 500, "INTERNAL_ERROR", "unexpected failure"); return
	}
	writeJSON(w, http.StatusOK, order)
}

func (h *OrderHandler) List(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit")) // net/http query access
	if limit <= 0 { limit = 20 }
	orders, err := h.store.List(r.Context(), limit)
	if err != nil { h.logger.Error("list orders", "err", err); writeError(w, 500, "INTERNAL_ERROR", "unexpected failure"); return }
	writeJSON(w, http.StatusOK, orders)
}
```

## Subrouters, groups, and middleware

```go
func RequireToken(token string) func(http.Handler) http.Handler { // standard net/http middleware shape
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Authorization") != "Bearer "+token {
				writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "missing or invalid token")
				return                                                 // do not call next: request stops here
			}
			next.ServeHTTP(w, r)                                   // continue the chain
		})
	}
}

func OrderRoutes(h *OrderHandler, adminToken string) chi.Router {
	r := chi.NewRouter()
	r.Get("/", h.List)                                             // mounted under /api/v1/orders
	r.Post("/", h.Create)
	r.Group(func(r chi.Router) {                                   // same prefix, extra middleware for these routes only
		r.Use(RequireToken(adminToken))
		r.Delete("/{id}", h.Delete)
	})
	r.With(middleware.AllowContentType("application/json")).Post("/bulk", h.BulkCreate) // one-route middleware
	return r
}

func buildRouter(h *OrderHandler, adminToken string) chi.Router {
	r := chi.NewRouter()
	r.Use(middleware.RequestID, middleware.Recoverer, middleware.Timeout(15*time.Second))
	r.Mount("/api/v1/orders", OrderRoutes(h, adminToken))           // mount a subrouter at a prefix
	r.Group(func(r chi.Router) {
		r.Use(RequireToken(adminToken))
		r.Get("/admin/stats", h.Stats)
	})
	r.Handle("/metrics", metricsHandler())                          // net/http handlers work directly
	r.Mount("/debug", middleware.Profiler())                        // pprof endpoints behind your chosen auth
	return r
}
```

`r.Use` only affects routes registered **after** the call on that router; that ordering rule is the main subtlety in chi middleware.

## Wiring and config

```go
type Config struct { Addr, DatabaseURL, AdminToken string }

func LoadConfig() Config {
	return Config{Addr: envOr("ADDR", ":8080"), DatabaseURL: mustEnv("DATABASE_URL"), AdminToken: mustEnv("ADMIN_TOKEN")}
}

// Dependencies are plain structs; the router is just another function returning http.Handler.
type App struct { cfg Config; logger *slog.Logger; orders OrderStore }

func (a *App) Handler() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID, middleware.Recoverer)
	h := &OrderHandler{store: a.orders, logger: a.logger}
	r.Route("/api/v1", func(r chi.Router) { r.Get("/orders/{id}", h.Get) })
	return r
}

func envOr(k, def string) string { if v := os.Getenv(k); v != "" { return v }; return def }
func mustEnv(k string) string {
	v := os.Getenv(k)
	if v == "" { log.Fatalf("missing env %s", k) }
	return v
}
```

Configuration is environment variables/flags or your choice of library; chi has no config loader and no DI container.

## Persistence (bring your own store)

```go
// database/sql + pgx stdlib driver, pgxpool, sqlc, GORM, ent, or bun all work unchanged.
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

Migrations via `goose`, `golang-migrate`, or `Atlas`; chi has no schema tooling.

## JSON, validation, and error helpers (you write them)

```go
type ErrorResponse struct {
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Fields  map[string]string `json:"fields,omitempty"`
}
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil { slog.Error("encode response", "err", err) }
}
func writeError(w http.ResponseWriter, status int, code, msg string) {
	writeJSON(w, status, ErrorResponse{Code: code, Message: msg})
}

// Generic strict JSON decoder: one JSON value, unknown fields rejected, body capped at 1 MB.
func decodeJSON[T any](w http.ResponseWriter, r *http.Request) (T, bool) {
	var v T
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20) // cap body size; *http.MaxBytesError signals 413
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&v); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "malformed request body"); return v, false
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF { // trailing data after the first value
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "body must contain a single JSON object"); return v, false
	}
	return v, true
}

type CreateOrderRequest struct {
	CustomerID string      `json:"customer_id" validate:"required"`
	Lines      []OrderLine `json:"lines" validate:"required,min=1,dive"`
}
type OrderLine struct { SKU string `json:"sku" validate:"required"`; Qty int `json:"qty" validate:"required,min=1"` }
var validate = validator.New(validator.WithRequiredStructEnabled())

func (h *OrderHandler) Create(w http.ResponseWriter, r *http.Request) {
	req, ok := decodeJSON[CreateOrderRequest](w, r)
	if !ok { return }
	if err := validate.Struct(req); err != nil { // go-playground/validator, called by hand
		var ve validator.ValidationErrors
		fields := map[string]string{}
		if errors.As(err, &ve) { for _, fe := range ve { fields[fe.Field()] = fe.Tag() } }
		writeJSON(w, 422, ErrorResponse{Code: "VALIDATION_FAILED", Message: "invalid order", Fields: fields}); return
	}
	order, err := h.store.Create(r.Context(), req.CustomerID, req.Lines)
	if err != nil { h.logger.Error("create order", "err", err); writeError(w, 500, "INTERNAL_ERROR", "unexpected failure"); return }
	writeJSON(w, http.StatusCreated, order)
}
```

Because chi has no error pipeline, every handler owns its error-to-status mapping (or you build a small helper like the above).

## Async, timeouts, and graceful shutdown

```go
func (h *OrderHandler) CreateAndNotify(w http.ResponseWriter, r *http.Request) {
	req, ok := decodeJSON[CreateOrderRequest](w, r)
	if !ok { return }
	order, err := h.store.Create(r.Context(), req.CustomerID, req.Lines)
	if err != nil { writeError(w, 500, "INTERNAL_ERROR", "unexpected failure"); return }

	// Every request already runs in its own goroutine (net/http). For background work, copy the values
	// you need first; do not use r.Context() after the handler returns (it is canceled when the request ends).
	orderID, requestID := order.ID, middleware.GetReqID(r.Context())
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second); defer cancel()
		if err := h.notifier.SendReceipt(ctx, orderID); err != nil {
			h.logger.Error("receipt failed", "order", orderID, "requestId", requestID, "err", err)
		}
	}()
	writeJSON(w, http.StatusAccepted, order)
}

func run(srv *http.Server) error {
	errCh := make(chan error, 1)
	go func() { if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) { errCh <- err } }()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM); defer stop()
	select {
	case err := <-errCh: return err
	case <-ctx.Done():
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second); defer cancel()
	return srv.Shutdown(shutdownCtx) // stop accepting, wait for in-flight requests
}
```

`middleware.Timeout(d)` wraps the request context with a deadline and writes a 504 when it expires; the handler must check `r.Context().Err()` or pass `r.Context()` to DB/HTTP calls for the timeout to actually stop work.

## Testing

```go
func testRouter(store OrderStore) http.Handler {
	h := &OrderHandler{store: store, logger: slog.Default()}
	r := chi.NewRouter()
	r.Use(middleware.Recoverer)
	r.Route("/api/v1", func(r chi.Router) { r.Get("/orders/{id}", h.Get) })
	r.NotFound(func(w http.ResponseWriter, r *http.Request) { writeError(w, 404, "NOT_FOUND", "no such endpoint") })
	return r
}

func TestGetOrder(t *testing.T) {
	h := testRouter(&fakeOrderStore{orders: map[int64]Order{42: {ID: 42, Status: "PENDING"}}})
	req := httptest.NewRequest(http.MethodGet, "/api/v1/orders/42", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req) // router is just an http.Handler
	if rec.Code != http.StatusOK { t.Fatalf("status = %d body = %s", rec.Code, rec.Body.String()) }
	var got Order
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil { t.Fatal(err) }
	if got.ID != 42 { t.Fatalf("id = %d", got.ID) }
}

func TestWithTestServer(t *testing.T) {
	ts := httptest.NewServer(testRouter(&fakeOrderStore{})) // real HTTP client behaviour
	defer ts.Close()
	resp, err := http.Get(ts.URL + "/api/v1/orders/999")
	if err != nil { t.Fatal(err) }
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound { t.Fatalf("status = %d", resp.StatusCode) }
}
```

Chi routers implement `http.Handler`, so `httptest.NewRequest` + `httptest.NewRecorder` and `httptest.NewServer` work without any framework-specific test helpers.

## Unique-syntax / API cheat sheet

| Feature | Syntax | Note |
|---|---|---|
| Router | `chi.NewRouter()` | implements `http.Handler`; zero external deps |
| Route | `r.Get("/orders/{id}", h.Get)` | `http.HandlerFunc`, not a chi-specific handler |
| Path param | `chi.URLParam(r, "id")` | regex: `{id:[0-9]+}`; wildcard: `*` |
| Nested paths | `r.Route("/api/v1", func(r chi.Router) { ... })` | subrouter with shared prefix |
| Mount | `r.Mount("/admin", adminRouter)` | mounts any `http.Handler`/chi router |
| Group | `r.Group(func(r chi.Router) { r.Use(auth); ... })` | inline routes with extra middleware |
| Single-route mw | `r.With(mw).Get("/orders", h.List)` | no group needed |
| Middleware | `func(http.Handler) http.Handler` | stdlib-compatible; any 3rd-party mw works |
| Built-in mw | `middleware.RequestID`, `RealIP`, `Logger`, `Recoverer`, `Timeout`, `Throttle`, `Compress`, `Profiler` | `github.com/go-chi/chi/v5/middleware` |
| Request ID | `middleware.GetReqID(r.Context())` | set by `middleware.RequestID` |
| Custom 404/405 | `r.NotFound(...)`, `r.MethodNotAllowed(...)` | by default `http.NotFound` |
| Inspect routes | `chi.Walk(r, func(method, route string, h http.Handler, mws ...) error { ... })` | debug/route listing |
| Render (optional) | `github.com/go-chi/render` | separate module, not in chi v5 |
| Test | `h.ServeHTTP(rec, req)`, `httptest.NewServer(h)` | standard library only |

## Deliberately missing

- **No JSON binding or response helpers.** No `c.JSON`, no `Bind`; `encoding/json` or the separate `go-chi/render` module is your layer.
- **No validation.** No struct-tag validation hook; add go-playground/validator and call it yourself.
- **No centralized error handler.** Handlers write status codes and bodies directly; error envelopes are a helper convention.
- **No dependency injection, config loader, ORM, or migrations.** Chi is a router plus middleware, nothing more.
- **No OpenAPI generation or API docs.** Hand-written specs or external tools only.
- **No framework-specific context.** Values live in the standard `context.Context`; there is no `chi.Context` passed into handlers.
- **No built-in test harness or `app.Test`.** Use `net/http/httptest` directly.
- **No automatic graceful shutdown or server timeouts.** `http.Server` is yours to configure and shut down.

## Pitfalls worth internalizing

- **`r.Use` ordering.** Middleware only applies to routes registered after `Use` on that router; adding `r.Use` after routes silently does nothing for them.
- **Route conflicts panic at registration.** Conflicting wildcard/param patterns (e.g., `/files/*` alongside `/files/{name}` at the same level, or duplicate patterns) panic when the router is built.
- **`Route` vs `Mount` trailing slashes.** `r.Route("/orders/{id}", ...)` with `r.Get("/", ...)` matches `GET /orders/42` and `/orders/42/`; `Mount` attaches a handler at a prefix with its own routing rules. Mixing them up yields 404s.
- **Context values in `URLParam`.** `chi.URLParam(r, "id")` reads from `r.Context()`; replacing the request context with `context.Background()` loses the route context.
- **`middleware.RealIP` trusts headers.** It rewrites `RemoteAddr` from `X-Forwarded-For`/`X-Real-IP`; behind multiple proxies or without one this can be spoofed or wrong. Only use it behind a trusted proxy.
- **`middleware.Timeout` does not stop handlers.** It cancels the request context and returns a 504, but the handler goroutine keeps running unless it respects `r.Context()`.
- **No default body limit.** `json.NewDecoder(r.Body)` reads unlimited input; wrap with `http.MaxBytesReader` (as in `decodeJSON`).
- **Raw net/http error handling.** There is no central error middleware: forgetting to write a response leaves a 200 with an empty body, and double-writing after `WriteHeader` logs superfluous header warnings.
- **Custom 404/405 must be set on the router that receives the request.** Setting `r.NotFound` on a subrouter only covers misses inside that subrouter.
- **Chi vs Go 1.22 `ServeMux`.** For simple method+param routing, `GET /orders/{id}` with `r.PathValue("id")` is enough; chi remains useful for groups, mounting, regex params, and middleware chains.
