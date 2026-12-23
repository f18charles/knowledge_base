---
title: Spring Boot Purpose and Work
type: framework
status: draft
confidence: medium
sources:
  - https://docs.spring.io/spring-boot/index.html
  - https://docs.spring.io/spring-boot/reference/index.html
  - https://spring.io/projects/spring-boot
tags: [frameworks, java, spring-boot, purpose]
created: 2026-12-23
updated: 2026-12-23
---

# Spring Boot — purpose and work

## What it is / purpose

Spring Boot is the convention-over-configuration layer on top of the Spring Framework. Its job is to remove the two things that made classic Spring painful: XML-heavy wiring and "deploy to an external application server" packaging. You get a runnable `main`, an embedded servlet or reactive server, auto-configured infrastructure (DataSource, JPA, Jackson, validation, security), and a curated dependency set ("starters") where versions are known to work together.

**Choose it when:** the service is a long-lived business backend, the team already knows Spring, you need off-the-shelf integrations (JPA, Security, Kafka, Batch, Actuator, OAuth2 resource server), and you value hiring pool and documentation over startup speed. It is the default answer to "we need a Java web service by next quarter."

**Don't choose it when:** you want sub-second native startup and minimal memory (Quarkus/Micronaut), a small frozen-footprint service you can audit in an afternoon (Javalin, Dropwizard), or a non-blocking event-driven core (Vert.x, WebFlux).

## How it works

1. **Bootstrap** — `SpringApplication.run` creates an `ApplicationContext` (`AnnotationConfigServletWebServerApplicationContext` for MVC), loads `@Configuration` classes, and starts the embedded Tomcat/Jetty/Undertow on port 8080.
2. **Auto-configuration** — `@EnableAutoConfiguration` imports ~150 candidate configuration classes listed in `META-INF/spring/org.springframework.boot.autoconfigure.AutoConfiguration.imports`. Each is guarded by `@ConditionalOnClass`, `@ConditionalOnMissingBean`, `@ConditionalOnProperty`: if you put a `DataSource` on the classpath and define no `DataSource` bean, Boot builds one from `spring.datasource.*`.
3. **Component scanning** — beans are discovered under the `@SpringBootApplication` package and registered as singleton definitions. Constructor injection happens when the context refreshes.
4. **Proxy post-processing** — `BeanPostProcessor`s wrap beans in JDK dynamic proxies or CGLIB subclasses to implement `@Transactional`, `@Async`, `@PreAuthorize`, `@Cacheable`, and `@Configuration` method interception.
5. **Request lifecycle (MVC)** — `DispatcherServlet` → `HandlerMapping` → `HandlerInterceptor`s → argument resolvers (`@RequestBody`, `@PathVariable`, `@Valid`) → controller → return-value handler (Jackson) → `@RestControllerAdvice` on exception. Servlet `Filter`s and Spring Security's `FilterChainProxy` run before the servlet.
6. **Shutdown** — graceful shutdown drains in-flight requests, then destroys beans; Actuator exposes health, metrics, and runtime state.

## Key concepts

| Concept | What it is | Where you meet it |
|---|---|---|
| Starter | Curated Maven dependency + transitive auto-config | `spring-boot-starter-web`, `-data-jpa`, `-security`, `-actuator` |
| Auto-configuration | Conditional bean definitions based on classpath/properties | `application.yml`, `@ConditionalOnMissingBean` |
| `@SpringBootApplication` | Config + auto-config + scan on one package | main class |
| Bean / DI | Singleton objects wired by constructor | `@Component`, `@Service`, `@Bean` |
| Profile | Named property overlay | `application-prod.yml`, `@Profile("prod")` |
| `@ConfigurationProperties` | Typed, validated binding of a property prefix | records, `@Validated` |
| Actuator endpoint | HTTP/JMX view of runtime | `/actuator/health`, `/actuator/metrics` |
| Test slice | Narrow context for fast tests | `@WebMvcTest`, `@DataJpaTest`, `@SpringBootTest` |
| Proxy | AOP wrapper enabling transactions/security/async | `@Transactional`, `@Async`, `@PreAuthorize` |

## Typical stack & ecosystem

- **Build:** Maven (Spring Initializr `pom.xml`) or Gradle; `spring-boot-maven-plugin` builds the executable jar.
- **Web:** Spring MVC + `spring-boot-starter-validation` (Hibernate Validator) + Jackson; WebFlux + `WebClient` for reactive.
- **Data:** Spring Data JPA/Hibernate, Flyway or Liquibase, `JdbcClient`, PostgreSQL/MySQL drivers, Testcontainers in tests.
- **Security:** Spring Security 6 with JWT resource server (`spring-boot-starter-oauth2-resource-server`), method security.
- **Observability:** Actuator + Micrometer (Prometheus registry, OTLP), Micrometer Tracing (OpenTelemetry bridge).
- **Docs:** springdoc-openapi (`/swagger-ui.html`).
- **Alternatives in the same family:** Spring Cloud (config, gateway, discovery), Spring Batch, Spring Integration, Spring AI.

## Deployment / runtime model

A single executable jar (`java -jar app.jar`) or a WAR for an external container (rare). Config comes from env vars, `application-{profile}.yml`, and command-line args, in that override order. A typical production setup is a container running on Java 21/25 with `-XX:MaxRAMPercentage`, health probes pointing at `/actuator/health/liveness` and `/readiness`, and metrics scraped by Prometheus. GraalVM native images are supported for low-startup/serverless deployments but trade build time and reflection configuration for a smaller, faster process. Virtual threads (`spring.threads.virtual.enabled=true`) let Tomcat handle many blocking requests without tuning a large platform-thread pool.

## How it compares to siblings

Against **Quarkus** and **Micronaut**, Spring Boot does more at runtime and less at build time: it is the most complete ecosystem and the most predictable hiring bet, but slower to start and heavier in memory unless you add virtual threads or native images. Against **Vert.x** it is blocking-first (MVC) with a reactive option (WebFlux) rather than event-loop-first. Against **Dropwizard** it optimizes for conventions and a huge integration surface where Dropwizard optimizes for a small, explicit, assembled-by-you stack. Against **Javalin** it is a full platform versus an embedded Jetty wrapper with routing.

## Adoption checklist

- Pin the Boot BOM and use Java 21/25; let the parent/BOM manage starter versions instead of overriding them.
- Start with `starter-web`, `starter-validation`, `starter-data-jpa`, `flyway`, `actuator`, and `starter-security`; add WebFlux only for streaming/backpressure needs.
- Use constructor injection and `@ConfigurationProperties` records; keep `@Transactional` on service methods called from other beans.
- Test with slices (`@WebMvcTest`, `@DataJpaTest`) plus `@SpringBootTest` + Testcontainers `@ServiceConnection`; boot the context in CI to catch wiring errors.
- Decide concurrency explicitly: virtual threads for blocking I/O, tuned executors with `@Async`, or WebFlux for non-blocking streams.

## Dependencies and machine requirements

- **Runtime / build:** JDK 17+ for Spring Boot 3.x (Boot 4.0 / Spring Framework 7 also baseline Java 17); use JDK 21 or 25. Maven 3.6.3+ or Gradle 8.x. No annotation processor is required for core.
- **Framework pieces:** `spring-boot-starter-web` brings Spring MVC, embedded Tomcat 10.1 (Jakarta Servlet 6), Jackson, and validation APIs; `starter-webflux` swaps in Reactor Netty. Add `starter-data-jpa` (+ a JDBC driver), `flyway-core`, `starter-validation`, `starter-security`, `starter-actuator`, and `starter-test` as needed.
- **External services:** none required by Boot itself — embedded Tomcat and an in-memory DB (H2) can run standalone. A typical stack adds PostgreSQL/MySQL, Redis, and Kafka/RabbitMQ.
- **Machine (dev):** 2 GB RAM minimum for IDE + Maven/Gradle + one app; 4–8 GB comfortable. Disk: ~300–500 MB for JDK/Maven caches plus ~50–150 MB per app's dependencies.
- **Machine (prod):** JVM 512 MB–1 GB heap per service as a starting point, 0.5–1 vCPU, 256–512 MB container overhead; fat jar is ~30–80 MB. Measure before sizing; GC choice affects headroom.
- **OS / arch:** tier-1 on Linux, macOS, and Windows (x64/arm64); JVM bytecode is portable. Container images (Temurin, Corretto, distroless) are standard; no OS-specific code needed.
- **Native / extras:** native-image builds need GraalVM or Mandrel 21/25, the `native-maven-plugin`, a C toolchain (GCC or Clang with zlib), and 8+ GB RAM; use Docker for container builds. Testcontainers-style integration tests need Docker or Podman.

## Related notes

- `frameworks/java/spring-boot/syntax.md` — annotations, code, cheat sheet, pitfalls.
- `frameworks/java/spring-boot/strengths-and-weaknesses.md` — trade-offs and when to pick it.
- `languages/java/syntax.md` — records, sealed types, virtual threads.
- `languages/java/strengths-and-weaknesses.md` — the JVM/ecosystem argument in general.
- `frameworks/java/quarkus/purpose-and-work.md` — build-time DI alternative.
- `frameworks/java/micronaut/purpose-and-work.md` — AOT annotation-processing alternative.
