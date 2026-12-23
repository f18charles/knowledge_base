---
title: Flask Purpose and Work
type: framework
status: draft
confidence: medium
sources:
  - https://flask.palletsprojects.com/en/stable/
  - https://flask.palletsprojects.com/en/stable/design/
  - https://flask.palletsprojects.com/en/stable/lifecycle/
tags: [frameworks, python, flask, purpose]
created: 2026-12-23
updated: 2026-12-23
---

# Flask — purpose and work

## What it is / purpose

Flask is a lightweight WSGI web application framework for Python. "Micro" describes its core, not its ceiling: Flask ships routing, request/response objects, sessions, Jinja2 templating, blueprints, a CLI, and a test client, and deliberately leaves database access, validation, auth, admin, and API documentation to extensions or application code. It was created to make small apps and single-file services trivial while still scaling to structured applications through blueprints and the application factory. Flask is a strong choice when you want to understand and choose every layer, when the team already knows Werkzeug/Jinja2/SQLAlchemy, or when a sync server-rendered app with progressive enhancement (HTMX, forms) is the target.

## How it works

Flask is a thin layer over **Werkzeug**, which supplies the WSGI toolkit, URL routing (`Map`/`Rule`), request/response wrappers, and the development server/debugger, plus **Jinja2** for templates. A `Flask` instance is a WSGI callable; its `wsgi_app` holds the routing map, view functions, error handlers, template context processors, and registered extensions. Configuration lives in one mapping (`app.config`) loaded in the app factory so the same code can be instantiated for tests, dev, and production.

**Request lifecycle**

1. The WSGI server calls `app(environ, start_response)` → `Flask.wsgi_app`. A `ContextVar` tracks the active app; extension setup and configuration already happened in `create_app()`/`init_app()` (the old `before_first_request` hook was removed in 3.0).
2. Flask pushes a `RequestContext` (request + app context, or a nested request in an app context); `request`, `session`, `g`, and `current_app` proxies now resolve via `contextvars`.
3. `full_dispatch_request` runs `before_request` functions (`before_app_request` on blueprints runs first); a non-`None` return short-circuits the request.
4. Routing matches `url_rule` + view args; for `MethodView` the verb selects the method (`get`, `post`, ...). A bad path/verb raises a Werkzeug `HTTPException` (404/405) that is handled like any other exception, never reaching the view.
5. The view returns a string, dict, tuple, generator, or `Response`; `make_response` normalises it to a `Response`.
6. `after_request` functions run in reverse registration order and can modify the response; then the response is returned; the session cookie is saved if the session was modified.
7. In DEBUG mode, exceptions propagate to Werkzeug's interactive debugger; otherwise `handle_user_exception`/`handle_exception` dispatch to registered `@app.errorhandler`s or the default HTML error page. In tests, `TESTING=True` makes exceptions propagate instead.
8. `teardown_request` and `teardown_appcontext` always run, even on exceptions; the contexts are popped and `wsgi.file_wrapper`/streaming takes over for generator responses.

## Key concepts

| Concept | What it means in practice |
|---|---|
| Application factory | `create_app(config)` builds a fresh `Flask` object, initialises extensions, registers blueprints; required for clean tests and multiple configs. |
| Blueprint | A collection of routes/hooks/error handlers with a name and optional `url_prefix`; registered on the app, including nested blueprints. |
| Request / app context | Explicit context objects behind `request`, `session`, `g`, `current_app` proxies; pushed around each request (or manually in scripts/tests). |
| `g` | A namespace on the app context for per-request values (current user, timer); cleared when the context pops. |
| `session` | Signed cookie-based session storage; client-visible, but tamper-evident with `SECRET_KEY`. |
| Hook (`before_request`, `after_request`) | The Flask substitute for middleware; `teardown_*` for cleanup on every outcome. |
| Extension | A package with an `init_app(app)` method (or `app.extensions[key]`) that wires itself into the factory. |
| WSGI middleware | Wrappers around `app.wsgi_app` for concerns that operate at the WSGI/HTTP level (ProxyFix, DispatcherMiddleware, CORS at the gateway). |
| CLI command | `@app.cli.command()` or `@bp.cli.command()` exposed through `flask`, useful for seed/migrate/ops tasks. |

## Typical stack & ecosystem

- **Extension set for a product API**: Flask-SQLAlchemy 3.x (SQLAlchemy 2.0 style), Flask-Migrate (Alembic), Pydantic or marshmallow for validation, Flask-JWT-Extended or Flask-Login for auth, Flask-CORS, Flask-Limiter.
- **Server-rendered apps**: Jinja2 templates, Flask-WTF forms + CSRF, Flask-Login sessions, HTMX or Alpine.js on the client, Flask-Babel for translations.
- **API docs**: `flask-smorest` or `apispec` for OpenAPI, `flask-restx` for namespaced resources; Flask itself generates no schema.
- **Background work**: Celery/RQ with Redis or RabbitMQ; Flask tasks are CLI commands or extension calls, not in-process background jobs.
- **Testing**: `pytest`, `app.test_client()`, `pytest-flask`, `factory_boy`, temporary SQLite or Testcontainers Postgres.
- **Server**: gunicorn (sync, gthread, gevent), waitress (Windows), uWSGI; nginx or a cloud load balancer in front; WhiteNoise or a CDN for static assets.
- **Tooling**: `ruff`, `mypy` with `flask` stubs, `django-environ`-style `python-dotenv`/`pydantic-settings` for env config, `flask --app app run --debug` locally.

## Deployment / runtime model

Flask apps are WSGI callables, so they run under any WSGI server. Gunicorn with sync workers is the simplest model: one request per worker process at a time, scale with more workers/containers. Threaded (`gthread`) or gevent/eventlet workers allow concurrency for I/O-bound sync code, at the cost of connection pool sizing and thread-safety discipline. Each process holds its own SQLAlchemy engine/connection pool and extension state; nothing is shared between workers except the database, Redis, and other external services, so in-memory caches and rate limiters must move to shared stores. The factory is referenced by the server (`gunicorn "app:create_app()"`), configuration comes from environment variables, and migrations run as a separate release step (`flask --app app db upgrade`). In production, static files are served by WhiteNoise, nginx, or a CDN; Flask's `static_folder` mainly serves development and URL generation. Async views run through `asgiref` inside each worker thread, so they improve throughput only when the WSGI worker/thread can run other requests concurrently, or when an ASGI server wraps the WSGI app (for example `asgiref.wsgi.WsgiToAsgi` under uvicorn/hypercorn). For genuinely async workloads, swapping Flask for Quart (the async API-compatible sibling from the same Pallets ecosystem) or FastAPI is the cleaner move.

## How it compares to siblings

Against **Django**, Flask is the opposite trade: you keep full control over the ORM, auth, and project layout and pay with more assembly and fewer security defaults, while Django provides all of that in one release cadence. Against **FastAPI**, Flask is sync-first, extension-driven, and template-friendly, with no built-in validation/OpenAPI/DI; FastAPI is async-native and typed but API-centric. Against **Starlette**, both are minimal and leave data/persistence to you, but Starlette is ASGI-native with WebSockets/SSE from the start and Flask is WSGI with a mature template/session/request-context model. Against **Pyramid**, Flask is smaller and more convention-light, while Pyramid adds explicit configuration, traversal routing, and security policies. Flask's niche is stable, comprehensible, sync web apps where the team wants to choose its own data and auth layers.

## Dependencies and machine requirements

- **Runtime/SDK**: Flask 3.0 requires Python 3.8+; Flask 3.1 (current) requires Python 3.9+, and current Werkzeug 3.1 also requires 3.9+. Latest Click (8.5+) and other transitive packages have their own, newer floors, so Python 3.10+ is the comfortable choice in 2026. Use `pip`/`venv` or `uv`; no compiler is needed when wheels exist.
- **Framework packages**: `werkzeug` (routing/WSGI), `jinja2` (+ `markupsafe`), `click` (CLI), `itsdangerous` (sessions), and `blinker` (signals) are installed automatically; the async extra `flask[async]` adds `asgiref`.
- **Server dependencies**: Flask ships only a development server; production needs a WSGI server — `gunicorn` (POSIX) or `waitress` (cross-platform) — and optionally `uvicorn` plus a WSGI-to-ASGI adapter; `python-dotenv` enables `.env` loading for the `flask` CLI.
- **Typical stack additions (not required)**: Flask-SQLAlchemy + Flask-Migrate/Alembic, Pydantic or marshmallow, Flask-Login, Flask-WTF, Flask-CORS; `psycopg[binary]` for PostgreSQL or stdlib `sqlite3` locally.
- **External services**: none required by Flask itself; a database, Redis (cache/session/rate limiting), and Celery/RQ are typical application additions.
- **Dev machine**: 2 cores / 4 GB RAM is comfortable; ~0.5–1 GB disk for the venv. `markupsafe` has wheels for common platforms; source builds need a C compiler.
- **Production sizing**: ~60–200 MB RSS per sync worker for small apps (200–400 MB for larger apps/templates); each sync worker serves one request at a time, and threaded/gevent workers trade memory for concurrency. 1 vCPU / 512 MB–1 GB is a minimal footprint; 2 vCPU / 2 GB is a reasonable small-service baseline.
- **OS/arch**: Linux/macOS/Windows for development; gunicorn is POSIX-only, so Windows production uses waitress or a container. The stack is pure Python (wheels cover common platforms; other architectures may compile MarkupSafe from source).

## Related notes

- `frameworks/python/flask/syntax.md` — app factory, blueprints, hooks, validation, SQLAlchemy, testing.
- `frameworks/python/flask/strengths-and-weaknesses.md` — fit, strengths, and the cases Flask should not handle.
- `languages/python/syntax.md` — decorators, context managers, and `async`/`await` syntax used throughout.
- `languages/python/strengths-and-weaknesses.md` — Python runtime and packaging trade-offs.
