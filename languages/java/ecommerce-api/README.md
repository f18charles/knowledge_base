# ecommerce-api — a micro e-commerce API in Spring Boot

A small Spring Boot API with two features and two persistence
technologies, chosen deliberately:

- **Products** (CRUD) → a **JSON file** catalog (`data/products.json`)
- **Orders** (create, list, status transitions) → **SQLite** (`data/shop.db`)

No ORM, no MongoDB, no auth on purpose: micro means *the interesting
part is the language and the seams*, not the infrastructure.

> Structure borrowed from `f18charles/lets-play` (feature-first
> packages, thin controllers, `ErrorResponse` envelope +
> `GlobalExceptionHandler`, RANDOM_PORT + `HttpClient` integration
> tests, Spring Boot 4.1.2 / Java 25). Two deliberate differences:
> persistence is SQLite + JSON instead of MongoDB, and the
> security stack (JWT/RBAC) is omitted.

## Layout

| Where | What it shows |
|---|---|
| `products/ProductStore.java` | A JSON-file persistence engine: Jackson round-trip, `synchronized` intrinsic locks (the Java counterpart of Go's lock-free channel style), atomic temp-file + rename writes, monotonic ids across restarts |
| `orders/OrderRepository.java` | Plain `JdbcTemplate` against SQLite: prepared statements, `RowMapper`, generated keys, a JSON-in-TEXT items column |
| `orders/OrderStatus.java` | An enum state machine as a `switch` expression — the compiler forces every case to be considered |
| `orders/OrderService.java` | The seam between both stores: streams + price snapshot (money as integer cents) + transition enforcement |
| `common/ErrorResponse.java` + `common/exception/` | The one error shape every failure leaves the API in; `@RestControllerAdvice` maps exceptions to status codes |
| `*_test` | Unit (temp dir, no Spring), service (Mockito seam), and full-stack (real SQLite + JSON + HTTP) tiers |

## Java principles exercised

- **Records** as value types (`Product`, `Order`, DTOs) — and their
  non-bean accessors (`priceCents()`, not `getPriceCents()`)
- **Interfaces + DI** — Spring's constructor injection, no `new` in
  services
- **Lambdas + streams + `Optional`** — the functional core
- **try-with-resources** — the JSON reader in `ProductStore.load`
- **Intrinsic locks** (`synchronized`) vs Go's "don't share memory"
- **Virtual threads** — `spring.threads.virtual.enabled=true`: one
  virtual thread per request, blocking code with async throughput
- **Checked exceptions vs runtime** — `IOException` is declared at
  the seams, domain errors are runtime + advice-mapped
- **Enums + switch expressions** for the order state machine
- **Generics** (`List<OrderItem>`, `TypeReference<List<OrderItem>>`)

## Run it

Needs **JDK 25** + Maven (the pom targets `java.version=25`; this
knowledge-base environment has no JDK, so verify with):

```sh
cd languages/java/ecommerce-api
mvn spring-boot:run        # API on :8080, data/ created next to it
mvn test                   # unit + service + full-stack tiers
```

## Endpoints

```sh
curl -X POST localhost:8080/api/v1/products \
  -d '{"name":"Gizmo","description":"A gizmo","priceCents":1999}'
curl localhost:8080/api/v1/products
curl -X POST localhost:8080/api/v1/orders \
  -d '{"items":[{"productId":1,"quantity":3}]}'      # -> totalCents 5997
curl -X PATCH localhost:8080/api/v1/orders/1/status \
  -d '{"status":"SHIPPED"}'
curl localhost:8080/api/v1/orders/status/SHIPPED
```

Status machine: `PENDING → SHIPPED | CANCELLED`, `SHIPPED → DELIVERED`;
illegal transitions return **409** with the same error envelope as
everything else. Unknown ids return **404**, bad payloads **400**.

## Persistence notes

- **Catalog = JSON file**: static-ish dataset, human-editable,
  atomically rewritten (temp file + rename) — a crash can never leave
  a half-written catalog.
- **Orders = SQLite**: transactional, single-writer (pool size 1),
  `schema.sql` applied on every start (`CREATE TABLE IF NOT EXISTS`
  is idempotent).
- **Price snapshot**: an order stores the price it was bought at, so
  later catalog edits never rewrite history.
- **Money = integer cents**: no `double` ever touches a price.
