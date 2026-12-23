---
title: Quarkus Syntax
type: framework
status: draft
confidence: medium
sources:
  - https://quarkus.io/guides/
  - https://quarkus.io/guides/cdi-reference
  - https://quarkus.io/guides/rest
tags: [frameworks, java, quarkus, syntax]
created: 2026-12-23
updated: 2026-12-23
---

# Quarkus syntax

Quarkus is a Kubernetes-native Java stack whose defining move is doing as much work as possible **at build time**: CDI wiring, configuration parsing, and much of the bootstrap are computed by the `quarkus-maven-plugin` and baked into the artifact. At runtime you write mostly standard Jakarta annotations — JAX-RS (`@Path`, `@GET`), CDI (`@ApplicationScoped`, `@Inject`), Bean Validation, JPA — plus SmallRye/Quarkus extensions for config, REST, and reactive types. Baseline is Java 17+ (use 21/25) and Jakarta EE 10 in Quarkus 3.x.

## Brief history / versions

- **2018/2019** — Red Hat starts Quarkus for containers, serverless, and GraalVM native images; 1.0 lands in late 2019.
- **2021 — 2.0** — Unified imperative/reactive model on RESTEasy Reactive and Mutiny, Vert.x underneath.
- **2023 — 3.0** — Jakarta EE 10 baseline, Java 17 minimum, `javax` → `jakarta`, Dev UI, Dev Services.
- **2023/24 — 3.x** — `quarkus-rest` replaces RESTEasy Reactive naming, `@RunOnVirtualThread`, continuous testing.
- **2025/26 — 3.20+/3.30 LTS line** — LTS every 6 months; fast-jar is default packaging, native via Mandrel/GraalVM.

## Feature overview

- **Build-time core:** ArC CDI, `quarkus-maven-plugin` augmentation, fast-jar or native executable, dev mode (`./mvnw quarkus:dev`) with live reload and continuous testing.
- **Web/REST:** `quarkus-rest` (JAX-RS on Vert.x) + `quarkus-rest-jackson`; imperative via `@Blocking`, reactive via `Uni<T>`/`Multi<T>`, virtual threads via `@RunOnVirtualThread`.
- **Config & DI:** SmallRye Config (`application.properties`, `%prod.` profiles, env overrides), `@ConfigMapping` interfaces, `@ConfigProperty`, scopes `@ApplicationScoped`/`@Singleton`/`@RequestScoped`.
- **Data:** Hibernate ORM + Panache (`PanacheEntity`, `PanacheRepository`), `@Transactional`, Flyway, reactive clients; Dev Services start databases/Kafka in dev/test.
- **Cross-cutting:** Hibernate Validator, `ExceptionMapper`, SmallRye Health, Micrometer, OpenTelemetry, OIDC/Security, OpenAPI.

## Outline

- REST resources · CDI and config · Filters and security · Panache · Validation and errors · Async/reactive · Testing · Cheat sheet · Missing · Pitfalls

## REST resources and routing

```java
@Path("/api/v1/orders") // jakarta.ws.rs — NOT Spring's @RequestMapping
@Produces(MediaType.APPLICATION_JSON) @Consumes(MediaType.APPLICATION_JSON)
public class OrderResource {
    private final OrderService orders;
    @Inject OrderResource(OrderService orders) { this.orders = orders; }

    @GET @Path("/{id}")
    public OrderResponse get(@PathParam("id") long id) { return OrderResponse.from(orders.find(id)); }

    @POST @Transactional // Panache writes need a transaction; CDI intercepts this call
    public Response create(@Valid CreateOrderRequest req) {
        Order order = orders.create(req);
        return Response.created(URI.create("/api/v1/orders/" + order.id)).entity(OrderResponse.from(order)).build();
    }
}
```

`@Blocking` on a class or method moves execution off the Vert.x event loop onto a worker thread; without it a `quarkus-rest` method runs on the event loop.

## CDI, configuration, and profiles

```java
@ApplicationScoped // normal-scoped bean: client proxy; @Singleton has no proxy
public class PricingService {
    private final PriceTable table;
    @Inject PricingService(PriceTable table) { this.table = table; }
}

@ConfigMapping(prefix = "shop.pricing") // typed config, bound once at startup and validated
public interface PricingConfig {
    @WithDefault("15m") Duration quoteTtl();       // shop.pricing.quote-ttl
    @WithDefault("0.21") BigDecimal taxRate();
    @WithName("currencies") List<String> currencies();
}

// application.properties
// shop.pricing.quote-ttl=15m
// %prod.shop.pricing.tax-rate=0.20   ← profile-scoped override
// quarkus.http.port=8080
// quarkus.datasource.db-kind=postgresql

@ApplicationScoped
public class ClockProducer {
    @Produces @Singleton Clock clock() { return Clock.systemUTC(); } // producer for third-party types
}
```

## Interceptors, filters, and security

```java
@Provider @Priority(Priorities.AUTHENTICATION)
public class RequestIdFilter implements ContainerRequestFilter { // JAX-RS filter, runs before the resource
    @Override public void filter(ContainerRequestContext ctx) {
        String id = Optional.ofNullable(ctx.getHeaderString("X-Request-Id")).orElse(UUID.randomUUID().toString());
        ctx.setProperty("requestId", id);
        ctx.getHeaders().putSingle("X-Request-Id", id);
    }
}

@ApplicationScoped
public class TimingRoutes {
    void init(@Observes Router router) {          // Vert.x route-level handler: quarkus-rest runs on Vert.x
        router.route().order(-1).handler(rc -> { rc.response().putHeader("X-Start", "1"); rc.next(); }); // must call next()
    }
}

// Security: @RolesAllowed is enough for endpoint RBAC once an identity extension (OIDC/JWT) is present
@GET @Path("/admin") @RolesAllowed("admin")
public List<OrderResponse> all() { /* ... */ }
```

Prefer JAX-RS `@RolesAllowed`/`@Authenticated` plus SmallRye JWT/OIDC over hand-written auth filters.

## Persistence with Panache

```java
@Entity @Table(name = "orders")
public class Order extends PanacheEntity {            // gives a public Long id and static helpers
    public String customerId;
    @Enumerated(EnumType.STRING) public Status status;
    @Version public long version;
}

@ApplicationScoped
public class OrderRepository implements PanacheRepository<Order> { // repository style; inject instead of static calls
    public List<Order> pendingFor(String customerId) {
        return find("customerId = ?1 and status = ?2", customerId, Status.PENDING).list();
    }
}

@ApplicationScoped
public class OrderService {
    @Inject OrderRepository repo;
    @Transactional
    public Order create(CreateOrderRequest req) {
        Order o = new Order(); o.customerId = req.customerId(); o.status = Status.PENDING;
        repo.persist(o);   // INSERT happens here; o.id is populated
        return o;
    }
}
```

Schema is managed by Flyway (`quarkus-flyway`) or `quarkus.hibernate-orm.database.generation=update` in dev only.

## Validation and error mapping

```java
public record CreateOrderRequest(@NotBlank String customerId, @NotEmpty List<@Valid OrderLine> lines) {}
public record OrderLine(@NotBlank String sku, @Min(1) int quantity) {}

public class OrderNotFoundException extends RuntimeException {
    public OrderNotFoundException(long id) { super("order " + id + " not found"); }
}

@Provider // JAX-RS maps uncaught exceptions through this; no Spring @RestControllerAdvice
public class OrderNotFoundMapper implements ExceptionMapper<OrderNotFoundException> {
    @Override public Response toResponse(OrderNotFoundException ex) {
        return Response.status(Response.Status.NOT_FOUND).type(MediaType.APPLICATION_JSON)
            .entity(new ErrorResponse("ORDER_NOT_FOUND", ex.getMessage())).build();
    }
}
```

`@Valid` on a parameter throws `ConstraintViolationException` (or `ResteasyReactiveViolationException` in newer Quarkus REST) — register a mapper for it to emit your envelope.

## Async, reactive, and virtual threads

```java
@ApplicationScoped
public class NotificationService {
    @Inject Mailer mailer;

    @Async // runs on a worker pool, returns immediately
    public void sendReceipt(long orderId) { mailer.send(orderId); }

    public Uni<OrderResponse> fetchRemote(long id) { // Mutiny: no thread held while awaiting
        return client.getOrder(id).map(OrderResponse::from);
    }

    @Scheduled(every = "5m") // quarkus-scheduler
    void reconcile() { /* ... */ }
}

@GET @Path("/slow") @RunOnVirtualThread // blocking JDBC/file I/O on a virtual thread (Java 21+)
public Report report() { return reportService.buildBlocking(); }
```

Rule of thumb: pure compute or non-blocking client calls may stay on the event loop; JDBC, file I/O, and blocking HTTP need `@Blocking` or `@RunOnVirtualThread`.

## Testing

```java
@QuarkusTest // boots the full app with the test profile; Dev Services starts PostgreSQL automatically
class OrderResourceTest {
    @Test void rejectsEmptyOrder() {
        given().contentType("application/json").body("{\"lines\":[]}")
            .when().post("/api/v1/orders")
            .then().statusCode(400).body("code", equalTo("VALIDATION_FAILED"));
    }
}

@QuarkusTest
class OrderServiceTest {
    @Inject OrderRepository repo;
    @Test @Transactional // test transaction rolls back afterwards
    void persistsOrder() { /* ... */ }
}

@QuarkusIntegrationTest // runs against the packaged jar/native binary over real HTTP
class OrderIT { /* ... */ }
```

`quarkus-junit5` + RestAssured is the standard pair; `@InjectSpy`/`@InjectMock` (or `QuarkusMock.installMockForType`) replace beans in tests.

## Unique-syntax / API cheat sheet

| Feature | Syntax | Note |
|---|---|---|
| App config | `application.properties` | profiles as `%prod.` prefixes, no YAML by default |
| Typed config | `@ConfigMapping(prefix = "shop.pricing")` | interface, build-time validated |
| Bean scope | `@ApplicationScoped` / `@Singleton` | ArC; `@Singleton` has no client proxy |
| Producer | `@Produces @Singleton` | on a CDI bean method |
| Route | `@GET @Path("/{id}")` | JAX-RS; `@PathParam`, `@QueryParam` |
| Off event loop | `@Blocking` | worker thread; `@NonBlocking` forces event loop |
| Virtual threads | `@RunOnVirtualThread` | per-method, Java 21+ |
| Reactive type | `Uni<T>`, `Multi<T>` | Mutiny, returned from resources/clients |
| Active record | `Order.findById(id)` | Panache entity statics |
| Transaction | `@Transactional` | on CDI bean methods |
| Error mapper | `@Provider implements ExceptionMapper<E>` | JAX-RS mechanism |
| Test | `@QuarkusTest`, `@QuarkusIntegrationTest` | Dev Services for deps |
| Dev mode | `./mvnw quarkus:dev` | live reload + continuous testing |

## Deliberately missing

- **No runtime component scanning.** Beans are discovered at build time; adding one means recompiling/augmenting (dev mode automates that).
- **No full CDI.** ArC lacks portable extensions, `@ConversationScoped`, and some decorator/interceptor features; no `beans.xml`-driven alternatives (use `@Alternative` + `@Priority`).
- **No external application server deployment.** The unit of deployment is the Quarkus fast-jar or native executable, not a WAR.
- **No Spring MVC annotations** unless you add the Spring DI/MVC compatibility extensions.
- **No runtime bean graph changes.** Bean definitions are fixed at build time; `@ApplicationScoped` instances are created lazily on first use.

## Pitfalls worth internalizing

- **Event-loop blocking.** A `quarkus-rest` method doing JDBC without `@Blocking`/`@RunOnVirtualThread` stalls the event loop and triggers blocked-thread warnings.
- **Self-invocation skips interceptors.** Calling a `@Transactional` or `@RolesAllowed` method from another method of the same bean bypasses ArC; inject the bean into itself or split the class.
- **Private/final methods aren't intercepted.** Interceptor bindings only apply to non-private, non-final, non-static methods.
- **Build-time vs runtime config.** `quarkus.*` build-time properties are fixed when the jar is built; changing them needs a rebuild, not just an env var.
- **Dev Services hide config errors.** Tests pass with an auto-provisioned container while prod fails on missing `quarkus.datasource.*`; pin the datasource for prod and check `%prod.` overrides.
- **Panache static methods vs repository.** Mixing active-record calls and injected repositories makes transactions/tests harder; pick one.
- **Native reflection.** DTOs not reachable from a REST endpoint or registered for reflection disappear in native images; failures show up only after a native build.
- **Extension names changed.** Older guides use `quarkus-resteasy-reactive-jackson`; current guides use `quarkus-rest` + `quarkus-rest-jackson` — don't mix them.
