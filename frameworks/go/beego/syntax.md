---
title: Beego Syntax
type: framework
status: draft
confidence: medium
sources:
  - https://github.com/beego/beego
  - https://github.com/beego/beedoc
  - https://pkg.go.dev/github.com/beego/beego/v2/server/web
tags: [frameworks, go, beego, syntax]
created: 2026-12-23
updated: 2026-12-23
---

# Beego syntax

Beego is Go's **full-stack, MVC-style web framework** — the Go analogy to Django or Rails — and its syntax shows it. Beego v2 (`github.com/beego/beego/v2`) is modular: `server/web` (routing, controllers, config, filters, sessions), `client/orm`, `core/config`, `core/logs`, `core/validation`, plus cache, task, and i18n. You can write functional routes (`web.Get("/x", func(ctx *context.Context) { ... })`), classic controllers embedding `web.Controller` with `Get()`/`Post()`, annotation routers (`// @router /orders/:id [get]` + `web.Include`), or v2's method-expression routers (`web.CtrlGet`). Configuration lives in `conf/app.conf` and package-level globals (`web.BConfig`, `web.AppConfig`). Current major is v2.x (v2.0 in 2021; v2.3.x current).

## Brief history / versions

- **2012** — astaxie (谢孟军) starts Beego, inspired by Tornado, Sinatra, and Flask; it becomes one of the earliest popular Go web frameworks, especially in China.
- **2013–2014 — v1.0–1.4** — MVC controllers, annotation router, Beego ORM, sessions, filters, `bee` CLI (`bee new`, `bee api`, `bee run`, `bee pack`).
- **2015–2020 — v1.5–1.12** — Namespaces, context package, ORM relations/transactions, graceful shutdown, admin service, cache/i18n/logs modules.
- **2021 — v2.0** — Major modularization: `server/web`, `core`, `client/orm`, `adapter`, `task`; new `*context.Context`; `web.Run()`; thread-safe ORM (`Ormer` stateless, `TxOrm` for transactions); Go module path `/v2`.
- **2022–2025 — v2.1–v2.3** — Automatic parameter handling, method-expression routers (`web.CtrlGet`), filter chains (`web.InsertFilterChain`), session/config fixes, Go 1.18+ support. Still v2; v1 is legacy.

## Feature overview

- **Routing & MVC:** functional routers `web.Get/Post/Put/Delete/Any(path, func(*context.Context))`, `web.Handler(path, http.Handler)`; controllers `web.Router("/path/:id", &Controller{}, "get:Get;post:Create")`; annotation routers (`// @router /path [get]` + `web.Include`); namespaces `web.NewNamespace("/v1", web.NSBefore(...), web.NSRouter(...))` + `web.AddNamespace`; v2 `web.CtrlGet("/ping", (*C).Ping)` and automatic parameter binding/return rendering.
- **Config & filters:** `conf/app.conf` via `web.AppConfig.String/DefaultString/DefaultInt`; `web.BConfig` for server/web settings (`Listen.HTTPPort`, `CopyRequestBody`, `RunMode`, session, admin service); `web.InsertFilter(pattern, pos, func(*context.Context), opts...)` with positions `BeforeStatic/BeforeRouter/BeforeExec/AfterExec/FinishRouter` and `web.WithReturnOnOutput(true)`; `web.InsertFilterChain` for around-filters; built-in prometheus/opentracing filter chains; session, cache, logs, i18n, task modules; `bee` CLI.
- **Data:** `client/orm` — `orm.RegisterModel`, `orm.RegisterDataBase`, `orm.NewOrm()`, `QueryTable(...).Filter(...)`, `Insert`, `Read`, `Update`, `Delete`, `TxOrm` transactions, `RunSyncdb`; raw SQL via `Ormer.Raw`; migrations external or `RunSyncdb` in dev; `encoding/json`/`ServeJSON`.
- **Operations:** `web.Run()`/`web.Run(":8080")`, graceful shutdown via `web.BConfig.Listen.Graceful`, optional admin service (`EnableAdmin`, port 8088) with health/metrics/profiler, auto API docs (`EnableDocs`).

## Outline

- Bootstrap/config/routing · Controllers and JSON · ORM · Filters/auth · Validation and errors · Async and shutdown · Testing · Cheat sheet · Missing · Pitfalls

## Bootstrap, config, and routing

```go
package main

import (
	"github.com/beego/beego/v2/client/orm"
	"github.com/beego/beego/v2/server/web"
	"github.com/beego/beego/v2/server/web/context"
	_ "github.com/lib/pq" // PostgreSQL driver for Beego ORM
)

type Order struct {
	Id         int64  `orm:"pk;auto"` // auto-increment primary key
	CustomerID string `orm:"column(customer_id)"`
	Status     string
}
func (Order) TableName() string { return "orders" } // default would be "order" (reserved word)

func init() {
	orm.RegisterModel(new(Order)) // models must be registered before NewOrm
	orm.RegisterDataBase("default", "postgres", web.AppConfig.DefaultString("dburl", ""))
	web.BConfig.CopyRequestBody = true // makes ctx.Input.RequestBody available
	web.BConfig.Listen.Graceful = true // web.Run handles SIGINT/SIGTERM gracefully
}

func main() {
	store := NewOrmOrderStore()

	// Functional routers: closures capture dependencies, no controller struct needed
	web.Get("/api/v1/orders/:id", func(ctx *context.Context) {
		id, err := strconv.ParseInt(ctx.Input.Param(":id"), 10, 64) // ":id" from the route pattern
		if err != nil { writeJSON(ctx, 400, ErrorResponse{Code: "INVALID_ID", Message: "id must be an integer"}); return }
		order, err := store.Find(ctx.Request.Context(), id)
		if errors.Is(err, orm.ErrNoRows) { writeJSON(ctx, 404, ErrorResponse{Code: "ORDER_NOT_FOUND", Message: "order not found"}); return }
		if err != nil { writeJSON(ctx, 500, ErrorResponse{Code: "INTERNAL_ERROR", Message: "unexpected failure"}); return }
		writeJSON(ctx, 200, order)
	})

	// Controller router: method mapping "get:Get;post:Create" (see next section)
	web.Router("/api/v1/orders", &OrderController{Store: store}, "post:Create")
	web.Run() // reads conf/app.conf (httpport, runmode, ...)
}
```

`conf/app.conf`: `appname = shop`, `httpport = 8080`, `runmode = prod`, `dburl = postgres://shop:secret@localhost:5432/shop?sslmode=disable`.

## Controllers and JSON responses

```go
// v2 controllers embed web.Controller; method names match HTTP verbs by convention (Get, Post, Put, Delete)
type OrderController struct {
	web.Controller
	Store OrderStore
}

func (c *OrderController) Get() { // GET /api/v1/orders/:id
	id, _ := strconv.ParseInt(c.Ctx.Input.Param(":id"), 10, 64)
	order, err := c.Store.Find(c.Ctx.Request.Context(), id)
	if err != nil {
		c.Ctx.Output.SetStatus(404)
		c.Data["json"] = ErrorResponse{Code: "ORDER_NOT_FOUND", Message: "order not found"}
		c.ServeJSON() // writes c.Data["json"] as application/json; call return after it
		return
	}
	c.Data["json"] = order
	c.ServeJSON() // does not stop execution by itself: always return
}

func (c *OrderController) Create() {
	var req CreateOrderRequest
	if err := json.NewDecoder(c.Ctx.Request.Body).Decode(&req); err != nil { // decode the body yourself; no validation hook here
		c.Ctx.Output.SetStatus(400)
		c.Data["json"] = ErrorResponse{Code: "INVALID_JSON", Message: "malformed request body"}
		c.ServeJSON(); return
	}
	order, err := c.Store.Create(c.Ctx.Request.Context(), req.CustomerID)
	if err != nil {
		c.Ctx.Output.SetStatus(500)
		c.Data["json"] = ErrorResponse{Code: "INTERNAL_ERROR", Message: "unexpected failure"}
		c.ServeJSON(); return
	}
	c.Ctx.Output.SetStatus(201)
	c.Data["json"] = order
	c.ServeJSON()
}

// Annotation router (alternative): register with web.Include(&OrderController{}) and comment the method
// @router /api/v1/orders/:id [get]
func (c *OrderController) GetOne() { /* ... */ }
```

Functional handlers are the easiest way to inject per-request dependencies; controllers are created by Beego from the struct you register, so injected fields must be set on that value before routing or resolved in `Prepare()`.

## ORM and transactions

```go
type OrderLine struct {
	Id      int64  `orm:"pk;auto"`
	OrderID int64  `orm:"column(order_id)"`
	SKU     string `orm:"size(64)"`
	Qty     int
}
type OrderStore interface {
	Find(ctx context.Context, id int64) (Order, error)
	Create(ctx context.Context, customerID string) (Order, error)
}
type ormOrderStore struct{}
func NewOrmOrderStore() OrderStore { return &ormOrderStore{} }

// v2 Ormer is stateless and safe for concurrent use; create one per operation (NewOrm is cheap).
func (s *ormOrderStore) Find(ctx context.Context, id int64) (Order, error) {
	o := orm.NewOrm()
	var order Order
	err := o.QueryTable(new(Order)).Filter("Id", id).One(&order) // SELECT ... WHERE id = ?
	if err != nil { return Order{}, err }                        // orm.ErrNoRows when missing
	return order, nil
}

func (s *ormOrderStore) Create(ctx context.Context, customerID string) (Order, error) {
	o := orm.NewOrm()
	tx, err := o.Begin() // v2: returns TxOrm (stateful, discard after commit/rollback)
	if err != nil { return Order{}, err }
	defer tx.Rollback() // no-op after Commit

	order := Order{CustomerID: customerID, Status: "PENDING"}
	if _, err := tx.Insert(&order); err != nil { return Order{}, err } // Id populated from RETURNING/LastInsertId
	if _, err := tx.Insert(&OrderLine{OrderID: order.Id, SKU: "SKU-1", Qty: 1}); err != nil { return Order{}, err }
	if err := tx.Commit(); err != nil { return Order{}, err }
	return order, nil
}
```

Schema: `orm.RunSyncdb("default", false, true)` creates/alters tables from registered models (use `force=false`; never in production), or manage SQL migrations yourself. `orm.Debug = true` logs SQL in development.

## Filters, auth, and middleware

```go
// FilterFunc is func(*context.Context). Filters run at fixed positions in the request lifecycle:
// web.BeforeStatic, web.BeforeRouter, web.BeforeExec, web.AfterExec, web.FinishRouter.
func RequestIDFilter(ctx *context.Context) {
	id := ctx.Request.Header.Get("X-Request-Id")
	if id == "" { id = uuid.NewString() }
	ctx.Input.SetData("requestId", id) // per-request scratch data, read back with GetData
	ctx.Output.Header("X-Request-Id", id)
}

func RequireAdmin(token string) web.FilterFunc {
	return func(ctx *context.Context) {
		if ctx.Request.Header.Get("Authorization") != "Bearer "+token {
			writeJSON(ctx, 401, ErrorResponse{Code: "UNAUTHORIZED", Message: "missing or invalid token"})
			// WithReturnOnOutput(true) means the chain stops once a response body has been written.
		}
	}
}

func init() {
	web.InsertFilter("/*", web.BeforeRouter, RequestIDFilter)
	web.InsertFilter("/*", web.BeforeExec, RequireAdmin("secret"), web.WithReturnOnOutput(true))
}

// Filter chains wrap the rest of the chain: code before next(ctx) runs inbound, code after runs outbound.
func TimingFilter() web.FilterChain {
	return func(next web.FilterFunc) web.FilterFunc {
		return func(ctx *context.Context) {
			start := time.Now()
			next(ctx) // must call next or the request stops here
			ctx.Output.Header("X-Response-Time", time.Since(start).String())
		}
	}
}
// web.InsertFilterChain("/*", TimingFilter())
// Namespaces group routes with their own filters: web.NewNamespace("/v1", web.NSBefore(auth), web.NSRouter(...))
```

Beego filters use the global `context.Context` (Beego's own type, not `context.Context`) and must be inserted before `web.Run()`.

## Validation and error responses

```go
type CreateOrderRequest struct {
	CustomerID string      `json:"customer_id"`
	Lines      []OrderLine `json:"lines"`
}
type ErrorResponse struct {
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Fields  map[string]string `json:"fields,omitempty"`
}

func validateCreate(req CreateOrderRequest) map[string]string {
	fields := map[string]string{}
	if strings.TrimSpace(req.CustomerID) == "" { fields["customer_id"] = "required" }
	if len(req.Lines) == 0 { fields["lines"] = "at least one line is required" }
	for i, l := range req.Lines {
		if l.SKU == "" { fields[fmt.Sprintf("lines[%d].sku", i)] = "required" }
		if l.Qty < 1 { fields[fmt.Sprintf("lines[%d].qty", i)] = "must be >= 1" }
	}
	return fields
}

func writeJSON(ctx *context.Context, status int, v any) {
	ctx.Output.SetStatus(status)
	ctx.Output.Header("Content-Type", "application/json; charset=utf-8")
	_ = ctx.Output.JSON(v, false, false) // (data, indent, encoding) — no HTML escaping
}

func createOrder(ctx *context.Context, store OrderStore) {
	var req CreateOrderRequest
	if err := json.NewDecoder(ctx.Request.Body).Decode(&req); err != nil {
		writeJSON(ctx, 400, ErrorResponse{Code: "INVALID_JSON", Message: "malformed request body"}); return
	}
	if fields := validateCreate(req); len(fields) > 0 {
		writeJSON(ctx, 422, ErrorResponse{Code: "VALIDATION_FAILED", Message: "invalid order", Fields: fields}); return
	}
	order, err := store.Create(ctx.Request.Context(), req.CustomerID)
	if err != nil { writeJSON(ctx, 500, ErrorResponse{Code: "INTERNAL_ERROR", Message: "unexpected failure"}); return }
	writeJSON(ctx, 201, order)
}
```

Beego has no exception/error pipeline like Echo's `HTTPErrorHandler`; each handler writes its own status and envelope. Controllers can call `c.Abort("404")` to trigger Beego's error page, but JSON APIs usually write directly as above.

## Async work and graceful shutdown

```go
func createAndNotify(ctx *context.Context, store OrderStore, notifier Notifier) {
	var req CreateOrderRequest
	if err := json.NewDecoder(ctx.Request.Body).Decode(&req); err != nil {
		writeJSON(ctx, 400, ErrorResponse{Code: "INVALID_JSON", Message: "malformed request body"}); return
	}
	order, err := store.Create(ctx.Request.Context(), req.CustomerID)
	if err != nil { writeJSON(ctx, 500, ErrorResponse{Code: "INTERNAL_ERROR", Message: "unexpected failure"}); return }

	// net/http gives each request its own goroutine. For background work, extract plain values first;
	// Beego's *context.Context is pooled and invalid after the handler returns.
	orderID, requestID := order.Id, ctx.Input.GetData("requestId")
	go func() {
		bg, cancel := context.WithTimeout(context.Background(), 30*time.Second); defer cancel()
		if err := notifier.SendReceipt(bg, orderID, fmt.Sprint(requestID)); err != nil {
			logs.Error("receipt failed: %v", err) // github.com/beego/beego/v2/core/logs
		}
	}()
	writeJSON(ctx, 202, order)
}
// main: web.BConfig.Listen.Graceful = true; web.Run() handles SIGINT/SIGTERM and waits for in-flight requests.
// web.BConfig.Listen.EnableAdmin = true exposes /healthcheck, /metrics, /profiler on port 8088.
```

## Testing

```go
func initTestApp() {
	// Beego is built around package-level global state (BeeApp, BConfig, routes, ORM registry).
	web.BConfig.CopyRequestBody = true
	web.BConfig.RunMode = web.PROD
	store := &fakeOrderStore{orders: map[int64]Order{42: {Id: 42, Status: "PENDING"}}}
	web.Get("/api/v1/orders/:id", func(ctx *context.Context) {
		id, _ := strconv.ParseInt(ctx.Input.Param(":id"), 10, 64)
		order, err := store.Find(ctx.Request.Context(), id)
		if err != nil { writeJSON(ctx, 404, ErrorResponse{Code: "ORDER_NOT_FOUND", Message: "order not found"}); return }
		writeJSON(ctx, 200, order)
	})
}

func TestGetOrder(t *testing.T) {
	initTestApp()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/orders/42", nil)
	rec := httptest.NewRecorder()
	web.BeeApp.Handlers.ServeHTTP(rec, req) // global app handler: no port, no web.Run()
	if rec.Code != http.StatusOK { t.Fatalf("status = %d body = %s", rec.Code, rec.Body.String()) }
	var got Order
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil { t.Fatal(err) }
	if got.Id != 42 { t.Fatalf("id = %d", got.Id) }
}
```

Because routes and config are global, tests that register routes interfere with each other; register once in `TestMain`, test handler functions directly with a constructed Beego context, or keep one Beego test package per process.

## Unique-syntax / API cheat sheet

| Feature | Syntax | Note |
|---|---|---|
| Functional route | `web.Get("/orders/:id", func(ctx *context.Context) { ... })` | closure captures dependencies |
| Controller route | `web.Router("/orders/:id", &C{}, "get:Get;post:Create")` | controller created from the struct value |
| Annotation route | `// @router /orders/:id [get]` + `web.Include(&C{})` | source parsed in dev mode; `URLMapping()` optional |
| Path param | `ctx.Input.Param(":id")` / `c.Ctx.Input.Param(":id")` | colon included in the key |
| Query param | `ctx.Input.Query("limit")` | also `c.GetString("limit")` in controllers |
| Config | `web.AppConfig.DefaultString("dburl", "")` | reads `conf/app.conf`; `web.BConfig` for server settings |
| Entry point | `web.Run()` / `web.Run(":8080")` | reads `httpport`; graceful with `Listen.Graceful` |
| Filter | `web.InsertFilter("/*", web.BeforeExec, fn, web.WithReturnOnOutput(true))` | `FilterFunc func(*context.Context)` |
| Filter chain | `web.InsertFilterChain("/*", func(next web.FilterFunc) web.FilterFunc { ... })` | around-filters |
| ORM model | `orm.RegisterModel(new(Order))`, `TableName() string` | tags: `orm:"pk;auto"`, `orm:"column(x)"` |
| ORM query | `o.QueryTable(new(Order)).Filter("Id", id).One(&order)` | `orm.ErrNoRows` when missing |
| Transaction | `tx, err := o.Begin(); defer tx.Rollback(); tx.Insert(&x); tx.Commit()` | `TxOrm` is stateful; `Ormer` is stateless |
| JSON in controller | `c.Data["json"] = v; c.ServeJSON()` | does not return; add `return` |
| JSON in filter/func | `ctx.Output.JSON(v, false, false)` | or marshal + `ctx.Output.Body` |
| Test | `web.BeeApp.Handlers.ServeHTTP(rec, req)` | global app state |

## Deliberately missing

- **No DI container.** Controllers are created by Beego from registered structs; dependencies are package globals, fields on the registered value, or closures in functional routes.
- **No first-class functional error pipeline.** No `HTTPErrorHandler` equivalent; handlers write status and body themselves (or use controller `Abort`).
- **No built-in validation hook in binding.** Use `core/validation` or a third-party validator and call it manually; JSON decoding is `encoding/json` or manual controller helpers.
- **No SQL migrations framework in v2 core.** `RunSyncdb` handles table sync/column addition in dev; real migrations need external tooling or hand-written SQL.
- **No `net/http` handler signature for normal routes.** Handlers are Beego `FilterFunc`/controller methods; `web.Handler` can mount an `http.Handler`, but the framework's context is its own type.
- **No OpenAPI-first workflow.** Beego's auto API docs feature (`EnableDocs`) is its own mechanism, not OpenAPI 3 generation/validation.
- **No reactive/event-loop model.** Standard goroutine-per-request `net/http` underneath.

## Pitfalls worth internalizing

- **`c.ServeJSON()` does not stop the handler.** Execution continues after it writes; always `return` (or `c.StopRun()`) right after, or you risk double writes and side effects after the response.
- **Beego's `context.Context` is not `context.Context`.** It is `*web/context.Context`; for cancellation/deadlines use `ctx.Request.Context()` / `c.Ctx.Request.Context()`, and do not retain Beego's context after the handler returns (it is pool-managed).
- **Global state everywhere.** `web.BConfig`, `web.BeeApp`, `web.AppConfig`, routes, `orm.RegisterModel`, and the default DB are process globals. Tests and multiple app instances in one process interfere; configure once in `init`/`TestMain`.
- **Filter activation order and `WithReturnOnOutput`.** Without `web.WithReturnOnOutput(true)`, writing a 401 in a filter does not stop later filters/handlers, and they may overwrite the response. Filters must be inserted before `web.Run()`.
- **`ctx.Input.RequestBody` is empty unless `CopyRequestBody` is true.** Set `web.BConfig.CopyRequestBody = true` or decode directly from `ctx.Request.Body` / `c.Ctx.Request.Body`.
- **v1 vs v2 ORM transaction API.** In v2 `o.Begin()` returns `(TxOrm, error)`; the v1 pattern `if err := o.Begin(); err != nil` does not compile. `TxOrm` is stateful and must not be shared across goroutines.
- **ORM model registration must happen before `orm.NewOrm()`.** `orm.RegisterModel` and `orm.RegisterDataBase("default", ...)` in `init()`; a missing registration causes panics in `QueryTable`.
- **`orm.RunSyncdb` with `force=true` drops data.** Use `force=false`; sync only adds columns/indexes and does not remove dropped ones, so schema drift needs manual migrations.
- **Reserved table names.** A model named `Order` maps to table `order` (a reserved SQL word); implement `TableName() string` to return `orders`.
- **Annotation routers need source access.** `web.Include` parses `@router` comments from Go source (dev mode); binaries built without source (trimmed containers, `-trimpath`) can lose those routes — prefer explicit `web.Router`/functional routes for production.
- **Controller instances and injected fields.** Beego creates a controller per request, but field values you set on the registered value are shared; keep per-request data in `c.Data`/locals.
