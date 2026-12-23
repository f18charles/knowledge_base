---
title: FastAPI Purpose and Work
type: framework
status: draft
confidence: medium
sources:
  - https://fastapi.tiangolo.com/
  - https://fastapi.tiangolo.com/tutorial/dependencies/
  - https://fastapi.tiangolo.com/advanced/events/
tags: [frameworks, python, fastapi, purpose]
created: 2026-12-23
updated: 2026-12-23
---

# FastAPI — purpose and work

## What it is / purpose

FastAPI is a modern, async-first Python framework for building HTTP APIs (and, via Starlette, WebSockets and SSE endpoints). Its purpose is to make typed Python functions the single source of truth for an API: parameter and body types drive request validation, serialization, and an OpenAPI schema, while a dependency-injection system wires sessions, auth, and configuration without global state. It sits on top of **Starlette** for ASGI routing/requests/responses and **Pydantic v2** for data validation. It competes with Flask and Django REST Framework on developer speed and with Node/Go frameworks on request throughput, while staying inside Python's typing ecosystem.

## How it works

At the bottom, an ASGI server (uvicorn, hypercorn, granian) calls the FastAPI application, which is a Starlette application with extra layers. On startup, FastAPI analyses every route's signature and builds a dependency tree (`Dependant`) for it: path parameters, query/header/cookie parameters, body models, and `Depends(...)` sub-dependencies, including their validation and caching rules. The OpenAPI schema is generated from the same analysis. At request time the ASGI scope flows through middleware, the router matches the path and method, the dependency tree is solved, and only then the user function is called.

**Request lifecycle**

1. ASGI server invokes the app with `scope`, `receive`, `send`; Starlette's middleware stack (`ServerErrorMiddleware` → user middleware → `ExceptionMiddleware`) runs.
2. `APIRouter` matches method + path (path converters such as `{item_id}` or typed `{item_id:int}`) and selects the `APIRoute`, which has a precomputed `Dependant`.
3. Dependencies are solved in order, recursively: each `Depends` callable gets its own parameters extracted/validated; results are cached per request (same callable → same object unless `use_cache=False`). Sub-dependencies run before their dependants.
4. Path/query/header/cookie/body values are extracted and validated by Pydantic; invalid input raises `RequestValidationError` → 422 before the handler body runs. Missing body or wrong content type produces 422 as well.
5. The endpoint runs: `async def` on the event loop, plain `def` in the AnyIO worker threadpool. The return value is serialized with `response_model`/return annotation (Pydantic v2) or encoded with `jsonable_encoder`, and wrapped in a `Response`.
6. Exception handlers (`HTTPException`, `RequestValidationError`, custom classes) turn errors into JSON responses.
7. Dependencies with `yield` run their teardown **after the response is sent** (since 0.106); `BackgroundTasks` also execute after the response, in-process.
8. Starlette sends the ASGI response; lifespan shutdown runs when the server stops.

## Key concepts

| Concept | What it means in practice |
|---|---|
| Path operation | A decorated function (`@app.get`, `@router.post`) with a typed signature; the signature is the API contract. |
| `APIRouter` | A group of routes with shared prefix/tags/dependencies, mounted with `include_router`; keeps large apps modular. |
| Pydantic model | Request/response schema with validation and serialization; `BaseModel` + `Field` + validators. |
| `Annotated` parameter | Declares where a value comes from and its constraints: `Path`, `Query`, `Header`, `Cookie`, `Body`, `Form`, `File`. |
| Dependency | A callable declared with `Depends`/`Security`; provides DB sessions, current user, settings; overridable in tests. |
| Lifespan | Async context manager around app startup/shutdown for pools and clients; replaces `on_event`. |
| Security scheme | `OAuth2PasswordBearer`, `HTTPBearer`, API-key classes that extract credentials and document auth in OpenAPI. |
| `response_model` | Output schema filter/serializer; protects against leaking ORM fields and drives docs. |
| Middleware | Starlette middleware or `@app.middleware("http")` for CORS, timing, request IDs, compression. |
| `TestClient` / ASGI transport | In-process test clients; `TestClient` (sync, httpx-based) and `httpx.AsyncClient(transport=ASGITransport(app))`. |

## Typical stack & ecosystem

- **Server**: uvicorn (dev and production), gunicorn with `uvicorn.workers.UvicornWorker`, hypercorn, or granian; one worker per CPU core, behind nginx/a load balancer.
- **Database**: PostgreSQL + SQLAlchemy 2.0 async engine (`asyncpg`) + Alembic migrations; SQLModel for a smaller Pydantic+SQLAlchemy hybrid; MongoDB via `motor`/`beanie`; Tortoise ORM as an alternative.
- **Validation/settings**: Pydantic v2 models in `schemas.py`; `pydantic-settings` for env-based config.
- **Auth**: custom JWT/OAuth2 dependencies (`pyjwt`/`python-jose`, `passlib`/`argon2-cffi` or `pwdlib`), `fastapi-users` for a batteries-included user layer, or an external IdP validated per request.
- **Testing**: `pytest`, `TestClient`, `httpx.AsyncClient` with `ASGITransport`, `pytest-asyncio`/`anyio`, `factory_boy`/`polyfactory`, Testcontainers for Postgres.
- **Ops & clients**: OpenAPI → TypeScript/Java clients (`openapi-typescript`, `orval`, `openapi-generator`); Sentry; Prometheus via `prometheus-fastapi-instrumentator`; Celery/Arq for real background work; Redis for cache and rate limits.
- **Templates (optional)**: Jinja2 via Starlette's `Jinja2Templates` for small server-rendered pages or emails.

## Deployment / runtime model

The runtime unit is an ASGI worker process, usually one per CPU core, with uvicorn or granian serving and gunicorn/systemd/container orchestrator supervising. Each worker owns one event loop: all concurrent requests share it, so every handler must either await async I/O or hand blocking work to a thread/process. Engine and client objects live in `lifespan` and are disposed on shutdown; sessions are per-request dependencies. A typical container runs migrations as a separate release step (Alembic `upgrade head`), then starts the API; health endpoints (`/healthz`) should not touch dependencies deeply. Horizontal scaling is stateless: sessions/JWT validated per request, caches and rate limits in Redis, files in object storage, background jobs in a separate worker container. On serverless (AWS Lambda via Mangum, Google Cloud Run), cold starts are dominated by Python import time and Pydantic model construction, so large apps should be split if latency matters.

## How it compares to siblings

Against **Flask**, FastAPI is async-native and typed: validation, serialization, and docs are automatic, but you give up Flask's long stable history, sync simplicity, and Jinja-first SSR ergonomics. Against **Django**, it is a lean API layer with no ORM, admin, or user system, and it embraces async rather than adding it onto a sync core. Against **Starlette**, FastAPI adds the parts that make an API framework: Pydantic validation, dependency injection, OpenAPI generation, and parameter extraction — while inheriting Starlette's middleware, WebSockets, and responses. Against **Litestar** or **BlackSheep**, it is the larger ecosystem and the more widely documented option, with dependencies on Pydantic's release cadence as the trade-off.

## Dependencies and machine requirements

- **Runtime/SDK**: FastAPI 0.11x declares Python 3.8+, but current Pydantic v2 sets the real floor: Pydantic 2.11+ requires Python 3.9+, 2.14 requires 3.10+; FastAPI's current line (0.16x, 2026) requires Python 3.11+. Use `pip`/`venv` or `uv`; `pip install "fastapi[standard]"` pulls the CLI and server extras.
- **Framework packages**: `starlette` (ASGI routing/middleware) and `pydantic` v2 (+ `pydantic-core`, a compiled Rust extension distributed as wheels) are required; `typing-extensions` comes along. Optional: `python-multipart` (forms/files), `email-validator` (`EmailStr`), `pydantic-settings` (config).
- **Server and test dependencies**: an ASGI server — `uvicorn[standard]` (or hypercorn/granian; uvloop/httptools are skipped on Windows) — and `httpx` for `TestClient`/async tests.
- **Typical data stack (not required)**: SQLAlchemy 2.x async + `asyncpg`/`psycopg` + Alembic, or SQLModel/Tortoise; `redis`; Celery/RQ/Arq for durable jobs.
- **External services**: none required by FastAPI itself (it is an ASGI library; `/docs` and the OpenAPI schema are in-process). A database and Redis/broker are typical application additions.
- **Dev machine**: 2 cores / 4 GB RAM is comfortable; ~1 GB disk for the venv + dependencies. `pydantic-core` ships wheels for CPython on Linux/macOS/Windows x86_64 and arm64 — no Rust toolchain is needed unless pip builds from source.
- **Production sizing**: ~80–300 MB RSS per uvicorn worker for a typical API (heavy models or large JSON can exceed 500 MB); async workers hold many concurrent I/O requests per process. 1 vCPU / 1 GB is a bare minimum; 2 vCPU / 2–4 GB is a sensible starting point, one worker per core.
- **OS/arch**: Linux (containers), macOS and Windows for dev; Windows runs uvicorn fine, but gunicorn is POSIX-only (run uvicorn directly or in a container). Native wheels cover the common platforms; unusual architectures may need a Rust toolchain for `pydantic-core`.

## Related notes

- `frameworks/python/fastapi/syntax.md` — annotated parameters, dependencies, Pydantic v2, errors, and testing.
- `frameworks/python/fastapi/strengths-and-weaknesses.md` — when FastAPI is the right default and where it bites.
- `frameworks/python/starlette/syntax.md` — the ASGI layer FastAPI is built on.
- `languages/python/syntax.md` — type hints and `async`/`await` syntax used in handlers.
- `languages/python/strengths-and-weaknesses.md` — Python runtime and async trade-offs.
