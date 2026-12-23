---
title: Starlette Syntax
type: framework
status: draft
confidence: medium
sources:
  - https://www.starlette.io/
  - https://www.starlette.io/routing/
  - https://www.starlette.io/middleware/
tags: [frameworks, python, starlette, syntax]
created: 2026-12-23
updated: 2026-12-23
---

# Starlette syntax

Starlette is a lightweight ASGI framework and toolkit: routing, requests and responses, WebSockets, middleware, background tasks, lifespan events, static files, templating, and a test client — and deliberately nothing above that. There is no ORM, validation, dependency-injection container, or OpenAPI generation; that is the layer FastAPI adds on top. The syntax is plain ASGI wrapped in ergonomic classes: an app is a callable receiving `(scope, receive, send)`; endpoints are `async def` functions or `HTTPEndpoint` classes receiving a `Request` and returning a `Response`; cross-cutting concerns are ASGI middleware classes.

## Brief history

- **2018** — Tom Christie (Encode) builds Starlette as the ASGI foundation for the next API Star; early releases cover routing, requests, responses, and WebSockets over ASGI 3.
- **2019–2020** — 0.12–0.14 add `TestClient`, lifespan/startup events, `BaseHTTPMiddleware`, and static files; FastAPI launches on top of Starlette.
- **2021–2022** — 0.17–0.20 improve `Jinja2Templates`, exception middleware, and move `TestClient` onto httpx.
- **2023** — 0.26 deprecates `on_startup`/`on_shutdown` in favour of the `lifespan` context manager (the hooks were removed in later releases).
- **2024–today** — the 0.3x/0.4x line drops older Python versions and tightens ASGI/httpx compatibility; Starlette is still pre-1.0, so pin versions.

## Feature overview

**ASGI application and routing** — `Starlette(routes=[...], middleware=[...], exception_handlers={...}, lifespan=...)`; `Route` for function/class endpoints, `Mount` for sub-apps and `StaticFiles`, `WebSocketRoute`/`WebSocketEndpoint`; path converters `{item_id}`, `{item_id:int}`, `{item_id:uuid}`, `{path:path}`.
**Requests, responses, tasks** — `Request` (`path_params`, `query_params`, `headers`, `json()`, `form()`, `body()`, `stream()`, `state`, `url_for`); `JSONResponse`, `PlainTextResponse`, `HTMLResponse`, `RedirectResponse`, `StreamingResponse`, `FileResponse`; `BackgroundTask`/`BackgroundTasks`.
**Cross-cutting concerns and tooling** — ASGI middleware classes (`__init__(app)` + `async __call__(scope, receive, send)`) or `BaseHTTPMiddleware` subclasses; built-in CORS, trusted hosts, GZip, sessions, HTTPS redirect; `HTTPException` + `exception_handlers`; `AuthenticationMiddleware` with pluggable backends; `lifespan` resources on `app.state`; `TestClient` (httpx), `run_in_threadpool`, `Jinja2Templates`, `StaticFiles`.

## Outline

App/routes/mounts → endpoints → request/validation/errors → lifespan/state → middleware/auth → WebSockets → streaming/background → testing → cheat sheet → deliberately missing → pitfalls.

## Application, routes, and endpoints

```python
# app/main.py
@asynccontextmanager
async def lifespan(app: Starlette):                      # startup above yield, shutdown below
    app.state.pool = await create_pool("postgresql://app:app@localhost/app")
    yield
    await app.state.pool.close()

routes = [
    Route("/health", endpoints.health, methods=["GET"]),
    Route("/items", endpoints.items, methods=["GET", "POST"]),
    Route("/items/{item_id:int}", endpoints.item_detail, methods=["GET"]),  # converter in braces
    Mount("/static", app=StaticFiles(directory="static"), name="static"),   # sub-ASGI app at a prefix
]

app = Starlette(
    routes=routes,
    lifespan=lifespan,                                   # also exception_handlers={HTTPException: handler, 404: handler}
    middleware=[Middleware(CORSMiddleware, allow_origins=["https://shop.example.com"], allow_methods=["*"])],
)                                                        # first middleware listed is the outermost user middleware
# Serve: uvicorn app.main:app --host 0.0.0.0 --port 8000 --workers 4

# app/endpoints.py
async def health(request: Request) -> JSONResponse:
    return JSONResponse({"status": "ok"})

class ItemEndpoint(HTTPEndpoint):                        # one method per verb; Route derives allowed methods
    async def get(self, request: Request) -> JSONResponse:
        return JSONResponse({"item_id": request.path_params["item_id"]})
    async def delete(self, request: Request) -> PlainTextResponse:
        return PlainTextResponse("", status_code=204)

# Route("/items/{item_id:int}", ItemEndpoint) -> GET and DELETE are routed, others get 405.
# A raw ASGI app (scope, receive, send) is attached with Mount, not Route:
async def raw_asgi_app(scope, receive, send) -> None:
    await PlainTextResponse("raw ASGI")(scope, receive, send)
raw_mount = Mount("/raw", app=raw_asgi_app)              # any ASGI callable can be a Mount target
```

## Request handling, validation, and errors

```python
class ItemCreate(BaseModel):                             # validation is not built in: pick Pydantic yourself
    name: str = Field(min_length=1, max_length=100)
    price: float = Field(gt=0)

async def create_item(request: Request) -> JSONResponse:
    try:
        payload = ItemCreate.model_validate(await request.json())   # body parse raises JSONDecodeError
    except (json.JSONDecodeError, ValidationError) as exc:
        return JSONResponse({"error": "validation_error", "detail": str(exc)}, status_code=422)
    item = await save_item(request.app.state.pool, payload)
    return JSONResponse(item, status_code=201,
                        headers={"Location": request.url_for("item_detail", item_id=item["id"])})

async def item_detail(request: Request) -> JSONResponse:
    item = await find_item(request.app.state.pool, request.path_params["item_id"])
    if item is None:
        raise HTTPException(status_code=404, detail="Item not found")   # handled below
    return JSONResponse(item)

async def http_exception_handler(request: Request, exc: HTTPException) -> JSONResponse:
    return JSONResponse({"error": exc.detail}, status_code=exc.status_code, headers=exc.headers)

async def not_found_handler(request: Request, exc: HTTPException) -> JSONResponse:
    return JSONResponse({"error": "not_found"}, status_code=404)

# exception_handlers={HTTPException: http_exception_handler, 404: not_found_handler}
# Integer keys handle status codes raised by the router; class keys handle the exception type.
```

## Lifespan, state, and shared resources

```python
# app.state holds process-wide resources created in lifespan; request.state is per-request scratch space.
async def list_items(request: Request) -> JSONResponse:
    pool = request.app.state.pool                        # set in lifespan; same object for every request
    rows = await pool.fetch("SELECT id, name, price FROM items ORDER BY id LIMIT 50")
    return JSONResponse([dict(r) for r in rows])

# Per-request values are attached by middleware/endpoints and read downstream: request.state.request_id = ...
# There is no DI container: dependencies are explicit arguments, app.state resources, and helper functions
# that take Request (or the pool) and return what the endpoint needs. Create pools/clients once in lifespan.
```

## Middleware and authentication

```python
# Pure ASGI middleware — preferred: it sees scope/receive/send and does not buffer the body.
class TimingMiddleware:
    def __init__(self, app: ASGIApp) -> None:
        self.app = app
    async def __call__(self, scope: Scope, receive: Receive, send: Send) -> None:
        if scope["type"] != "http":                      # let lifespan/websocket scopes pass through untouched
            await self.app(scope, receive, send); return
        started = time.perf_counter()
        async def send_with_timing(message: Message) -> None:
            if message["type"] == "http.response.start":
                MutableHeaders(scope=message)["X-Process-Time-ms"] = f"{(time.perf_counter() - started) * 1000:.1f}"
            await send(message)
        await self.app(scope, receive, send_with_timing)

# BaseHTTPMiddleware is easier to read (dispatch(request, call_next) -> response) but wraps the response stream;
# prefer pure ASGI middleware for streaming-sensitive paths.

# Authentication: AuthenticationMiddleware + AuthenticationBackend populate request.user / request.auth
class TokenAuthBackend(AuthenticationBackend):
    async def authenticate(self, conn):
        token = conn.headers.get("authorization", "").removeprefix("Bearer ").strip()
        if not token:
            return None                                  # unauthenticated; @requires("authenticated") rejects
        user = await lookup_user(token)
        if user is None:
            raise AuthenticationError("invalid token")   # turned into a 400 by default
        return AuthCredentials(["authenticated"]), SimpleUser(user.email)

@requires("authenticated")
async def me(request):
    return JSONResponse({"email": request.user.display_name})

# Starlette(routes=[Route("/me", me)],
#           middleware=[Middleware(AuthenticationMiddleware, backend=TokenAuthBackend())])
```

## WebSockets

```python
class Echo(WebSocketEndpoint):
    encoding = "text"                                    # "text", "bytes", or "json" (auto encode/decode)
    async def on_connect(self, websocket: WebSocket) -> None:
        await websocket.accept()
        self.room = websocket.path_params.get("room", "lobby")
    async def on_receive(self, websocket: WebSocket, data) -> None:
        await websocket.send_text(f"echo: {data}")       # data is decoded per `encoding`
    async def on_disconnect(self, websocket: WebSocket, close_code: int) -> None:
        pass                                             # clean up subscriptions here

routes_ws = [WebSocketRoute("/ws/{room}", Echo)]
# WebSocketRoute also accepts a plain function endpoint that receives the WebSocket directly:
#   async def ws_endpoint(websocket: WebSocket): await websocket.accept(); ...
```

## Async, streaming, and background tasks

```python
async def sse(request):
    async def events():
        for i in range(10):
            yield f"data: {i}\n\n"
            await asyncio.sleep(1)                       # awaits without blocking the event loop
    return StreamingResponse(events(), media_type="text/event-stream")

async def report(request):
    # Blocking libraries (sync DB drivers, file IO, CPU-light helpers) must leave the event loop:
    data = await run_in_threadpool(build_report, request.query_params.get("range", "7d"))
    return JSONResponse(data, background=BackgroundTask(write_audit_log, request.user, "/report"))
    # BackgroundTask runs after the body is sent, in-process — not a durable job queue.
```

## Testing

```python
# tests/test_app.py
def test_health():
    with TestClient(app) as client:                      # context manager runs lifespan startup/shutdown
        response = client.get("/health")
    assert response.status_code == 200 and response.json() == {"status": "ok"}

def test_item_detail_404():
    with TestClient(app) as client:
        response = client.get("/items/999")
    assert response.status_code == 404 and response.json() == {"error": "not_found"}

async def test_health_async():                           # the app is an ASGI callable; httpx drives it in-process
    async with httpx.AsyncClient(transport=httpx.ASGITransport(app=app), base_url="http://test") as client:
        assert (await client.get("/health")).status_code == 200
```

## Unique-syntax / API cheat sheet

| Feature | Syntax | Note |
|---|---|---|
| Route | `Route("/items", endpoint, methods=["GET", "POST"])` | function, `HTTPEndpoint` subclass, or `Mount` for ASGI apps |
| Path param | `"/items/{item_id:int}"` | converters: `str` (default), `int`, `float`, `uuid`, `path` |
| Mount sub-app | `Mount("/static", app=StaticFiles(directory="static"))` | strips prefix; any ASGI app works |
| App | `Starlette(routes=[...], middleware=[...], lifespan=...)` | middleware list is outer-to-inner |
| Request | `request.path_params`, `request.query_params`, `await request.json()` | body parsing raises on bad JSON |
| Response | `JSONResponse(data, status_code=201, headers={...})` | or `PlainTextResponse`, `HTMLResponse`, `RedirectResponse` |
| Stream | `StreamingResponse(async_gen(), media_type="text/event-stream")` | backpressure via ASGI send |
| Error | `raise HTTPException(404, "Item not found")` | map with `exception_handlers={HTTPException: fn, 404: fn}` |
| Middleware | class with `__init__(self, app)` and `async __call__(self, scope, receive, send)` | or `BaseHTTPMiddleware.dispatch` |
| Auth | `AuthenticationMiddleware` + `AuthenticationBackend` + `@requires("authenticated")` | populates `request.user`/`request.auth` |
| WebSocket | `WebSocketRoute("/ws/{room}", Echo)` | `WebSocketEndpoint` or function endpoint |
| Lifespan | `@asynccontextmanager async def lifespan(app): yield` | resources on `app.state` |
| Threadpool | `await run_in_threadpool(fn, *args)` | for blocking libraries inside async endpoints |
| Test client | `with TestClient(app) as client:` | runs lifespan; uses httpx |
| URL building | `request.url_for("item_detail", item_id=1)` | route `name=` must be set |

## Deliberately missing

- No request validation, serialization, or schema generation — pair with Pydantic or hand-written checks; FastAPI adds this layer.
- No dependency-injection container — explicit arguments, `app.state`, and helper functions are the patterns.
- No ORM, migrations, pool manager, or sessions — use SQLAlchemy/asyncpg/`databases` and create pools in lifespan.
- No authentication flows, user model, sessions UI, or password hashing — only `AuthenticationMiddleware` and a pluggable backend; sessions need `SessionMiddleware`.
- No admin, OpenAPI docs, or template helpers beyond `Jinja2Templates`; no GraphQL/RPC.
- No background job queue — `BackgroundTask` is in-process; no built-in server or CLI (run with uvicorn/hypercorn/granian).

## Pitfalls worth internalizing

- **Blocking the event loop.** Sync DB drivers, `requests`, `time.sleep`, or heavy CPU in an `async def` stalls every request on that worker; use async drivers or `run_in_threadpool`/`anyio.to_thread`.
- **`BaseHTTPMiddleware` is not transparent.** It streams through an extra task and has known issues with context variables and cancelled streams; prefer pure ASGI middleware for timing, auth, or streaming-sensitive paths.
- **`lifespan` must be triggered.** `TestClient(app)` without `with` and servers that skip lifespan leave `app.state` resources unset.
- **Middleware ordering.** User middleware wraps in list order (first = outermost); exceptions raised in middleware can bypass exception handlers in surprising ways.
- **Unhandled decode errors are 500s.** `await request.json()`/`request.form()` raise on malformed input; catch and return 400/422 explicitly.
- **`HTTPException` vs `404` handler keys.** Integer status keys take precedence over class keys for router-generated errors; define both for one JSON envelope.
- **`request.state` is per request, `app.state` is per process.** Never store request data on the app or create clients per request.
- **Streaming + background tasks.** `BackgroundTask` runs after the body is sent and has no access to resources you already closed; workers can exit before long tasks finish.
- **Path converters are routing, not validation.** `/items/{item_id:int}` does not match `/items/abc` (404, not 422); non-path input is still your job.
- **Still pre-1.0.** Minor releases change middleware internals and supported Python/httpx versions; pin Starlette with FastAPI and test upgrades.
