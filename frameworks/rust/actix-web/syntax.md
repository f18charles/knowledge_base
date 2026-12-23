---
title: Actix Web Syntax
type: framework
status: draft
confidence: medium
sources:
  - https://actix.rs/docs/
  - https://docs.rs/actix-web/latest/actix_web/
  - https://github.com/actix/actix-web
tags: [frameworks, rust, actix-web, syntax]
created: 2026-12-23
updated: 2026-12-23
---

# Actix Web syntax

Actix Web is a mature, high-performance Rust web framework built on **actix-rt** (a Tokio-based runtime) and **hyper**. Where Axum is a thin tower layer, Actix Web ships a fuller framework: attribute-macro routing (`#[get("/users/{id}")]`), extractors (`web::Path`, `web::Query`, `web::Json`, `web::Data`), an `App` builder created per worker, its own middleware traits, and a `ResponseError` trait for mapping errors to responses. Each `HttpServer` worker runs a single-threaded Tokio runtime, so handlers run on a `LocalSet` and their futures do not need to be `Send` — a notable difference from Axum.

## Brief history

- **2017** — Nikolay Kim (fafhrd91) creates Actix Web on top of the Actix actor framework; it quickly becomes one of the fastest web frameworks in TechEmpower benchmarks.
- **2019–2020** — 1.0 (2019) stabilises the API; 2.0 (2020) adopts `async`/`await` and the `#[actix_web::main]` attribute.
- **2021** — 3.0 moves to Tokio 1.0 via actix-rt 2.0 and modernises error/response handling.
- **2022** — 4.0 (September 2022) simplifies middleware with `forward_ready!`, drops legacy APIs, and becomes the current major line; 4.x requires Rust 1.72+ in recent releases.
- **2023–today** — 4.4–4.11 add `middleware::from_fn`, incremental performance, MSRV bumps, and security fixes; 4.x is widely deployed and actively maintained, with a large ecosystem of companion crates (`actix-cors`, `actix-web-httpauth`, `actix-web-validator`, `actix-session`).

## Feature overview

**Routing and handlers** — attribute macros `#[get]`, `#[post]`, `#[route("/x", method = "GET", ...)]` and builder APIs `web::get().to(handler)`, `App::service`, `web::scope`, `.configure(config_fn)`; path patterns `/users/{id}` (4.x syntax); handlers are async fns returning `impl Responder`, `HttpResponse`, or `Result<T, E>` where `E: ResponseError`.
**Extractors and state** — `web::Path<T>`, `web::Query<T>`, `web::Json<T>`, `web::Form<T>`, `web::Data<T>` (Arc-backed shared state), `HttpRequest`, `web::Bytes`; custom extractors implement `FromRequest`; body-consuming extractor goes last; `web::JsonConfig` tunes limits (2 MB default) and error handlers.
**Middleware, errors, runtime, testing** — built-in `Logger`, `Compress`, `NormalizePath`, `Condition`, `DefaultHeaders`; `actix-cors`; custom middleware via `.wrap_fn(...)` or `Transform`/`Service` with `forward_ready!`; `ResponseError` maps app errors; `#[actix_web::main]` per-worker runtime, `.workers(n)`, `.shutdown_timeout(30)`, graceful signals; tests via `#[actix_web::test]`, `test::init_service`, `TestRequest`, `call_service`, `read_body_json`; `web::block` offloads blocking work.

## Outline

Bootstrap/routing → handlers/extractors/validation → errors → persistence → middleware → async/ownership notes → testing → cheat sheet → deliberately missing → pitfalls.

## Bootstrap, routing, and shared state

```rust
// Cargo.toml: actix-web = "4", serde = { version = "1", features = ["derive"] },
// validator = { version = "0.20", features = ["derive"] }, sqlx = { version = "0.8", features = ["runtime-tokio", "postgres", "migrate"] },
// thiserror = "2", tracing = "0.1", tracing-subscriber = "0.3"

#[derive(Clone)]
struct AppState { db: sqlx::PgPool }

#[actix_web::main]                                       // starts an actix-rt System (Tokio current-thread runtime)
async fn main() -> std::io::Result<()> {
    tracing_subscriber::fmt::init();
    let db = sqlx::PgPool::connect(&std::env::var("DATABASE_URL").unwrap()).await.unwrap();
    sqlx::migrate!("./migrations").run(&db).await.unwrap();
    let state = web::Data::new(AppState { db });        // Arc-backed: create ONCE, clone into each worker

    HttpServer::new(move || {                            // closure runs once per worker -> only cheap clones here
        App::new()
            .app_data(state.clone())                     // Data::clone shares the same Arc/PgPool across workers
            .wrap(middleware::Logger::default())
            .service(web::scope("/api/v1").service(list_users).service(create_user).service(get_user))
            .route("/health", web::get().to(health))
    })
    .bind(("0.0.0.0", 8080))?
    .workers(4)                                          // default: available parallelism
    .shutdown_timeout(30)
    .run()
    .await
}

async fn health() -> impl Responder { HttpResponse::Ok().json(serde_json::json!({ "status": "ok" })) }
```

## Handlers, extractors, and validation

```rust
#[derive(Deserialize, Validate)]
struct CreateUser {
    #[validate(length(min = 1, max = 80))] name: String,
    #[validate(email)] email: String,
}

#[derive(Serialize, sqlx::FromRow)]
struct User { id: i64, name: String, email: String }

#[derive(Deserialize)]
struct ListParams { per_page: Option<u32> }

#[get("/users")]                                         // attribute macros register routes (actix-web "macros" feature)
async fn list_users(state: web::Data<AppState>, params: web::Query<ListParams>)
    -> Result<HttpResponse, AppError> {
    let limit = params.per_page.unwrap_or(20).min(100) as i64;
    let users = sqlx::query_as::<_, User>("SELECT id, name, email FROM users ORDER BY id LIMIT $1")
        .bind(limit).fetch_all(&state.db).await?;
    Ok(HttpResponse::Ok().json(users))
}

#[post("/users")]
async fn create_user(state: web::Data<AppState>, payload: web::Json<CreateUser>)
    -> Result<HttpResponse, AppError> {
    payload.validate()?;                                 // body-consuming extractor goes LAST; default JSON limit 2 MB
    let user = sqlx::query_as::<_, User>(
        "INSERT INTO users (name, email) VALUES ($1, $2) RETURNING id, name, email")
        .bind(&payload.name).bind(&payload.email).fetch_one(&state.db).await?;
    Ok(HttpResponse::Created().json(user))
}

#[get("/users/{id}")]                                    // actix-web 4 path syntax: {id}
async fn get_user(state: web::Data<AppState>, path: web::Path<i64>) -> Result<HttpResponse, AppError> {
    let user = sqlx::query_as::<_, User>("SELECT id, name, email FROM users WHERE id = $1")
        .bind(path.into_inner()).fetch_optional(&state.db).await?
        .ok_or(AppError::NotFound)?;
    Ok(HttpResponse::Ok().json(user))
}
```

## Errors and responses

```rust
#[derive(Debug, thiserror::Error)]
enum AppError {
    #[error("not found")] NotFound,
    #[error("validation failed: {0}")] Validation(#[from] validator::ValidationErrors),
    #[error("database error")] Database(#[from] sqlx::Error),
}

impl ResponseError for AppError {                         // actix-web's error-to-response trait
    fn status_code(&self) -> StatusCode {
        match self {
            AppError::NotFound => StatusCode::NOT_FOUND,
            AppError::Validation(_) => StatusCode::UNPROCESSABLE_ENTITY,
            AppError::Database(_) => StatusCode::INTERNAL_SERVER_ERROR,
        }
    }
    fn error_response(&self) -> HttpResponse {
        let code = match self {
            AppError::NotFound => "not_found",
            AppError::Validation(_) => "validation_error",
            AppError::Database(e) => {
                tracing::error!(error = ?e, "database failure");   // log details, never return them
                "internal_error"
            }
        };
        HttpResponse::build(self.status_code()).json(serde_json::json!({ "error": code }))
    }
}

// Extractor rejections are responses too: configure them per App via app_data, e.g.
//   .app_data(web::JsonConfig::default().limit(1_048_576).error_handler(|err, _req| {
//       ErrorBadRequest(serde_json::json!({ "error": "invalid_json", "detail": err.to_string() }))
//   }))
// where ErrorBadRequest is a custom error implementing ResponseError (or actix_web::error::InternalError).
```

## Persistence

```rust
// sqlx 0.8 on Postgres: web::Data<PgPool> (or app state holding it) is shared across workers via Arc.
// Queries: sqlx::query_as::<_, User>("... $1 ...").bind(id).fetch_optional(&pool).await?
// Transactions: let mut tx = pool.begin().await?; ...; tx.commit().await?;  (drop = rollback)
// Migrations: sqlx::migrate!("./migrations").run(&pool).await? once in main() before HttpServer::bind.
// Diesel (sync) with deadpool/r2d2: use a sync pool in state and offload every call with web::block.
```

## Middleware

```rust
use actix_web::dev::Service;                             // brings `.call` on the downstream service into scope
use actix_web::Error;
use std::time::Instant;

// Custom timing middleware with a closure. `srv.call(req)` moves the request downstream; the async block gets
// the ServiceResponse back and may mutate headers before returning it.
let app = App::new()
    .wrap_fn(|req, srv| {
        let started = Instant::now();
        let fut = srv.call(req);
        async move {
            let mut res = fut.await?;
            res.headers_mut().insert(
                actix_web::http::header::HeaderName::from_static("x-process-time-ms"),
                actix_web::http::header::HeaderValue::from_str(&started.elapsed().as_millis().to_string()).unwrap(),
            );
            Ok::<_, Error>(res)
        }
    })
    .wrap(middleware::Compress::default())
    .wrap(middleware::Logger::default())                 // built-ins: Logger, Compress, NormalizePath, Condition
    .wrap(actix_cors::Cors::permissive());               // actix-cors crate

// `wrap` order: the LAST middleware registered is the OUTERMOST (runs first on request, last on response).
// For reusable middleware implement Transform + Service + ServiceFuture (actix-service) or a factory fn with
// wrap_fn; `forward_ready!()` forwards the poll_ready impl. Auth: actix-web-httpauth or a custom wrap.
```

## Async, ownership, and concurrency notes

```rust
// Each HttpServer worker is a single-threaded Tokio runtime (actix-rt) with a LocalSet; handler futures run
// locally and are not required to be Send. Rc/RefCell can cross .await within one handler, but such tasks
// cannot be moved to another thread — keep cross-worker state Send + Sync (Arc<Mutex<T>> etc.).
//
// Blocking work must leave the worker: web::block(move || blocking_call()).await?;
// (web::block returns Result<R, BlockingError>; if the closure returns Result, unwrap both layers with `??`).
// Detached tasks: actix_web::rt::spawn(...) stays on the current worker (no Send needed); tokio::spawn requires Send.
// Never call block_on inside a handler, and do not nest #[tokio::main] inside #[actix_web::main].
```

## Testing

```rust
#[actix_web::test]
async fn create_user_returns_201() {
    let app = test::init_service(                         // builds the real App + routes in-process
        App::new()
            .app_data(web::Data::new(test_state().await))   // test PgPool as state
            .service(web::scope("/users").service(create_user)),
    )
    .await;
    let req = test::TestRequest::post().uri("/users")
        .insert_header(("content-type", "application/json"))
        .set_payload(r#"{"name":"Ada","email":"ada@example.com"}"#)
        .to_request();
    let resp = test::call_service(&app, req).await;
    assert_eq!(resp.status(), StatusCode::CREATED);
    let body: serde_json::Value = test::read_body_json(resp).await;   // consumes the response; read after status
    assert_eq!(body["name"], "Ada");
}
```

## Unique-syntax / API cheat sheet

| Feature | Syntax | Note |
|---|---|---|
| Route macro | `#[get("/users/{id}")]` on `async fn` | requires default `macros` feature; builder: `web::get().to(h)` |
| Scope/configure | `web::scope("/api/v1").service(h)` / `.configure(cfg)` | prefixes and groups routes |
| Handler return | `Result<HttpResponse, AppError>` or `impl Responder` | error must implement `ResponseError` (or `ResponseError`-able) |
| Path param | `path: web::Path<i64>` / `web::Path<(u32, String)>` | `{id}` syntax in 4.x; `into_inner()` yields the tuple |
| Query params | `web::Query<ListParams>` | serde `Deserialize` |
| JSON body | `web::Json<CreateUser>` | consumes body; must be last; 2 MB default limit |
| App state | `.app_data(web::Data::new(state))` + `web::Data<AppState>` | create once, clone per worker (Arc) |
| Error mapping | `impl ResponseError for AppError { status_code; error_response }` | extractor errors use `JsonConfig::error_handler` |
| Middleware | `.wrap(Logger::default())`, `.wrap_fn(|req, srv| ...)` | last registered = outermost |
| Blocking offload | `web::block(move || work()).await` | returns `Result<R, BlockingError>`; `??` if closure returns Result |
| Detached task | `actix_web::rt::spawn(async move { ... })` | local to worker; `tokio::spawn` needs `Send` |
| Server | `HttpServer::new(move || App::new()...).bind(("0.0.0.0", 8080))?.workers(4).run().await` | closure runs per worker |
| Test | `#[actix_web::test]`, `test::init_service`, `TestRequest`, `call_service`, `read_body_json` | in-process, real `App` |

## Deliberately missing

- No ORM, migrations, or query builder — `sqlx`, `diesel` (+ deadpool/r2d2), or `sea-orm` are separate crates; state and pools are yours.
- No DI container or config framework — `web::Data`/`app_data`, closure captures, and `clap`/`config`/`figment`.
- No derive-based validation in the core — `actix-web-validator` (`actix_web_validator::Json/Query/Path`) or manual `validator`/`garde` calls.
- No built-in auth, sessions, or CSRF — `actix-web-httpauth`, `actix-session`, `actix-cors` are companion crates; tokens are custom.
- No OpenAPI generation, templates, or admin in the core — `utoipa-actix-web`, `askama`/`minijinja`, and custom code.
- No structured error envelope by default — extractor rejections return plain text 400 unless `JsonConfig`/custom extractors override them.
- No built-in job queue or scheduled tasks — background workers/correlation are separate crates or processes.

## Pitfalls worth internalizing

- **State created inside `HttpServer::new` is per worker.** Building a pool, client, or cache inside the closure duplicates it N times; create `web::Data` once in `main()` and clone the handle per worker. Avoid blocking calls inside the closure too.
- **Blocking the worker stalls all its connections.** Each worker is single-threaded; sync DB drivers, file IO, or CPU work in a handler must go through `web::block` or `spawn_blocking` (with `Send` data).
- **JSON rejections are plain-text 400s.** Malformed JSON, wrong `Content-Type`, and oversized bodies (2 MB default) all return extractor errors, not your JSON envelope; set `JsonConfig::error_handler` and `.limit(...)`.
- **Body extractor must be last.** Only one `FromRequest` extractor may consume the payload; `web::Json` after another body extractor or before other consuming extractors misbehaves or fails to compile.
- **`web::Data` duplication vs per-worker caches.** `Cell`/`RefCell` are `!Sync`, so `web::Data<RefCell<_>>` cannot be used; use `tokio::sync::Mutex`/`RwLock` or `parking_lot` for shared mutation, and remember locks held across `.await` block other tasks on the worker.
- **`wrap` order is reversed.** The last `.wrap(...)` registered is the outermost; putting `Logger` last logs requests that compression/CORS layers may short-circuit.
- **`#[actix_web::main]` vs `#[tokio::main]`.** Don't nest runtimes or call `block_on` inside handlers; use `actix_web::rt::spawn` for detached work on the worker, `tokio::spawn` only with `Send + 'static`.
- **`?` on foreign errors.** `sqlx::Error` cannot implement `ResponseError` directly (orphan rule): wrap it in `AppError` via `#[from]` and map to status/code there.
- **Handler futures are local, tasks are not free.** Because handlers do not require `Send`, borrowing non-`Send` data is easy in a handler, but the moment you `tokio::spawn` you need owned `Send` data; design state to be `Send + Sync` from the start.
- **Graceful shutdown defaults.** `.shutdown_timeout(30)` is the default; check long-lived streams/WebSockets and DB pool close behaviour so in-flight requests finish.
