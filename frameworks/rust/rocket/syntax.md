---
title: Rocket Syntax
type: framework
status: draft
confidence: medium
sources:
  - https://rocket.rs/
  - https://rocket.rs/guide/v0.5/
  - https://api.rocket.rs/v0.5/rocket/
tags: [frameworks, rust, rocket, syntax]
created: 2026-12-23
updated: 2026-12-23
---

# Rocket syntax

Rocket is a Rust web framework built around attribute macros and trait-driven request handling: routes are annotated functions (`#[get("/users/<id>")]`), inputs arrive through **request guards** (types implementing `FromRequest`) and **data guards** (`FromData`, e.g. `Json<T>`), outputs go through **responders** (`Responder`, e.g. `Json<T>`, `(Status, Json<T>)`), and lifecycle hooks are **fairings**. Configuration is typed and layered through Figment (`Rocket.toml`, `ROCKET_*` environment variables, code overrides). Since 0.5, handlers are `async fn`s on stable Rust and state is stored once with `.manage(...)`. Compared with Axum or Actix, more of the wiring is done by macros and traits the compiler checks across routes, guards, and responders.

## Brief history

- **2016** — Sergio Benitez releases Rocket with macro-based routes, request guards, responders, and fairings; it becomes one of the most ergonomic Rust web frameworks but requires nightly Rust.
- **2018** — 0.4 ships and remains the stable line for years while 0.5 is developed; it still needs nightly for procedural-macro features.
- **2023** — 0.5 (November 2023) finally lands: stable Rust, async handlers, `rocket::build()`/`.launch()`, `&State<T>`, `rocket_db_pools`, `rocket_ws`, `rocket_dyn_templates`, and typed configuration via Figment.
- **2024–today** — 0.5.x patch releases; development is slow and the API is stable. The ecosystem is smaller than Axum's/Actix's, and many third-party crates target 0.5 only after a delay.

## Feature overview

**Routing and handlers** — `#[get]`, `#[post]`, `#[put]`, `#[delete]`, `#[patch]`, `#[head]`, `#[options]`, `#[route(..., method = ...)]`; dynamic segments `<id>` typed by the handler argument; route `rank`; mounting with `.mount("/prefix", routes![...])`; handlers are `async fn` returning any `Responder` or `Result<T, E>` where both implement `Responder`.
**Guards, data, responses** — request guards (`&State<T>`, `&CookieJar`, custom `FromRequest`), data guards (`Json<T>`, `Form<T>`, `String`, `Data<'_>`), responders (`Json<T>`, `status::Created<T>`, `Redirect`, `Template`, tuples `(Status, Json<T>)`, custom `Responder`); `Outcome::Success`/`Error`/`Forward`.
**Fairings, state, config, errors** — `.manage(state)` (stored once, shared by reference), `&State<T>` or `req.rocket().state::<T>()`; fairings via `AdHoc` or the `Fairing` trait (`ignite`/`liftoff`/`request`/`response`/`shutdown`); `Rocket.toml` + `ROCKET_*` env + `Figment`; catchers (`#[catch(404)]`) registered with `.register("/", catchers![...])`; `rocket::local` test clients (tracked/untracked, async/blocking); `#[rocket::main]` / `#[launch]` for startup.

## Outline

Bootstrap/routing → handlers/guards/validation → errors/catchers → persistence → fairings/config → async notes → testing → cheat sheet → deliberately missing → pitfalls.

## Bootstrap, routing, and managed state

```rust
// Cargo.toml: rocket = { version = "0.5", features = ["json"] }, serde = { version = "1", features = ["derive"] },
// sqlx = { version = "0.8", features = ["runtime-tokio", "postgres", "migrate"] }, validator = { version = "0.20", features = ["derive"] }
#[macro_use]
extern crate rocket;

use rocket::{get, post, routes, serde::json::Json, State};
use rocket::fairing::AdHoc;
use rocket::http::Status;

#[derive(Clone)]
struct AppState { db: sqlx::PgPool }                     // managed once, shared by reference across workers

#[rocket::main]                                          // async main: pool setup + migrations before launch
async fn main() -> Result<(), rocket::Error> {
    let db = sqlx::PgPool::connect(&std::env::var("DATABASE_URL").unwrap()).await.unwrap();
    sqlx::migrate!("./migrations").run(&db).await.unwrap();
    rocket::build()
        .manage(AppState { db })                         // state must be Send + Sync + 'static
        .mount("/", routes![health, list_users, create_user, get_user])
        .register("/", catchers![not_found])
        .attach(AdHoc::on_liftoff("log-liftoff", |_| Box::pin(async { rocket::info!("rocket ready"); })))
        .launch()
        .await?;
    Ok(())
}

#[get("/health")]
fn health() -> &'static str { "ok" }

// Rocket.toml: [default] address = "0.0.0.0", port = 8000, workers = 8, log_level = "normal"
// Env overrides automatically: ROCKET_PORT=9000 ROCKET_LOG_LEVEL=debug ROCKET_ADDRESS=0.0.0.0
// In code: rocket::build().configure(rocket::Config::figment().merge(("port", 9000)))
```

## Handlers, guards, and validation

```rust
#[derive(Deserialize, Validate)]
struct CreateUser {
    #[validate(length(min = 1, max = 80))] name: String,
    #[validate(email)] email: String,
}

#[derive(Serialize, sqlx::FromRow)]
struct User { id: i64, name: String, email: String }

#[derive(Serialize)]
struct ErrorBody { error: &'static str }

enum ApiError { NotFound, Unauthorized, Validation(validator::ValidationErrors), Database(sqlx::Error) }

impl From<ApiError> for (Status, Json<ErrorBody>) {      // both sides of Result<_, E> implement Responder
    fn from(err: ApiError) -> Self {
        match err {
            ApiError::NotFound => (Status::NotFound, Json(ErrorBody { error: "not_found" })),
            ApiError::Unauthorized => (Status::Unauthorized, Json(ErrorBody { error: "unauthorized" })),
            ApiError::Validation(_) => (Status::UnprocessableEntity, Json(ErrorBody { error: "validation_error" })),
            ApiError::Database(e) => {
                rocket::error!(error = ?e, "database failure");   // log details, never return them
                (Status::InternalServerError, Json(ErrorBody { error: "internal_error" }))
            }
        }
    }
}

#[get("/users")]
async fn list_users(state: &State<AppState>) -> Result<Json<Vec<User>>, (Status, Json<ErrorBody>)> {
    let users = sqlx::query_as::<_, User>("SELECT id, name, email FROM users ORDER BY id LIMIT 50")
        .fetch_all(&state.db).await.map_err(ApiError::Database)?;
    Ok(Json(users))
}

#[post("/users", data = "<payload>")]                    // `data = "<name>"` binds the request body parameter
async fn create_user(state: &State<AppState>, payload: Json<CreateUser>)
    -> Result<(Status, Json<User>), (Status, Json<ErrorBody>)> {
    payload.validate().map_err(ApiError::Validation)?;   // Json<T> derefs to T; malformed/mismatched bodies
    let user = sqlx::query_as::<_, User>(                // are rejected by the data guard (400/413/422)
        "INSERT INTO users (name, email) VALUES ($1, $2) RETURNING id, name, email")
        .bind(&payload.name).bind(&payload.email).fetch_one(&state.db).await.map_err(ApiError::Database)?;
    Ok((Status::Created, Json(user)))
}

#[get("/users/<id>")]                                    // dynamic segment <id>; parse type comes from the argument
async fn get_user(state: &State<AppState>, id: i64) -> Result<Json<User>, (Status, Json<ErrorBody>)> {
    let user = sqlx::query_as::<_, User>("SELECT id, name, email FROM users WHERE id = $1")
        .bind(id).fetch_optional(&state.db).await.map_err(ApiError::Database)?
        .ok_or(ApiError::NotFound)?;
    Ok(Json(user))
}
```

## Errors, catchers, and custom request guards

```rust
use rocket::{Request, request::{FromRequest, Outcome}};

#[derive(Debug)]
struct ApiUser { id: i64 }

#[rocket::async_trait]                                   // Rocket 0.5 traits use async_trait
impl<'r> FromRequest<'r> for ApiUser {
    type Error = ApiError;
    async fn from_request(req: &'r Request<'_>) -> Outcome<Self, Self::Error> {
        let Some(token) = req.headers().get_one("Authorization").and_then(|v| v.strip_prefix("Bearer ")) else {
            return Outcome::Error((Status::Unauthorized, ApiError::Unauthorized));   // short-circuits the route
        };
        match verify_token(token).await {                // guards may do async work (DB, JWKS)
            Some(id) => Outcome::Success(ApiUser { id }),
            None => Outcome::Error((Status::Unauthorized, ApiError::Unauthorized)),
        }
    }
}
// Handler use: async fn me(user: ApiUser) -> Json<User> { ... }
// Outcome::Forward(data) passes the request to the next matching route with the same rank ordering.

#[catch(404)]                                            // catchers render framework/routing errors
fn not_found(req: &Request<'_>) -> (Status, Json<ErrorBody>) {
    (Status::NotFound, Json(ErrorBody { error: "not_found" }))
}
// register("/", catchers![not_found]) — without a JSON catcher, unmatched routes return Rocket's HTML error page.
```

## Persistence, fairings, and configuration

```rust
// sqlx 0.8 on Postgres: PgPool lives in managed state (&State<AppState>), shared by reference across workers.
// Transactions: let mut tx = pool.begin().await?; ...; tx.commit().await?;  (drop = rollback)
// Migrations: run sqlx::migrate!("./migrations").run(&pool).await? in main() before .launch(); or rocket_db_pools
// with a fairing that initialises the pool at ignite time and exposes it via &Connection<Db> request guards.

// AdHoc fairings cover common lifecycle hooks without implementing the Fairing trait:
//   AdHoc::on_request("req-id", |req, _data| Box::pin(async move { ... }))   // before routing
//   AdHoc::on_response("header", |_req, res| Box::pin(async move { res.set_raw_header("X-App", "shop"); }))
//   AdHoc::on_shutdown("close", |_rocket| Box::pin(async { ... }))
// Custom Fairing: impl Fairing { fn info() -> Info { Kind::Ignite | Liftoff | Request | Response | Shutdown } ... }
// Fairings cannot short-circuit requests: use request guards for auth, responders for responses.
// Config: request.rocket().config() or state loaded from Figment; request.rocket().state::<AppState>() in guards.
```

## Async, ownership, and concurrency notes

```rust
// Rocket 0.5 runs on a multi-threaded Tokio runtime (workers = cores by default); handlers are async_trait
// futures, so values held across .await must be Send. Never hold a std::sync::MutexGuard or a non-Send Rc
// across .await: use tokio::sync::Mutex/RwLock or drop the guard before awaiting.
// Rocket stores managed state once (no per-worker duplication); &State<T> borrows it, so make fields Sync
// (PgPool is; use Arc<Mutex<T>> or Arc<RwLock<T>> for mutable shared data).
// Blocking or CPU-bound work: rocket::tokio::task::spawn_blocking(move || heavy(data)).await.
// Background tasks: rocket::tokio::spawn(async move { ... }) (Send + 'static) runs on the same runtime.
```

## Testing

```rust
use rocket::http::ContentType;
use rocket::local::asynchronous::Client;

#[rocket::async_test]
async fn create_user_returns_201() {
    let client = Client::tracked(                        // tracked: runs attach + liftoff like production
        rocket::build().manage(test_state().await).mount("/", routes![create_user]),
    )
    .await
    .unwrap();
    let res = client.post("/users").header(ContentType::JSON)
        .body(r#"{"name":"Ada","email":"ada@example.com"}"#)
        .dispatch().await;
    assert_eq!(res.status(), Status::Created);
    let user: serde_json::Value = res.into_json().await.unwrap();
    assert_eq!(user["name"], "Ada");
}

// Blocking tests: rocket::local::blocking::Client::tracked(...) inside a plain #[test] function.
// Client::untracked(...) skips fairings/liftoff when only routing/guards matter.
// Config overrides in tests: rocket::build().configure(rocket::Config::figment().merge(("port", 0)))
```

## Unique-syntax / API cheat sheet

| Feature | Syntax | Note |
|---|---|---|
| Route attribute | `#[get("/users/<id>")]` | macros from `rocket::{get, post, ...}`; `#[macro_use] extern crate rocket;` also works |
| Body binding | `#[post("/users", data = "<payload>")]` + `payload: Json<CreateUser>` | `Json<T>` is a data guard; requires the `json` feature |
| Dynamic segment | `<id>` typed by the argument (`id: i64`) | `<path..>` for trailing path segments |
| Mount routes | `.mount("/", routes![health, get_user])` | prefix + routes listed at once |
| Managed state | `.manage(AppState { .. })` + `state: &State<AppState>` | stored once; must be `Send + Sync + 'static` |
| State in guards | `req.rocket().state::<AppState>()` | returns `Option<&T>` |
| Guard | `impl<'r> FromRequest<'r> for ApiUser` with `#[rocket::async_trait]` | `Outcome::Success` / `Error((Status, E))` / `Forward(data)` |
| Responder | `Json<T>`, `(Status, Json<T>)`, `status::Created<T>`, `Redirect` | or `impl Responder<'r, 'static>` |
| Error type | `Result<T, E>` where both implement `Responder` | `impl From<ApiError> for (Status, Json<ErrorBody>)` |
| Catcher | `#[catch(404)] fn not_found(req: &Request<'_>) -> ...` + `.register("/", catchers![...])` | framework/routing errors only |
| Fairing | `AdHoc::on_request/on_response/on_liftoff/on_shutdown` or `impl Fairing` | cannot short-circuit requests |
| Config | `Rocket.toml` + `ROCKET_*` env + `.configure(Config::figment().merge(...))` | typed access via `rocket.config()` |
| Test client | `rocket::local::asynchronous::Client::tracked(...)` + `.dispatch().await` | `#[rocket::async_test]`; blocking client available |

## Deliberately missing

- No ORM, query builder, or migrations — `sqlx`, `diesel`, `sea-orm`; `rocket_db_pools` only manages pool lifecycles.
- No derive-based validation in the core — `validator`/`garde` called in handlers or inside custom data guards.
- No authentication, sessions, or CSRF framework — `rocket_csrf`, `rocket_oauth2`, or custom guards/fairings; cookies are built in (`&CookieJar`).
- No built-in OpenAPI generation — `okapi`/`utoipa` have Rocket integrations of varying freshness; otherwise hand-maintain specs.
- No admin, background job queue, or rate limiting — external crates or a gateway.
- No first-party async ecosystem lock-in — Rocket is its own framework over Tokio; tower/hyper layers are not directly reusable.
- No middleware that can short-circuit — fairings observe, guards decide, responders produce; plan cross-cutting auth as guards.

## Pitfalls worth internalizing

- **`#[launch]` cannot await setup.** Pool creation, migrations, and async config need `#[rocket::main] async fn main() -> Result<(), rocket::Error>`.
- **Macros need imports.** Route/catcher macros require either `#[macro_use] extern crate rocket;` or `use rocket::{get, post, routes, catchers};`; missing imports produce confusing "cannot find macro" errors.
- **Route matching is exact.** `/users` and `/users/` are different paths unless you declare both (no automatic trailing-slash redirect); overlapping routes resolve by rank then declaration order, so add `rank = n` or distinct paths deliberately.
- **`Json<T>` failures bypass your envelope.** Malformed JSON → 400, type mismatch → 422, oversized body → 413, with Rocket's default error body; register a catcher or custom error handlers for JSON clients.
- **Catchers are not a response post-processor.** Adding `#[catch(404)]` does not intercept `(Status::NotFound, Json(...))` returned from a handler; it handles routing/guard failures. Keep handler errors consistent yourself.
- **Fairings cannot abort or rewrite a request.** Auth and tenant checks belong in guards; fairings are for headers, logging, metrics, and startup/shutdown resources. Attach order matters for response hooks.
- **Guards run before the handler and can be async, but body-consuming data guards come last.** `FromRequest` guards only see the request head; body parsing/validation (`Json<T>`) is a separate data guard step, and failed deserialization short-circuits before your code runs.
- **Managed state is shared and stored once.** Make it `Sync`; use `Arc<Mutex<T>>`/`Arc<RwLock<T>>` (`tokio::sync` if held across `.await`) for mutation, and avoid building a pool or client per request inside guards.
- **Handlers must be `Send`.** Rocket's Tokio workers are multi-threaded; a `std::sync::MutexGuard` or `Rc` held across `.await` fails to compile. Blocking work belongs in `spawn_blocking`.
- **0.4 tutorials are stale.** `#[launch]` vs `#[rocket::main]`, `&State<T>` vs `State<T>`, `rocket::build()` vs `rocket::ignite()`, and async guards all changed in 0.5; verify examples against the 0.5 guide.
