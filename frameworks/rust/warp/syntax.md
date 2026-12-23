---
title: Warp Syntax
type: framework
status: draft
confidence: medium
sources:
  - https://docs.rs/warp/latest/warp/
  - https://github.com/seanmonstar/warp
  - https://docs.rs/warp/latest/warp/filters/index.html
tags: [frameworks, rust, warp, syntax]
created: 2026-12-23
updated: 2026-12-23
---

# Warp syntax

Warp is a Rust web framework built on **hyper** and **Tokio** around a single idea: **everything is a filter**. A `Filter` is a typed function from request parts to a value or a `Rejection`; `warp::path`, `warp::get`, `warp::query`, `warp::body::json`, and `warp::header` are small filters combined with `.and(...)`, `.or(...)`, `.map(...)`, `.and_then(...)`, and `.recover(...)`. Routes are just a composed filter value served by `warp::serve`. There are no attribute macros and no framework DI: shared state is a `warp::any().map(move || state.clone())` filter, handlers are `async fn`s returning `Result<impl Reply, Rejection>`, and errors are modelled as rejections that must be recovered into responses.

## Brief history

- **2017** — Sean McArthur (hyper's author) releases Warp 0.1 on hyper 0.11, tokio-core, and futures 0.1; filters were designed for compile-time composition of request handling.
- **2019** — 0.2 moves to `async`/`await` and hyper 0.13/Tokio 0.2; the filter API stays the defining abstraction.
- **2020–2021** — 0.3 rebases on hyper 0.14 and Tokio 1.0, adds `warp::serve`, improves WebSockets and test utilities; 0.3.x becomes the long-lived stable line.
- **2022–today** — 0.3.x patch releases (0.3.7 in the 0.3 line) fix security and dependency issues; development is slow, and hyper 1.0 support has been long pending — check the current release before starting a new project.

## Feature overview

**Filters and routing** — primitive filters `warp::path("users")`, `warp::path::param::<i64>()`, `warp::path::end()`, the `warp::path!("api" / "v1" / "users" / i64)` macro, `warp::get/post/put/delete/patch/head/options`, `warp::query::<T>()`, `warp::header::optional::<String>(...)`, `warp::header::headers_cloned()`, `warp::host()`, `warp::addr()`; combinators `and`, `or`, `map`, `and_then`, `untuple_one`, `unify`, `boxed`, `recover`, `with`.
**Body, replies, and rejections** — `warp::body::json::<T>()`, `form`, `bytes`, `string`, `aggregate` (no default size limit — add `warp::body::content_length_limit(n)` before them); replies `warp::reply::json(&x)`, `with_status`, `with_header`, `Response`, `impl Reply`; rejection type `warp::Rejection` with `reject::custom(E)` for `E: Reject`, built-ins (`NotFound`, `MethodNotAllowed`, `PayloadTooLarge`, `BodyDeserializeError`) inspected via `err.find::<T>()` or `err.is_not_found()`.
**Server, state, extras, testing** — `warp::serve(routes).run(([127,0,0,1], 3030)).await`, `bind_with_graceful_shutdown`, `tls()` (rustls feature); shared state via `warp::any().map(move || Arc::clone(&state))`; built-in filters for WebSockets (`warp::ws()`), static files (`warp::fs::dir`), CORS (`warp::cors()`), compression (`warp::compression`), and tracing/logging; tests with `warp::test::request().method("GET").path("/...").reply(&routes).await`; `sqlx`/Diesel for persistence.

## Outline

Server/routing → filters and handlers → validation and replies → rejections/errors → state and persistence → WebSockets/middleware → async notes → testing → cheat sheet → deliberately missing → pitfalls.

## Server, routes, and state

```rust
// Cargo.toml: warp = "0.3", tokio = { version = "1", features = ["macros", "rt-multi-thread", "signal"] },
// serde = { version = "1", features = ["derive"] }, sqlx = { version = "0.8", features = ["runtime-tokio", "postgres", "migrate"] },
// validator = { version = "0.20", features = ["derive"] }, thiserror = "2", tracing = "0.1", tracing-subscriber = "0.3"

use std::convert::Infallible;
use std::sync::Arc;
use warp::{Filter, Rejection, Reply};

#[derive(Clone)]
struct AppState { db: sqlx::PgPool }                     // PgPool is Arc-backed; Clone is cheap

fn with_state(state: Arc<AppState>) -> impl Filter<Extract = (Arc<AppState>,), Error = Infallible> + Clone {
    warp::any().map(move || Arc::clone(&state))          // state is a filter that injects the Arc
}

#[tokio::main]
async fn main() {
    tracing_subscriber::fmt::init();
    let db = sqlx::PgPool::connect(&std::env::var("DATABASE_URL").unwrap()).await.unwrap();
    sqlx::migrate!("./migrations").run(&db).await.unwrap();
    let state = Arc::new(AppState { db });
    let routes = routes(state);                          // Error = Infallible after .recover(...)
    warp::serve(routes)
        .bind_with_graceful_shutdown(([0, 0, 0, 0], 3030), async {
            tokio::signal::ctrl_c().await.ok();          // stop accepting, let in-flight requests finish
        })
        .await;
}

fn routes(state: Arc<AppState>) -> impl Filter<Extract = (impl Reply,), Error = Infallible> + Clone {
    let health = warp::path("health").and(warp::get()).map(|| "ok");   // simpler: just return &'static str
    let api = list_users(state.clone())
        .or(create_user(state.clone()))
        .or(get_user(state))
        .or(health);                                     // `or` tries branches in order
    api.recover(handle_rejection)                        // convert every Rejection into a Response (Error = Infallible)
}
```

## Filters, handlers, and validation

```rust
// Handlers return `Result<Response, Rejection>` so every branch of `.or(...)` has the same extract type.
// (Different `impl Reply` types from different handlers do not unify; convert with `.into_response()` or box.)
use warp::reply::{json, Response};
use warp::http::StatusCode;

#[derive(Deserialize)]
struct ListParams { per_page: Option<u32> }

#[derive(Deserialize, Validate)]
struct CreateUser {
    #[validate(length(min = 1, max = 80))] name: String,
    #[validate(email)] email: String,
}

#[derive(Serialize, sqlx::FromRow)]
struct User { id: i64, name: String, email: String }

fn list_users(state: Arc<AppState>) -> impl Filter<Extract = (Response,), Error = Rejection> + Clone {
    warp::path!("api" / "v1" / "users")                  // path! matches literal segments and typed params
        .and(warp::get())
        .and(warp::query::<ListParams>())
        .and(with_state(state))
        .and_then(|params: ListParams, state: Arc<AppState>| async move {
            let limit = params.per_page.unwrap_or(20).min(100) as i64;
            let users = sqlx::query_as::<_, User>("SELECT id, name, email FROM users ORDER BY id LIMIT $1")
                .bind(limit).fetch_all(&state.db).await
                .map_err(ApiError::Database)
                .map_err(reject::custom)?;               // custom rejection for the recovery handler
            Ok::<_, Rejection>(json(&users).into_response())
        })
}

fn create_user(state: Arc<AppState>) -> impl Filter<Extract = (Response,), Error = Rejection> + Clone {
    warp::path!("api" / "v1" / "users")                  // route order matters: POST after GET on same path is fine
        .and(warp::post())
        .and(warp::body::content_length_limit(64 * 1024))   // body::json has NO default limit — always cap it
        .and(warp::body::json::<CreateUser>())           // body filters consume the body; place them last
        .and(with_state(state))
        .and_then(|payload: CreateUser, state: Arc<AppState>| async move {
            payload.validate().map_err(ApiError::Validation).map_err(reject::custom)?;
            let user = sqlx::query_as::<_, User>(
                "INSERT INTO users (name, email) VALUES ($1, $2) RETURNING id, name, email")
                .bind(&payload.name).bind(&payload.email).fetch_one(&state.db).await
                .map_err(ApiError::Database).map_err(reject::custom)?;
            Ok::<_, Rejection>(warp::reply::with_status(json(&user), StatusCode::CREATED).into_response())
        })
}

fn get_user(state: Arc<AppState>) -> impl Filter<Extract = (Response,), Error = Rejection> + Clone {
    warp::path!("api" / "v1" / "users" / i64)            // typed segment: parses as i64 into the handler argument
        .and(warp::get())
        .and(with_state(state))
        .and_then(|id: i64, state: Arc<AppState>| async move {
            let user = sqlx::query_as::<_, User>("SELECT id, name, email FROM users WHERE id = $1")
                .bind(id).fetch_optional(&state.db).await.map_err(ApiError::Database).map_err(reject::custom)?
                .ok_or_else(|| reject::custom(ApiError::NotFound))?;
            Ok::<_, Rejection>(json(&user).into_response())
        })
}
```

## Rejections and error handling

```rust
use warp::reject::{self, Rejection};

#[derive(Debug, thiserror::Error)]
enum ApiError {
    #[error("not found")] NotFound,
    #[error("unauthorized")] Unauthorized,
    #[error("validation failed: {0}")] Validation(validator::ValidationErrors),
    #[error("database error")] Database(sqlx::Error),
}
impl warp::reject::Reject for ApiError {}                // marker trait: makes it findable in a Rejection

async fn handle_rejection(err: Rejection) -> Result<impl Reply, Infallible> {
    let (status, code) = if err.is_not_found() {
        (StatusCode::NOT_FOUND, "not_found")
    } else if let Some(ApiError::NotFound) = err.find::<ApiError>() {
        (StatusCode::NOT_FOUND, "not_found")
    } else if err.find::<ApiError>().is_some_and(|e| matches!(e, ApiError::Unauthorized)) {
        (StatusCode::UNAUTHORIZED, "unauthorized")
    } else if matches!(err.find::<ApiError>(), Some(ApiError::Validation(_))) {
        (StatusCode::UNPROCESSABLE_ENTITY, "validation_error")
    } else if err.find::<warp::filters::body::BodyDeserializeError>().is_some() {
        (StatusCode::BAD_REQUEST, "invalid_json")        // JSON body failed to parse / deserialize
    } else if err.find::<warp::reject::PayloadTooLarge>().is_some() {
        (StatusCode::PAYLOAD_TOO_LARGE, "payload_too_large")
    } else if err.find::<warp::reject::MethodNotAllowed>().is_some() {
        (StatusCode::METHOD_NOT_ALLOWED, "method_not_allowed")
    } else {
        tracing::error!(rejection = ?err, "unhandled rejection");
        (StatusCode::INTERNAL_SERVER_ERROR, "internal_error")
    };
    Ok(warp::reply::with_status(warp::reply::json(&serde_json::json!({ "error": code })), status))
}
// All branches return the same WithStatus<Json> type, so `impl Reply` is one concrete type.
// For 405s include an Allow header: build warp::reply::with_header(..., "allow", "GET").
```

## State, persistence, and middleware

```rust
// Persistence: sqlx PgPool inside Arc<AppState>; every handler calls the pool via the state filter.
// Transactions: let mut tx = pool.begin().await?; ...; tx.commit().await?;  (drop = rollback)
// Migrations: sqlx::migrate!("./migrations").run(&pool).await? once at startup before warp::serve.
// For Diesel (sync) use deadpool/r2d2 and offload calls with tokio::task::spawn_blocking.

// Middleware in Warp is just filters composed into the chain (or `with` on a filter):
//   warp::log::custom("request", |info| tracing::info!(status = info.status().as_u16(), path = %info.path()));
//   warp::cors().allow_origin("https://shop.example.com").allow_methods(vec!["GET", "POST"]).build()
//   warp::compression::gzip()   |   warp::header::optional::<String>("authorization")
// Filters that only observe can `.map(|reply: Response| { ...; reply })` or wrap with `warp::reply::with_header`.
// Auth as a filter: read the Authorization header, return Err(reject::custom(ApiError::Unauthorized)) on failure.
```

## WebSockets, async, and ownership notes

```rust
// WebSockets are a built-in filter: warp::ws() extracts a Ws upgrade; on_upgrade spawns a task per connection.
let chat = warp::path("chat")
    .and(warp::ws())
    .map(|ws: warp::ws::Ws| ws.on_upgrade(|websocket| async move {
        let (mut tx, mut rx) = websocket.split();        // futures_util::StreamExt + SinkExt
        while let Some(Ok(msg)) = rx.next().await {
            if msg.is_text() && tx.send(msg).await.is_err() { break; }
        }
    }));

// Warp routes are `Send + Sync + Clone`; handler futures from `and_then` must be `Send`.
// Never hold a std::sync::MutexGuard, Rc, or RefMut across .await: use tokio::sync::Mutex/RwLock or drop it.
// Shared state uses Arc (wrapped in the state filter); mutable state needs Arc<Mutex<T>> / Arc<RwLock<T>>.
// Blocking or CPU-bound work: tokio::task::spawn_blocking(move || heavy(data)).await inside the handler.
// Detached tasks: tokio::spawn(async move { ... }) (Send + 'static); never block_on inside a handler.
```

## Testing

```rust
#[tokio::test]
async fn create_user_returns_201() {
    let state = Arc::new(test_state().await);            // test PgPool
    let api = routes(state);                             // same filters as production, Infallible after recover
    let response = warp::test::request()                 // in-process request; no socket, no server
        .method("POST").path("/api/v1/users")
        .header("content-type", "application/json")
        .json(&serde_json::json!({ "name": "Ada", "email": "ada@example.com" }))
        .reply(&api)
        .await;
    assert_eq!(response.status(), StatusCode::CREATED);
    let user: serde_json::Value = serde_json::from_slice(response.body()).unwrap();
    assert_eq!(user["name"], "Ada");
}

#[tokio::test]
async fn missing_user_is_json_404() {
    let api = routes(Arc::new(test_state().await));
    let response = warp::test::request().method("GET").path("/api/v1/users/999").reply(&api).await;
    assert_eq!(response.status(), StatusCode::NOT_FOUND);
    assert_eq!(serde_json::from_slice::<serde_json::Value>(response.body()).unwrap()["error"], "not_found");
}
```

## Unique-syntax / API cheat sheet

| Feature | Syntax | Note |
|---|---|---|
| Path filter | `warp::path!("api" / "v1" / "users" / i64)` | or `warp::path("users").and(warp::path::param::<i64>())`; `path::end()` stops partial matches |
| Method filter | `warp::get()`, `warp::post()`, ... | compose with `.and(...)` |
| Query | `warp::query::<ListParams>()` | serde `Deserialize`; rejection becomes `InvalidQuery`/`FailedToDeserializeQueryString` |
| JSON body | `warp::body::json::<CreateUser>()` | consumes body; no default size limit — add `content_length_limit` first |
| Reply | `warp::reply::json(&x)`, `with_status`, `with_header`, `.into_response()` | branches must unify types for `.or()` |
| Handler | `async fn(T1, T2) -> Result<impl Reply, Rejection>` passed to `.and_then(...)` | futures must be `Send` |
| State | `warp::any().map(move || Arc::clone(&state))` + `.and(...)` | a filter that yields the shared `Arc` |
| Custom error | `enum ApiError` + `impl warp::reject::Reject` + `reject::custom(err)` | inspect with `err.find::<ApiError>()` |
| Error recovery | `.recover(handle_rejection)` returning `Result<impl Reply, Infallible>` | required before `warp::serve` (needs `Error = Infallible`) |
| Routing | `a.or(b).or(c)` | tries filters in order; a rejection falls through to the next branch |
| WebSocket | `warp::ws().map(|ws| ws.on_upgrade(|socket| async move { ... }))` | split into `tx`/`rx` with futures-util |
| Static files / CORS | `warp::fs::dir("static")`, `warp::cors()` | built-in filters, feature-gated parts |
| Server | `warp::serve(routes).run((addr, port)).await` | `bind_with_graceful_shutdown` for orchestrated shutdown |
| Test | `warp::test::request().method(..).path(..).reply(&routes).await` | `response.status()`, `response.body()` |

## Deliberately missing

- No ORM, migrations, or query builder — `sqlx`, `diesel`, or `sea-orm`; pools live in your `Arc<AppState>` and filters.
- No DI container, config system, or CLI — `warp::any().map(...)`, `clap`, `config`/`figment`/env vars by hand.
- No derive-based validation — `validator`/`garde` called in handlers; `serde` only checks shape/types, not semantics.
- No OpenAPI generation, templates, admin, auth flows, sessions, or CSRF helpers in the core.
- No attribute-macro routing — filters and the `path!` pattern macro are the routing language.
- No built-in middleware trait — middleware is either a filter (`.map`/`.and_then`/`with`) or `warp::reply::with_*` wrappers.
- No default JSON body size limit — `body::json()` reads unbounded input unless you add `content_length_limit`.
- No bundled graceful-shutdown defaults or worker tuning — `warp::serve` runs on Tokio and is configured in code.

## Pitfalls worth internalizing

- **Filter type errors are enormous.** A missed `.and(...)`, wrong extract ordering, or mismatched reply type produces walls of trait bounds; build routes incrementally and annotate helper functions, or `boxed()` at boundaries.
- **`.or()` needs matching extract types.** Handlers returning different `impl Reply` types cannot be combined directly; return `Response` (via `into_response()`) or box so branches share a type.
- **Body filters have no size limit.** `warp::body::json()`/`bytes()`/`aggregate()` read arbitrarily large bodies; always pair them with `warp::body::content_length_limit(n)` placed before the body filter.
- **Rejections are not errors and fall through.** A rejected filter (wrong method, failed validation, missing header) lets `.or(...)` try the next branch; if nothing matches, the final rejection should ideally be 404 — custom rejections must not accidentally turn into "not found".
- **`.recover` must be complete.** The recovered filter has `Error = Infallible`, which `warp::serve` requires; forgetting a rejection variant yields a 500 or an unhelpful 404 message in the default recovery.
- **Body-consuming filters go last and only once.** `.and(warp::body::json::<T>())` must come after path/method/header filters, and a second body filter in the same branch sees an empty body.
- **Handler futures must be `Send`.** `and_then` requires `Send` futures on a `Send + Sync` route; holding a `std::sync::MutexGuard` or `Rc` across `.await` fails to compile — use `tokio::sync` locks or shorten the borrow.
- **State injection is manual.** Every route that needs state must `.and(with_state(state.clone()))`; forgetting it gives a filter arity mismatch, not a runtime error.
- **Error responses need consistent types.** `handle_rejection` branches must return the same reply type; use `warp::reply::with_status(json(&value), status)` with one JSON value type across branches.
- **Release pace and hyper version.** Warp 0.3.x has been slow-moving and still targets hyper 0.14; check for a hyper 1.0 release before adopting it in new long-lived projects.
