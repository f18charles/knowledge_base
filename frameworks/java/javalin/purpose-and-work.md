---
title: Javalin Purpose and Work
type: framework
status: draft
confidence: medium
sources:
  - https://javalin.io/
  - https://javalin.io/documentation
  - https://javalin.io/tutorials/getting-started
tags: [frameworks, java, javalin, purpose]
created: 2026-12-23
updated: 2026-12-23
---

# Javalin — purpose and work

## What it is / purpose

Javalin is a **lightweight Java and Kotlin web framework built on embedded Jetty 12**. It is the Java/Kotlin equivalent of Express, Flask, or Go's `chi`: a small routing and handler API with WebSockets, SSE, request validation, and a set of optional plugins — and nothing else. Its purpose is to let you write a JSON API or real-time endpoint in a single readable `main` method without a DI container, annotations, classpath scanning, or a large framework dependency tree.

**Choose it when:** you want a small service, a BFF/aggregator, a webhook receiver, a real-time WebSocket/SSE endpoint, or a teaching example, and you value a small surface over framework features. It also suits teams that want to pick their own persistence and security libraries instead of inheriting a platform's. With Java 21 virtual threads, Javalin handles blocking I/O with the simple thread-per-request model at low cost.

**Don't choose it when:** you need a full platform (DI, ORM, security, batch, messaging, Actuator-like observability), a large ecosystem, compile-time wiring, or conventions that many developers share. Spring Boot, Quarkus, or Micronaut fit those. For reactive, very high connection-count services, Vert.x is the more natural fit.

## How it works

1. **`Javalin.create(config -> ...)`** builds the configuration: HTTP settings (port later, content type, max body size), Jetty tuning, JSON mapper, bundled plugins, concurrency mode, and — since Javalin 7 — every route and handler through `config.routes.*`.
2. **Embedded Jetty 12.** `app.start(port)` starts Jetty with Javalin's handler chain attached; `app.stop()` shuts it down. There is no external application server and no WAR. Javalin 7 also supports `config.jetty.modifyServer`/`modifyServletContextHandler` for low-level Jetty customization.
3. **Request lifecycle.** Jetty accepts the connection and dispatches to a Javalin handler. The chain is: `before` → `beforeMatched` (only if a route matched) → matched endpoint handler → `afterMatched` → error handler (for `ctx.status(404)`-style misses) → `after`. If any step throws, the chain jumps to the matching `exception` handler and then still runs `after`.
4. **Handler execution model.** A handler is a `Handler` functional interface (`void handle(Context ctx)`). By default a Jetty `QueuedThreadPool` of ~250 threads serves requests; with `config.concurrency.useVirtualThreads = true` on Java 21+, each request runs on a virtual thread. Handlers must be thread-safe.
5. **Context.** `ctx` wraps Jetty's request/response and offers typed accessors: path/query/form params, headers, cookies, `bodyAsClass`, `bodyValidator`, `attribute` (per-request state), `cookieStore` (client-side serialized state), and response methods `status`, `json`, `result`, `header`, `future`, `async`.
6. **Matching.** Routes are matched in registration order. Path patterns support `{name}` (single segment), `<name>` (accepts slashes), and `*` wildcards; `/api/*` before-handlers match prefixes.
7. **Async.** `ctx.future(Supplier<CompletableFuture>)` lets Javalin switch the request into async mode and release the Jetty thread while a future completes; `ctx.async(config, Runnable)` runs blocking work on Javalin's async executor with optional timeout and timeout callback.
8. **Plugins.** Bundled plugins (CORS, basic auth, route overview, global headers, dev logging, SSL redirects) and satellite plugins (rate limiter, OpenAPI, Micrometer, SSL helpers) hook into the lifecycle via the `Plugin` interface.

## Key concepts

| Concept | What it is | Where you meet it |
|---|---|---|
| `Javalin` | The app instance; entry point and lifecycle (`start`, `stop`) | `Javalin.create(...)` |
| `JavalinConfig` | Creation-time configuration object | `config.routes`, `config.http`, `config.jetty`, `config.concurrency` |
| `RoutesConfig` | Where routes, before/after handlers, exceptions, errors, WS/SSE are registered | inside `create` in Javalin 7 |
| `Context` (`ctx`) | Per-request state; request accessors and response setters | every handler |
| `Handler` | `void handle(Context ctx)` functional interface | lambdas `ctx -> ...` |
| `HandlerType` | HTTP method value; extensible in Javalin 7 | `config.routes.addHttpHandler(PROPFIND, ...)` |
| `Key<T>` / appData | Typed application-wide data attached to the instance | `config.appData(key, value)` |
| `bodyValidator` | Fluent validation over a deserialized body | `.check(cond, msg).get()` |
| `JavalinTest` | Test harness with random port and HTTP client | `javalin-testtools` |
| Bundled plugin | Built-in feature toggled in config | CORS, basic auth, route overview, dev logging |
| Satellite module | Optional add-on with the same version as Javalin | `javalin-micrometer`, `javalin-ssl`, OpenAPI, rate limiter |

## Typical stack & ecosystem

- **Core:** `io.javalin:javalin` (or `javalin-bundle` = core + Jackson + Logback + test tools). Requires Java 17+ and Jetty 12 on 7.x.
- **JSON:** Jackson by default (`JavalinJackson`); Gson or others via a `JsonMapper`. Java time/Kotlin modules are auto-registered if present.
- **Templates (optional):** per-engine `javalin-rendering-*` modules (Freemarker, Velocity, Thymeleaf, Pebble) and the legacy JavalinVue plugin; most APIs are JSON-first.
- **Persistence:** none included — plain JDBC + HikariCP, JDBI 3, Hibernate/JPA, jOOQ, or Exposed (Kotlin); Flyway/Liquibase for migrations.
- **Validation:** built-in `bodyValidator`/`queryParamAsClass` typed validators; Jakarta Bean Validation can be called manually.
- **Security:** bundled basic auth/CORS; for real auth use Javalin's `AccessManager`/roles with your own JWT/OIDC verification (e.g., Nimbus JOSE + JWT) or a filter before routes.
- **Observability:** `javalin-micrometer` satellite for metrics; otherwise add Micrometer/OpenTelemetry manually.
- **Docs / API:** OpenAPI plugin (Javalin 6+/7) or community `javalin-openapi`; no compile-time spec generation from handlers.
- **Testing:** `javalin-testtools` (`JavalinTest`, OkHttp client), JUnit 5, Testcontainers.
- **Kotlin:** the API is designed to be idiomatic in both Java and Kotlin; Kotlin gets extension functions and DSL-like lambdas.

## Deployment / runtime model

A Javalin app is a plain JVM `main` with embedded Jetty. Build a fat jar (`maven-shade-plugin` or Gradle shadow) and run `java -jar app.jar`; configure through environment variables/system properties (there is no built-in config file loader). Typical production setup: a small container (256–512 MB), JVM 21/25, `useVirtualThreads = true` for blocking JDBC/HTTP work, health/readiness endpoints written as ordinary routes, and metrics through `javalin-micrometer`. Startup is sub-second and memory is modest (Jetty + Jackson + your libs). There is no native-image path provided by the project; it is a JVM framework.

## How it compares to siblings

Against **Spring Boot**, Quarkus, and Micronaut, Javalin is a library rather than a platform: no DI, no auto-configuration, no ORM/security/batch ecosystem, but also no proxy magic, no startup scan, and a much smaller dependency tree. Against **Dropwizard**, Javalin is lighter and more direct (lambdas on Jetty, no Jersey/JAX-RS layer, no admin port, no JDBI bundle), while Dropwizard brings a curated stack and built-in ops endpoints. Against **Vert.x**, Javalin is blocking thread-per-request (or virtual threads) with a simple `ctx` API, not an event loop, event bus, or Future composition model. Against **Spark Java** (its ancestor), Javalin is the maintained, Jetty 12, WebSocket/validation/plugin-equipped successor. Against **Go's Gin/Chi**, it is the same "small router" idea with JVM libraries and virtual threads instead of a static binary.

## Dependencies and machine requirements

- **Runtime / build:** Javalin 7.x requires Java 17+ and Jetty 12; Javalin 6.x needed Java 11+. Maven or Gradle; no annotation processor and no DI container. Virtual-thread mode (`config.concurrency.useVirtualThreads = true`) only takes effect when running on Java 21+.
- **Framework pieces:** `io.javalin:javalin` (core + transitive Jetty 12 server) and Jackson for JSON; `javalin-bundle` bundles core, Jackson, Logback, and test tools. Typical optional modules: `javalin-testtools` (JUnit 5 + OkHttp), `javalin-rendering-*` (template engines), `javalin-micrometer`, `javalin-ssl`. You supply your own JDBC driver + pool (e.g., HikariCP), validator, and migrations tool.
- **External services:** none required by Javalin — embedded Jetty is the whole server. A typical stack adds PostgreSQL/MySQL through a JDBC pool; caches and brokers are present only if you add clients.
- **Machine (dev):** 1–2 GB RAM minimum; 2–4 GB comfortable with IDE and a local database. Disk: ~50–150 MB of dependency cache per project.
- **Machine (prod):** a 128–512 MB heap is a normal small-service range with 0.25–1 vCPU and 256–512 MB containers; with virtual threads, memory is driven by in-flight requests and DB pools rather than thread stacks. Fat jar is ~15–25 MB. Startup is sub-second.
- **OS / arch:** standard JVM platforms (Linux, macOS, Windows; x64/arm64); containers are straightforward. No first-party native-image support — treat JVM deployment as the target.
- **Build extras:** Docker or Podman for Testcontainers database tests; `JavalinTest` runs in-process without Docker.

## Related notes

- `frameworks/java/javalin/syntax.md` — routes, validation, async, testing, pitfalls.
- `frameworks/java/javalin/strengths-and-weaknesses.md` — trade-offs and fit.
- `frameworks/java/dropwizard/purpose-and-work.md` — heavier embedded-Jetty stack with admin port.
- `frameworks/java/spring-boot/purpose-and-work.md` — full platform alternative.
- `frameworks/java/vertx/purpose-and-work.md` — event-loop alternative.
- `languages/java/syntax.md` — records, lambdas, virtual threads used in Javalin code.
