---
title: Poem Syntax
type: framework
status: draft
confidence: medium
sources:
  - https://docs.rs/poem/latest/poem/
  - https://github.com/poem-web/poem
  - https://docs.rs/poem-openapi/latest/poem_openapi/
tags: [frameworks, rust, poem, syntax]
created: 2026-12-23
updated: 2026-12-23
---

# Poem syntax

Poem is a compact, async-first web framework for Rust built on **Tokio** and **hyper 1.x**. Everything that can handle a request implements one trait, `Endpoint` (`type Output: IntoResponse; async fn call(&self, req: Request) -> Result<Self::Output>`), and the `#[handler]` attribute turns an ordinary async function with extractor arguments into an endpoint. Routes are built with `Route::new().at("/users/:id", get(get_user))`, shared state with `.data(AppState)`, middleware with `.with(...)`, `.around(...)`, `.before(...)`, `.after(...)`, and responses with `IntoResponse`. OpenAPI lives in the companion `poem-openapi` crate (protocol-first handlers, Swagger UI), while the core stays small, with optional cargo features for WebSockets, SSE, multipart, sessions, CSRF, CORS, compression, static files, and tracing/OpenTelemetry.

## Brief history

- **2020** — The poem-web project releases Poem 0.1 as a small async framework on Tokio and hyper, with an endpoint-trait design and fine-grained extractors.
- **2021–2022** — 1.x adds middleware, WebSockets, SSE, sessions/CSRF, OpenAPI (via `poem-openapi`), and a test client; the API stabilises around `Route`/`Endpoint`.
- **2023** — 2.0 migrates to hyper 1.0 and modernises the endpoint/middleware traits and extractors.
- **2024** — 3.0 removes `#[async_trait]` in favour of native async functions in traits (Rust 1.75+), updates `Endpoint` to return `Result<Self::Output>`, and aligns `poem-openapi` 5.x with hyper 1.0.
- **2025–today** — 3.1.x is current (3.1.12 at the time of writing); maintenance is steady, the community is small, and `poem-openapi` is the flagship companion crate.

## Feature overview

**Endpoints and routing** — `#[handler] async fn(extractors...) -> impl IntoResponse` or `Result<T, E>`; `Route::new().at("/users", get(h).post(h2)).at("/users/:id", get(get_user)).nest("/api", api)`; path params `:id`, tail wildcard `*path`, regex `:name<\d+>` and `<\d+>`; `get/post/put/delete/patch/head/options/any`; `EndpointExt::{with, around, before, after, data}`.
**Extractors and responses** — `Path<T>`, `Query<T>`, `Json<T>`, `Form<T>`, `Data<&T>`, `HeaderMap`, `RemoteAddr`, `Body`, `Multipart`, `CookieJar`, `Session`; `Json<T>`, `Html<T>`, `Redirect`, `StatusCode`, tuples `(StatusCode, Json<T>)`, `Response`; `IntoResponse` for custom types; `poem::Error`, `poem::Result<T>`, `error::*` helpers, `EndpointExt::catch_error`/`catch_all_error`.
**State, middleware, extras, tooling** — `.data(state)` requires `Clone + Send + Sync + 'static`, extracted as `Data<&AppState>`; built-in middleware behind features (`middleware::Tracing`, `Cors`, `Csrf`, `SizeLimit`, `NormalizePath`, `RequestId`, `Compression`, `AddData`, OpenTelemetry); `TestClient::new(app)` with `get/post/...().send().await`, `assert_status`, `assert_text`; `Server::new(TcpListener::bind(...)).run(app).await`; `poem-openapi` (`#[derive(OpenApi)]`, `OpenApiService`, Swagger UI) for OpenAPI-first services; `sqlx`/Diesel for persistence.

## Outline

Server/routing/state → handlers/extractors/validation → errors → persistence → middleware → OpenAPI → async notes → testing → cheat sheet → deliberately missing → pitfalls.

## Server, routes, and state

```rust
// Cargo.toml: poem = "3" (default features include server/tokio; add "websocket", "sse", "static-files",
// "compression", "cookie", "session", "csrf", "cors", "opentelemetry" as needed), tokio = { version = "1", features = ["macros", "rt-multi-thread"], }
// serde = { version = "1", features = ["derive"] }, sqlx = { version = "0.8", features = ["runtime-tokio", "postgres", "migrate"] },
// validator = { version = "0.20", features = ["derive"] }, thiserror = "2", tracing = "0.1"

use poem::{get, handler, listener::TcpListener, middleware::Tracing, web::Data, EndpointExt, Route, Server};
use poem::http::StatusCode;

#[derive(Clone)]
struct AppState { db: sqlx::PgPool }                     // .data() requires Clone + Send + Sync + 'static

#[tokio::main]
async fn main() -> Result<(), std::io::Error> {
    tracing_subscriber::fmt::init();
    let db = sqlx::PgPool::connect(&std::env::var("DATABASE_URL").unwrap()).await.unwrap();
    sqlx::migrate!("./migrations").run(&db).await.unwrap();

    let app = Route::new()
        .at("/health", get(health))
        .nest("/api/v1", Route::new()
            .at("/users", get(list_users).post(create_user))
            .at("/users/:id", get(get_user)))            // poem path params: :id, *rest, <regex>, :name<regex>
        .data(AppState { db })                           // attaches state; handlers extract Data<&AppState>
        .with(Tracing);                                  // wraps the route; one route value for the whole app

    Server::new(TcpListener::bind("0.0.0.0:3000")).run(app).await   // tokio::signal::ctrl_c via graceful variant
}

#[handler]
async fn health() -> &'static str { "ok" }
```

## Handlers, extractors, and validation

```rust
use poem::web::{Json, Path, Query};
use poem::IntoResponse;

#[derive(Deserialize, Validate)]
struct CreateUser {
    #[validate(length(min = 1, max = 80))] name: String,
    #[validate(email)] email: String,
}

#[derive(Serialize, sqlx::FromRow)]
struct User { id: i64, name: String, email: String }

#[derive(Deserialize)]
struct ListParams { per_page: Option<u32> }

#[handler]                                                // turns this async fn into an Endpoint
async fn list_users(Query(params): Query<ListParams>, Data(state): Data<&AppState>)
    -> Result<Json<Vec<User>>, ApiError> {
    let limit = params.per_page.unwrap_or(20).min(100) as i64;
    let users = sqlx::query_as::<_, User>("SELECT id, name, email FROM users ORDER BY id LIMIT $1")
        .bind(limit).fetch_all(&state.db).await?;        // #[from] sqlx::Error -> ApiError
    Ok(Json(users))
}

#[handler]
async fn create_user(Json(payload): Json<CreateUser>, Data(state): Data<&AppState>)
    -> Result<(StatusCode, Json<User>), ApiError> {
    payload.validate()?;                                 // ValidationErrors -> ApiError (422) via #[from]
    let user = sqlx::query_as::<_, User>(
        "INSERT INTO users (name, email) VALUES ($1, $2) RETURNING id, name, email")
        .bind(&payload.name).bind(&payload.email).fetch_one(&state.db).await?;
    Ok((StatusCode::CREATED, Json(user)))                // tuples (StatusCode, R) implement IntoResponse
}

#[handler]
async fn get_user(Path(id): Path<i64>, Data(state): Data<&AppState>) -> Result<Json<User>, ApiError> {
    let user = sqlx::query_as::<_, User>("SELECT id, name, email FROM users WHERE id = $1")
        .bind(id).fetch_optional(&state.db).await?
        .ok_or(ApiError::NotFound)?;
    Ok(Json(user))
}
// Extractor failures (wrong content type, malformed JSON, bad query/path) become poem::Error responses
// before the handler runs; handlers returning Result<T, E> need both T: IntoResponse and E: IntoResponse.
```

## Errors and responses

```rust
use poem::{IntoResponse, Response};

#[derive(Debug, thiserror::Error)]
enum ApiError {
    #[error("not found")] NotFound,
    #[error("validation failed: {0}")] Validation(#[from] validator::ValidationErrors),
    #[error("database error")] Database(#[from] sqlx::Error),
}

impl IntoResponse for ApiError {                          // custom error type -> HTTP response
    fn into_response(self) -> Response {
        let (status, code) = match &self {
            ApiError::NotFound => (StatusCode::NOT_FOUND, "not_found"),
            ApiError::Validation(_) => (StatusCode::UNPROCESSABLE_ENTITY, "validation_error"),
            ApiError::Database(e) => {
                tracing::error!(error = ?e, "database failure");   // log details, never return them
                (StatusCode::INTERNAL_SERVER_ERROR, "internal_error")
            }
        };
        (status, Json(serde_json::json!({ "error": code }))).into_response()
    }
}

// Per-endpoint error handling/transformation without changing the error type:
//   .catch_error(|err: ApiError| async move { ... })      // poem::EndpointExt
//   .catch_all_error(|err: poem::Error| async move { ... })
// Built-in helpers: poem::Error::from_string("msg", StatusCode::BAD_REQUEST), error::NotFoundError, etc.
```

## Persistence

```rust
// sqlx 0.8 on Postgres: PgPool lives inside AppState, attached via .data(...) and extracted as Data<&AppState>.
// Queries are async and bound; use ? with #[from] sqlx::Error on ApiError (map to 500 in IntoResponse).
// Transactions: let mut tx = pool.begin().await?; ...; tx.commit().await?;  (drop = rollback)
// Migrations: sqlx::migrate!("./migrations").run(&pool).await? once at startup before Server::run.
// Diesel (sync) + deadpool/r2d2: keep a sync pool in AppState and offload calls with tokio::task::spawn_blocking.
```

## Middleware

```rust
use poem::{Endpoint, Request};
use poem::middleware::AddData;

// Built-in middleware behind cargo features: Tracing, Cors, Csrf, SizeLimit, NormalizePath, RequestId,
// Compression, AddData/AddDataEndpoint, OpenTelemetry; attach with .with(...) and configure via builder methods.
let app = Route::new()
    .at("/admin", get(admin))
    .around(|ep, req| async move {                       // custom middleware without a new type or trait impl
        if req.headers().get("x-api-key").and_then(|v| v.to_str().ok()) != Some("secret") {
            return Ok(StatusCode::UNAUTHORIZED.into_response());
        }
        ep.call(req).await.map(|out| out.into_response())   // Arc<E> is an Endpoint; map output to Response
    })
    .with(Tracing)
    .with(AddData::new(FeatureFlags::default()));

// Ordering: each `.with`/`.around` wraps everything registered before it (last added runs outermost).
// Custom Endpoint (poem 3 uses native async fn in traits — no #[async_trait]):
struct RequireApiKey<E> { inner: E }
impl<E: Endpoint> Endpoint for RequireApiKey<E> {
    type Output = Response;
    async fn call(&self, req: Request) -> poem::Result<Response> {
        if req.headers().get("x-api-key").and_then(|v| v.to_str().ok()) != Some("secret") {
            return Ok(StatusCode::UNAUTHORIZED.into_response());
        }
        Ok(self.inner.get_response(req).await)           // get_response converts inner errors into a Response
    }
}
// Use a custom Endpoint directly in a route: Route::new().at("/admin", RequireApiKey { inner: get(admin) })
// (or wrap it via EndpointExt::around / implement poem::middleware::Middleware to use `.with`).
```

## OpenAPI with poem-openapi

```rust
// poem-openapi 5.x (separate crate, matched to poem 3): protocol-first handlers with #[OpenApi] + #[oai].
//   #[derive(OpenApi)] #[openapi(paths(...), components(schemas(...)))] struct ApiDoc;
//   #[OpenApi] impl Api { #[oai(path = "/users/:id", method = "get")] async fn get_user(&self, ...) -> ... }
//   let service = OpenApiService::new(Api, "Shop API", "1.0.0"); let ui = service.swagger_ui();
//   Route::new().nest("/", service).nest("/docs", ui)
// poem-openapi has its own payload/param extractors (poem_openapi::payload::Json, param::Path) and derives
// (Object, ApiResponse, Multipart); it generates /openapi.json, Swagger UI, and ReDoc endpoints.
```

## Async, ownership, and testing

```rust
// Handlers run on Tokio; the Endpoint::call future is Send, so values held across .await must be Send.
// Never hold a std::sync::MutexGuard, Rc, or RefMut across .await: use tokio::sync::Mutex/RwLock or drop it.
// `.data(T)` stores a Clone value per endpoint; extract Data<&T> to borrow it, or Data<T> to get a clone.
// Blocking/CPU work: tokio::task::spawn_blocking(move || heavy(data)).await; detached: tokio::spawn(async move { ... }).

use poem::test::TestClient;

#[tokio::test]
async fn routes_return_expected_statuses() {
    let app = Route::new().data(test_state().await)
        .at("/health", get(health))
        .at("/users", get(list_users).post(create_user))
        .at("/users/:id", get(get_user));
    let cli = TestClient::new(app);                      // in-process client, no socket

    cli.get("/health").send().await.assert_status_is_ok();
    cli.get("/health").send().await.assert_text("ok").await;

    let created = cli.post("/users")
        .header("Content-Type", "application/json")
        .body(r#"{"name":"Ada","email":"ada@example.com"}"#)
        .send().await;
    created.assert_status(StatusCode::CREATED);          // resp.assert_status_is_ok / assert_text also available

    cli.get("/users/999").send().await.assert_status(StatusCode::NOT_FOUND);
}
```

## Unique-syntax / API cheat sheet

| Feature | Syntax | Note |
|---|---|---|
| Handler | `#[handler] async fn get_user(Path(id): Path<i64>) -> Result<Json<User>, ApiError>` | turns an async fn into an `Endpoint` |
| Route | `Route::new().at("/users/:id", get(get_user))` | `:id`, `*rest`, `<regex>`, `:name<regex>`; `.nest("/api", sub)` |
| Mixed methods | `.at("/users", get(list_users).post(create_user))` | chain method endpoints |
| State | `.data(AppState { .. })` + `Data(state): Data<&AppState>` | data type: `Clone + Send + Sync + 'static` |
| Path/query/body | `Path(id): Path<i64>`, `Query(p): Query<T>`, `Json(p): Json<T>` | failed extraction -> `poem::Error` response (typically 400) |
| Response | `Json<T>`, `(StatusCode::CREATED, Json(user))`, `Response`, `impl IntoResponse` | `Result<T, E>` works when both sides are `IntoResponse` |
| Error | `impl IntoResponse for ApiError { fn into_response(self) -> Response }` | or map `poem::Error` via `.catch_error(...)` |
| Middleware | `.with(Tracing)`, `.around(\|ep, req\| async move { ... })`, `.before/.after` | last added wraps outermost |
| Custom endpoint | `impl Endpoint for X { type Output = Response; async fn call(&self, req: Request) -> poem::Result<Response> }` | native async fn in trait (Rust 1.75+), no `#[async_trait]` |
| OpenAPI | `poem-openapi`: `#[OpenApi]`, `#[oai(path = "...", method = "get")]`, `OpenApiService` | separate crate, generated docs/UI |
| Server | `Server::new(TcpListener::bind("0.0.0.0:3000")).run(app).await` | graceful-shutdown constructor also available |
| Test | `TestClient::new(app)`, `cli.get("/").send().await`, `assert_status`, `assert_text` | in-process, no sockets |

## Deliberately missing

- No ORM, migrations, or query builder — `sqlx`, `diesel`, or `sea-orm`; `AppState` and `.data(...)` hold the pool.
- No DI container or configuration system — `.data(...)` state, extractor functions, `clap`/`config`/env vars.
- No first-party validation in the core — `validator`/`garde` (or `poem-openapi`'s typed payloads with `serde` constraints).
- No admin, auth flows, user model, or session store in the core — `session`/`csrf`/`cors` features are building blocks; JWT and login are custom.
- No templating built in — use `askama`, `minijinja`, `maud`, or `poem-openapi`'s HTML responses.
- No background job queue, rate limiter, or scheduler — Tokio tasks or external crates/processes.
- No attribute-macro routing beyond `#[handler]` — uses method endpoints and `Route` builders instead.
- No first-party error envelope — extractor errors use poem's default plain-text bodies until you add handlers/wrappers.

## Pitfalls worth internalizing

- **`Data<T>` requires `Clone`.** `.data(...)` needs `Clone + Send + Sync + 'static`; put shared pools/clients in a small `Clone` struct (or `Arc`) and extract `Data<&AppState>` to borrow rather than clone per request.
- **Extractor rejections bypass `ApiError`.** Wrong `Content-Type`, malformed JSON, or bad path/query params produce `poem::Error` responses before the handler runs; use custom extractors or `.catch_error(...)` for one JSON error envelope.
- **Middleware ordering is reverse of registration intuition.** Each `.with`/`.around` wraps the endpoint built so far; the last added runs outermost. Attach auth/size limits before the routes they must protect.
- **`Endpoint` futures are `Send`.** Holding a `std::sync::MutexGuard`, `Rc`, or `RefMut` across `.await` fails to compile; use `tokio::sync` locks or shorten the borrow.
- **Blocking the Tokio worker.** Sync DB drivers, file IO, or CPU-heavy work inside a handler degrades all requests on the worker; use async drivers or `spawn_blocking`.
- **`.nest` strips the prefix.** `.nest("/api/v1", Route::new().at("/users", ...))` matches `/api/v1/users`; `.at("/api/v1/users", ...)` at the root does the same. Duplicate paths in one `Route` panic at build time.
- **`#[handler]` and extractor order.** Extractors run in argument order and each consumes its own part of the request; body-consuming `Json`/`Form` should come last, and custom extractors implementing `FromRequest` must be `Send`.
- **poem-openapi is a parallel API.** Handlers use `poem_openapi::{payload, param}` extractors and version-matched `poem-openapi` 5.x with `poem` 3.x; mismatched versions or mixing `poem::web::Json` with `poem_openapi::payload::Json` does not compile.
- **Small ecosystem, breaking majors.** 1.x → 2.x → 3.x changed traits and extractors; pin versions, read changelogs, and expect fewer tutorials than Axum/Actix.
- **Graceful shutdown and limits are opt-in.** Configure graceful shutdown, request/body size limits, timeouts, and connection limits explicitly; poem's defaults are minimal.
