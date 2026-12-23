---
title: Dropwizard Purpose and Work
type: framework
status: draft
confidence: medium
sources:
  - https://www.dropwizard.io/en/stable/manual/index.html
  - https://www.dropwizard.io/en/stable/manual/core.html
  - https://www.dropwizard.io/en/stable/manual/jdbi3.html
tags: [frameworks, java, dropwizard, purpose]
created: 2026-12-23
updated: 2026-12-23
---

# Dropwizard — purpose and work

## What it is / purpose

Dropwizard is an **opinionated assembly of proven libraries** for RESTful JSON services on the JVM: Jetty for HTTP, Jersey for JAX-RS, Jackson for JSON, Hibernate Validator for input checks, Dropwizard Metrics for telemetry, JDBI 3 for SQL, and Logback for logging. Unlike Spring Boot, it does not discover or auto-configure anything: you create a configuration class, an `Application` subclass, and register the pieces you want. Its goal is to make a service that is cheap to operate: one fat jar, one YAML file, a separate admin port with health checks/metrics/tasks, and no hidden runtime machinery.

**Choose it when:** you want a small, explicit, blocking-Jetty REST API with SQL you control (JDBI) and dislike annotation-driven magic or large dependency trees; you are maintaining an existing Dropwizard service (many were built 2013–2018 and are still running); or you need a lean service with an ops-friendly admin interface.

**Don't choose it when:** you are starting a new project in 2026 and want ecosystem breadth, DI, ORM, security, or active community momentum — Spring Boot, Quarkus, or Micronaut are the mainstream choices. For tiny services, Javalin or a Go framework is simpler, and for reactive/high-concurrency work Vert.x is purpose-built.

## How it works

1. **`Application.run(args)`** parses the YAML file from the command line, builds the `Bootstrap`, runs bundles and commands, and loads the `Configuration` subclass through Jackson.
2. **`initialize(Bootstrap<C>)`** is where you add commands, configuration source providers, and bundles (e.g., Liquibase migrations). Each bundle gets a chance to contribute to the bootstrap and later to the environment.
3. **`run(C config, Environment env)`** is the wiring point. `env` exposes Jetty (`env.jersey()`), the admin context (`env.admin()`), lifecycle hooks (`env.lifecycle()`), metrics (`env.metrics()`), and health checks (`env.healthChecks()`). Resources, exception mappers, filters, health checks, managed objects, and executors are all registered here.
4. **Jetty starts two connectors:** the application connector (8080 by default) for your resources, and the admin connector (8081) for health checks, metrics, tasks, and thread dumps. Both are configured from YAML.
5. **Request lifecycle:** Jetty thread pool → Jersey `ContainerRequestFilter`s (ordered by `@Priority`) → resource method with argument injection (`@PathParam`, `@QueryParam`, `@Valid` body) → filters on the response. Exceptions bubble to the nearest registered `ExceptionMapper`.
6. **Data access** goes through JDBI 3: `jdbi.onDemand(OrderDao.class)` creates a proxy that opens a connection per call, binds `@Bind` parameters, maps result rows to records/POJOs, and closes. Use `jdbi.useTransaction(handle -> ...)` for multi-statement atomic work.
7. **Lifecycle:** anything implementing `Managed` (or built via `env.lifecycle()`) has `start()`/`stop()` called with Jetty; health checks and metrics are served by the admin context.

## Key concepts

| Concept | What it is | Where you meet it |
|---|---|---|
| `Application<C>` | Entry point; `initialize` + `run` | main class |
| `Configuration` | YAML-bound config with validation annotations | `ShopConfiguration extends Configuration` |
| `Environment` | Registry of Jersey, admin, metrics, health, lifecycle | argument to `run` |
| Resource | JAX-RS class (`@Path`) registered explicitly | Jersey, `jakarta.ws.rs` on 4.x |
| `ContainerRequestFilter` / `ExceptionMapper` | Middleware and error mapping | `@Provider` + manual registration |
| Bundle | Reusable `ConfiguredBundle` for bootstrap/run contributions | `MigrationBundle`, custom bundles |
| Command | CLI subcommand on the same jar | `db migrate`, custom `ConfiguredCommand` |
| JDBI DAO | Interface with `@SqlQuery`/`@SqlUpdate` | `jdbi.onDemand(...)` |
| Admin connector | Separate port for ops endpoints | `/healthcheck`, `/metrics`, `/tasks` |
| `DropwizardAppExtension` / `ResourceExtension` | JUnit 5 test harnesses | integration and resource tests |

## Typical stack & ecosystem

- **Web:** `dropwizard-core` (Jetty + Jersey + Jackson + Validation), `dropwizard-auth` (Basic/OAuth2 + `@RolesAllowed`), `dropwizard-jersey`, `dropwizard-http2` if needed.
- **Data:** `dropwizard-jdbi3` + JDBC driver + HikariCP (via `DataSourceFactory`), `dropwizard-migrations` (Liquibase CLI), `dropwizard-flyway` (community), `dropwizard-redis`/`dropwizard-mongo` for other stores.
- **Ops:** `dropwizard-metrics` (Codahale metrics, `@Timed`, `@Metered`, JMX/CSV/Graphite reporters), `dropwizard-health` (pluggable health checks), Logback, `dropwizard-request-logging`/`dropwizard-jul` alternatives.
- **Docs:** `dropwizard-swagger` (community) or hand-maintained OpenAPI; unlike Spring/Quarkus/Micronaut there is no first-party OpenAPI generator.
- **Testing:** `dropwizard-testing` (`DropwizardAppExtension`, `ResourceExtension`), JUnit 5, Testcontainers.
- **Configuration:** `dropwizard-configuration` (Jackson YAML + Hibernate Validator), `dropwizard-logging`.

## Deployment / runtime model

The build uses `maven-shade-plugin` (or Gradle shadow) to produce one **fat jar**. You run `java -jar shop.jar server config.yml`; the `server` command starts Jetty and blocks until shutdown. The admin port runs in the same JVM and exposes health checks, metrics, tasks, and thread dumps — a deliberate ops feature, and a port that must stay private. Configuration is one YAML file plus `-Ddw.*` overrides and optional env-var substitution via `SubstitutingSourceProvider`; secrets are commonly injected through environment variables or a config server. Because it is plain blocking Jetty, capacity is sized by the Jetty thread pool and DB connection pool; there is no event loop or reactive story. Startup is typically one to three seconds; memory is modest relative to Spring Boot because there is no DI container or auto-configuration scan.

## How it compares to siblings

Against **Spring Boot**, Dropwizard trades ecosystem and conventions for explicitness: fewer dependencies, no proxies, no auto-configuration, but also no Spring Security/Data/Batch catalog and a much smaller community. Against **Javalin**, Dropwizard is still a curated stack (Jersey, JDBI, validation, metrics, admin port), while Javalin is a routing layer over Jetty where every other piece is your choice. Against **Quarkus/Micronaut**, Dropwizard performs no build-time wiring and no native-image work; startup and memory are worse than native Quarkus but the model is simpler to trace. Against **Vert.x**, Dropwizard is blocking thread-per-request with SQL, not event-loop/reactive. Its closest historical sibling is **Jersey + embedded Jetty assembled by hand** — Dropwizard is that assembly, standardized.

## Adoption checklist

- Depend on `dropwizard-core`, `dropwizard-jdbi3`, `dropwizard-migrations`, `dropwizard-auth`, and `dropwizard-testing`; keep versions on the Dropwizard BOM.
- Register every resource, `ExceptionMapper`, filter, health check, and executor in `Application.run()` and verify by booting the app in a test.
- Keep resources stateless (constructor-injected DAOs, no mutable fields) and wrap multi-DAO writes in `jdbi.useTransaction`.
- Configure client timeouts and Jetty/Jersey thread pools deliberately; the default thread-per-request model blocks on slow downstreams.
- Keep the admin port private, move secrets to environment variables, and use `ResourceExtension` for fast tests plus `DropwizardAppExtension` for full-stack ones.

## Dependencies and machine requirements

- **Runtime / build:** Dropwizard 4.x requires Java 11+ (this note targets Java 17/21); Dropwizard 5.x requires Java 17+. Build with Maven (the documented path, using `maven-shade-plugin` for the fat jar) or Gradle; no annotation processor is required. Import the `io.dropwizard:dropwizard-dependencies` BOM to align versions.
- **Framework pieces:** `dropwizard-core` brings embedded Jetty (11 in 4.x, 12 in 5.x), Jersey (Jakarta REST), Jackson, Hibernate Validator, Dropwizard Metrics, and Logback. Typical additions: `dropwizard-jdbi3` + a JDBC driver (HikariCP via `DataSourceFactory`), `dropwizard-migrations` for Liquibase, `dropwizard-auth`, and `dropwizard-testing`.
- **External services:** none required by the framework — Jetty and the admin connector run in-process, and `DataSourceFactory` only needs a database when you register one. A typical stack adds PostgreSQL or MySQL; message brokers and caches are external libraries, not Dropwizard modules.
- **Machine (dev):** 2 GB RAM minimum for IDE + Maven + app; 4 GB comfortable with a local database container. Disk: ~150–300 MB of Maven cache per project; build output is the shaded jar.
- **Machine (prod):** thread-per-request Jetty means capacity is set by the Jetty worker pool and DB pool, not cores alone; start with 0.5–1 vCPU, 256 MB–1 GB heap, and a 512 MB–1 GB container. The fat jar is typically 60–100 MB. Startup is 1–3 s.
- **OS / arch:** standard JVM platforms (Linux, macOS, Windows; x64/arm64); containers work without special flags. There is no maintained GraalVM native-image path.
- **Build extras:** `DropwizardAppExtension` tests can run without Docker; Testcontainers + `-Ddw.database.url=...` needs Docker or Podman for database-backed tests. Keep port 8081 (admin) off public networks.

## Related notes

- `frameworks/java/dropwizard/syntax.md` — `Application`, config, JDBI, filters, testing, pitfalls.
- `frameworks/java/dropwizard/strengths-and-weaknesses.md` — trade-offs and fit.
- `frameworks/java/javalin/syntax.md` — lighter Jetty-based alternative.
- `frameworks/java/spring-boot/purpose-and-work.md` — main auto-configured alternative.
- `languages/java/syntax.md` — records and modern Java used in Dropwizard resources and DTOs.
