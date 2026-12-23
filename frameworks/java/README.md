# Java — backend frameworks

Java's backend world is dominated by JVM frameworks that sit on the Servlet/Servlet-reactive stack, plus one full enterprise standard (Jakarta EE). The decision is mostly about footprint, startup time, and how much opinionation you want.

## What each framework is mostly for

| Framework | Mostly for | Notes |
|---|---|---|
| Spring Boot | Enterprise services, monoliths, microservices, the default Java backend stack | Auto-config, DI, huge Spring ecosystem (Security, Data, Batch, Cloud) |
| Quarkus | Cloud-native microservices, Kubernetes, serverless, fast startup | Build-time processing, native images, Dev Services, Jakarta APIs |
| Micronaut | Cloud-native microservices and serverless/lambda | Compile-time DI/AOP, low reflection, fast startup, small memory |
| Vert.x | High-concurrency, event-driven and reactive services | Non-blocking event loop, polyglot, toolkit rather than framework |
| Dropwizard | Opinionated REST/JSON microservices | Jetty + Jersey + Jackson + Metrics + JDBI; lean, ops-friendly |
| Javalin | Small/mid REST APIs where simplicity wins | Minimal Jetty-based HTTP framework, no heavy magic |

## Popularity and employability

**Ranked (most → least):**

1. **Spring Boot** — dominant by a huge margin: majority of Java backend job postings, largest community, default in enterprise and Spring shops.
2. **Quarkus** — the clear second in modern cloud-native/Kubernetes roles, especially Red Hat/OpenShift-influenced shops.
3. **Micronaut** — strong cloud/serverless niche; smaller than Quarkus but growing and visible in job ads.
4. **Vert.x** — used in reactive/high-throughput systems and as a base for other frameworks, but few dedicated job ads.
5. **Dropwizard** — established in long-lived microservices and fintech/telecom, in maintenance mode for new adoption.
6. **Javalin** — niche; popular for small internal services, rare as a job keyword.

## Learning curve (hardest → easiest)

1. **Spring Boot** — huge ecosystem, auto-configuration and proxy magic; "learn Spring" means Spring Boot + Data + Security + MVC/WebFlux + testing; deep ceiling.
2. **Quarkus** — build-time model, CDI/Jakarta standards, panache, native-image debugging; moderate-high effort even for Spring devs.
3. **Vert.x** — async/reactive mental model (event loop, futures, handlers) and a toolkit programming style; low-level and unopinionated.
4. **Dropwizard** — Java + Jersey + a handful of libraries; conceptually simple, but you assemble and configure the pieces yourself.
5. **Micronaut** — familiar Spring-like annotations with less magic; moderate learning curve.
6. **Javalin** — tiny API, plain Jetty handlers; fastest to learn for someone who knows Java and HTTP.

## Best overall

**Spring Boot** — best overall and most chosen by a wide margin. Reasons: every common requirement (security/OAuth2, data access, validation, metrics, batch, messaging, OpenAPI) has a mature first-party or near-first-party solution; the job market is the largest; hiring and onboarding are easiest because "Spring" is the default Java backend skill; and it works for monoliths and microservices alike. The cost is startup time, memory, and framework complexity.

**Alternatives:** **Quarkus** or **Micronaut** when cold start, low memory, or native images matter (serverless/edge/Kubernetes); **Vert.x** when you actually need an event-loop/reactive toolkit; **Dropwizard** for a lean, no-magic service or in an existing Dropwizard estate; **Javalin** for small internal APIs.
