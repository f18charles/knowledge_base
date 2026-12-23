---
title: Micronaut Purpose and Work
type: framework
status: draft
confidence: medium
sources:
  - https://docs.micronaut.io/latest/guide/
  - https://micronaut.io/
  - https://micronaut.io/guides/
tags: [frameworks, java, micronaut, purpose]
created: 2026-12-23
updated: 2026-12-23
---

# Micronaut — purpose and work

## What it is / purpose

Micronaut is a JVM framework for building microservices, serverless functions, and modular applications with **ahead-of-time dependency injection and HTTP routing**. It was built from scratch (not on Spring or Jakarta CDI) to avoid the two costs of reflection-heavy frameworks: startup time/memory and runtime surprises when wiring is resolved by scanning. The compiler generates the bean wiring and route tables; the runtime is small and Netty-based.

**Choose it when:** startup and memory matter (containers, serverless, AWS Lambda, GraalVM native images), you want compile-time DI without adopting Jakarta EE APIs, you like reactive programming with Reactor/RxJava, or you are building Kotlin/Groovy services (Micronaut has strong language support). It is also a good fit for small, focused microservices and CLI tools.

**Don't choose it when:** you need Spring's integration breadth, your team's skills are Spring/Jakarta-centric, or you want JPA/Hibernate as the default persistence model. Quarkus is the closer choice if you want Jakarta standards; Spring Boot is the safer choice for a big enterprise application.

## How it works

1. **Compile time.** The Micronaut annotation processor reads `@Controller`, `@Singleton`, `@Factory`, `@ConfigurationProperties`, `@JdbcRepository`, and friends. It generates classes like `$OrderControllerDefinition`, `$PricingServiceDefinition`, and repository implementations.
2. **Bean context.** At startup `ApplicationContext` (default `NettyApplicationContext` for an HTTP app) loads the generated definitions. No classpath scan happens; the set of beans is baked into the binary. `@Requires` conditions are evaluated against the environment, properties, and bean presence.
3. **HTTP handling.** Netty receives the request; generated route executors bind path/query/body arguments and invoke the controller. By default a controller method runs on the event loop, so blocking work must be offloaded with `@ExecuteOn(TaskExecutors.BLOCKING)`, or the method returns a reactive `Publisher`/`Mono`/`Flux`.
4. **Filters.** `HttpServerFilter` beans wrap route execution; Micronaut 4 filters return `Publisher<MutableHttpResponse<?>>` so they can mutate responses on the way out.
5. **Data.** Micronaut Data's processor generates repository implementations at compile time, either SQL/JDBC (`@JdbcRepository`) or over JPA (`@Jpa`); transactions come from the datastore transaction manager (`@Transactional`).
6. **Serialization & validation.** Jackson is the default JSON layer; `micronaut-serde-jackson` replaces reflection-based Jackson with compile-time Serde serializers for native-image friendliness. Jakarta Bean Validation runs through `micronaut-validation`.

## Key concepts

| Concept | What it is | Where you meet it |
|---|---|---|
| `ApplicationContext` | The DI container built from generated definitions | `ApplicationContext.run()` / `@MicronautTest` |
| Bean scope | `@Singleton` (default-ish), `@Prototype`, `@Context`, `@RequestScope` | service classes, factories |
| Factory | `@Factory` class with annotated producer methods | third-party types |
| `@Requires` | Compile-time/runtime condition for a bean | `env`, `property`, `beans`, `missingBeans` |
| `@Controller` + `@Get` | Compiled route definitions | HTTP endpoints |
| `@Client` | Declarative HTTP client interface | calls to other services |
| `HttpServerFilter` | Reactive request/response filter | headers, tracing, logging |
| `@Error` + `ExceptionHandler` | Global or status-scoped exception mapping | error envelopes |
| Micronaut Data | Compile-time repository generation (SQL or JPA) | `@JdbcRepository`, `CrudRepository` |
| Micronaut Test Resources | Auto-provisioned containers for tests | datasource/Kafka dependencies |
| Micronaut AWS | Lambda, API Gateway, and serverless integrations | serverless deployments |

## Typical stack & ecosystem

- **Build:** Maven (`micronaut-maven-plugin`) or Gradle; `mn` CLI / Micronaut Launch to generate projects; `micronaut-platform` BOM.
- **Web:** `micronaut-http-server-netty`, `micronaut-http-client`, `micronaut-http-validation` (compile-time route validation).
- **Data:** `micronaut-data-jdbc` + `micronaut-jdbc-hikari` + driver; `micronaut-data-jpa` + Hibernate when full JPA is needed; `micronaut-flyway` for migrations; MongoDB/Redis modules.
- **Security:** `micronaut-security-jwt`, `micronaut-security-oauth2`, `@Secured`.
- **Observability:** Micrometer (`micronaut-micrometer-core`), tracing (OpenTelemetry/Zipkin), `micronaut-management` endpoints.
- **Other:** `micronaut-openapi` (generates OpenAPI at compile time from controllers), `micronaut-serde`, `micronaut-scheduling`, `micronaut-kafka`, `micronaut-aws`.
- **Languages:** Java, Kotlin (coroutines), Groovy.

## Deployment / runtime model

A Micronaut app is a plain JVM process with an embedded Netty server — typically a fat jar (`java -jar`) or a Docker image. For serverless, Micronaut AWS packages handlers for Lambda/API Gateway and can be compiled to a native executable. GraalVM native images are supported via the Micronaut Maven/Gradle plugins; because the DI and HTTP layers are generated, most apps need few or no reflection hints (serialization is the common exception — use Serde or register reflect-config). Configuration comes from `application.yml`, `application-{env}.yml`, system properties, and environment variables, with property sources ordered so env vars override files. Startup is typically hundreds of milliseconds on the JVM and tens of milliseconds native for small apps.

## How it compares to siblings

Micronaut vs **Quarkus**: both compile-time DI frameworks with fast startup and native images. Quarkus builds on Jakarta CDI/JAX-RS and uses a build-step augmentation phase; Micronaut uses its own DI/HTTP APIs, pure annotation processing, and has stronger built-in support for Kotlin, Groovy, Reactor/RxJava, and AWS Lambda. Micronaut vs **Spring Boot**: same problem space, opposite runtime strategy — Micronaut has a much smaller ecosystem and talent pool but faster startup, lower memory, and compile-time wiring errors. Micronaut vs **Vert.x**: Vert.x is a low-level event-loop toolkit; Micronaut is a convention-driven framework that happens to run on Netty and can integrate with Vert.x. Micronaut vs **Javalin/Dropwizard**: those are far smaller and give you routing or a curated stack, not DI, data, and cloud integrations.

## Adoption checklist

- Start from Micronaut Launch with `micronaut-http-server-netty`, `micronaut-validation`, `micronaut-data-jdbc`, `micronaut-jdbc-hikari`, `micronaut-flyway`, `micronaut-management`, and `micronaut-openapi`.
- Keep the Micronaut Gradle/Maven plugins so annotation processors and `-parameters` are applied; verify generated bean definitions exist in the build output.
- Return reactive types or annotate blocking endpoints with `@ExecuteOn(TaskExecutors.BLOCKING)`; never do JDBC on the event loop.
- Use constructor injection, `@Singleton` services, and `@ConfigurationProperties` records; guard environment-specific beans with `@Requires`.
- Test with `@MicronautTest` + `@Client("/")` and Test Resources for databases; try a native build early to surface serialization/reflection issues.

## Dependencies and machine requirements

- **Runtime / build:** JDK 17+ for Micronaut 4.x (21/25 recommended); Maven 3.8+ or Gradle 8.x with the Micronaut Maven/Gradle plugins. Annotation processing is not optional: `micronaut-inject-java` (and the HTTP/Data processors) must run at compile time, and the plugins add `-parameters`; Kotlin and Groovy need their own Micronaut processors.
- **Framework pieces:** `micronaut-http-server-netty` (Netty/Reactor HTTP), `micronaut-http-client` for `@Client`, `micronaut-validation`; for data, `micronaut-data-jdbc` + `micronaut-jdbc-hikari` + a JDBC driver (or `micronaut-data-jpa` + Hibernate). Typical additions: `micronaut-flyway`, `micronaut-management`, `micronaut-openapi`, `micronaut-serde-jackson`, `micronaut-test-junit5`.
- **External services:** none required by the framework itself; Netty is embedded and a stateless service needs nothing else. A typical stack adds PostgreSQL/MySQL (plus Flyway), Kafka or RabbitMQ, and Redis. Micronaut Test Resources auto-provisions containers in tests when the matching module is present, which needs Docker or Podman.
- **Machine (dev):** 2 GB RAM minimum for IDE + Gradle/Maven + app; 4–8 GB comfortable with test containers. Disk: ~100–300 MB of dependency cache per project plus build output.
- **Machine (prod):** small JVM services start well under 1 s with a 128–512 MB heap, 0.25–1 vCPU, 256–512 MB containers; the fat jar is ~30–60 MB. Native executables start in tens of milliseconds and use tens of MB of RSS.
- **OS / arch:** JVM mode: Linux, macOS, Windows (x64/arm64). Native images via GraalVM; AWS Lambda deployments use Java or native custom runtimes.
- **Native prerequisites:** GraalVM/Mandrel with `native-image`, Micronaut's native build support (`native-maven-plugin` or `mn`), a C toolchain (GCC/Clang) or Docker for container builds, and 6–8+ GB RAM. Serialization is the usual reason to add `micronaut-serde` or reflection config.

## Related notes

- `frameworks/java/micronaut/syntax.md` — annotations, code, cheat sheet, pitfalls.
- `frameworks/java/micronaut/strengths-and-weaknesses.md` — trade-offs and fit.
- `frameworks/java/quarkus/purpose-and-work.md` — build-step, Jakarta-based AOT alternative.
- `frameworks/java/spring-boot/purpose-and-work.md` — runtime-configured mainstream alternative.
- `languages/java/syntax.md` — records and virtual threads used in Micronaut apps.
