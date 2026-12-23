---
title: Starlette Purpose and Work
type: framework
status: draft
confidence: medium
sources:
  - https://www.starlette.io/
  - https://www.starlette.io/applications/
  - https://www.starlette.io/middleware/
tags: [frameworks, python, starlette, purpose]
created: 2026-12-23
updated: 2026-12-23
---

# Starlette — purpose and work

## What it is / purpose

Starlette is a lightweight ASGI framework and toolkit for Python. It provides the async HTTP/WebSocket plumbing an application needs — routing, request/response abstractions, middleware, lifespan events, background tasks, static files, templates, authentication middleware, and a test client — while leaving data access, validation, serialization, and API documentation to other libraries. It has two roles: a standalone microframework for small async services, gateways, and WebSocket endpoints, and the foundation of **FastAPI**, which layers Pydantic validation, dependency injection, and OpenAPI on top of Starlette's application, routing, and middleware. Starlette matters architecturally because it is the de facto reference implementation of ASGI ergonomics in Python, and because understanding it explains most of FastAPI's runtime behavior.

## How it works

An ASGI application is a callable `app(scope, receive, send)`. Starlette wraps that primitive in composable layers. `Starlette.__init__` builds a middleware stack around a `Router`: `ServerErrorMiddleware` (outermost, turns unhandled errors into 500s), then user middleware in declaration order, then `ExceptionMiddleware` (maps exceptions to `exception_handlers`), then the router. `Router` owns `Route`/`WebSocketRoute`/`Mount` objects; `Mount` holds another ASGI app and forwards the scope with the prefix stripped. State lives on `app.state`, created in the lifespan context manager.

**Request lifecycle**

1. The ASGI server (uvicorn/hypercorn/granian) connects, parses HTTP, and calls the app with an `http` scope containing method, path, headers, and query string.
2. `ServerErrorMiddleware` wraps the call; user middleware runs `__call__(scope, receive, send)` in list order; `ExceptionMiddleware` sits just inside them.
3. The `Router` matches the path against routes top to bottom, extracts path params using converters (`str`, `int`, `float`, `uuid`, `path`), and invokes the endpoint with a `Request` object that wraps `scope`, `receive`, and a cached `body`.
4. For `HTTPEndpoint` classes the router checks the method name (`get`, `post`, ...) and returns 405 with an `Allow` header if missing; for function endpoints, `Route.methods` is checked. Unmatched paths raise `HTTPException(404)`.
5. The endpoint returns a `Response`; its `__call__` sends `http.response.start` and `http.response.body` messages. `StreamingResponse` sends body chunks as the async iterator yields, respecting backpressure via `receive` on disconnect.
6. Any `BackgroundTask` attached to the response runs after the body is sent, in the same task; exceptions there are logged by the server/error middleware.
7. Exceptions raised by endpoints/middleware are matched against `exception_handlers` (specific exception class or HTTP status code) and converted to responses; unhandled ones hit `ServerErrorMiddleware` and yield a 500.
8. For `lifespan` scopes, `Router.lifespan` enters the app's async context manager at startup and exits it at shutdown; WebSocket scopes go through the same middleware stack to `WebSocketRoute`/`WebSocketEndpoint`.

## Key concepts

| Concept | What it means in practice |
|---|---|
| ASGI app | Any callable `(scope, receive, send)`; Starlette's `Starlette` instance, a `Mount`ed sub-app, or a raw function. |
| `Route` vs `Mount` | `Route` maps path+methods to a function, `HTTPEndpoint` class, or ASGI app; `Mount` delegates a prefix to a whole ASGI app (e.g. `StaticFiles`). |
| `HTTPEndpoint` | Class-based endpoint with `async def get/post/...`; methods define the allowed verbs. |
| `Request` / `Response` | Thin wrappers over ASGI messages: params, headers, `json()`/`form()`/`stream()` on the way in; status/headers/body/streaming on the way out. |
| Middleware | Either a pure ASGI class or a `BaseHTTPMiddleware` subclass; configured via `middleware=[Middleware(...)]` or added with `app.add_middleware(...)`. |
| `ExceptionMiddleware` | The layer that turns `HTTPException` and other exceptions into responses using `exception_handlers` keyed by status code or exception class. |
| Lifespan | `async def lifespan(app)` context manager passed to `Starlette(lifespan=...)`; creates/destroys pools and clients on `app.state`. |
| `AuthenticationMiddleware` | Runs an `AuthenticationBackend` per request/WebSocket connection, setting `request.user` and `request.auth`; `@requires(...)` enforces scopes. |
| `WebSocketEndpoint` | Class with `on_connect`, `on_receive`, `on_disconnect`; `encoding` handles text/bytes/json automatically. |
| `TestClient` | httpx-based in-process client; context-manager use runs lifespan. |

## Typical stack & ecosystem

- **Server**: uvicorn or hypercorn (ASGI, HTTP/1.1 + WebSocket), granian as a newer Rust-based alternative; one process per core behind a proxy.
- **Database**: SQLAlchemy 2.0 async engine or raw asyncpg/psycopg3 pools created in lifespan; `databases` (Encode) for lightweight async queries; Alembic for migrations.
- **Validation & serialization**: Pydantic v2 used manually in endpoints, or upgrade to FastAPI when most endpoints need it; `orjson`/`ujson` responses for throughput.
- **Auth & sessions**: `AuthenticationMiddleware` with a JWT/session/API-key backend; `SessionMiddleware` (signed cookie via `itsdangerous`); OAuth flows via Authlib or an external IdP.
- **Templating & static**: `Jinja2Templates`, `StaticFiles`, or a CDN in front; HTMX/Alpine for light interactivity.
- **Real-time**: raw WebSockets or SSE via `StreamingResponse`; Redis pub/sub or a message broker for fan-out across workers.
- **Testing & ops**: `pytest`, `TestClient`, `httpx.ASGITransport`, `asgi-lifespan`, OpenTelemetry instrumentation, Sentry. There is no OpenAPI generator: teams either adopt FastAPI or hand-maintain a schema.
- **Companion libraries**: Encode's `databases`, `typesystem`/`orm` are separate projects; many tools in this space target FastAPI, not bare Starlette.

## Deployment / runtime model

Starlette is deployed as an ASGI app under uvicorn, hypercorn, or granian, with several worker processes per container/VM and a reverse proxy (nginx, Envoy, cloud load balancer) in front for TLS, timeouts, and buffering. Each worker has one event loop; concurrency is cooperative, so a single blocking call stalls that worker's in-flight requests. Shared resources (DB pools, httpx clients, Redis pools, template environments) are created once per worker in lifespan and stored on `app.state`. Multi-worker deployments cannot share in-memory WebSocket rooms, caches, or rate limits — move that state to Redis/Postgres and use a pub/sub channel for broadcast. Streaming and SSE need proxy buffering disabled and sensible idle timeouts; WebSockets need proxy upgrade support and sticky routing only if you keep per-connection state. Graceful shutdown lets in-flight requests finish before lifespan tears down pools. Because Starlette is a library rather than a product, release steps, migrations, health endpoints, and observability are explicit parts of your application code.

## How it compares to siblings

Against **FastAPI**, Starlette is the same ASGI core without the typed layer: you write manual parsing and validation, you have no dependency injection or OpenAPI, and you keep full control and a smaller dependency surface. Against **Flask**, Starlette is async-native and supports WebSockets, SSE, and lifespan out of the box, but lacks Flask's mature template/forms/session ecosystem and its long-stable API. Against **Django**, it is a toolkit rather than a full-stack framework: no ORM, admin, auth flows, or conventions. Against **aiohttp** or **Tornado**, Starlette is the ASGI-standard choice with the broadest middleware and server compatibility and the clearest path to FastAPI; aiohttp remains attractive when its client/server ecosystem is already in use.

## Related notes

- `frameworks/python/starlette/syntax.md` — routing, endpoints, middleware, WebSockets, streaming, testing, and cheat sheet.
- `frameworks/python/starlette/strengths-and-weaknesses.md` — when the toolkit is enough and when to step up.
- `frameworks/python/fastapi/purpose-and-work.md` — the framework built on Starlette.
- `frameworks/python/django/purpose-and-work.md` — the batteries-included comparison point.
- `languages/python/syntax.md` — `async`/`await` and context manager syntax used throughout.
