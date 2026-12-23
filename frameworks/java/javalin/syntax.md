---
title: Javalin Syntax
type: framework
status: draft
confidence: medium
sources:
  - https://javalin.io/documentation
  - https://javalin.io/tutorials/getting-started
  - https://javalin.io/plugins
tags: [frameworks, java, javalin, syntax]
created: 2026-12-23
updated: 2026-12-23
---

# Javalin syntax

Javalin is a thin, annotation-free layer over embedded Jetty 12: `Javalin.create(config -> ...)` returns an app, and the entire API is Java/Kotlin lambdas — `config.routes.get("/path/{id}", ctx -> ...)` — where `ctx` is the request and response. There is no DI, no classpath scanning, and no XML/YAML configuration file built in. **Javalin 7 (current, 7.x)** requires Java 17+ and Jetty 12 and changed one rule: routes and handlers are registered inside `Javalin.create(...)` via `config.routes.*`; you can no longer call `app.get(...)` after `start()`. Javalin 6.x and earlier allowed routes on the app instance, so older snippets look different.

## Brief history / versions

- **2017** — David Åse creates Javalin as a Java/Kotlin-friendly rewrite of Spark Java ideas and a lightweight alternative to Ktor/Spring.
- **2018 — 1.0** — First stable release; embedded Jetty, lambda handlers, WebSockets.
- **2019/2020 — 2.0/3.0** — Kotlin-first API polish, Swagger plugin, Jetty upgrades; Java 8–11.
- **2021 — 4.0** — Java 11 baseline, Jetty 11 (Jakarta servlet API), `ctx.future()` async support.
- **2022/2023 — 5.0** — `{id}` path-parameter syntax (replacing `:id`), `Context` rewrite, validation API.
- **2023/2024 — 6.0** — Virtual-thread option, OpenAPI plugin replacing Swagger, rate limiter, reworked config (`config.routes`, `config.http`, `config.jetty`).
- **2025/2026 — 7.x (7.3 current)** — Java 17+, Jetty 12, routes only inside `config.routes`, custom `HandlerType` for non-standard HTTP methods.

## Feature overview

- **Routing & handlers:** `config.routes.get/post/put/patch/delete/head/options` with `{}` path params (no slashes) and `<>` params (accept slashes); `before`, `beforeMatched`, `after`, `afterMatched`, wildcard `/*`, handler wrappers (`config.router.handlerWrapper`); `config.routes.ws(...)` WebSockets, SSE; handler groups via `config.router.apiBuilder` or plain methods.
- **Context & responses:** `ctx.pathParam`, `ctx.queryParam`, `ctx.bodyAsClass`, `ctx.bodyValidator`, `ctx.json`, `ctx.result`, `ctx.status`, `ctx.header`, `ctx.attribute`, `ctx.cookieStore`; Jackson by default (`JavalinJackson`), swappable through `config.jsonMapper`.
- **Middleware & errors:** before/after handlers; `config.routes.exception(E.class, (e, ctx) -> ...)`; `config.routes.error(status, ctx -> ...)`; bundled plugins (CORS, basic auth, route overview, global headers, dev logging, SSL redirects), `RateLimitPlugin`, access manager for roles.
- **Concurrency & ops:** thread-per-request Jetty pool (default 250 threads) or `config.concurrency.useVirtualThreads = true` on Java 21+; `ctx.future(...)` / `ctx.async(...)`.

## Outline

- Creating the app and routing · Wiring and config · Middleware · Persistence · Validation and errors · Async/WS/SSE · Testing · Cheat sheet · Missing · Pitfalls

## Creating the app and routing

```java
public class App {
    public static void main(String[] args) {
        var repo = new OrderRepository(DataSourceFactory.fromEnv());   // plain Java wiring
        var orders = new OrderService(repo);

        var app = Javalin.create(config -> {
            config.http.defaultContentType = "application/json";
            config.concurrency.useVirtualThreads = true;              // Java 21+: Jetty serves each request on a virtual thread
            config.bundledPlugins.enableCors(cors -> cors.addRule(it -> it.allowHost("https://shop.example")));
            config.bundledPlugins.enableDevLogging();                 // request/response logger for local work

            config.routes.get("/api/v1/orders/{id}", ctx -> {
                long id = Long.parseLong(ctx.pathParam("id"));         // {id} -> no slashes in the value
                ctx.json(OrderResponse.from(orders.find(id)));
            });

            config.routes.post("/api/v1/orders", ctx -> {
                CreateOrderRequest req = ctx.bodyValidator(CreateOrderRequest.class)
                    .check(r -> r.customerId() != null && !r.customerId().isBlank(), "customerId is required")
                    .check(r -> r.lines() != null && !r.lines().isEmpty(), "at least one line is required")
                    .get();                                            // throws ValidationException -> mapped below
                ctx.status(201).json(OrderResponse.from(orders.create(req)));
            });
        });

        app.start(8080);                                               // or app.start("0.0.0.0", 8080)
    }
}
```

In Javalin 7 all `config.routes.*` calls must happen inside `create`; keeping route tables in separate `Routes.register(config, deps)` methods keeps `main` readable.

## Wiring and configuration (no DI)

```java
public record ShopConfig(String dbUrl, String dbUser, String dbPassword, int port) {
    public static ShopConfig fromEnv() {
        return new ShopConfig(require("DB_URL"), require("DB_USER"), require("DB_PASSWORD"),
            Integer.parseInt(System.getenv().getOrDefault("PORT", "8080")));
    }
    private static String require(String name) {
        String v = System.getenv(name);
        if (v == null || v.isBlank()) throw new IllegalStateException("missing env " + name);
        return v;
    }
}

// Shared state for handlers: appData with a typed Key, or captured local variables
public final class Keys { public static final Key<OrderService> ORDERS = new Key<>("orders"); }
var app = Javalin.create(config -> {
    config.appData(Keys.ORDERS, orders);                               // set once
    config.routes.get("/api/v1/orders/{id}", ctx -> {
        OrderService svc = ctx.appData(Keys.ORDERS);                   // read in any handler
        ctx.json(svc.find(Long.parseLong(ctx.pathParam("id"))));
    });
});

// JSON mapper customization (Jackson is the default)
JavalinJackson mapper = new JavalinJackson().updateMapper(m -> m.setSerializationInclusion(JsonInclude.Include.NON_NULL));
var tuned = Javalin.create(config -> { config.jsonMapper(mapper); config.http.maxRequestSize = 1_000_000L; });
```

## Middleware and before/after handlers

```java
var app = Javalin.create(config -> {
    config.routes.before(ctx -> {                                      // runs before every request, including 404s
        String id = Optional.ofNullable(ctx.header("X-Request-Id")).orElse(UUID.randomUUID().toString());
        ctx.attribute("requestId", id);
    });
    config.routes.beforeMatched("/api/admin/*", ctx -> {              // only when a route actually matched
        String token = ctx.header("Authorization");
        if (token == null || !token.equals("Bearer " + System.getenv("ADMIN_TOKEN"))) {
            throw new ForbiddenResponse("admin token required");       // exception handler returns 403
        }
    });
    config.routes.afterMatched(ctx -> ctx.header("X-Request-Id", ctx.attribute("requestId"))); // even after errors
    config.routes.get("/api/v1/orders/{id}", ctx -> { /* ... */ });
});
```

Handler order in Javalin is fixed: `before` → `beforeMatched` → endpoint → `afterMatched` → `error` → `after`; an exception in any step jumps to the matching `exception` handler.

## Persistence (bring your own data layer)

```java
// Javalin has no persistence module. Plain JDBC via a pool is enough for small services;
// JDBI, Hibernate, or jOOQ are add-ons you wire yourself.
public class OrderRepository {
    private final DataSource ds;
    public OrderRepository(DataSource ds) { this.ds = ds; }

    public Optional<Order> findById(long id) {
        String sql = "SELECT id, customer_id, status FROM orders WHERE id = ?";
        try (Connection c = ds.getConnection(); PreparedStatement ps = c.prepareStatement(sql)) {
            ps.setLong(1, id);
            try (ResultSet rs = ps.executeQuery()) {
                return rs.next() ? Optional.of(Order.from(rs)) : Optional.empty();
            }
        } catch (SQLException e) {
            throw new DataAccessException("find order " + id, e);     // unchecked: handler lambdas cannot throw SQLException
        }
    }

    public long insert(String customerId) {
        String sql = "INSERT INTO orders (customer_id, status) VALUES (?, 'PENDING') RETURNING id";
        try (Connection c = ds.getConnection(); PreparedStatement ps = c.prepareStatement(sql)) {
            ps.setString(1, customerId);
            try (ResultSet rs = ps.executeQuery()) { rs.next(); return rs.getLong(1); } // one statement = one implicit tx
        } catch (SQLException e) {
            throw new DataAccessException("insert order", e);
        }
    }
}
```

For multi-statement atomicity use `c.setAutoCommit(false)` with `commit`/`rollback`, or add JDBI and call `jdbi.useTransaction(handle -> ...)`; schema changes are handled by Flyway/Liquibase run from your own startup code or build.

## Validation and error mapping

```java
public class OrderNotFoundException extends RuntimeException {
    public OrderNotFoundException(long id) { super("order " + id + " not found"); }
}
public class ForbiddenResponse extends RuntimeException { public ForbiddenResponse(String m) { super(m); } }

var app = Javalin.create(config -> {
    // Typed body validators throw ValidationException (io.javalin.validation.ValidationException)
    config.routes.exception(ValidationException.class, (e, ctx) ->
        ctx.status(400).json(new ErrorResponse("VALIDATION_FAILED", e.getMessage())));
    config.routes.exception(OrderNotFoundException.class, (e, ctx) ->
        ctx.status(404).json(new ErrorResponse("ORDER_NOT_FOUND", e.getMessage())));
    config.routes.exception(ForbiddenResponse.class, (e, ctx) ->
        ctx.status(403).json(new ErrorResponse("FORBIDDEN", e.getMessage())));
    config.routes.exception(DataAccessException.class, (e, ctx) ->
        ctx.status(500).json(new ErrorResponse("INTERNAL_ERROR", "database failure"))); // don't leak SQL details
    config.routes.error(404, ctx ->                                   // no handler matched
        ctx.status(404).json(new ErrorResponse("NOT_FOUND", "no such endpoint")));
});
```

Unhandled exceptions become a 500 with a stack trace in dev; always register a catch-all `Exception.class` handler in production to control the envelope.

## Async, virtual threads, WebSockets, SSE

```java
var app = Javalin.create(config -> {
    config.concurrency.useVirtualThreads = true;                      // preferred on Java 21+: blocking code scales cheaply

    // ctx.future: use an existing CompletableFuture API; the Jetty thread is released while it runs
    config.routes.get("/api/v1/orders/{id}/quote", ctx ->
        ctx.future(() -> shippingClient.quoteAsync(Long.parseLong(ctx.pathParam("id")))
            .thenApply(QuoteResponse::from)
            .exceptionally(ex -> { ctx.status(502); return new QuoteResponse(null, "unavailable"); })));

    // ctx.async: push blocking work off the request thread, with timeout support
    config.routes.get("/api/v1/orders/{id}/report", ctx ->
        ctx.async(cfg -> {
            cfg.timeout = 5_000;
            cfg.onTimeout(c -> c.status(504).result("report timed out"));
        }, () -> ctx.json(reportService.buildBlocking(Long.parseLong(ctx.pathParam("id"))))));

    // WebSocket endpoint: one path per socket, event lambdas
    config.routes.ws("/ws/orders/{id}", ws -> {
        ws.onConnect(wsCtx -> wsCtx.send("connected to " + wsCtx.pathParam("id")));
        ws.onMessage(wsCtx -> wsCtx.send("ack: " + wsCtx.message()));
        ws.onClose(wsCtx -> { /* cleanup */ });
    });
    // Server-Sent Events
    config.routes.sse("/sse/orders", sse -> sse.onClose(() -> { /* ... */ }));
});
```

`useVirtualThreads` applies to the request thread pool; `ctx.future`/`ctx.async` remain useful for releasing the request thread during I/O waits.

## Testing

```java
class OrderApiTest {
    static final Javalin app = Javalin.create(config -> {
        config.routes.get("/api/v1/orders/{id}", ctx -> {
            if (ctx.pathParam("id").equals("999")) throw new OrderNotFoundException(999);
            ctx.json(new OrderResponse(Long.parseLong(ctx.pathParam("id")), "PENDING"));
        });
        config.routes.exception(OrderNotFoundException.class, (e, ctx) ->
            ctx.status(404).json(new ErrorResponse("ORDER_NOT_FOUND", e.getMessage())));
    });

    @Test void returns404ForMissingOrder() {                           // javalin-testtools: random port, no teardown hassle
        JavalinTest.test(app, (server, client) -> {
            var response = client.get("/api/v1/orders/999");
            assertEquals(404, response.code());
            assertTrue(response.body().string().contains("ORDER_NOT_FOUND"));
        });
    }
}
```

`JavalinTest.test(app, (server, client) -> ...)` starts the app on a random port for the duration of the lambda and gives you an OkHttp `client`; for unit tests of services, plain JUnit without Javalin is enough.

## Unique-syntax / API cheat sheet

| Feature | Syntax | Note |
|---|---|---|
| Create app | `Javalin.create(config -> { ... }).start(8080)` | Javalin 7: routes only inside `config.routes` |
| Route | `config.routes.get("/orders/{id}", ctx -> ...)` | `{}` params, `<>` accepts slashes |
| Path param | `ctx.pathParam("id")` | string; parse yourself or `pathParamAsClass` |
| JSON body | `ctx.bodyAsClass(Dto.class)` | Jackson by default |
| Validated body | `ctx.bodyValidator(Dto.class).check(...).get()` | throws `ValidationException` |
| Response | `ctx.status(201).json(dto)` | fluent `Context` |
| Shared app data | `config.appData(KEY, value)` / `ctx.appData(KEY)` | typed `Key<T>` |
| Before/after | `config.routes.before(ctx -> ...)`, `afterMatched(...)` | fixed order; `beforeMatched` only on hits |
| Error by type | `config.routes.exception(E.class, (e, ctx) -> ...)` | register per exception |
| Error by status | `config.routes.error(404, ctx -> ...)` | unmatched routes |
| Async | `ctx.future(() -> future)`, `ctx.async(cfg -> ..., runnable)` | releases the request thread |
| Virtual threads | `config.concurrency.useVirtualThreads = true` | Java 21+; Jetty pool otherwise |
| WebSocket / SSE | `config.routes.ws("/ws/{room}", ws -> ...)`, `config.routes.sse(...)` | lambda event handlers |
| Test | `JavalinTest.test(app, (server, client) -> ...)` | random port, OkHttp client |

## Deliberately missing

- **No dependency injection.** No `@Inject`, container, or scopes; wire in `main` and capture dependencies via closures or `config.appData`.
- **No auto-configuration or starters.** Jetty is embedded, but Jackson, logging, datasource pools, and metrics are dependencies you add and configure.
- **No persistence or ORM layer.** No JPA, JDBI wrapper, or migrations runner; bring JDBC/JDBI/Hibernate and Flyway/Liquibase.
- **No annotation-based controllers.** No `@RestController` or `@Path` scanning; routes are lambdas.
- **No built-in configuration file loader.** No `application.yml`; use env vars, system properties, or parse a file yourself.
- **No security framework.** Bundled plugins cover basic auth, CORS, and rate limiting, but there is no user store, JWT/OIDC stack, or authorization model.

## Pitfalls worth internalizing

- **Javalin 7 route registration.** `app.get(...)` after `start()` no longer compiles; every route must be registered in `config.routes` inside `create`. Most tutorials predate this.
- **`{}` vs `<>` path params.** `/orders/{id}` stops at the next slash; use `/files/<path>` when the parameter should capture slashes. Wildcards `/*` cannot be extracted.
- **Thread safety of handlers.** Handlers run on many threads (or virtual threads); never mutate shared fields in a handler or a captured singleton service.
- **Checked exceptions in lambdas.** `Handler.handle(Context)` throws nothing checked; wrap `SQLException`/`IOException` in unchecked exceptions or handle inside the lambda.
- **Exceptions in `after` handlers.** After-handlers still run after errors; throwing there overrides the original error. Keep them defensive (logging, headers).
- **Blocking on the Jetty pool.** Without virtual threads, long downstream calls eat the 250-thread pool; use `ctx.future`/`ctx.async` or enable virtual threads.
- **`ctx.result()` vs `ctx.json()` overwrite.** Setting a result twice overwrites the first; mixing `json()` then `result()` produces a JSON content type with a non-JSON body.
- **Validation errors are not automatic.** `ctx.bodyValidator(...).get()` throws `ValidationException`; without a registered handler it becomes a 500, not a 400.
- **No default security.** Bundled basic auth compares plain strings from config; do not ship it as real authentication.
