---
title: Tornado Purpose and Work
type: framework
status: draft
confidence: medium
sources:
  - https://www.tornadoweb.org/en/stable/
  - https://www.tornadoweb.org/en/stable/guide/
  - https://www.tornadoweb.org/en/stable/httpclient.html
tags: [frameworks, python, tornado, purpose]
created: 2026-12-23
updated: 2026-12-23
---

# Tornado — purpose and work

## What it is / purpose

Tornado is an asynchronous Python web framework and networking library. It was created to serve many thousands of long-lived, mostly idle connections without a thread per connection — real-time feeds, chat, notifications, and push — at a time when Python had no `asyncio`. The package includes its own non-blocking HTTP server, an async HTTP client, WebSocket support, templating, signed cookies/XSRF, and queues. Since Tornado 6 the event loop is `asyncio`'s, so Tornado is less a separate runtime and more a handler-class HTTP framework plus an async client on standard asyncio. Its purpose today is focused: real-time and long-lived-connection services where a self-contained, stable async stack is preferred, and existing systems built on Tornado's handler model.

## How it works

A Tornado process runs a single event loop (`IOLoop`, a wrapper around `asyncio`'s loop) per thread. `HTTPServer(app, ...)` listens on sockets; each accepted connection becomes an `HTTPConnection` that parses HTTP messages and calls the `Application` callable. `Application` is a router: a list of `(regex, handler_class, kwargs)` rules, a set of settings, and a transform chain. It instantiates the matched `RequestHandler` per request, invokes its lifecycle methods, and lets transforms (XSRF, GZip, chunked encoding, etc.) wrap the handler's execution.

**Request lifecycle**

1. `main()` creates the loop via `asyncio.run(...)`, builds a shared connection pool/client, constructs `Application`, and calls `HTTPServer(app).listen(port)`.
2. `IOLoop` accepts the connection and reads/parses the HTTP request without blocking other connections.
3. `Application.__call__` runs the request through its transforms, matches the path against the regex handler list, and creates the handler with `(application, request, **route_kwargs)`.
4. The handler runs `initialize(**route_kwargs)`, then `prepare()` (which may be `async`), then the verb method (`get`, `post`, ...) — an `async def` coroutine is awaited on the loop.
5. Handler methods write output with `write()`/`render()`; when the coroutine returns, the response is finished automatically (`finish()`); `on_finish()` runs afterward for cleanup.
6. Raising `HTTPError` or calling `send_error()` produces an error response through `write_error()`; unmatched routes go to the default `ErrorHandler` (404/405) or `default_handler_class`.
7. `@tornado.web.authenticated` checks `get_current_user()` before the verb method; XSRF transforms verify tokens on unsafe methods when `xsrf_cookies=True`.
8. WebSocket upgrade requests go to `WebSocketHandler.open()` and subsequent frames to `on_message()`/`on_close()` on the same loop; each socket is a long-lived coroutine-friendly object, not a thread.
9. On shutdown, the loop stops, `HTTPServer` stops listening, and pending tasks are cancelled; there is no lifespan context manager, so resources are closed in `main()`'s `finally` block.

## Key concepts

| Concept | What it means in practice |
|---|---|
| `IOLoop` | Tornado's name for the asyncio event loop; in Tornado 6 it is the standard loop, created by `asyncio.run` or `IOLoop.current()`. |
| `Application` | Router + settings + transforms; callable as the HTTP request handler; constructed once per process. |
| `HTTPServer` | Accepts connections and feeds them to `Application`; `app.listen(port)` is the shorthand; one server per process. |
| `RequestHandler` | Per-request object whose `initialize`/`prepare`/`get`/`post`/`on_finish` methods handle one exchange. |
| Route kwargs | `(regex, Handler, {"pool": pool})` injects shared objects into `initialize` per request. That, plus settings, is Tornado's "DI". |
| `write_error` / `HTTPError` | The error path; override `write_error` to return JSON instead of Tornado's HTML error page. |
| Transforms (`tornado.web.OutputTransform`) | Response post-processors such as GZip and chunked transfer; `@stream_request_body` for uploads. |
| XSRF / secure cookies | `xsrf_cookies=True` enforces CSRF tokens; `set_secure_cookie` stores signed (not encrypted) client-side state. |
| `WebSocketHandler` | Long-lived connection handlers with `open`/`on_message`/`on_close`; `check_origin` guards against cross-site socket hijacking. |
| `AsyncHTTPClient` | Tornado's non-blocking HTTP client, usable inside handlers and workers to call other services concurrently. |
| `tornado.queues` | Async producer/consumer queues on the same loop, useful for in-process fan-out and work pipelines. |

## Typical stack & ecosystem

- **Server**: Tornado's own `HTTPServer` (no gunicorn/uvicorn needed); nginx or a cloud load balancer for TLS, buffering, and timeouts; several processes per host behind the proxy.
- **Database**: async drivers only — asyncpg or psycopg3 async for Postgres, Motor for MongoDB, redis-py asyncio; sync SQLAlchemy/Django ORM work only through `run_in_executor` and are a smell in hot paths.
- **Validation & serialization**: Pydantic or marshmallow called explicitly in `prepare()`/handlers; Tornado's templating and JSON helpers otherwise.
- **Auth**: custom `get_current_user`, signed cookies, XSRF tokens; JWT libraries (PyJWT) verified in `prepare()` for APIs; OAuth flows via Authlib or an external identity provider.
- **Real-time**: native `WebSocketHandler`; Redis pub/sub or a broker for multi-process fan-out; long-polling and chunked responses for one-way feeds.
- **Templating**: `tornado.template` for server-rendered pages (autoescaped HTML); most Tornado services are API/WebSocket-only.
- **Testing & tooling**: `tornado.testing.AsyncHTTPTestCase`, `AsyncTestCase` + `@gen_test`, `bind_unused_port`, `ruff`, `mypy`; observability via structured logging and OpenTelemetry instrumentation (manual or community packages, not first-party).

## Deployment / runtime model

A Tornado service is just a Python process running an event loop with its own HTTP server; there is no WSGI/ASGI server in front and therefore no worker model supplied by the framework. Scale it with multiple processes (one per CPU core, forked or supervised by systemd/containers/Kubernetes, or sharing sockets via `SO_REUSEPORT`) behind a reverse proxy. Each process is single-threaded on its loop: CPU-bound work must go to a process pool, and blocking third-party libraries must be wrapped in `run_in_executor`/`to_thread` or replaced with async clients. Per-process memory holds in-flight WebSockets and in-memory queues, so load balancing needs sticky sessions only if connections carry state, and broadcast across processes needs Redis pub/sub or another broker. Because the loop is asyncio's, ordinary `asyncio` primitives and libraries interoperate; you can embed Tornado handlers in an existing asyncio service, but you cannot mount a Tornado `Application` as an ASGI app under uvicorn. Graceful shutdown means stopping new accepts, waiting or cancelling handlers/WebSockets, and closing pools in a `finally` block around the loop.

## How it compares to siblings

Against **Starlette/FastAPI**, Tornado is the older, more self-contained asyncio stack: it brings its own server and client and a per-request handler class, while Starlette defines the ASGI standard, has richer middleware/typing hooks, and connects to the broader ASGI server and ecosystem (and FastAPI adds validation, DI, and OpenAPI). Against **Flask/Django**, Tornado is async-native with WebSockets built in but has none of their ORM, admin, validation, or template/forms ecosystem. Against **aiohttp**, both are asyncio servers with clients; aiohttp has a larger client/framework ecosystem, while Tornado's handler/transform model and long-lived-connection heritage remain its distinguishing traits. Its main modern weakness is ecosystem gravity: new async Python projects overwhelmingly target ASGI.

## Dependencies and machine requirements

- **Runtime/SDK**: Tornado 6.4 requires Python 3.8+; 6.5.x (the line this note targets) requires Python 3.9+; Tornado 6.6 (current) requires Python 3.11+. Use `pip`/`venv` or `uv`. The package is pure Python; the optional `curl_httpclient` extra needs `pycurl` (libcurl headers + a C compiler).
- **Framework packages**: none — Tornado is standalone. Its own HTTP server, `AsyncHTTPClient`, routing, WebSocket support, templating, and testing helpers come in one distribution, and it uses the stdlib `asyncio` event loop.
- **Typical stack additions (not required)**: `asyncpg`/`psycopg` async or Motor for databases, the asyncio `redis` client, Pydantic/marshmallow for validation, `PyJWT` for tokens, `pytest`; TLS verification uses the OS trust store or `certifi`.
- **External services**: none required by Tornado itself; PostgreSQL/Redis are typical application additions. Multi-process fan-out needs Redis pub/sub or another broker because WebSocket/queue state is per process.
- **Dev machine**: 2 cores / 4 GB RAM; ~0.5 GB disk for the venv; very light to install and start.
- **Production sizing**: ~50–150 MB RSS per process (one event loop each), typically one process per core; memory grows with buffered response bodies and in-flight requests, not with idle connections. 1 vCPU / 512 MB–1 GB handles a small real-time service; raise file-descriptor limits (`ulimit -n`, container limits) for thousands of WebSockets.
- **OS/arch**: Linux, macOS, and Windows all support Tornado's asyncio loop (the pre-6 `IOLoop` installers are gone); containers are common. Pure Python, so no platform-specific native library is required unless you add drivers or `pycurl`.

## Related notes

- `frameworks/python/tornado/syntax.md` — handlers, validation, WebSockets, persistence offload, testing, and cheat sheet.
- `frameworks/python/tornado/strengths-and-weaknesses.md` — fit, strengths, and when Tornado is the wrong choice.
- `frameworks/python/starlette/purpose-and-work.md` — the ASGI framework that occupies Tornado's former niche.
- `languages/python/syntax.md` — `async`/`await` and context manager syntax used in handlers and tests.
- `languages/python/strengths-and-weaknesses.md` — Python runtime and concurrency trade-offs.
