---
title: Dropwizard Syntax
type: framework
status: draft
confidence: medium
sources:
  - https://www.dropwizard.io/en/stable/manual/index.html
  - https://www.dropwizard.io/en/stable/manual/core.html
  - https://www.dropwizard.io/en/stable/manual/jdbi3.html
tags: [frameworks, java, dropwizard, syntax]
created: 2026-12-23
updated: 2026-12-23
---

# Dropwizard syntax

Dropwizard is a **"bring your own assembly" framework**: it bundles proven libraries (Jetty, Jersey/JAX-RS, Jackson, Hibernate Validator, Dropwizard Metrics, JDBI 3, Logback) into one runnable fat jar, and you wire them in a single `Application` subclass. There is no DI container and no component scanning — the syntax is a YAML `Configuration` class, an `Application<C>` with `initialize`/`run`, JAX-RS `@Path` resources registered by hand, and JDBI `@SqlQuery` DAO interfaces. Dropwizard 4.x is the Jakarta EE baseline (Java 17+, use 21/25) with Jetty 11 and `jakarta.*` imports; 5.x moves to Jetty 12.

## Brief history / versions

- **2011** — Coda Hale and the Yammer team release Dropwizard: "ops-friendly, high-performance RESTful web services."
- **2012–2016** — 0.x builds the recipe (Jetty + Jersey + Jackson + Metrics + JDBI); 1.0 (2016) adds Java 8 and JUnit rules.
- **2018–2019** — 1.3/1.4: JDBI 3 becomes the documented persistence layer.
- **2020 — 2.0** — JUnit 5 (Jupiter), `DropwizardAppExtension`; Java 11 baseline.
- **2022/2023 — 3.0/4.0** — 3.0 Java 11 + JUnit 5; **4.0** moves to Jakarta EE 9/10 (`jakarta.ws.rs`, Jetty 11, Jakarta Validation).
- **2025 — 5.0** — Jetty 12, Java 17+, Jakarta EE 10; 4.x remains the conservative choice for many shops.

## Feature overview

- **Bootstrap & HTTP:** `Application<C>` with `initialize(Bootstrap)`/`run(Configuration, Environment)`; fat jar via `maven-shade-plugin`; Jetty connectors + a **separate admin connector** (health, metrics, tasks; port 8081).
- **API layer (Jersey/Jakarta REST):** `@Path` resources, `@GET`/`@POST`, `@PathParam`, `@QueryParam`, `@Valid` bodies; `ExceptionMapper`; `ContainerRequestFilter`/`ContainerResponseFilter`; `AuthDynamicFeature`.
- **Config & validation:** YAML bound to a `Configuration` subclass with Jackson (`@JsonProperty`, `@NotNull`, `@Valid`); `-Ddw.<path>=<value>` overrides; Hibernate Validator.
- **Data:** `dropwizard-jdbi3` (`Jdbi`, `onDemand`, `@SqlQuery`, `@SqlUpdate`, `@GetGeneratedKeys`), `DataSourceFactory` (HikariCP), `dropwizard-migrations` (Liquibase); no ORM.
- **Ops:** Dropwizard Metrics (`@Timed`, `@Metered`, `MetricRegistry`), `HealthCheck`s, admin `Task`s, Logback; bundles and `ConfiguredCommand`s.

## Outline

- Bootstrap and config · Resources · Wiring/commands/bundles · Middleware/auth/metrics · JDBI · Validation and errors · Async · Testing · Cheat sheet · Missing · Pitfalls

## Application bootstrap and configuration

```java
public class ShopApplication extends Application<ShopConfiguration> {
    public static void main(String[] args) throws Exception { new ShopApplication().run(args); }

    @Override public void initialize(Bootstrap<ShopConfiguration> bootstrap) {
        bootstrap.addBundle(new MigrationBundle()); // Liquibase commands on the admin port ("db migrate config.yml")
    }

    @Override public void run(ShopConfiguration config, Environment env) throws Exception {
        Jdbi jdbi = Jdbi.create(config.getDataSourceFactory().build(env.metrics(), "postgresql")); // Hikari pool + metrics
        OrderDao orders = jdbi.onDemand(OrderDao.class);
        env.jersey().register(new OrderResource(orders));   // resources are registered manually
        env.jersey().register(new ApiErrors());             // exception mappers too
        env.jersey().register(new RequestIdFilter());
        env.healthChecks().register("database", new DatabaseHealthCheck(jdbi));
    }
}

public class ShopConfiguration extends Configuration {
    @NotNull @Valid
    private DataSourceFactory database = new DataSourceFactory(); // bound from the "database:" YAML block
    @JsonProperty("database") public DataSourceFactory getDataSourceFactory() { return database; }
    @JsonProperty("database") public void setDataSourceFactory(DataSourceFactory database) { this.database = database; }

    @Min(1) private int maxOrderLines = 50; // bound from "maxOrderLines:"
    public int getMaxOrderLines() { return maxOrderLines; }
}
```

```yaml
# config.yml
server:
  applicationConnectors: [{ type: http, port: 8080 }]
  adminConnectors: [{ type: http, port: 8081 }]
logging: { level: INFO }
database:
  driverClass: org.postgresql.Driver
  url: jdbc:postgresql://localhost:5432/shop
  user: shop
  password: secret
```

Dropwizard validates `config.yml` with Hibernate Validator at startup; a missing `database.url` fails fast before Jetty opens ports.

## Resources and routing

```java
@Path("/api/v1/orders") // jakarta.ws.rs (Dropwizard 4+); javax.ws.rs on 2.x/3.x
@Produces(MediaType.APPLICATION_JSON) @Consumes(MediaType.APPLICATION_JSON)
public class OrderResource {
    private final OrderDao orders;
    public OrderResource(OrderDao orders) { this.orders = orders; } // plain constructor, wired in run()

    @GET @Path("/{id}")
    public OrderResponse get(@PathParam("id") long id) {
        return orders.findById(id).map(OrderResponse::from)
            .orElseThrow(() -> new OrderNotFoundException(id));     // mapped by OrderNotFoundMapper
    }

    @POST
    public Response create(@Valid CreateOrderRequest req) {
        long id = orders.insert(req.customerId());
        return Response.created(URI.create("/api/v1/orders/" + id))
            .entity(orders.findById(id).map(OrderResponse::from).orElseThrow()).build();
    }

    @GET
    public List<OrderResponse> search(@QueryParam("customerId") String customerId) {
        return orders.findByCustomer(customerId).stream().map(OrderResponse::from).toList();
    }
}
```

## Wiring, commands, and bundles (no DI)

```java
// Wiring is constructor calls in Application.run(); conditional wiring is plain Java.
// Custom command available as: java -jar shop.jar sync-orders config.yml
public class SyncOrdersCommand extends ConfiguredCommand<ShopConfiguration> {
    public SyncOrdersCommand() { super("sync-orders", "reconcile orders with the warehouse"); }
    @Override protected void run(Bootstrap<ShopConfiguration> bootstrap, Namespace ns, ShopConfiguration config) throws Exception {
        Jdbi jdbi = Jdbi.create(config.getDataSourceFactory().build(new MetricRegistry(), "cli"));
        jdbi.onDemand(OrderDao.class).markStaleAsCancelled();
    }
}
// bootstrap.addCommand(new SyncOrdersCommand());

// A bundle packages bootstrap + run contributions (and can register admin tasks)
public class OrderJobsBundle implements ConfiguredBundle<ShopConfiguration> {
    @Override public void initialize(Bootstrap<?> bootstrap) { }
    @Override public void run(ShopConfiguration config, Environment env) {
        env.admin().addTask(new Task("reconcile") {
            @Override public void execute(Map<String, String> params, PrintWriter out) { out.println("done"); }
        });
    }
}
```

## Middleware: filters, auth, metrics

```java
@Provider @Priority(Priorities.AUTHENTICATION) // JAX-RS filter ordering; runs before matching
public class RequestIdFilter implements ContainerRequestFilter, ContainerResponseFilter {
    @Override public void filter(ContainerRequestContext req) {
        String id = Optional.ofNullable(req.getHeaderString("X-Request-Id")).orElse(UUID.randomUUID().toString());
        req.setProperty("requestId", id);
    }
    @Override public void filter(ContainerRequestContext req, ContainerResponseContext res) {
        res.getHeaders().putSingle("X-Request-Id", req.getProperty("requestId"));
    }
}

// dropwizard-auth: filter + @Auth on resource parameters + @RolesAllowed support
AuthFilter<BasicCredentials, ShopUser> basic = new BasicCredentialAuthFilter.Builder<ShopUser>()
    .setAuthenticator(new ShopAuthenticator()).setRealm("shop").buildAuthFilter();
env.jersey().register(new AuthDynamicFeature(basic));
env.jersey().register(new AuthValueFactoryProvider.Binder<>(ShopUser.class));
env.jersey().register(RolesAllowedDynamicFeature.class);
// In a resource: public OrderResponse get(@Auth ShopUser user, @PathParam("id") long id) { ... }
// Metrics on methods: @Timed(name = "orders.create") counts and times calls; @Metered counts rates
```

## Persistence with JDBI 3

```java
public interface OrderDao {
    @SqlQuery("SELECT id, customer_id, status FROM orders WHERE id = :id")
    Optional<Order> findById(@Bind("id") long id);

    @SqlQuery("SELECT id, customer_id, status FROM orders WHERE customer_id = :customerId ORDER BY id DESC")
    List<Order> findByCustomer(@Bind("customerId") String customerId);

    @SqlUpdate("INSERT INTO orders (customer_id, status) VALUES (:customerId, 'PENDING')")
    @GetGeneratedKeys("id")                       // returned long is the generated primary key
    long insert(@Bind("customerId") String customerId);
}

// Multi-statement transaction: onDemand opens a connection per call, so wrap explicitly
jdbi.useTransaction(handle -> {
    OrderDao dao = handle.attach(OrderDao.class);
    long id = dao.insert("cus_42");
    handle.execute("INSERT INTO outbox (order_id, type) VALUES (?, 'ORDER_CREATED')", id);
});
```

Schema management is separate: Liquibase via `dropwizard-migrations` (`db migrate config.yml`) or Flyway wired in `run()`. There is no JPA/Hibernate in the default stack.

## Validation and error mapping

```java
public record CreateOrderRequest(@NotBlank String customerId, @NotEmpty List<@Valid OrderLine> lines) {}
public record OrderLine(@NotBlank String sku, @Min(1) int quantity) {}
public class OrderNotFoundException extends RuntimeException {
    public OrderNotFoundException(long id) { super("order " + id + " not found"); }
}

@Provider
public class OrderNotFoundMapper implements ExceptionMapper<OrderNotFoundException> {
    @Override public Response toResponse(OrderNotFoundException ex) {
        return Response.status(Response.Status.NOT_FOUND).type(MediaType.APPLICATION_JSON)
            .entity(new ErrorResponse("ORDER_NOT_FOUND", ex.getMessage())).build();
    }
}

@Provider // Bean Validation failures on @Valid bodies arrive as ConstraintViolationException
public class ValidationMapper implements ExceptionMapper<ConstraintViolationException> {
    @Override public Response toResponse(ConstraintViolationException ex) {
        Map<String, String> fields = ex.getConstraintViolations().stream().collect(Collectors.toMap(
            v -> v.getPropertyPath().toString(), ConstraintViolation::getMessage, (a, b) -> a));
        return Response.status(Response.Status.BAD_REQUEST).type(MediaType.APPLICATION_JSON)
            .entity(new ErrorResponse("VALIDATION_FAILED", fields)).build();
    }
}
```

Both mappers must be registered in `run()` — Dropwizard does not scan for `@Provider` classes.

## Async and scheduled work

```java
// Dropwizard is blocking: Jersey worker threads run request methods. For async, use @Suspended
// and resume the AsyncResponse from a managed executor.
@GET @Path("/{id}/report")
public void report(@PathParam("id") long id, @Suspended AsyncResponse ar) {
    reportExecutor.submit(() -> {
        try { ar.resume(reportService.build(id)); }               // 200 with entity
        catch (Exception e) { ar.resume(e); }                     // routed through exception mappers
    });
}

// Managed executor from the environment lifecycle (closed on shutdown)
// reportExecutor = env.lifecycle().executorService("report").minThreads(2).maxThreads(8).build();
ScheduledExecutorService scheduler = env.lifecycle().scheduledExecutorService("reconcile").build();
scheduler.scheduleWithFixedDelay(() -> { /* every 5 min */ }, 0, 5, TimeUnit.MINUTES);
```

## Testing

```java
class OrderApiTest {
    @RegisterExtension
    static final DropwizardAppExtension<ShopConfiguration> APP =
        new DropwizardAppExtension<>(ShopApplication.class, "src/test/resources/config-test.yml");

    @Test void returns404ForMissingOrder() {
        Response res = APP.client().target("http://localhost:" + APP.getLocalPort() + "/api/v1/orders/999")
            .request().get();
        assertEquals(404, res.getStatus());
        String body = res.readEntity(String.class); // plain string avoids registering a Jackson provider on the test client
        assertTrue(body.contains("ORDER_NOT_FOUND"));
    }
}

class OrderResourceTest {
    @RegisterExtension
    static final ResourceExtension RESOURCES = ResourceExtension.builder()
        .addResource(new OrderResource(fakeDao))                  // no HTTP server, no Jetty: unit-style resource tests
        .addProvider(new OrderNotFoundMapper()).build();

    @Test void mapsMissingOrderTo404() {
        Response res = RESOURCES.target("/api/v1/orders/999").request().get();
        assertEquals(404, res.getStatus());
    }
}
```

`DropwizardAppExtension` boots the whole app with the admin port too; Testcontainers can provide PostgreSQL and `-Ddw.database.url=...` system properties override the YAML.

## Unique-syntax / API cheat sheet

| Feature | Syntax | Note |
|---|---|---|
| App class | `extends Application<C>` | `initialize` + `run` |
| Config | `extends Configuration` + `@JsonProperty` fields | YAML validated with `@NotNull`/`@Valid` |
| Override | `-Ddw.database.url=...` | system-property path under `dw` |
| Run | `new ShopApplication().run(args)` | `server config.yml` / `db migrate config.yml` |
| Resource | `@Path` + `@GET`/`@POST` (Jersey) | register instances in `run()` |
| Error mapper | `implements ExceptionMapper<E>` | register the instance manually |
| Persistence | `@SqlQuery` / `@SqlUpdate` on a JDBI interface | `jdbi.onDemand(OrderDao.class)` |
| Transaction | `jdbi.useTransaction(handle -> ...)` | explicit for multi-DAO work |
| Auth | `AuthDynamicFeature` + `@Auth` parameter | `dropwizard-auth` |
| Metrics | `@Timed`, `@Metered`, `MetricRegistry` | admin port exposes `/metrics` |
| Health | `env.healthChecks().register(name, check)` | admin port `/healthcheck` |
| Admin port | default 8081 | tasks, health, metrics, threads |
| Test | `DropwizardAppExtension`, `ResourceExtension` | JUnit 5 extensions |

## Deliberately missing

- **No DI container.** No `@Inject`, component scan, or bean scopes; objects are constructed in `Application.run()` and passed via constructors.
- **No auto-configuration.** Nothing is created because a library is on the classpath; you register every resource, mapper, filter, and health check.
- **No ORM by default.** Hibernate/JPA are not part of the standard stack; JDBI + explicit SQL is the opinionated choice.
- **No reactive stack.** Jetty + Jersey are blocking thread-per-request; async requires `@Suspended` and an executor.
- **No WAR/external container model.** The fat jar with embedded Jetty is the deployment unit.
- **No dev-mode live reload.** The edit-run-test loop is manual; no Dev Services-like dependency containers.

## Pitfalls worth internalizing

- **Forgetting to register a provider.** `@Provider` annotations are not scanned; an unregistered `ExceptionMapper` or filter is silently ignored, and errors become default 500s.
- **Resources are singletons.** Jersey resource classes are instantiated once and shared across threads; keep them stateless (constructor-injected DAO, no mutable fields).
- **`onDemand` DAO opens a connection per call.** Two DAO calls in one business operation are two transactions unless wrapped in `jdbi.useTransaction`/`inTransaction`.
- **YAML naming.** Jackson binds by `@JsonProperty` names; a mismatch fails validation or binds null. Env-var substitution needs `SubstitutingSourceProvider`.
- **Admin port exposure.** The admin connector (8081) exposes health, metrics, tasks, and thread dumps; never publish it to the internet.
- **Config validation only covers `@Valid` fields.** Nested configs need `@Valid` on the field to validate their own constraints.
- **Blocking the Jetty thread pool.** Slow downstream calls without timeouts exhaust Jersey worker threads; configure client timeouts and size the pool deliberately.
- **JUnit 4 vs 5 and `javax` vs `jakarta`.** Old tutorials use `DropwizardAppRule`/JUnit 4 rules and `javax.ws.rs`; Dropwizard 2+/4 uses JUnit 5 extensions and `jakarta.*` imports (5.x moves to Jetty 12).
