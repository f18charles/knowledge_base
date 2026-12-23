---
title: Vert.x Purpose and Work
type: framework
status: draft
confidence: medium
sources:
  - https://vertx.io/docs/
  - https://vertx.io/docs/vertx-core/java/
  - https://vertx.io/docs/vertx-web/java/
tags: [frameworks, java, vertx, purpose]
created: 2026-12-23
updated: 2026-12-23
---

# Vert.x — purpose and work

## What it is / purpose

Eclipse Vert.x is a toolkit for building **event-driven, non-blocking, polyglot applications on the JVM**. It is not a full-stack framework like Spring Boot or Quarkus: it is a set of libraries on top of Netty — an event-loop runtime, a web router, an event bus, reactive clients, and an async composition model (`Future`/`Promise`, with Mutiny/RxJava bindings). Its purpose is to let a small number of threads handle a large number of concurrent connections, and to make message passing (event bus, verticles) the primary way components coordinate.

**Choose it when:** you are building gateways, proxies, streaming APIs, real-time systems (WebSockets, SSE), or services with very high connection counts where thread-per-request becomes expensive; you want a non-blocking core by construction rather than by convention; or you want a lightweight toolkit without a DI container and annotation magic. Verticles and the event bus also suit actor-like designs.

**Don't choose it when:** your workload is CRUD with blocking JDBC/JPA and your team is comfortable with Spring/Quarkus; Vert.x will make you hand-wire everything and run blocking ORM calls on worker threads. It is also a poor fit for teams that want framework conventions, compile-time verification, and a big integration catalog.

## How it works

1. **Vertx instance.** `Vertx.vertx()` creates a runtime with event-loop threads (one per CPU core by default), a worker pool, and shared data structures. It owns the lifecycle of servers, clients, timers, and verticles.
2. **Event loop model.** Each event loop runs one thread and processes events in a loop. A handler must never block: it starts an async operation and returns, and a callback/Future is completed later on the same context.
3. **Verticles.** A verticle is a deployable unit with its own `config()`, deployed with `DeploymentOptions` (instances, worker flag, isolation group). A standard verticle is assigned one event-loop context, so its state can be non-thread-safe as long as it stays on that context. Worker verticles and `executeBlocking` move blocking code to worker threads.
4. **HTTP server.** `vertx.createHttpServer().requestHandler(router)` binds a `Router`. `Router` matches method+path, runs matching `Handler<RoutingContext>` in order, and terminates when a handler writes the response or calls `ctx.fail`. `BodyHandler` must run before handlers that read the body.
5. **Future/Promise.** `Future<T>` is a read-side value; `Promise<T>` is the write side. Async operations return `Future`; you chain with `compose`/`map`/`recover` or join with `CompositeFuture`. Handlers are an older callback API still used by the event bus and HTTP server internals.
6. **Event bus.** An address-based message bus inside the JVM (optionally clustered via Hazelcast/Infinispan): `send` (fire-and-forget), `request` (expects one reply), `publish` (all subscribers). It is the decoupling mechanism between verticles and services.
7. **Clients.** SQL, Mongo, Redis, Kafka, and HTTP clients are all async and return `Future`. Reactive SQL clients (`vertx-pg-client`, etc.) use `$1` placeholders and `Row` objects; `pool.withTransaction` wraps a connection in a transaction.
8. **Shutdown.** `vertx.close()` undeploys verticles, calling `stop(Promise)` so resources like pools and servers can close.

## Key concepts

| Concept | What it is | Where you meet it |
|---|---|---|
| Event loop | Thread running non-blocking handlers | `VertxOptions.setEventLoopPoolSize` |
| Verticle | Deployable, context-bound component | `extends AbstractVerticle` |
| `RoutingContext` | State of one HTTP request/response in the router | `ctx.pathParam`, `ctx.json`, `ctx.fail` |
| `Handler<T>` | Function invoked when an event arrives | `router.get(...).handler(ctx -> ...)` |
| `Future` / `Promise` | Async result / completion handle | `compose`, `map`, `recover`, `onSuccess` |
| Event bus | Address-based messaging inside (or across) the JVM | `vertx.eventBus()` |
| Worker verticle / `executeBlocking` | Offload blocking work off the event loop | `DeploymentOptions.setWorker(true)` |
| `SharedData` | Locks, maps, counters across verticles | `vertx.sharedData()` |
| `ConfigRetriever` | Merged config from files, env, sysprops | `vertx-config` |
| Vert.x Web | Router, body handling, static files, templates, auth handlers | `vertx-web`, `vertx-web-client` |

## Typical stack & ecosystem

- **Core:** `vertx-core`; `vertx-web` for routing; `vertx-web-client`; `vertx-web-validation` or `vertx-web-openapi` for schema validation.
- **Data:** `vertx-pg-client` / `vertx-mysql-client` / `vertx-mongo-client` / `vertx-redis-client`; `vertx-sql-client-templates` for typed mapping; `vertx-jdbc-client` for bridging blocking JDBC.
- **Messaging:** `vertx-kafka-client`, `vertx-amqp-client`, `vertx-rabbitmq-client`, `vertx-mail-client`; event bus clustering via `vertx-hazelcast`.
- **Security:** `vertx-auth-jwt`, `vertx-auth-oauth2`, `vertx-auth-common`; CORS/CSRF handlers in `vertx-web`.
- **Operations:** `vertx-micrometer-metrics`, `vertx-health-check`, `vertx-opentelemetry`/Zipkin tracing.
- **Polyglot:** Java, Kotlin, and historically JavaScript, Groovy, Ruby, Ceylon bindings (the polyglot story is much smaller today; Java and Kotlin dominate).
- **Higher-level options:** Quarkus (built on Vert.x), Eclipse Vert.x Web + OpenAPI RouterBuilder, or `vertx-service-proxy` for async service interfaces.

## Deployment / runtime model

A Vert.x app is a plain JVM process: a `main` that creates `Vertx`, deploys verticles, and waits. Packaging is a shaded jar or normal classpath app in a container; there is no application server. Configuration is passed as JSON (`-conf config.json`), read through `ConfigRetriever` from files/env/sysprops, or fetched from a config store. Clustering (`vertx-hazelcast` on the classpath + `VertxOptions.setClustered(true)`) makes the event bus span nodes. Metrics and health checks are exposed through Micrometer/`vertx-health-check` on separate HTTP routes or the management interface. Because nothing blocks, a small container (256–512 MB, 2 CPUs) can hold many idle/streaming connections; the footprint is close to bare Netty plus your libraries.

## How it compares to siblings

Vert.x is a **toolkit**, while Spring Boot, Quarkus, Micronaut, and Dropwizard are **frameworks** with DI, conventions, and data stacks. Quarkus actually runs on Vert.x and gives you a Jakarta-annotation layer on top of it; pure Vert.x gives you the event loop without the framework. Against Spring WebFlux, both are non-blocking, but WebFlux hides the event loop behind Reactor and Spring's DI/security/data ecosystem, whereas Vert.x exposes verticles, the event bus, and handlers directly. Javalin and Dropwizard are blocking and simpler; Vert.x is the choice when the non-blocking model itself is the point.

## Adoption checklist

- Decompose the service into verticles (HTTP edge, event consumers, workers) and deploy multiple instances per core; keep verticle state single-threaded.
- Use reactive clients end to end (`vertx-pg-client`, `vertx-web-client`, Kafka client) and `Future.compose`/`CompositeFuture` instead of blocking calls.
- Push any unavoidable JDBC/file work to `vertx.executeBlocking` or worker verticles; enable blocked-thread warnings in dev.
- Add `BodyHandler`, `vertx-web-validation` or the OpenAPI `RouterBuilder`, explicit `errorHandler`s per status, and JWT/OAuth handlers where needed.
- Wire Micrometer metrics, health checks, and event-bus addresses as named constants; load config through `ConfigRetriever` (file + env).

## Dependencies and machine requirements

- **Runtime / build:** Vert.x 4.x current releases (4.5) need Java 11+ (Java 17/21 recommended; Vert.x 5 requires Java 17+). Maven or Gradle; Vert.x is a set of plain libraries — no container, no application server, and no code generation for standard Java handlers.
- **Framework pieces:** `vertx-core` pulls in Netty 4.x; `vertx-web` for `Router`/`RoutingContext`. Typical additions: `vertx-web-client`, `vertx-pg-client` or `vertx-mysql-client` (reactive SQL), `vertx-auth-jwt`/`vertx-auth-oauth2`, `vertx-health-check`, `vertx-micrometer-metrics`, `vertx-config`, `vertx-hazelcast` (clustered event bus). Native epoll/kqueue transports are optional Linux/macOS extras.
- **External services:** none required by Vert.x; the event loop, event bus, and HTTP server are in-process. A typical stack adds PostgreSQL or MongoDB, Redis, and Kafka/RabbitMQ through reactive clients.
- **Machine (dev):** 2 GB RAM minimum; 4 GB comfortable with IDE and a database container. Disk: ~50–150 MB of dependency cache per project.
- **Machine (prod):** event-loop threads default to the number of cores, so CPU sizing is direct: start with 1–2 vCPUs per instance and a 256–512 MB container. A 128–512 MB heap is typical for small services, but budget off-heap direct memory too (Netty buffers, pooled SQL connections) via `-XX:MaxDirectMemorySize`. Startup is sub-second; the app jar is a few MB plus dependencies.
- **OS / arch:** any JVM tier-1 platform (Linux, macOS, Windows; x64/arm64); containers are the usual target. There is no official native-image story; GraalVM builds are community/experimental.
- **Build extras:** Docker or Podman for integration tests (Testcontainers); if you run clustering, ensure Hazelcast ports are reachable between nodes.

## Related notes

- `frameworks/java/vertx/syntax.md` — handlers, Futures, event bus, code, pitfalls.
- `frameworks/java/vertx/strengths-and-weaknesses.md` — trade-offs and fit.
- `frameworks/java/quarkus/purpose-and-work.md` — Jakarta framework built on Vert.x.
- `frameworks/java/spring-boot/purpose-and-work.md` — blocking-first alternative with a WebFlux option.
- `languages/java/syntax.md` — modern Java and virtual threads, which change the calculus for blocking code.
