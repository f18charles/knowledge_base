---
title: Poem Purpose and Work
type: framework
status: draft
confidence: medium
sources:
  - https://docs.rs/poem/latest/poem/
  - https://github.com/poem-web/poem
  - https://docs.rs/poem-openapi/latest/poem_openapi/
tags: [frameworks, rust, poem, purpose]
created: 2026-12-23
updated: 2026-12-23
---

# Poem — purpose and work

## What it is / purpose

Poem is a compact, production-oriented web framework for Rust built on **Tokio** and **hyper 1.x**. Its purpose is to provide a small core — one `Endpoint` trait, a `Route` builder, extractor types, and middleware combinators — plus opt-in feature crates for the things real services need: OpenAPI (`poem-openapi`), WebSockets, SSE, multipart, compression, static files, cookies/sessions, CSRF, CORS, and tracing/OpenTelemetry middleware. Compared with Axum or Actix Web, Poem is less about an ecosystem of layers and more about a self-contained framework with batteries behind cargo features and a first-party OpenAPI story. It suits teams that want a lightweight hyper/Tokio service with ergonomic `#[handler]` functions and generated API documentation.

## How it works

The core abstraction is `Endpoint`: an object-safe-unfriendly but simple trait with `type Output: IntoResponse` and a native `async fn call(&self, req: Request) -> Result<Self::Output>`. Handlers are functions with extractor arguments, wrapped by `#[handler]` into an endpoint; `get(h)`, `post(h)` turn them into method-specific endpoints; `Route::new().at(path, endpoint).nest(prefix, route)` is itself an `Endpoint` that matches paths (with `:param`, `*wildcard`, and regex segments) and delegates. Middleware via `EndpointExt` (`with`, `around`, `before`, `after`) simply wraps an endpoint in another endpoint. `.data(value)` attaches typed data to the request extensions, read back by the `Data<&T>` extractor — a simple, clone-based substitute for a DI container.

**Request lifecycle**

1. `Server::new(TcpListener::bind(addr))` accepts connections on Tokio; hyper 1.x parses HTTP/1.1 or HTTP/2 into a `poem::Request` with a streaming `Body`.
2. The outermost middleware added with `.with`/`.around` runs first (last added = outermost); each wrapper may inspect or modify the request, short-circuit with a response, or delegate to the inner endpoint.
3. `Route` matches the path in registration order and then the method endpoint (`get(...).post(...)`); an unmatched path yields 404 through `poem::Error`, an unmatched method on a matched path yields 405.
4. `#[handler]` resolves extractor arguments left to right: `Path`, `Query`, `HeaderMap`, `Data`, `RemoteAddr`, `CookieJar`, then body-consuming `Json`/`Form`/`Body`/`Multipart`. Extraction failures return `poem::Error` (usually 400) before the handler body runs.
5. The async handler runs on Tokio and returns a value implementing `IntoResponse` (or `Result<T, E>` where both do). The response is produced by `IntoResponse::into_response`.
6. Middleware unwinds on the way out, allowing header/metrics injection (tracing spans from `Tracing`, compression, CORS headers, request IDs).
7. Errors returned as `poem::Error` (or custom `E: IntoResponse` inside `Result`) are converted by `IntoResponse` into responses; `.catch_error(...)`/`.catch_all_error(...)` middleware can intercept and reshape them.
8. Hyper writes the response. With graceful shutdown configured, the accept loop stops on the signal and in-flight requests are allowed to complete before the server future resolves.

## Key concepts

| Concept | What it means in practice |
|---|---|
| `Endpoint` | The single request-handler trait: `type Output: IntoResponse` and `async fn call(&self, req: Request) -> poem::Result<Self::Output>`. |
| `#[handler]` | Attribute macro converting an async fn with extractor arguments into an endpoint value/constructor. |
| `Route` | Path router endpoint: `.at("/users/:id", get(h))`, `.nest("/api", sub)`, method endpoints via `get`/`post`/... |
| Path patterns | `:id` named params, `*rest` tail wildcard, `<regex>` and `:name<regex>` typed/regex segments. |
| Extractor | Argument type implementing `FromRequest`: `Path<T>`, `Query<T>`, `Json<T>`, `Form<T>`, `Data<&T>`, `HeaderMap`, `RemoteAddr`, `CookieJar`, `Body`, `Multipart`. |
| `IntoResponse` | Response trait implemented by `Json<T>`, `Html<T>`, `StatusCode`, tuples, `Response`, and your error enum. |
| `.data(T)` / `Data<&T>` | Type-map data attached to an endpoint (or request) for handlers to borrow; `T: Clone + Send + Sync + 'static`. |
| `EndpointExt` | Combinators on endpoints: `with` (middleware), `around`, `before`, `after`, `data`, `catch_error`, `catch_all_error`, `boxed`. |
| Middleware | Anything wrapping an endpoint: built-ins behind features (`Tracing`, `Cors`, `Csrf`, `SizeLimit`, `NormalizePath`, `RequestId`, `Compression`, `AddData`, OpenTelemetry) or a custom `Endpoint`/`Middleware`. |
| `poem::Error` | Framework error type carrying a status and message; extractor failures and unknown routes use it. |
| `Server` | Built-in hyper/Tokio server: `Server::new(TcpListener::bind(..)).run(app).await`; graceful shutdown and connection limits configured on it. |
| `poem-openapi` | Companion crate adding `#[OpenApi]`/`#[oai]` handlers, typed payload extractors, `/openapi.json`, Swagger UI, ReDoc. |
| `TestClient` | In-process test client: `TestClient::new(app).get("/").send().await` with `assert_status`/`assert_text`. |

## Typical stack & ecosystem

- **Runtime and server**: built-in `Server` on Tokio + hyper 1.x; TLS is usually terminated at a reverse proxy/load balancer (or by wrapping the listener), while cargo features add compression, WebSocket, SSE, static files, and OpenTelemetry.
- **Data**: `sqlx` 0.8 (runtime-tokio, Postgres/MySQL/SQLite, `sqlx::migrate!`), Diesel (+ deadpool/r2d2 via `spawn_blocking`), `sea-orm`, Redis for caching/sessions.
- **Validation & serialization**: `serde` in extractors; `validator`/`garde` in handlers or `poem-openapi` typed payloads with `serde` attributes; `thiserror` for error enums mapped through `IntoResponse`.
- **API contracts**: `poem-openapi` 5.x is the first-party route: derive `OpenApi`, implement with `#[OpenApi]`/`#[oai]`, serve `OpenApiService` plus `swagger_ui()`/`redoc()`; this is Poem's biggest differentiator versus Warp and Rocket.
- **Auth, sessions, security**: `session` and `csrf` features, `Cors`/`Csrf`/`SizeLimit` middleware, `jsonwebtoken`/`argon2` in custom extractors or `around` middleware; no full auth framework.
- **Real-time and static**: `websocket` and `sse` features, `static-files` for serving directories, `multipart` for uploads.
- **Observability**: `tracing` + `Tracing` middleware, `requestid`, OpenTelemetry middleware behind the `opentelemetry` feature; Prometheus via custom `around` middleware.
- **Testing**: `poem::test::TestClient`, `#[tokio::test]`, `sqlx::test`/Testcontainers, `wiremock` for outbound HTTP.

## Deployment / runtime model

Poem compiles to a single static binary with an embedded hyper 1.x/Tokio server: deploy as a container or systemd unit behind nginx/Envoy/cloud load balancers, with configuration and secrets from environment variables parsed at startup (`clap`/`config`/`envy`). State (`AppState` with a `PgPool`, Redis client, config) is built once in `main()` and attached with `.data(...)`; handlers borrow it via `Data<&AppState>`, so pools are shared across all workers/tasks. Tokio's multi-threaded runtime runs handler futures on worker threads; futures are `Send`, so blocking or CPU-heavy work must go to `spawn_blocking`. Graceful shutdown, keep-alive, HTTP/2, and connection limits are configured on `Server`; readiness/liveness routes are regular handlers that should stay shallow. Horizontal scaling is stateless: shared state in Postgres/Redis, sessions in Redis or signed cookies, files in object storage, background work in separate workers. OpenTelemetry/tracing spans wrap requests via middleware and export over OTLP; metrics are custom or gateway-level. Compile time and binary size are the main pipeline costs (release profile tuning recommended), and dependency versions of `poem` and `poem-openapi` must move together.

## How it compares to siblings

Against **Axum**, Poem is a single integrated framework with its own `Endpoint` trait, `Route`, `.with`/`.around` middleware, and first-party OpenAPI; Axum is thinner, composes with tower/hyper layers and the broader ecosystem, and leaves OpenAPI to `utoipa`/`aide`. Against **Actix Web**, Poem is smaller and simpler, with no per-worker `App` factory or `LocalSet` runtime rules and a more modern trait design; Actix has more built-in server tuning, a larger companion ecosystem, and benchmark-leading performance. Against **Rocket**, Poem is less macro-heavy and has first-party OpenAPI, while Rocket has typed guards, responders, fairings, typed config, templates, and a longer track record. Against **Warp**, both are compact hyper/Tokio frameworks, but Poem's `#[handler]` + extractor API is more conventional than filter combinators and comes with `poem-openapi`. Against Python frameworks, Poem trades iteration speed for Rust performance and safety, and its handler style feels closer to FastAPI than the other Rust frameworks.

## Dependencies and machine requirements

- **Toolchain**: Rust stable via `rustup` + Cargo. Poem 3.1.12 declares MSRV Rust 1.85 and edition 2024 (3.0.0 declared 1.75 and edition 2021); edition 2024 itself requires Cargo/Rust 1.85+, so older toolchains cannot build 3.1.x.
- **Crate dependencies**: `poem` pulls in `tokio`, `hyper` 1.x, `http`, `http-body-util`, `bytes`, `futures-util`, `pin-project-lite`, `serde`/`serde_json` (for `Json`), `serde_urlencoded`, `mime`, and `tracing` (used by the tracing middleware). OpenAPI is the separate `poem-openapi` 5.x crate, which must stay version-matched to Poem 3.x and adds `serde`, `serde_json`, `indexmap`, and friends.
- **Optional cargo features**: server/Tokio (default), plus `websocket`, `sse`, `multipart`, `compression`, `static-files`, `cookie`, `session` (with Redis/SQLx session backends), `csrf`, `cors`, `requestid`, `size-limit`, `normalize-path`, `embedded`, and `opentelemetry` — enable only what you use to keep build time and binary size down.
- **Persistence and validation crates**: `sqlx` 0.8/0.9 (runtime-tokio + Postgres/MySQL/SQLite) or Diesel + `deadpool`/`r2d2`; `validator`/`garde` + `thiserror`; `tracing`/`tracing-subscriber`.
- **Native build prerequisites**: a C linker (`gcc`/`build-essential`/`clang`, Xcode CLT, or MSVC Build Tools); `pkg-config` + `libssl-dev` if using OpenSSL/`native-tls`, while `rustls` (`ring`/`aws-lc-rs`) still compiles C/assembly (CMake for `aws-lc-sys`). `sqlx` compile-time macros need `DATABASE_URL` or offline `.sqlx` data.
- **External services**: none required by Poem itself; typical additions are PostgreSQL, Redis (caching/sessions), and an OTLP collector for OpenTelemetry.
- **Dev machine**: 2+ cores and 8 GB RAM recommended; `target/` several GB (5–10 GB disk budget). Edition-2024 and proc-macro-heavy crates (`sqlx`, `poem-openapi`, `serde`) dominate compile time.
- **Production runtime**: one static binary, typically 5–25 MB stripped (20–45 MB with sqlx/rustls/OpenTelemetry); about 5–40 MB RSS minimal and 30–100 MB with pools/TLS/tracing. 1 vCPU / 64–256 MB for a small service; 2 vCPU / 512 MB+ for throughput.
- **OS/arch**: Tier-1 Linux (x86_64, aarch64), macOS (x86_64, arm64), Windows (x86_64, MSVC). Static `musl` builds work for containers (musl target + linker); glibc builds need a compatible host glibc; bundle TLS roots for `scratch`/`distroless` images.

## Related notes

- `frameworks/rust/poem/syntax.md` — routes, handlers, extractors, errors, middleware, OpenAPI, testing, cheat sheet.
- `frameworks/rust/poem/strengths-and-weaknesses.md` — fit, strengths, and when Poem is the wrong choice.
- `frameworks/rust/axum/purpose-and-work.md` — the tower-native alternative.
- `frameworks/rust/actix-web/purpose-and-work.md` — the high-throughput full-framework alternative.
- `frameworks/rust/rocket/purpose-and-work.md` — the macros/guards/fairings alternative.
- `frameworks/rust/warp/purpose-and-work.md` — the filter-combinator alternative.
- `languages/rust/syntax.md` — ownership, traits, `Result`/`?`, and async syntax used throughout.
- `languages/rust/strengths-and-weaknesses.md` — Rust performance and async trade-offs.
