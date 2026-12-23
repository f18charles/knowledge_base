---
title: Micronaut Syntax
type: framework
status: draft
confidence: medium
sources:
  - https://docs.micronaut.io/latest/guide/
  - https://docs.micronaut.io/latest/guide/#di
  - https://micronaut.io/guides/
tags: [frameworks, java, micronaut, syntax]
created: 2026-12-23
updated: 2026-12-23
---

# Micronaut syntax

Micronaut has no XML and no runtime classpath scanning. Its syntax is Java annotations processed by **annotation processors at compile time**: the compiler generates bean definitions, HTTP routes, and (with Micronaut Data) repository implementations. The result is a small runtime with fast startup and low memory, in the same spirit as Quarkus but with Micronaut's own DI and HTTP APIs rather than Jakarta CDI/JAX-RS. Micronaut 4.x targets Java 17+ (use 21/25), runs on Netty, and supports Java, Kotlin, and Groovy.

## Brief history / versions

- **2018 — 1.0** — Graeme Rocher and the Grails team (Object Computing) ship a ground-up, cloud-native, AOT-DI framework on Netty.
- **2020 — 2.0** — Java 8 baseline, improved GraalVM support, Micronaut Data matures.
- **2021 — 3.0** — Java 11 baseline, Jakarta EE 9 alignment in parts, Kotlin coroutines.
- **2023 — 4.0** — Java 17 baseline, Reactor integration, `micronaut-serde` (compile-time serialization), Micronaut HTTP Client rewrite, virtual-thread support on Java 21.
- **2024/25 — 4.x** — Micronaut Test Resources, Platform BOM releases, continued 4.x line.

## Feature overview

- **Compile-time core:** annotation processors generate bean definitions and route metadata; no reflection-based DI by default; `micronaut-http-server-netty` for the server, `micronaut-platform` BOM for versions.
- **HTTP & clients:** `@Controller("/orders")`, `@Get`, `@Post`, `@Body`, `@QueryValue`, `@Header`; declarative `@Client` interfaces; `@ServerFilter` filters.
- **DI & config:** `@Singleton`, `@Prototype`, `@Factory`, `@Requires(env = "prod")`, `@Named`, constructor injection; `@ConfigurationProperties`, `application.yml` with per-environment files.
- **Data:** Micronaut Data `@JdbcRepository`/`@MongoRepository` over `CrudRepository<T, ID>`, derived queries, `@Query`; `@MappedEntity`, `@Id`, `@GeneratedValue`, `@Transactional`; Flyway.
- **Cross-cutting:** `@Valid` + Jakarta Validation, `@Error` handlers, `@Secured`/JWT/OIDC, Micrometer, OpenAPI generator, GraalVM native, Micronaut AWS.

## Outline

- Controllers and routing · DI and config · Filters and security · Micronaut Data · Validation and errors · Async/reactive · Testing · Cheat sheet · Missing · Pitfalls

## Controllers and routing

```java
@Controller("/api/v1/orders") // class-level base path
public class OrderController {
    private final OrderService orders;
    public OrderController(OrderService orders) { this.orders = orders; } // sole constructor = injected

    @Get("/{id}") // parameter name must match the URI variable; needs -parameters (added by Micronaut build plugins)
    public OrderResponse get(Long id) { return OrderResponse.from(orders.find(id)); }

    @Post @Status(HttpStatus.CREATED) // replaces building a Response just to set the code
    public OrderResponse create(@Body @Valid CreateOrderRequest req) { return OrderResponse.from(orders.create(req)); }

    @Get("/search")
    public List<OrderResponse> search(@QueryValue String customerId, @QueryValue(defaultValue = "20") int limit) {
        return orders.byCustomer(customerId, limit).stream().map(OrderResponse::from).toList();
    }
}
```

Returning `HttpResponse<T>`, `Maybe`, `Single`, or `Publisher` (Reactor) is also allowed; plain types are serialized by Jackson (or Micronaut Serialization with `micronaut-serde-jackson`).

## Dependency injection and configuration

```java
@Singleton // one instance per context; @Prototype = new per injection point
public class PricingService {
    private final PriceTable table;
    public PricingService(PriceTable table) { this.table = table; }
}

@Factory // for third-party types you cannot annotate
public class ClockFactory {
    @Singleton Clock clock() { return Clock.systemUTC(); }

    @Requires(env = "prod")                 // bean exists only in the prod environment
    @Named("strict") @Singleton Validator strictValidator() { return new StrictValidator(); }
}

@ConfigurationProperties("shop.pricing") // constructor-bound config record; validated at startup
public record PricingConfig(Duration quoteTtl, BigDecimal taxRate, List<String> currencies) {}

// application.yml
// shop.pricing: { quote-ttl: 15m, tax-rate: 0.21, currencies: [EUR, USD] }
// application-prod.yml overrides the same keys for the prod environment
```

Field injection works (`@Inject` on a non-private field) but constructor injection keeps beans immutable and testable without a container.

## Filters, security, and middleware

```java
@ServerFilter("/api/**") // Micronaut 4 filter returns a Publisher of the response
public class RequestIdFilter implements HttpServerFilter {
    @Override public Publisher<MutableHttpResponse<?>> doFilter(HttpRequest<?> request, ServerFilterChain chain) {
        String id = request.getHeaders().get("X-Request-Id", String.class)
            .orElseGet(() -> UUID.randomUUID().toString());
        return Flux.from(chain.proceed(request))
            .doOnNext(res -> res.header("X-Request-Id", id)); // response mutation on the way out
    }
}

@Client("/internal/pricing") // declarative HTTP client: interface implemented at compile time
public interface PricingClient {
    @Get("/{sku}") Single<BigDecimal> price(String sku);
}

@Secured(SecurityRule.IS_AUTHENTICATED) // rules from micronaut-security-jwt
@Controller("/api/v1/account")
public class AccountController {
    @Secured("ROLE_ADMIN")
    @Get("/admin") public List<AccountResponse> admin() { /* ... */ }
}
```

## Persistence with Micronaut Data

```java
@MappedEntity("orders")
public class Order {
    @Id @GeneratedValue(GeneratedValue.Type.IDENTITY) Long id;
    @MappedProperty("customer_id") String customerId;
    String status;
}

// No runtime JPA: the repository implementation is generated at compile time from the interface
@JdbcRepository(dialect = Dialect.POSTGRES)
public interface OrderRepository extends CrudRepository<Order, Long> {
    List<Order> findByCustomerIdAndStatus(String customerId, String status); // derived query

    @Query("SELECT * FROM orders WHERE status = :status ORDER BY id DESC LIMIT 10")
    List<Order> newestByStatus(String status);
}

@Singleton
public class OrderService {
    private final OrderRepository repo;
    public OrderService(OrderRepository repo) { this.repo = repo; }

    @Transactional // Micronaut Data transaction manager
    public Order create(CreateOrderRequest req) {
        Order order = new Order(); order.customerId = req.customerId(); order.status = "PENDING";
        return repo.save(order); // INSERT; generated id returned
    }
}
```

`@Jpa` + Hibernate is available when you need JPA rather than Micronaut Data's JDBC/JPA-lite model. Schema migrations: Flyway (`micronaut-flyway`) or `schema-generate: CREATE_UPDATE` in dev only.

## Validation and error handling

```java
public record CreateOrderRequest(@NotBlank String customerId, @NotEmpty List<@Valid OrderLine> lines) {}
public record OrderLine(@NotBlank String sku, @Min(1) int quantity) {}

public class OrderNotFoundException extends RuntimeException {
    public OrderNotFoundException(long id) { super("order " + id + " not found"); }
}

@Produces @Singleton @Error(global = true) // global exception handler: one bean converts exceptions to HTTP responses
public class ApiErrors implements ExceptionHandler<Exception, HttpResponse<?>> {
    @Override public HttpResponse<?> handle(HttpRequest request, Exception ex) {
        if (ex instanceof OrderNotFoundException notFound) {
            return HttpResponse.notFound(new ErrorResponse("ORDER_NOT_FOUND", notFound.getMessage()));
        }
        if (ex instanceof ConstraintViolationException invalid) {
            return HttpResponse.badRequest(new ErrorResponse("VALIDATION_FAILED", invalid.getMessage()));
        }
        return HttpResponse.serverError(new ErrorResponse("INTERNAL_ERROR", "unexpected failure"));
    }
}
```

You can also put `@Error(status = HttpStatus.NOT_FOUND)` on a handler class for a specific status; return `HttpResponse` with your envelope rather than raw strings.

## Async, reactive, and scheduled work

```java
@Controller("/api/v1/reports")
public class ReportController {
    private final ReportService reports;
    public ReportController(ReportService reports) { this.reports = reports; }

    @Get("/{id}") // reactive return: the event loop is not held while waiting
    public Mono<ReportResponse> report(String id) { return reports.fetchReactive(id); }

    @Get("/{id}/blocking")
    @ExecuteOn(TaskExecutors.BLOCKING) // blocking JDBC must leave the Netty event loop
    public ReportResponse blocking(String id) { return reports.buildBlocking(id); }
}

@Singleton
public class NotificationService {
    @Async // fire-and-forget; configure with micronaut.executors.*
    public void sendReceipt(long orderId) { /* mail */ }

    @Scheduled(fixedRate = "5m") // scheduling runs on the configured executor
    void reconcile() { /* ... */ }
}
```

Reactive controllers use Project Reactor (`Mono`/`Flux`) or RxJava; virtual threads (Java 21) can back a custom `@ExecuteOn` executor when you want blocking code at scale.

## Testing

```java
@MicronautTest // boots the application context with the test environment
class OrderControllerTest {
    @Inject @Client("/") HttpClient client; // in-process HTTP client, no port needed

    @Test void rejectsEmptyOrder() {
        HttpResponse<String> res = client.toBlocking().exchange(
            HttpRequest.POST("/api/v1/orders", "{\"lines\":[]}").contentType(MediaType.APPLICATION_JSON), String.class);
        assertEquals(HttpStatus.BAD_REQUEST, res.getStatus());
    }
}

@MicronautTest
class OrderServiceTest {
    @Inject OrderRepository repo;
    @MockBean(NotificationService.class) NotificationService notifications; // replaced for the whole context

    @Test void createsOrder() { /* ... */ }
}
```

`@MicronautTest` defaults to a mock environment; Micronaut Test Resources (`micronaut-test-resources-jdbc-postgresql`) starts a database container automatically in tests, similar to Quarkus Dev Services.

## Unique-syntax / API cheat sheet

| Feature | Syntax | Note |
|---|---|---|
| Controller | `@Controller("/orders")` + `@Get("/{id}")` | not JAX-RS, not Spring MVC |
| Status code | `@Status(HttpStatus.CREATED)` | no `Response` builder needed |
| Body binding | `@Body @Valid CreateOrderRequest req` | record + Jakarta validation |
| Query/default | `@QueryValue(defaultValue = "20") int limit` | path vars bind by parameter name |
| Bean scope | `@Singleton` / `@Prototype` | no `@ApplicationScoped` proxies |
| Factory | `@Factory` + `@Singleton` method | for third-party types |
| Conditional bean | `@Requires(env = "prod")` | also `property`, `missingBeans`, `beans` |
| Config binding | `@ConfigurationProperties("shop.pricing")` | constructor-bound record |
| Declarative client | `@Client("/internal") interface X` | implementation generated at compile time |
| Data repository | `@JdbcRepository(dialect = Dialect.POSTGRES)` | generated from `CrudRepository` |
| Error handler | `@Error(global = true)` + `ExceptionHandler` | returns `HttpResponse` |
| Filter | `implements HttpServerFilter` | returns `Publisher<MutableHttpResponse<?>>` |
| Offload blocking | `@ExecuteOn(TaskExecutors.BLOCKING)` | event loop stays free |
| Test | `@MicronautTest`, `@Client("/")`, `@MockBean` | in-process HTTP |

## Deliberately missing

- **No runtime scanning or reflection-based DI.** Bean definitions and routes are generated by annotation processors; a class outside the compile-time scan root (`Application` base package) is not discovered until recompiled.
- **No JAX-RS / CDI.** `@Path`, JAX-RS `@GET`, `@ApplicationScoped`, and CDI `@Inject` are not Micronaut's API (some Jakarta annotations are mapped, but the native APIs differ).
- **No Spring MVC / Spring DI syntax.** No `@RestController`, `@Autowired`, `@RequestMapping`.
- **No external servlet container.** Micronaut HTTP runs on Netty; there is no WAR deployment model.
- **No full JPA by default.** Micronaut Data generates SQL/JDBC access at compile time; Hibernate/JPA is optional (`@Jpa`).

## Pitfalls worth internalizing

- **Missing annotation processors.** Without the Micronaut annotation processor on the compile classpath (configured by the Micronaut Maven/Gradle plugins), beans and routes silently don't exist at runtime.
- **Missing `-parameters`.** Path variables and `@QueryValue` bind by parameter name; the Micronaut build plugins add `-parameters`, but hand-rolled `javac` builds break binding.
- **Blocking the event loop.** A controller doing JDBC or `Thread.sleep` directly on Netty's event loop stalls concurrent requests; use `@ExecuteOn(TaskExecutors.BLOCKING)` or a reactive type.
- **Scope mismatch.** Injecting a `@Prototype` bean into a `@Singleton` creates it once; `@Singleton` is the default for `@Controller`/`@Factory` methods.
- **`@Requires` surprises.** A bean guarded by `@Requires(env = "prod")` is missing in tests unless the environment is activated, producing `NoSuchBeanException` at startup.
- **Private fields with `@Inject`.** Field injection requires non-private fields; constructor injection avoids the issue and makes tests plain JUnit.
- **Micronaut Data ≠ JPA.** No lazy loading, dirty checking, or entity graphs; `save` is explicit and queries come from method names or `@Query` SQL.
- **Native image serialization.** Without `micronaut-serde` or reflection config, Jackson DTOs can fail in native images; Micronaut's AOT generation covers its HTTP layer, not arbitrary reflection.
