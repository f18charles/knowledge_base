---
title: Quarkus Purpose and Work
type: framework
status: draft
confidence: medium
sources:
  - https://quarkus.io/guides/
  - https://quarkus.io/guides/cdi-reference
  - https://quarkus.io/blog/
tags: [frameworks, java, quarkus, purpose]
created: 2026-12-23
updated: 2026-12-23
---

# Quarkus — purpose and work

## What it is / purpose

Quarkus ("Supersonic Subatomic Java") is Red Hat's Kubernetes-native framework for Java. The problem it targets is the JVM's traditional runtime cost: slow startup, high memory, and framework bootstrapping that repeats the same reflection and annotation scanning on every restart. Quarkus shifts that work into the **build**: its Maven/Gradle plugin augments your application, resolves CDI beans, and produces either a fast-jar or a GraalVM/Mandrel native executable.

**Choose it when:** you want Java with fast startup and low memory (serverless, scale-to-zero, dense containers, CLI-style services), you like the standard Jakarta APIs (JAX-RS, CDI, JPA, Bean Validation), and you value dev mode with live reload, continuous testing, and Dev Services that spin up databases/Kafka automatically.

**Don't choose it when:** your team's entire muscle memory and third-party integrations are Spring-specific, you depend on a library that only works through runtime reflection, or your process needs full CDI/runtime plugin behavior. Spring Boot remains the safer ecosystem bet.

## How it works

1. **Augmentation (build time).** `quarkus-maven-plugin` runs the Quarkus build step chain. Extensions contribute build items; ArC validates the CDI graph, removes unused beans, and generates bytecode for injection and interceptors. Config is parsed and defaults are baked in.
2. **Bootstrap (runtime).** The generated `Application` class starts a small runtime: it reads runtime config, starts Vert.x (even for servlet-style REST), instantiates the remaining beans, and registers routes.
3. **HTTP layer.** `quarkus-rest` is JAX-RS implemented on Vert.x. Routes are registered at build time. A request runs on a Vert.x event loop unless the method is `@Blocking` (worker pool) or `@RunOnVirtualThread` (Java 21 virtual thread); the choice is per method and known at build time.
4. **CDI (ArC).** `@ApplicationScoped` beans are lazily created with client proxies so scopes work across injection points; `@Singleton` beans are created directly and must avoid circular dependencies. Interceptors and decorators are applied by generated subclasses/call sites.
5. **Persistence.** Hibernate ORM runs inside the app; Panache adds static methods or repository helpers. Dev Services starts a container (PostgreSQL, MySQL, Kafka, Redis…) when the extension is present and no URL is configured.
6. **Dev mode & tests.** `quarkus:dev` watches sources, recompiles, re-augments, and restarts on change; `@QuarkusTest` boots the app once with the `test` profile and runs inside the same JVM.

## Key concepts

| Concept | What it is | Where you meet it |
|---|---|---|
| Extension | A Quarkus module that contributes dependencies + build steps | `quarkus-rest`, `quarkus-hibernate-orm-panache`, `quarkus-oidc` |
| Build-time augmentation | Framework processing done at build, not at startup | `quarkus-maven-plugin`, build logs |
| Fast-jar | Quarkus' default packaging: a `quarkus-app/` directory with `quarkus-run.jar` | `target/quarkus-app/` |
| Native image | Ahead-of-time compiled executable via GraalVM/Mandrel | `-Pnative`, `native` profile |
| ArC | Quarkus' build-time CDI implementation | `@ApplicationScoped`, `@Inject`, `@Produces` |
| Panache | Active-record/repository layer over Hibernate ORM | `PanacheEntity`, `PanacheRepository` |
| Dev mode | Live reload + continuous testing console | `./mvnw quarkus:dev` |
| Dev Services | Auto-provisioned containers for unconfigured dependencies | tests and dev mode |
| Config profile | `%dev`, `%test`, `%prod` prefixes and build-time vs runtime config | `application.properties` |

## Typical stack & ecosystem

- **Build:** Maven (recommended, `quarkus-maven-plugin`) or Gradle; extension catalog via `quarkus` CLI / code.quarkus.io.
- **Web & API:** `quarkus-rest` + `quarkus-rest-jackson`, `quarkus-smallrye-openapi`, `quarkus-hibernate-validator`.
- **Data:** `quarkus-hibernate-orm-panache`, `quarkus-jdbc-postgresql`, `quarkus-flyway`, `quarkus-reactive-pg-client` for reactive SQL.
- **Security:** `quarkus-oidc`, `quarkus-smallrye-jwt`, `quarkus-security` with `@RolesAllowed`.
- **Messaging / async:** `quarkus-messaging-kafka` (SmallRye Reactive Messaging), `quarkus-scheduler`, `quarkus-vertx`.
- **Observability:** `quarkus-smallrye-health`, `quarkus-micrometer-registry-prometheus`, `quarkus-opentelemetry`.
- **Testing:** `quarkus-junit5`, RestAssured, `quarkus-test-common` mocks, `@QuarkusIntegrationTest`.

## Deployment / runtime model

The default artifact is a **fast-jar**: `target/quarkus-app/quarkus-run.jar` plus `lib/` and `quarkus/` directories, launched with `java -jar`. With `-Pnative` (or `-Dquarkus.native.container-build=true`) it becomes a standalone executable with roughly 30–100 ms startup and tens of MB RSS on small services, at the cost of minutes-long multi-stage Docker builds. Config is split into build-time-fixed (`quarkus.*` marked build time) and runtime overrideable (env vars, system properties, `application.properties`). Containers are the normal target: distroless or UBI images, health at `/q/health/live` and `/q/health/ready`, metrics at `/q/metrics`.

## How it compares to siblings

Against **Spring Boot**, Quarkus trades ecosystem breadth and hiring familiarity for build-time wiring, fast dev loops, and native-first design; Jakarta APIs make it feel familiar to Java EE veterans while Spring users must unlearn `@RestController`/`@Autowired`. Against **Micronaut**, both are AOT/build-time frameworks, but Quarkus uses CDI + JAX-RS + build steps (augmentation), while Micronaut uses its own DI and compile-time annotation processors with Netty, and is less committed to Jakarta APIs. Against **Vert.x**, Quarkus sits on top of it and gives a higher-level, annotation-driven programming model. Against **Javalin/Dropwizard**, it is a full platform, not a router or a lean assembled stack.

## Adoption checklist

- Generate the project from code.quarkus.io or the Quarkus CLI with `quarkus-rest`, `quarkus-rest-jackson`, `quarkus-hibernate-orm-panache`, `quarkus-jdbc-postgresql`, `quarkus-flyway`, `quarkus-smallrye-health`, and `quarkus-micrometer-registry-prometheus`.
- Mark every JDBC/file/blocking HTTP endpoint `@Blocking` or `@RunOnVirtualThread`; let pure compute stay on the event loop.
- Use `@ConfigMapping` for typed config and verify `%prod.` overrides; distinguish build-time-fixed properties from runtime ones.
- Pick Panache active-record or repository style per domain, not both; keep `@Transactional` at the service boundary.
- Run `@QuarkusTest` with RestAssured and `@QuarkusIntegrationTest` against the packaged jar; build native only when startup/memory numbers justify it.

## Dependencies and machine requirements

- **Runtime / build:** JDK 17+ for Quarkus 3.x (21/25 recommended); Maven 3.8.6+ (recommended, with the Quarkus Maven plugin) or Gradle. Build-time augmentation is mandatory: the plugin runs extension build steps, generates ArC bytecode, and indexes application classes with Jandex — there is no runtime classpath scanner.
- **Framework pieces:** `quarkus-rest` + `quarkus-rest-jackson` (JAX-RS on Vert.x/Netty), `quarkus-arc` (CDI, pulled in transitively); typical additions: `quarkus-hibernate-orm-panache`, `quarkus-jdbc-postgresql`, `quarkus-flyway`, `quarkus-hibernate-validator`, `quarkus-smallrye-health`, `quarkus-micrometer-registry-prometheus`, `quarkus-oidc`.
- **External services:** none required by Quarkus itself. Dev Services starts PostgreSQL/Kafka/Redis containers automatically in dev/test when the extension is present and no URL is configured — that needs a running Docker or Podman daemon. Production typically adds PostgreSQL, Kafka, and/or Redis.
- **Machine (dev):** 2 GB RAM minimum (4–8 GB comfortable with IDE, dev mode, and one or two Dev Services containers). Disk: JDK/Maven plus ~100–300 MB of Maven cache per project.
- **Machine (prod):** fast-jar: 128–512 MB heap is a reasonable small-service starting point, 0.25–1 vCPU, 256–512 MB container; artifact ~40–100 MB. Native executable: tens of MB RSS and ~30–100 ms startup, often a 64–256 MB container.
- **OS / arch:** JVM mode runs on Linux, macOS, and Windows (x64/arm64). Native builds run on Linux/macOS; on Windows use a container build (Docker/Podman with WSL2).
- **Native prerequisites:** Mandrel or GraalVM (matched to the Quarkus LTS line), the `native` Maven/Gradle profile, a C toolchain (GCC/Clang, glibc or musl) or Docker for container builds, and 6–8+ GB RAM; native compilation takes minutes and belongs in CI, not the dev loop.

## Related notes

- `frameworks/java/quarkus/syntax.md` — annotations, code, cheat sheet, pitfalls.
- `frameworks/java/quarkus/strengths-and-weaknesses.md` — trade-offs and fit.
- `languages/java/syntax.md` — modern Java used in Quarkus code.
- `frameworks/java/spring-boot/purpose-and-work.md` — the runtime-configured comparison point.
- `frameworks/java/micronaut/purpose-and-work.md` — the other AOT-first Java framework.
