---
title: Spring Boot Syntax
type: framework
status: draft
confidence: medium
sources:
  - https://docs.spring.io/spring-boot/index.html
  - https://docs.spring.io/spring-boot/reference/index.html
  - https://docs.spring.io/spring-framework/reference/index.html
tags: [frameworks, java, spring-boot, syntax]
created: 2026-12-23
updated: 2026-12-23
---

# Spring Boot syntax

Spring Boot is not a syntax of its own — it is Spring Framework plus auto-configuration, an embedded server, and starter dependencies. The syntax is annotations on Java 21 classes plus a `pom.xml`/`build.gradle` and `application.yml`. Boot 3.x targets Jakarta EE 9+ (`jakarta.*`, not `javax.*`), requires Java 17+ (use 21 or 25), and runs on Tomcat by default.

## Brief history / versions

- **2014 — 1.0** — Starters, embedded Tomcat, `@SpringBootApplication`.
- **2018 — 2.0** — WebFlux/Netty, Micrometer, Actuator v2.
- **2022 — 3.0** — Java 17 baseline, `javax` → `jakarta`, Spring Framework 6, GraalVM native support.
- **2023/24 — 3.2/3.3** — Virtual threads (`spring.threads.virtual.enabled=true`), `RestClient`, CDS.
- **2024/25 — 3.4/3.5** — Structured logging, `@MockitoBean`; 4.0 (Framework 7) is the next major.

## Feature overview

- **Bootstrap & web:** `@SpringBootApplication`, embedded Tomcat/Jetty/Undertow, `@RestController` MVC or WebFlux `RouterFunction`.
- **DI & config:** `@Configuration`/`@Bean`/`@Service`/`@Repository`, constructor injection, `application.yml` profiles, `@ConfigurationProperties`.
- **Data:** Spring Data JPA (Hibernate), `JdbcClient`, Flyway/Liquibase auto-run, `@Transactional` proxies.
- **Cross-cutting:** servlet filters/`HandlerInterceptor`, `@RestControllerAdvice`, Bean Validation (`jakarta.validation`), Security 6, Actuator + Micrometer.
- **Runtime:** `@Async`/executors, virtual threads via one property, fat jar (`java -jar`) or native image.

## Outline

- Bootstrapping and routing · DI and configuration · Middleware and security · Persistence · Validation and errors · Async · Testing · Cheat sheet · Missing · Pitfalls

## Bootstrapping the application and routing

```java
@SpringBootApplication // = @Configuration + @EnableAutoConfiguration + @ComponentScan on this package
public class ShopApplication {
    public static void main(String[] args) { SpringApplication.run(ShopApplication.class, args); }
}

@RestController
@RequestMapping("/api/v1/orders")
class OrderController {
    private final OrderService orders;
    OrderController(OrderService orders) { this.orders = orders; } // sole constructor = implicit @Autowired

    @GetMapping("/{id}")
    OrderResponse get(@PathVariable long id) { return OrderResponse.from(orders.find(id)); } // missing -> exception -> 404

    @PostMapping @ResponseStatus(HttpStatus.CREATED)
    OrderResponse create(@Valid @RequestBody CreateOrderRequest req) { return OrderResponse.from(orders.create(req)); }
}
```

The package of `ShopApplication` is the component-scan root: a controller in `com.other` is silently not found.

## Dependency injection and configuration

```java
@Configuration
class ShopConfig {
    @Bean Clock clock() { return Clock.systemUTC(); } // method name = bean name
}
@Service
class PricingService {
    private final Clock clock;
    PricingService(Clock clock) { this.clock = clock; } // constructor injection: final fields, trivial to test
}

@ConfigurationProperties(prefix = "shop.pricing") // constructor-bound record; missing/invalid property fails startup
record PricingProperties(Duration quoteTtl, BigDecimal taxRate, List<String> currencies) {}

// application.yml
// shop.pricing: { quote-ttl: 15m, tax-rate: 0.21, currencies: [EUR, USD] }
```

Records need `@EnableConfigurationProperties(PricingProperties.class)` or `@ConfigurationPropertiesScan` on the app class.

## Middleware: filters, interceptors, security

```java
@Component
class RequestIdFilter extends OncePerRequestFilter { // servlet filter: wraps the whole DispatcherServlet
    @Override protected void doFilterInternal(HttpServletRequest req, HttpServletResponse res, FilterChain chain)
            throws ServletException, IOException {
        String id = Optional.ofNullable(req.getHeader("X-Request-Id")).orElse(UUID.randomUUID().toString());
        MDC.put("requestId", id); res.setHeader("X-Request-Id", id);
        try { chain.doFilter(req, res); } finally { MDC.remove("requestId"); }
    }
}

@Configuration
class WebConfig implements WebMvcConfigurer {
    @Override public void addInterceptors(InterceptorRegistry registry) {
        registry.addInterceptor(new AuthInterceptor()).addPathPatterns("/api/**"); // MVC-level, sees HandlerMethod
    }
}

@Bean SecurityFilterChain security(HttpSecurity http) throws Exception { // Security 6 lambda DSL; deny is explicit
    return http.authorizeHttpRequests(a -> a.requestMatchers("/actuator/health").permitAll().anyRequest().authenticated())
        .oauth2ResourceServer(o -> o.jwt(Customizer.withDefaults())).build();
}
```

## Persistence and transactions

```java
@Entity
class OrderEntity {
    @Id @GeneratedValue(strategy = GenerationType.IDENTITY) Long id;
    @Column(nullable = false) String customerId;
    @Enumerated(EnumType.STRING) Status status;
    @Version long version; // optimistic locking
}
interface OrderRepository extends JpaRepository<OrderEntity, Long> {
    List<OrderEntity> findByCustomerIdAndStatus(String customerId, Status status); // derived query
}

@Service
class OrderService {
    private final OrderRepository repo;
    OrderService(OrderRepository repo) { this.repo = repo; }

    @Transactional(readOnly = true) // proxy-based: self-invocation bypasses it
    OrderEntity find(long id) { return repo.findById(id).orElseThrow(() -> new OrderNotFoundException(id)); }

    @Transactional
    OrderEntity create(CreateOrderRequest req) { /* ... */ }
}
```

Schema changes live in `src/main/resources/db/migration/V1__init.sql` (Flyway); Hibernate `ddl-auto` should be `validate` outside tests.

## Validation and error handling

```java
record CreateOrderRequest(@NotBlank String customerId, @NotEmpty List<@Valid OrderLine> lines) {}
record OrderLine(@NotBlank String sku, @Min(1) int quantity) {}

@RestControllerAdvice // one envelope for every controller; Spring picks the most specific handler
class ApiErrors {
    @ExceptionHandler(OrderNotFoundException.class) @ResponseStatus(HttpStatus.NOT_FOUND)
    ErrorResponse notFound(OrderNotFoundException ex) { return new ErrorResponse("ORDER_NOT_FOUND", ex.getMessage()); }

    @ExceptionHandler(MethodArgumentNotValidException.class) @ResponseStatus(HttpStatus.BAD_REQUEST)
    ErrorResponse invalid(MethodArgumentNotValidException ex) {
        var fields = ex.getBindingResult().getFieldErrors().stream()
            .collect(Collectors.toMap(FieldError::getField, FieldError::getDefaultMessage));
        return new ErrorResponse("VALIDATION_FAILED", fields);
    }
}
```

## Async and concurrency

```java
@Configuration @EnableAsync
class AsyncConfig {
    @Bean ThreadPoolTaskExecutor applicationTaskExecutor() { // bean name overrides Boot's default executor
        var ex = new ThreadPoolTaskExecutor();
        ex.setCorePoolSize(8); ex.setMaxPoolSize(32); ex.setQueueCapacity(500);
        ex.setThreadNamePrefix("app-"); ex.initialize(); return ex;
    }
}

@Service
class NotificationService {
    @Async // returns immediately; exceptions go to AsyncUncaughtExceptionHandler, not the caller
    public CompletableFuture<Void> sendReceipt(long orderId) { return CompletableFuture.runAsync(() -> mailer.send(orderId)); }
}
```

For blocking I/O at scale set `spring.threads.virtual.enabled=true` (Boot 3.2+) instead of hand-tuning pools; keep `@Async` for genuine fire-and-forget work.

## Testing

```java
@SpringBootTest(webEnvironment = SpringBootTest.WebEnvironment.RANDOM_PORT)
@AutoConfigureMockMvc
class OrderApiTest {
    @Autowired MockMvc mvc;

    @Test void rejectsEmptyOrder() throws Exception {
        mvc.perform(post("/api/v1/orders").contentType(MediaType.APPLICATION_JSON).content("{\"lines\":[]}"))
           .andExpect(status().isBadRequest()).andExpect(jsonPath("$.code").value("VALIDATION_FAILED"));
    }
}

@WebMvcTest(OrderController.class) // slice: controller + MVC infra only
class OrderControllerTest {
    @Autowired MockMvc mvc;
    @MockitoBean OrderService orders; // Boot 3.4+ (replaces deprecated @MockBean)
}

@Testcontainers @SpringBootTest
class OrderRepositoryIT {
    @Container @ServiceConnection // Boot 3.1+: wires the container into spring.datasource.*
    static PostgreSQLContainer<?> pg = new PostgreSQLContainer<>("postgres:16");
}
```

## Unique-syntax / API cheat sheet

| Feature | Syntax | Note |
|---|---|---|
| App bootstrap | `@SpringBootApplication` | config + auto-config + component scan |
| Bean factory | `@Bean` in `@Configuration` | method name = bean name |
| Config binding | `@ConfigurationProperties(prefix = "x")` | constructor-bound records |
| Route | `@GetMapping("/{id}")` | MVC annotation; WebFlux uses `RouterFunction` |
| Body + validation | `@Valid @RequestBody` | Bean Validation via `jakarta.validation` |
| Error envelope | `@RestControllerAdvice` + `@ExceptionHandler` | one class, all controllers |
| Transaction | `@Transactional` | proxy-based; `readOnly` flag |
| Async | `@Async` | needs `@EnableAsync` + executor bean |
| Virtual threads | `spring.threads.virtual.enabled=true` | one property, Tomcat + executors |
| Test slice | `@WebMvcTest`, `@DataJpaTest` | fast, narrowed context |
| Testcontainers wiring | `@ServiceConnection` | no `@DynamicPropertySource` needed |

## Deliberately missing / not built in

- No built-in authentication UI or user store — Security gives you the filter chain, not identity.
- No migration DSL: Flyway/Liquibase are separate dependencies; Boot only runs them.
- No annotation-based HTTP client generation in core; use `RestClient`, `WebClient`, or Spring Cloud OpenFeign/HTTP Interfaces.
- No compile-time DI validation: wiring errors surface at startup, not at build time (unlike Quarkus/Micronaut).
- No built-in scheduler UI or job queue — `@Scheduled` is in-process only.

## Pitfalls worth internalizing

- **`@Transactional` self-invocation** — calling a `@Transactional` method from another method on the same bean skips the proxy; no transaction starts.
- **Private/final methods + proxies** — CGLIB can't intercept `private`/`final` methods; Kotlin classes need the `kotlin-spring` plugin to be `open`.
- **Component scan root** — controllers outside the `@SpringBootApplication` package are not registered; failures are 404s, not errors.
- **`ddl-auto=update` in production** — drifts silently; use Flyway/Liquibase and `validate`.
- **Blocking the event loop** — in WebFlux, one blocking call on a Netty event-loop thread stalls every request on that thread; offload or use virtual-thread MVC.
- **`@MockBean` deprecated** — Boot 3.4+ prefers `@MockitoBean` / `@MockitoSpyBean`.
- **Fat jar vs native image** — native images need reflection/AOT hints outside Boot's reach; startup drops to ~100 ms but build time rises to minutes.
