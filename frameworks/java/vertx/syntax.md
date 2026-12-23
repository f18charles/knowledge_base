---
title: Vert.x Syntax
type: framework
status: draft
confidence: medium
sources:
  - https://vertx.io/docs/
  - https://vertx.io/docs/vertx-core/java/
  - https://vertx.io/docs/vertx-web/java/
tags: [frameworks, java, vertx, syntax]
created: 2026-12-23
updated: 2026-12-23
---

# Vert.x syntax

Vert.x is not an annotation framework — it is a **library of event-loop building blocks**. The syntax is callbacks and `Future`/`Promise` composition: you create a `Vertx` instance, deploy *verticles* (the unit of deployment), mount `Handler<RoutingContext>` functions on a `Router`, and share state through the `EventBus`. Everything is non-blocking by design; when you must block, you say so explicitly with `executeBlocking` or a worker verticle. Examples use the Vert.x 4.x API (4.5.x); 5.x is the newer major.

## Brief history / versions

- **2011** — Tim Fox creates Vert.x at VMware as a polyglot, event-driven platform on Netty.
- **2013** — The project moves to the Eclipse Foundation as Eclipse Vert.x.
- **2015 — 3.0** — Java 8, RxJava support, clustering; 3.x becomes popular for microservice gateways.
- **2020 — 4.0** — `Future`/`Promise` replace callbacks as the primary async type, Mutiny/RxJava 3 bindings, new reactive SQL clients.
- **2023/24 — 4.4/4.5** — Java 17+ baseline in recent releases, virtual-thread integration (`Future.await()`, worker virtual threads).
- **2025 — 5.0** — API cleanup, new `Vertx` builder, improved observability and virtual-thread support; 4.x remains common in production.

## Feature overview

- **Core runtime:** event loops (one per CPU core by default), `AbstractVerticle`, `Vertx.deployVerticle`, worker/worker-virtual verticles, `Future<T>`/`Promise<T>` (`compose`, `map`, `recover`, `CompositeFuture`).
- **Web (`vertx-web`):** `Router`, `RoutingContext`, `BodyHandler`, `StaticHandler`, sub-routers, `vertx-web-client`, `vertx-web-validation` (JSON Schema), OpenAPI `RouterBuilder`; sessions/CORS/CSRF/JWT/OAuth2 as modules.
- **Messaging & state:** `EventBus` (point-to-point, publish/subscribe, request/reply, optional Hazelcast cluster), `SharedData` maps/locks/counters, `vertx.executeBlocking`.
- **Data:** reactive SQL clients (`vertx-pg-client`, `vertx-mysql-client`, `vertx-mssql-client`), `vertx-mongo-client`, `vertx-redis-client`, `vertx-jdbc-client` (blocking JDBC on workers), `vertx-sql-client-templates`.
- **Operations:** Micrometer metrics, `vertx-health-check`, OpenTelemetry/Zipkin tracing, `VertxOptions` tuning.

## Outline

- Verticles and bootstrap · Routing and handlers · Config, JSON, wiring · Middleware/auth · Reactive SQL · Validation and errors · Async and event bus · Testing · Cheat sheet · Missing · Pitfalls

## Verticles and bootstrap

```java
public class MainVerticle extends AbstractVerticle {
    @Override public void start(Promise<Void> startPromise) {   // Vert.x 4 signature: async startup
        Router router = Router.router(vertx);
        router.route().handler(BodyHandler.create());             // request bodies are not read unless you add this
        router.get("/api/v1/orders/:id").handler(ctx -> {
            String id = ctx.pathParam("id");                      // :id in the path -> pathParam("id")
            ctx.response().putHeader("content-type", "application/json").end(Json.encode(new OrderDto(id, "PENDING")));
        });

        vertx.createHttpServer().requestHandler(router)
            .listen(config().getInteger("http.port", 8080))       // config() reads --conf / DeploymentOptions config
            .onSuccess(server -> startPromise.complete())         // complete only after bind
            .onFailure(startPromise::fail);
    }
}

public class App {
    public static void main(String[] args) {
        Vertx vertx = Vertx.vertx(new VertxOptions().setEventLoopPoolSize(Runtime.getRuntime().availableProcessors()));
        vertx.deployVerticle(new MainVerticle())
            .onSuccess(id -> System.out.println("deployed " + id)).onFailure(Throwable::printStackTrace);
    }
}
```

A verticle instance is single-threaded: its handlers run on one event-loop thread unless deployed as a worker. Deploy multiple instances (`new DeploymentOptions().setInstances(4)`) to use all cores.

## Routing and handlers

```java
Router api = Router.router(vertx);

api.route("/api/v1/*").handler(ctx -> {                        // path-scoped middleware for everything under /api/v1
    long start = System.nanoTime();
    ctx.addHeadersEndHandler(v -> ctx.response().putHeader("X-Response-Time", (System.nanoTime() - start) + "ns"));
    ctx.next();                                                 // always call next() or the request stops here
});

api.get("/api/v1/orders").handler(this::listOrders);           // method reference: Handler<RoutingContext>
api.post("/api/v1/orders").handler(this::createOrder);
api.get("/api/v1/orders/:id").handler(this::getOrder);

private void getOrder(RoutingContext ctx) {
    long id = Long.parseLong(ctx.pathParam("id"));              // throws NumberFormatException -> 500 unless caught
    orderService.find(id)
        .onSuccess(order -> ctx.json(OrderDto.from(order)))      // POJO -> JSON via Jackson Databind
        .onFailure(ctx::fail);                                   // routes to the failure/error handler
}

vertx.createHttpServer().requestHandler(api).listen(8080);
```

Sub-routers keep large APIs manageable: `api.route("/v1/*").subRouter(v1Router)` (newer API; `mountSubRouter` is deprecated in 4.x).

## Configuration, JSON, and wiring

```java
// No DI container: construct dependencies explicitly, often in the verticle or a small factory
public class OrderVerticle extends AbstractVerticle {
    private OrderService orders;                                 // field is safe: single-threaded verticle

    @Override public void start(Promise<Void> startPromise) {
        JsonObject db = config().getJsonObject("db");            // {"db":{"host":"localhost","port":5432}}
        PgPool pool = PgPool.pool(vertx, new PgConnectOptions()
            .setHost(db.getString("host")).setPort(db.getInteger("port"))
            .setDatabase("shop").setUser("shop").setPassword(db.getString("password")), new PoolOptions());
        this.orders = new OrderService(pool);
        startPromise.complete();                                 // stop(Promise) should close the pool on undeploy
    }
}

// Config from a file and environment, merged by ConfigRetriever
ConfigRetriever retriever = ConfigRetriever.create(vertx, new ConfigRetrieverOptions()
    .addStore(new ConfigStoreOptions().setType("file").setConfig(new JsonObject().put("path", "config.json")))
    .addStore(new ConfigStoreOptions().setType("env")));
retriever.getConfig().onSuccess(cfg -> /* ... */);

record OrderDto(long id, String status) {}
OrderDto dto = JsonObject.mapFrom(order).mapTo(OrderDto.class); // or Json.decodeValue(buffer, OrderDto.class)
```

## Middleware: body parsing, auth, filters

```java
router.route().handler(BodyHandler.create());                    // must run before handlers that read ctx.body()
router.route().handler(CorsHandler.create().addOrigin("https://shop.example")); // vertx-web CORS

// JWT auth is a handler from vertx-auth-jwt / vertx-auth-oauth2
JWTAuth auth = JWTAuth.create(vertx, new JWTAuthOptions()
    .addPubSecKey(new PubSecKeyOptions().setAlgorithm("RS256").setPublicKey(publicKeyPem)));
router.route("/api/v1/admin/*").handler(JWTAuthHandler.create(auth, null)); // missing/invalid token -> 401

// Role check inside a handler (not an annotation)
router.get("/api/v1/admin/orders").handler(ctx -> {
    User user = ctx.user();
    if (user == null || !user.authorizations().contains("role", "admin")) { ctx.fail(403); return; }
    ctx.json(List.of());
});
```

Filters are just handlers registered earlier in the chain; order is the order of registration.

## Persistence with the reactive SQL client

```java
public class OrderService {
    private final PgPool pool;
    public OrderService(PgPool pool) { this.pool = pool; }

    public Future<Order> find(long id) {
        return pool.preparedQuery("SELECT id, customer_id, status FROM orders WHERE id = $1") // $1 placeholders, not ?
            .execute(Tuple.of(id))                               // Future<RowSet<Row>>
            .map(rows -> rows.iterator().hasNext() ? Order.from(rows.iterator().next()) : null);
    }

    public Future<Order> create(String customerId) {
        return pool.withTransaction(conn ->                      // BEGIN/COMMIT/ROLLBACK handled for you
            conn.preparedQuery("INSERT INTO orders (customer_id, status) VALUES ($1, 'PENDING') RETURNING id, status")
                .execute(Tuple.of(customerId))
                .map(rows -> Order.from(rows.iterator().next())));
    }
}
```

`Row.getLong("id")`/`Row.getString("status")` replace ORM mapping. Using JPA/Hibernate means running a blocking ORM inside `executeBlocking` or a worker verticle — an awkward fit that usually pushes teams to Quarkus/Spring instead.

## Validation and error handling

```java
router.post("/api/v1/orders").handler(ctx -> {
    CreateOrderRequest req;
    try {
        req = ctx.body().asPojo(CreateOrderRequest.class);        // BodyHandler parsed JSON into a Buffer
    } catch (DecodeException e) { ctx.fail(400, e); return; }     // 400 with the cause preserved
    if (req.customerId() == null || req.customerId().isBlank()) {
        ctx.fail(400, new IllegalArgumentException("customerId is required")); return;
    }
    orders.create(req.customerId()).onSuccess(o -> ctx.response().setStatusCode(201).json(o)).onFailure(ctx::fail);
});

// Central failure handler: every ctx.fail(status) or failed Future lands here
router.errorHandler(400, ctx -> ctx.json(new ErrorResponse("VALIDATION_FAILED", ctx.failure().getMessage())));
router.errorHandler(404, ctx -> ctx.json(new ErrorResponse("NOT_FOUND", "resource not found")));
router.errorHandler(500, ctx -> ctx.json(new ErrorResponse("INTERNAL_ERROR", "unexpected failure")));
```

For schema-driven validation use `vertx-web-validation` (JSON Schema for body/query/path) or generate routes from an OpenAPI spec with `RouterBuilder` (`vertx-web-openapi`), which validates requests before your handler runs.

## Async composition and the event bus

```java
// Compose dependent calls without blocking a thread
Future<OrderView> view = orderService.find(id)
    .compose(order -> customerService.find(order.customerId()).map(c -> new OrderView(order, c)))
    .recover(err -> err instanceof OrderNotFoundException ? Future.succeededFuture(null) : Future.failedFuture(err));

// Run two independent calls in parallel and join them
CompositeFuture.all(priceService.quote(sku), stockService.available(sku))
    .onSuccess(cf -> { BigDecimal price = cf.resultAt(0); int stock = cf.resultAt(1); /* ... */ });

// Offload blocking code (JDBC, files) to a worker thread
vertx.executeBlocking(() -> blockingJdbcCall());                 // ordered by default per context

// Event bus: decouple components; request() expects a reply, send() does not
vertx.eventBus().consumer("orders.created", msg -> auditService.record(msg.body()));
vertx.eventBus().request("orders.lookup", id, ar -> {
    if (ar.succeeded()) ctx.json(ar.result().body()); else ctx.fail(ar.cause());
});
```

Timers (`vertx.setPeriodic(5000, id -> ...)`) and `SharedData` locks/maps cover scheduling and cross-verticle coordination.

## Testing

```java
@ExtendWith(VertxExtension.class) // vertx-junit5 injects a Vertx and a VertxTestContext
class OrderApiTest {
    @Test void returns404(Vertx vertx, VertxTestContext testContext) {
        vertx.deployVerticle(new MainVerticle())
            .compose(id -> WebClient.create(vertx).get(8080, "localhost", "/api/v1/orders/999").send())
            .onComplete(testContext.succeeding(res -> testContext.verify(() -> {
                assertEquals(404, res.statusCode());
                testContext.completeNow();                       // failure to complete times out the test
            })));
    }
}

@Test // pure unit test of a service without an HTTP server
void serviceComposes(Vertx vertx, VertxTestContext testContext) {
    new OrderService(fakePool).find(1).onComplete(testContext.succeeding(order -> {
        testContext.verify(() -> assertNotNull(order));
        testContext.completeNow();
    }));
}
```

`VertxTestContext` fails the test on any `failFuture`/uncaught exception, so async assertions must be checked inside `testContext.verify`.

## Unique-syntax / API cheat sheet

| Feature | Syntax | Note |
|---|---|---|
| Unit of deployment | `class X extends AbstractVerticle` | single-threaded by default |
| Async startup | `start(Promise<Void> startPromise)` | complete/fail the promise |
| Route | `router.get("/orders/:id").handler(ctx -> ...)` | `RoutingContext`, not annotations |
| Path variable | `ctx.pathParam("id")` | from `:id` |
| JSON response | `ctx.json(dto)` | Jackson Databind under the hood |
| Async chain | `future.compose(...).map(...).recover(...)` | no blocking, no threads held |
| Parallel join | `CompositeFuture.all(a, b)` | `resultAt(i)` to read results |
| Offload blocking | `vertx.executeBlocking(() -> ...)` | returns a `Future` |
| Event bus | `vertx.eventBus().request("addr", body, ar -> ...)` | request/reply over an address |
| Error path | `ctx.fail(400, cause)` + `router.errorHandler(400, ctx -> ...)` | handlers per status |
| Reactive SQL | `pool.preparedQuery("... $1").execute(Tuple.of(id))` | `$n` placeholders, `Future<RowSet<Row>>` |
| Transaction | `pool.withTransaction(conn -> ...)` | returns `Future<T>` |
| Config | `config()` / `ConfigRetriever` | JSON objects, file + env stores |
| Test | `@ExtendWith(VertxExtension.class)` + `VertxTestContext` | async test verification |

## Deliberately missing

- **No DI container.** No `@Inject`, component scanning, or bean scopes; wire objects in verticles or factories (or bring Spring/Guice manually).
- **No annotation-based controllers.** Routing is programmatic `Router` handlers; OpenAPI-driven route generation is an extension, not core.
- **No thread-per-request model.** There is no "blocking is fine" default; handlers run on event loops and blocking must be offloaded.
- **No ORM.** SQL clients are low-level reactive drivers; JPA/Hibernate are not part of the stack and must run on worker threads.
- **No built-in schema validation in core `vertx-web`.** It lives in `vertx-web-validation`/the OpenAPI builder, not in every handler.
- **No conventions for project layout, config precedence, or errors.** Those are application decisions Vert.x does not make.

## Pitfalls worth internalizing

- **Blocking the event loop.** JDBC, `Thread.sleep`, file I/O, or a slow `HttpClient` call directly in a handler freezes every request on that event-loop thread; watch for Vert.x blocked-thread warnings.
- **Forgetting `ctx.next()`.** A middleware handler that neither ends the response nor calls `next()` hangs the request; calling `ctx.json()` twice throws `IllegalStateException`.
- **Missing `BodyHandler`.** Without it `ctx.body()` is null; adding it only to `/api/*` breaks handlers mounted elsewhere.
- **`RoutingContext` is not thread-safe.** Don't hand it to another thread or use it after the response ends; capture the data you need first.
- **Failures swallowed in callbacks.** `onFailure` that only logs leaves the HTTP response hanging; always `ctx.fail` or end the response in both branches.
- **`executeBlocking` ordering.** Calls from the same context are serialized by default (ordered=true); use `executeBlocking(code, false)` for parallel execution.
- **Shared mutable state across verticles.** A field on a shared service is safe only inside one verticle; across event loops use `SharedData`, actors over the event bus, or thread-safe collections.
- **Verticle `config()` is per-deployment.** `--conf`/`-conf` JSON and `DeploymentOptions.setConfig` apply; environment variables are not read automatically unless you add a config store.
