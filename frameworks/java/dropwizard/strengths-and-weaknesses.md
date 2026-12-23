---
title: Dropwizard Strengths and Weaknesses
type: framework
status: draft
confidence: medium
sources:
  - https://www.dropwizard.io/en/stable/manual/index.html
  - https://www.dropwizard.io/en/stable/manual/core.html
  - https://github.com/dropwizard/dropwizard
tags: [frameworks, java, dropwizard, strengths, weaknesses]
created: 2026-12-23
updated: 2026-12-23
---

# Dropwizard — strengths and weaknesses

One file, both sides. TL;DR: pick Dropwizard for a small, explicit, blocking-Jetty JSON service with hand-written SQL (JDBI) and an ops-friendly admin port — especially an existing one. Avoid it for greenfield projects that need ecosystem breadth, DI, ORM, native images, or a growing community.

## Quick verdict table

| | Good fit | Poor fit |
|---|---|---|
| Service type | Focused REST/JSON APIs with SQL you control | Large enterprise platforms, event-driven/reactive services |
| Team | Senior JVM engineers who like explicit wiring and JAX-RS/JDBI | Teams wanting DI, conventions, or starter catalogs |
| Persistence | Hand-written SQL via JDBI, Liquibase | Complex domain models needing JPA/Hibernate |
| Lifecycle | Existing Dropwizard services; small stable APIs | New strategic projects with multi-year feature growth |

## One overall reason to choose Dropwizard

If you can only remember one thing: **Dropwizard is the most transparent way to run a blocking JAX-RS + JDBI service on the JVM.** One `Application` class shows every resource, mapper, filter, and health check; one YAML configures Jetty, the database pool, and logging; one fat jar starts both the API port and an admin port with health and metrics. Nothing is discovered by scanning, nothing is proxied, and the request path is easy to trace — but you write and maintain all that wiring yourself.

## Reasons to use Dropwizard (the why)

1. **Explicit wiring.** `run()` is the whole object graph; grep finds every component, and there are no proxies or conditional beans to reason about.
2. **Lean, stable dependency set.** Jetty + Jersey + Jackson + JDBI + Metrics is a small, well-understood stack compared with a Spring Boot starter tree.
3. **Ops-friendly by default.** A dedicated admin port with health checks, metrics, tasks, and thread dumps is built in.
4. **SQL-first persistence.** JDBI DAOs keep queries visible and reviewable; no ORM magic or lazy-loading surprises.
5. **Good blocking model.** Thread-per-request Jetty is simple to reason about and fine for ordinary I/O-bound CRUD services.
6. **Mature JAX-RS knowledge transfers.** Jersey resources, filters, and exception mappers are standard Jakarta REST concepts.

## Strengths

1. **Low magic, high traceability.** Stack traces map to your code and the libraries; no CGLIB proxies, classpath scanning, or auto-configuration conditions.
2. **Small footprint for a Java framework.** No DI container or auto-config scan means fast-ish startup (1–3 s) and modest memory.
3. **Curated, cohesive libraries.** Jetty, Jersey, Jackson, Hibernate Validator, JDBI, Metrics, and Logback are integrated and versioned together; fewer compatibility puzzles.
4. **Admin port as a first-class feature.** Health checks (`/healthcheck`), metrics (`/metrics`), tasks, and thread dumps are available on a separate connector from day one.
5. **Config validation at startup.** The YAML-bound `Configuration` class uses `@NotNull`/`@Valid`; misconfiguration fails before Jetty binds ports.
6. **Extensible via bundles and commands.** The same jar can run `server`, `db migrate`, `check`, and custom `ConfiguredCommand`s — useful for CLI ops.
7. **JDBI 3 is productive.** Declarative SQL interfaces, generated keys, row mapping to records, and straightforward transactions without JPA's complexity.
8. **JUnit 5 test harnesses.** `DropwizardAppExtension` for full-stack tests and `ResourceExtension` for fast resource tests without a server.
9. **Predictable request path.** Jersey filters, `@Priority`, and `ExceptionMapper`s follow the JAX-RS spec; debugging is linear.

## Weaknesses

1. **Small community and slower momentum.** Far fewer contributors and third-party integrations than Spring; releases and Jetty/Jakarta upgrades lag behind the mainstream.
2. **You wire everything.** Every resource, mapper, filter, health check, executor, and pool must be registered in `run()`; no auto-configuration and no DI container (you can add Guice, but it is not idiomatic).
3. **No ORM or JPA.** JDBI is excellent for SQL-centric services but there is no Hibernate, lazy loading, or repository abstraction; complex relational models need manual mapping and SQL.
4. **Blocking only.** Thread-per-request Jetty; high-concurrency streaming/WebSocket workloads are not its strength, and async requires `@Suspended` plus an executor.
5. **No native image story.** GraalVM native-image support is not a maintained first-class path; startup/memory benefits of Quarkus/Micronaut are out of reach.
6. **No first-party OpenAPI/Swagger.** Documentation relies on community bundles or hand-maintained specs.
7. **No dev-mode hot reload or Dev Services.** The edit-run-test loop is slower than Quarkus/Micronaut/Spring DevTools; test dependencies (DB containers) are manual.
8. **Version migration pain.** 2.x → 3.x → 4.x moved JUnit rules to extensions and `javax` → `jakarta`; many tutorials online still target old versions and don't compile.
9. **No auth or security defaults.** `dropwizard-auth` gives filters and annotations, but you bring the user store, JWT/OIDC integration, and role mapping yourself.
10. **Easy to under-engineer structure.** With no conventions, each team invents its own package layout, transaction boundaries, and error format; consistency relies on discipline.

## When to use

- An existing Dropwizard service that works and needs maintenance or incremental features.
- A small, stable JSON API over SQL where the team prefers explicit wiring and JDBI to JPA.
- A service that benefits from a built-in admin port (health, metrics, tasks) without adding Actuator-like dependencies.
- Environments that value a small, auditable dependency tree and predictable request handling.

## When NOT to use

- New strategic projects expecting years of feature growth and many integrations — Spring Boot or Quarkus are safer bets.
- Complex domain models that benefit from JPA/Hibernate or a richer data-access layer.
- Serverless, native-image, or memory-constrained deployments.
- Reactive, streaming, or very high connection-count services.
- Teams that rely on auto-configuration, dev-mode hot reload, or a large hiring pool.

## Related notes

- `frameworks/java/dropwizard/syntax.md` — bootstrap, config, resources, JDBI, tests, pitfalls.
- `frameworks/java/dropwizard/purpose-and-work.md` — architecture and request lifecycle.
- `frameworks/java/javalin/strengths-and-weaknesses.md` — simpler embedded-Jetty alternative.
- `frameworks/java/spring-boot/strengths-and-weaknesses.md` — auto-configured mainstream alternative.
- `languages/java/strengths-and-weaknesses.md` — JVM ecosystem trade-offs.

## Open questions

- For a small SQL-centric API in 2026, does Dropwizard still beat Spring Boot + JdbcClient in dependency weight and clarity, or is the ecosystem gap decisive?
- Is JDBI + hand-written SQL an advantage or a maintenance burden once the schema grows past a dozen tables?
- Does the admin-port design influence Spring Boot's Actuator, and is there anything Dropwizard exposes that Actuator does not?
- How costly is the Dropwizard 4 → 5 (Jetty 12) migration for typical applications, and will the project keep pace with future Jakarta releases?
