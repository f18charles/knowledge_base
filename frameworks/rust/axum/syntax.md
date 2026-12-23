---
title: Axum Syntax
type: framework
status: draft
confidence: medium
sources:
  - https://docs.rs/axum/latest/axum/
  - https://github.com/tokio-rs/axum
  - https://docs.rs/axum/latest/axum/extract/index.html
tags: [frameworks, rust, axum, syntax]
created: 2026-12-23
updated: 2026-12-23
---

# Axum syntax

Axum is the Tokio team's web framework for Rust, built as a thin, typed layer on **hyper 1.x**, **tower**, and **tokio**. Its syntax is ordinary async Rust: routing is a builder of `Router`s, handlers are `async fn`s whose arguments implement `FromRequestParts` (path, query, state, headers) or `FromRequest` (body: `Json`, `Form`, `Bytes`, `String`), and responses are any type implementing `IntoResponse`. Cross-cutting concerns are tower `Layer`s or `middleware::from_fn` functions. There is no macro-based routing and no framework-owned runtime; ownership means handler futures must be `Send` and shared state must be cheap to `Clone` (usually `Arc`-backed).

## Brief history

- **2021** — 0.1 (July 2021) by David Pedersen and the Tokio team, built on hyper + tower as a small, composable alternative to Actix Web.
- **2022** — 0.6 introduces the `State` extractor and `with_state`, simplifying typed application state.
- **2023** — 0.7 moves to hyper 1.0 and tower 0.4/0.5, adds `axum::serve`, removes `#[async_trait]` from extractor traits, and changes `Router` extraction.
- **2024–2025** — 0.8 (Dec 2024/Jan 2025) switches path syntax to `/{id}` and `/{*rest}` (matchit 0.8), drops `#[async_trait]` for `FromRequest`/`FromRequestParts` (RPITIT), and changes `Option<T>` extractor behaviour. 0.8.x is the current line on Tokio 1.x, hyper 1.x, tower 0.5.

## Feature overview

**Routing and handlers** — `Router::new().route("/users/{id}", get(h).post(create)).nest(...).merge(...).fallback(...)`; method routers `get/post/put/patch/delete/head/options/any`; handlers are `async fn` returning `impl IntoResponse` (including `Result<T, E>` when `E: IntoResponse`); `with_state` attaches shared state; `route_layer`/`layer` apply tower layers.
**Extractors and responses** — `Path<T>`, `Query<T>`, `State<T>`, `Json<T>`, `Form<T>`, `HeaderMap`, `Extension<T>`, `Request`, plus custom `FromRequestParts`/`FromRequest` impls; `#[derive(FromRef)]` for substates, `#[debug_handler]` for trait errors; `Json`, `Html`, `StatusCode`, tuples, `Response`, `axum::response::IntoResponse`.
**Middleware, errors, testing, runtime** — tower `Layer`s and `tower_http` (`TraceLayer`, `CorsLayer`, `CompressionLayer`, `TimeoutLayer`), `axum::middleware::from_fn`/`from_fn_with_state`; application errors by implementing `IntoResponse` (usually `thiserror` + `anyhow`); tests via `tower::ServiceExt::oneshot` and `http_body_util::BodyExt`; runs on Tokio (`#[tokio::main]`, `axum::serve`, graceful shutdown via `with_graceful_shutdown`), typically with `sqlx`/`diesel` for persistence.

## Outline

Bootstrap/routing → state/extractors/validation → errors → persistence → middleware → async/ownership notes → testing → cheat sheet → deliberately missing → pitfalls.

## Bootstrap, routing, and state

```rust
// Cargo.toml: axum = "0.8", tokio = { version = "1", features = ["macros", "rt-multi-thread"] },
// serde = { version = "1", features = ["derive"] }, validator = { version = "0.20", features = ["derive"] },
// sqlx = { version = "0.8", features = ["runtime-tokio", "postgres", "migrate"] },
// tower-http = { version = "0.6", features = ["trace", "cors"] }, thiserror = "2", anyhow = "1", tracing = "0.1"

#[derive(Clone)]
struct AppState { db: sqlx::PgPool }                     // PgPool is Arc-backed, so clone() is cheap

#[tokio::main]
async fn main() -> anyhow::Result<()> {
    tracing_subscriber::fmt::init();
    let db = sqlx::PgPool::connect(&std::env::var("DATABASE_URL")?).await?;
    sqlx::migrate!("./migrations").run(&db).await?;
    let app = Router::new()
        .route("/health", get(health))
        .route("/users", post(create_user).get(list_users))
        .route("/users/{id}", get(get_user))             // axum 0.8 path syntax: {id}, not :id
        .with_state(AppState { db });                   // state is attached last

    let listener = tokio::net::TcpListener::bind("0.0.0.0:3000").await?;
    axum::serve(listener, app).await?;                  // .with_graceful_shutdown(signal()) for rolling deploys
    Ok(())
}
async fn health() -> &'static str { "ok" }
```

## Extractors and validation

```rust
#[derive(Deserialize)]
struct ListParams { page: Option<u32>, per_page: Option<u32> }      // unknown fields are ignored by default

#[derive(Deserialize, Validate)]
struct CreateUser {
    #[validate(length(min = 1, max = 80))] name: String,
    #[validate(email)] email: String,
}

#[derive(Serialize, sqlx::FromRow)]
struct User { id: i64, name: String, email: String }

async fn list_users(State(state): State<AppState>, Query(params): Query<ListParams>)
    -> Result<Json<Vec<User>>, AppError> {
    let limit = params.per_page.unwrap_or(20).min(100) as i64;
    let users = sqlx::query_as::<_, User>("SELECT id, name, email FROM users ORDER BY id LIMIT $1")
        .bind(limit).fetch_all(&state.db).await?;
    Ok(Json(users))
}

async fn create_user(State(state): State<AppState>, Json(payload): Json<CreateUser>)
    -> Result<(StatusCode, Json<User>), AppError> {   // body-consuming Json must be the LAST argument
    payload.validate()?;                                 // -> 422 via From<ValidationError> for AppError
    let user = sqlx::query_as::<_, User>(
        "INSERT INTO users (name, email) VALUES ($1, $2) RETURNING id, name, email")
        .bind(&payload.name).bind(&payload.email).fetch_one(&state.db).await?;
    Ok((StatusCode::CREATED, Json(user)))
}

async fn get_user(State(state): State<AppState>, Path(id): Path<i64>) -> Result<Json<User>, AppError> {
    sqlx::query_as::<_, User>("SELECT id, name, email FROM users WHERE id = $1")
        .bind(id).fetch_optional(&state.db).await?.map(Json).ok_or(AppError::NotFound)
}
```

## Errors and responses

```rust
#[derive(Debug, thiserror::Error)]
enum AppError {
    #[error("not found")] NotFound,
    #[error("unauthorized")] Unauthorized,
    #[error("validation failed: {0}")] Validation(#[from] validator::ValidationErrors),
    #[error("database error")] Database(#[from] sqlx::Error),
}

impl IntoResponse for AppError {                         // any error type can become a response
    fn into_response(self) -> Response {
        let (status, code) = match &self {
            AppError::NotFound => (StatusCode::NOT_FOUND, "not_found"),
            AppError::Unauthorized => (StatusCode::UNAUTHORIZED, "unauthorized"),
            AppError::Validation(_) => (StatusCode::UNPROCESSABLE_ENTITY, "validation_error"),
            AppError::Database(_) => {
                tracing::error!(error = ?self, "database failure");   // log details, never return them
                (StatusCode::INTERNAL_SERVER_ERROR, "internal_error")
            }
        };
        (status, Json(serde_json::json!({ "error": code }))).into_response()
    }
}
```

## Persistence

```rust
// sqlx 0.8 with Postgres: PgPool lives in AppState, queries are async and bound via .bind(...).
// Compile-time checked variants (query_as!, query!) need DATABASE_URL or sqlx-data.json at build time;
// the runtime-checked query_as::<_, User>(...) above needs only sqlx::FromRow.
let user: Option<User> = sqlx::query_as::<_, User>("SELECT id, name, email FROM users WHERE id = $1")
    .bind(id).fetch_optional(&pool).await?;
// Transactions: let mut tx = pool.begin().await?; ...; tx.commit().await?;  (drop = rollback)
// Migrations: sqlx::migrate!("./migrations").run(&pool).await?; or diesel migrations with a sync pool
// (r2d2/deadpool) called from spawn_blocking. Keep one pool per process, created once in main().
```

## Middleware

```rust
use axum::{extract::Request, middleware::{self, Next}, response::Response};

async fn require_api_key(req: Request, next: Next) -> Result<Response, AppError> {
    if req.headers().get("x-api-key").and_then(|v| v.to_str().ok()) != Some("secret") {
        return Err(AppError::Unauthorized);             // Err must implement IntoResponse
    }
    Ok(next.run(req).await)
}

let protected = Router::new()
    .route("/admin", get(admin))
    .route_layer(middleware::from_fn(require_api_key));   // only runs when a route matches (no 404s)

let app = Router::new()
    .route("/users", get(list_users))
    .layer(TraceLayer::new_for_http())                  // runs for every request, including unmatched/404
    .with_state(state);
// Both layer() and route_layer() wrap only routes added BEFORE the call. tower-http CorsLayer,
// CompressionLayer, and TimeoutLayer plug in the same way; ServiceBuilder composes several layers.
```

## Async, ownership, and concurrency notes

```rust
// Handlers run on Tokio worker threads; their futures must be Send + 'static (no borrowed locals across await).
// std::sync::MutexGuard, RefCell/RefMut, or a sqlx::Transaction held across .await makes the future !Send:
//   { let mut guard = state.cache.lock().unwrap(); guard.insert(key); }   // drop the guard before awaiting
// Use tokio::sync::Mutex when a lock must be held across .await; prefer message passing / owned data.
// CPU-bound or blocking work: tokio::task::spawn_blocking(move || heavy(data)).await — never in the handler.
// Shared state that is not Arc-backed: wrap in Arc<T> (or Arc<Mutex<T>>/Arc<RwLock<T>>) before AppState.
// Detached work: tokio::spawn(async move { ... }) requires Send + 'static; it is cancelled only on runtime drop.
```

## Testing

```rust
use http_body_util::BodyExt;   // dev-deps: tower = { version = "0.5", features = ["util"] },
use tower::ServiceExt;         //           http-body-util = "0.1", serde_json = "1"

#[tokio::test]
async fn create_user_returns_201() {
    let app = test_app(test_pool().await);              // Router with a test PgPool as state
    let request = Request::builder().method("POST").uri("/users")
        .header("content-type", "application/json")
        .body(Body::from(r#"{"name":"Ada","email":"ada@example.com"}"#)).unwrap();
    let response = app.oneshot(request).await.unwrap();  // Router implements Service; oneshot consumes it
    assert_eq!(response.status(), StatusCode::CREATED);
    let bytes = response.into_body().collect().await.unwrap().to_bytes();
    let user: serde_json::Value = serde_json::from_slice(&bytes).unwrap();
    assert_eq!(user["name"], "Ada");
}
```

## Unique-syntax / API cheat sheet

| Feature | Syntax | Note |
|---|---|---|
| Route | `.route("/users/{id}", get(show).post(update))` | 0.8 braces; nested routers via `nest`/`merge` |
| Handler | `async fn show(Path(id): Path<i64>) -> Result<Json<User>, AppError>` | last arg may consume body |
| State | `.with_state(state)` + `State(state): State<AppState>` | attach after all routes; state must be `Clone` |
| Shared mutable state | `Arc<Mutex<T>>` or `Arc<RwLock<T>>` inside state | `tokio::sync` lock if held across `.await` |
| Query | `Query(params): Query<ListParams>` | serde `Deserialize`; unknown fields ignored |
| JSON body | `Json(payload): Json<CreateUser>` | consumes body; must be last; rejection = plain-text error by default |
| Response | `(StatusCode::CREATED, Json(user))` or `impl IntoResponse` | tuples convert via `IntoResponse` |
| Error | `impl IntoResponse for AppError` | `thiserror` enum + `From` impls; return `Result<T, AppError>` |
| Middleware (fn) | `middleware::from_fn(require_api_key)` | `async fn(Request, Next) -> Result<Response, E>` |
| Layer scope | `.route_layer(layer)` vs `.layer(layer)` | route_layer: matched routes only; both wrap earlier routes |
| Fallback | `.fallback(handler)` / `.fallback(|| async { (StatusCode::NOT_FOUND, Json(...)) })` | unmatched paths |
| Test | `app.oneshot(request).await` | `tower::ServiceExt`; body via `BodyExt::collect` |
| Path syntax gotcha | `/{id}`, `/{*rest}` | `/:id` panics at router build time in 0.8 |

## Deliberately missing

- No ORM, migrations, or query builder — `sqlx`, `diesel`, or `sea-orm` are separate crates; pools are your state.
- No DI container or configuration system — `State`/`FromRef`, `clap`/`figment`/`config`, and your own constructors.
- No derive-based request validation — extractors only deserialize; `validator`/`garde` must be called manually (or `axum-valid`).
- No built-in auth, sessions, cookies (add `axum-extra`), rate limiting, or CSRF — `tower-http` and middleware cover parts.
- No template engine, OpenAPI generation, or admin — use `askama`/`minijinja`/`utoipa` as add-ons.
- No macro routing and no bundled server runtime — handlers are plain functions, serving is `axum::serve` on Tokio.
- No graceful default error envelope — `Json<T>` rejections return plain text with 400/415/422 unless wrapped with `WithRejection` (axum-extra) or custom extractors.

## Pitfalls worth internalizing

- **Non-`Send` guard across `.await`.** Holding `std::sync::MutexGuard`, `RefMut`, or an open transaction while awaiting produces a long `Send` error; shorten the borrow or use `tokio::sync::Mutex`.
- **Extractor order.** Only the last parameter may consume the body (`Json`, `Form`, `Bytes`, `String`); a second body extractor or a body extractor before `State` will not compile.
- **0.8 path syntax.** `/:id` routers panic at startup with a helpful message; use `/{id}` and `/{*rest}`. Route conflicts also panic on overlap.
- **`layer` vs `route_layer`.** `route_layer` does not run for unmatched routes or fallback; auth/logging that must cover 404s needs `.layer(...)`. Layers only wrap routes registered before the call.
- **`State` without `.with_state`.** Missing state inference shows up as an opaque "trait bound not satisfied" error; annotate routers or use `#[debug_handler]` to see the real problem.
- **Default extractor rejections.** Malformed JSON, missing `Content-Type`, or a missing path parameter produce `JsonRejection`/`PathRejection` plain-text responses, not your JSON error envelope; wrap them if clients need consistency.
- **Blocking the runtime.** Synchronous file/database work inside an async handler occupies a worker thread; use async drivers or `spawn_blocking`.
- **Body size and timeouts.** Default body limit is 2 MB (`DefaultBodyLimit` to change); there is no default request timeout — add `TimeoutLayer`.
- **Graceful shutdown.** `axum::serve` ends immediately unless you pass `with_graceful_shutdown`; in-flight requests are dropped otherwise.
- **Clone-heavy state.** Putting non-`Arc` large structs in `State` clones them per request; keep `AppState` cheap to clone (pools, `Arc`s).
