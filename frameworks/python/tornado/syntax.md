---
title: Tornado Syntax
type: framework
status: draft
confidence: medium
sources:
  - https://www.tornadoweb.org/en/stable/
  - https://www.tornadoweb.org/en/stable/web.html
  - https://www.tornadoweb.org/en/stable/guide/
tags: [frameworks, python, tornado, syntax]
created: 2026-12-23
updated: 2026-12-23
---

# Tornado syntax

Tornado is an asynchronous Python web framework and networking library built around a non-blocking event loop. Originally written to serve thousands of long-lived connections for FriendFeed, it includes both an HTTP server and an async HTTP client, plus WebSockets, templating, signed cookies/XSRF, and queues in one package. Since Tornado 6 the event loop is asyncio's (`IOLoop` wraps it), so handlers are ordinary `async def` coroutines. The syntax is class-based: routes map to `RequestHandler` subclasses whose `get`/`post`/... methods write the response; shared setup goes in `initialize`, per-request setup in `prepare`.

## Brief history

- **2009** — Built at FriendFeed (Bret Taylor and others), open-sourced after Facebook acquired the company; one of the earliest production event-loop web frameworks in Python.
- **2010–2013** — Versions 1–3 spread through real-time services; Tornado's own HTTP server and `AsyncHTTPClient` were the attraction before `asyncio` existed.
- **2014–2017** — Tornado 4 adds Python 3 support and native coroutine interoperability; 4.x runs in many long-lived production systems.
- **2018–2019** — Tornado 5 makes `asyncio` the event loop; 6.0 drops Python 2, removes the legacy `AsyncIOMainLoop`, and standardises `async`/`await`.
- **2020–today** — 6.1–6.5 add Python-version support, security hardening, and deprecations (for example multi-process `start()`); 6.5.x is current and development is maintenance-paced.

## Feature overview

**Server and handlers** — `HTTPServer` + `Application(handlers, **settings)`; routes are regex tuples `(r"/items/(\d+)", Handler, {"db": db})`; `RequestHandler` lifecycle `initialize` → `prepare` → `get`/`post`/... → `on_finish`; `write`, `finish`, `redirect`, `send_error`, `render`; `@tornado.web.authenticated`, `get_current_user`, secure cookies, XSRF, `default_handler_class`, `write_error`.
**Realtime and async I/O** — `WebSocketHandler` (`open`, `on_message`, `on_close`, `check_origin`); `AsyncHTTPClient`, `tornado.queues.Queue`, `IOLoop.current().run_in_executor`, `asyncio.gather`; `@tornado.web.stream_request_body` for uploads.
**Templates, config, tooling** — `tornado.template` (`self.render`, autoescaping), `xsrf_form_html()`, UI modules; `tornado.options.define`/`parse_command_line`; `Application` settings (`cookie_secret`, `xsrf_cookies`, `static_path`, `template_path`, `login_url`); `AsyncHTTPTestCase`, `AsyncTestCase`, `@gen_test`, `bind_unused_port` for tests; `tornado.gen` kept only for legacy code.

## Outline

App/routes/startup → RequestHandler lifecycle → validation/errors → config/shared state → persistence/blocking calls → auth/XSRF → WebSockets/concurrency → testing → cheat sheet → deliberately missing → pitfalls.

## Application, routes, and startup

```python
# app/main.py
define("port", default=8888, type=int, help="HTTP port")

async def main() -> None:
    options.parse_command_line()
    pool = await create_pool("postgresql://app:app@localhost/app")   # async driver (e.g. asyncpg)
    app = Application(
        [(r"/health", HealthHandler),
         (r"/users/(\d+)", UserHandler, {"pool": pool})],            # kwargs go to initialize()
        cookie_secret="change-me-from-env",                          # signs cookies; read from env
        xsrf_cookies=True,                                           # enforce CSRF token on unsafe methods
        debug=False,                                                 # never True in production
        # default_handler_class=Json404Handler,                      # JSON 404s instead of Tornado's default page
    )
    HTTPServer(app).listen(options.port)
    logging.info("listening on :%d", options.port)
    await asyncio.Event().wait()                                     # run until cancelled/shutdown signal

if __name__ == "__main__":
    asyncio.run(main())

# app/handlers.py — base handler with a JSON error envelope
class HealthHandler(RequestHandler):
    def get(self) -> None:
        self.write({"status": "ok"})             # dict -> JSON; str -> text/html

class BaseHandler(RequestHandler):
    def write_error(self, status_code: int, **kwargs) -> None:
        self.set_header("Content-Type", "application/json")
        self.finish(json.dumps({"error": self._reason, "status": status_code}))
```

## RequestHandler lifecycle and validation

```python
class UserCreate(BaseModel):                     # Tornado has no schema validation; Pydantic/marshmallow is manual
    email: str = Field(pattern=r"^[^@\s]+@[^@\s]+\.[^@\s]+$")
    name: str = Field(min_length=1, max_length=80)

class UserHandler(BaseHandler):
    def initialize(self, pool) -> None:          # called per request, before prepare(); args from the route dict
        self.pool = pool

    async def prepare(self) -> None:             # may be a coroutine; runs before the verb method
        self.set_header("Cache-Control", "no-store")
        if self.request.method == "POST" and "application/json" not in self.request.headers.get("Content-Type", ""):
            raise HTTPError(415, "Expected application/json")

    def get(self, user_id: str) -> None:         # regex groups arrive as strings; convert explicitly
        self.write({"user_id": int(user_id)})

    async def post(self, user_id: str) -> None:
        try:
            payload = UserCreate.model_validate(self.get_json_body())   # raises ValueError/ValidationError
        except (ValueError, ValidationError) as exc:
            self.set_status(422)
            self.write({"error": "validation_error", "detail": str(exc)})
            return                             # return after writing; finish() runs automatically
        row = await self.pool.fetchrow(
            "INSERT INTO users (email, name) VALUES ($1, $2) RETURNING id", payload.email, payload.name)
        self.set_status(201)
        self.set_header("Location", f"/users/{row['id']}")
        self.write({"id": row["id"], "email": payload.email, "name": payload.name})

class DetailHandler(BaseHandler):
    async def get(self, user_id: str) -> None:
        row = await self.application.settings["pool"].fetchrow(
            "SELECT id, email FROM users WHERE id = $1", int(user_id))
        if row is None:
            raise HTTPError(404, "User not found")   # -> write_error() -> JSON envelope
        self.write(dict(row))
```

## Validation and error handling

```python
# Raise HTTPError(status, log_message) anywhere; send_error()/write_error() build the response.
# get_json_body() raises a plain ValueError on malformed JSON; catch it and map to 400/422 like above.
# Unmatched routes and methods produce Tornado's default ErrorHandler (404/405) unless overridden:
class Json404Handler(ErrorHandler):
    def prepare(self) -> None:
        raise HTTPError(404, "Not found")

# Application(..., default_handler_class=Json404Handler)
# Error handlers should never echo stack traces when debug=False.
```

## Configuration and shared state (no DI container)

```python
class ApiHandler(BaseHandler):
    def initialize(self, users_repo) -> None:
        self.users_repo = users_repo                        # injected per route via the handlers list

    @property
    def jwt_secret(self) -> str:
        return self.application.settings["jwt_secret"]      # read from Application settings

# There is no DI container. main() does: options.parse_command_line() -> build pool/repos ->
# Application(..., jwt_secret=options.jwt_secret) -> pass repos via route kwargs.
# Tests construct a fresh Application with fake repos and override settings instead of patching globals.
```

## Persistence and blocking calls

```python
# Use async drivers on the event loop (asyncpg, Motor, redis.asyncio, httpx.AsyncClient).
# Sync ORM/driver code must leave the loop — run it in a thread pool, never directly in a handler:
engine = create_engine("postgresql+psycopg://app:app@localhost/app")   # sync engine, used only in threads

def blocking_lookup(user_id: int) -> dict | None:
    with engine.connect() as conn:
        row = conn.execute(text("SELECT id, email FROM users WHERE id = :id"), {"id": user_id}).mappings().first()
    return dict(row) if row else None

class LegacyHandler(BaseHandler):
    async def get(self, user_id: str) -> None:
        row = await IOLoop.current().run_in_executor(None, blocking_lookup, int(user_id))
        if row is None:
            raise HTTPError(404, "User not found")
        self.write(row)

# Alternative: asyncio.to_thread(blocking_lookup, int(user_id)) on Python 3.9+.
# Transactions: keep one connection/transaction per request in prepare/on_finish and roll back on error.
```

## Auth, cookies, and XSRF

```python
class LoginHandler(BaseHandler):
    def get(self) -> None:
        self.render("login.html")                    # includes {% module xsrf_form_html() %} with xsrf_cookies=True
    def post(self) -> None:
        self.set_secure_cookie("session", self.get_body_argument("email"))   # HMAC-signed with cookie_secret
        self.redirect("/dashboard")

class DashboardHandler(BaseHandler):
    @authenticated
    def get(self) -> None:                           # @authenticated uses get_current_user
        self.write({"user": self.current_user})
    def get_current_user(self) -> str | None:
        raw = self.get_secure_cookie("session")      # bytes | None
        return raw.decode() if raw else None

# API alternative: read a Bearer token in prepare(), verify the JWT, raise HTTPError(401) on failure.
# set_secure_cookie values are signed, not encrypted — store only identifiers, never secrets.
```

## WebSockets and concurrency

```python
class ChatHandler(WebSocketHandler):
    def check_origin(self, origin: str) -> bool:      # CSRF protection for cross-site WebSocket hijacking
        return origin in {"https://chat.example.com"}
    def open(self, room: str) -> None:
        self.room = room
        self.write_message({"type": "joined", "room": room})   # dict -> JSON frame
    def on_message(self, message: str) -> None:
        self.write_message({"type": "echo", "room": self.room, "message": message})
    def on_close(self) -> None:
        pass

# Concurrency: concurrent awaits with asyncio.gather; fan out to tornado.queues.Queue producer/consumer coroutines.
async def fan_out(client, urls: list[str]):
    return await asyncio.gather(*(client.fetch(url) for url in urls))   # cancels siblings on first exception

# Application([(r"/ws/(\w+)", ChatHandler)], websocket_ping_interval=20)
```

## Testing

```python
# tests/test_handlers.py
class UserApiTest(AsyncHTTPTestCase):
    def get_app(self):
        return make_app(pool=FakePool())             # factory builds a fresh Application with fakes

    def test_health(self):
        response = self.fetch("/health")             # runs the IOLoop and returns the HTTP response
        assert response.code == 200 and json.loads(response.body) == {"status": "ok"}

    def test_validation_error_is_json(self):
        response = self.fetch("/users/1", method="POST", headers={"Content-Type": "application/json"},
                              body=json.dumps({"email": "not-an-email", "name": "Ada"}))
        assert response.code == 422 and json.loads(response.body)["error"] == "Invalid request body"

    def test_missing_user_404(self):
        response = self.fetch("/users/999")
        assert response.code == 404 and json.loads(response.body)["status"] == 404
```

## Unique-syntax / API cheat sheet

| Feature | Syntax | Note |
|---|---|---|
| Route table | `Application([(r"/users/(\d+)", UserHandler, {"pool": pool})])` | regex groups become handler args (strings) |
| Handler verb | `def get(self, user_id)` / `async def post(self)` | each verb is a method; `prepare` runs first |
| Shared handler args | `def initialize(self, pool)` | per-request injection from the route dict |
| Read input | `self.get_argument("q")`, `self.get_query_argument`, `self.get_json_body()` | body args vs query args are separate; missing raises 400 |
| Write output | `self.write(dict_or_str)`, `self.finish(...)`, `self.render("t.html", ...)` | dict → JSON; response ends when the method returns |
| Status/headers | `self.set_status(201)`, `self.set_header("Location", ...)`, `self.redirect(url)` | `send_error(code, msg)` builds an error response |
| Error override | `def write_error(self, status_code, **kwargs)` | JSON error envelope lives here |
| Async I/O | `await pool.fetchrow(...)`, `await AsyncHTTPClient().fetch(url)` | never call blocking drivers directly |
| Offload sync work | `await IOLoop.current().run_in_executor(None, fn, *args)` | or `asyncio.to_thread` |
| WebSocket | `class Chat(WebSocketHandler): open / on_message / on_close` | override `check_origin` for browser clients |
| Cookies/auth | `set_secure_cookie`, `get_secure_cookie`, `@authenticated`, `get_current_user` | needs `cookie_secret`; signed, not encrypted |
| XSRF | `xsrf_cookies=True` + `{% module xsrf_form_html() %}` / `X-Xsrftoken` header | enforced on POST/PUT/PATCH/DELETE |
| Settings | `self.application.settings["key"]` / `self.settings` | `cookie_secret`, `static_path`, `template_path`, `login_url` |
| Tests | `AsyncHTTPTestCase.get_app`, `self.fetch(path, method=..., body=...)` | `response.code`, `response.body` |

## Deliberately missing

- No ORM, migrations, repository layer, or database pool management — bring asyncpg/Motor/SQLAlchemy and build the pool in `main()`.
- No request validation or serialization layer — Pydantic/marshmallow in `prepare()` or the verb method is manual glue.
- No dependency-injection container — `initialize` kwargs, `Application.settings`, and module singletons.
- No ASGI interface — a Tornado `Application` cannot be mounted under uvicorn/Starlette/FastAPI; integrate at the HTTP level or wrap WSGI apps with `tornado.wsgi.WSGIContainer`.
- No built-in API docs/OpenAPI, admin, user model, or session store beyond signed cookies; no background job queue.
- No built-in multi-process worker manager — use a process manager/container orchestrator or `SO_REUSEPORT` sockets.
- No automatic per-request cleanup hook like Django's `teardown_request`; use `on_finish`/`try-finally` explicitly.

## Pitfalls worth internalizing

- **One blocked thread stalls the whole worker.** Sync DB drivers, `requests`, `time.sleep`, or heavy JSON/CPU work in a handler blocks every connection on that process; offload with `run_in_executor`/`to_thread` or use async drivers.
- **`initialize` runs per request, not once per app.** Building an engine or loading config there repeats work on every call; create shared objects in `main()` and pass them in.
- **Regex groups are strings.** `/users/(\d+)` matches digits but still hands you `"42"`; convert and validate explicitly.
- **Exceptions after writing.** Exceptions in `prepare()`/`initialize()` route through `send_error`; errors after headers/body are written lead to a 500 and a truncated response — validate and authorise before writing.
- **XSRF and JSON APIs.** With `xsrf_cookies=True`, cookie-authenticated POSTs need the `X-Xsrftoken` header; token/Bearer APIs that do not use cookies still face the setting's checks unless exempted deliberately.
- **WebSocket origin checks are on you.** Override `check_origin`; otherwise any web page can open a socket with the user's cookies.
- **`get_json_body()` raises plain `ValueError`.** Catch it and return 400/415/422 yourself, or clients see Tornado's HTML error page.
- **Shutdown and cancellation.** `CancelledError`/client disconnect propagates through awaits; clean up in `on_finish` and do not swallow `asyncio.CancelledError`.
- **Multi-process state is not shared.** WebSockets, in-memory queues, and caches live in one process; use Redis pub/sub for fan-out across processes.
- **Legacy `@gen.coroutine`/`tornado.gen`.** Old examples use `yield` and `gen.multi`; new code should stay in `async`/`await` and `asyncio` primitives.
