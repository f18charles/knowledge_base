---
title: Pyramid Syntax
type: framework
status: draft
confidence: medium
sources:
  - https://docs.pylonsproject.org/projects/pyramid/en/latest/
  - https://docs.pylonsproject.org/projects/pyramid/en/latest/narr/
  - https://docs.pylonsproject.org/projects/pyramid/en/latest/api/
tags: [frameworks, python, pyramid, syntax]
created: 2026-12-23
updated: 2026-12-23
---

# Pyramid syntax

Pyramid is a general-purpose WSGI framework from the Pylons Project built around **explicit configuration**: a `Configurator` collects routes, views, renderers, request methods, security policies, tweens, and subscribers, then produces a WSGI application. It supports both URL dispatch (route patterns) and traversal (walking a resource tree), view predicates (method, accept header, custom), pluggable renderers (JSON, strings, Jinja2), and pluggable authentication/authorization policies. It is sync and WSGI-only; Pyramid 2.x assumes Python 3 and modern security APIs (`request.identity`, `config.add_exception_view`). The syntax is decorator-heavy for views (`@view_config`) and configuration-heavy for everything else.

## Brief history

- **2010–2011** — Chris McDonough creates Pyramid under the Pylons Project, blending Pylons' WSGI/URL-dispatch heritage with BFG/Repoze's traversal and declarative configuration; 1.0 ships in early 2011.
- **2012–2016** — 1.3–1.7 add `pyramid_jinja2`, `pyramid_tm`, `pyramid_retry`, tweens, view derivers, and scaffolds; it becomes the framework behind CMS products such as Kotti and Substance D.
- **2017–2019** — 1.8–1.10 focus on Python 3, security policies, `request.identity`, and cleanup of legacy APIs.
- **2021** — Pyramid 2.0 drops Python 2, removes long-deprecated APIs, standardises `request.identity`, and adds `config.add_exception_view`, `set_authentication_policy`, `set_authorization_policy`, and `request.remember`/`request.forget`.
- **2022–today** — 2.0.x maintenance releases only; the API is stable and the community small. New projects choose it deliberately for configurability, traversal, or existing-product continuity.

## Feature overview

**Configuration and routing** — `Configurator` with imperative `add_route`/`add_view`/`include` or declarative `@view_config`/`@subscriber` discovered by `config.scan()`; URL dispatch patterns (`/api/items/{id}`) with `request.matchdict` and `request.route_url`; traversal via a root factory and resources implementing `__getitem__`, `__parent__`, `__name__` (hybrid routes use `/*traverse`).
**Views and responses** — view callables `(context, request) -> dict | Response`; renderers (`json`, `string`, `pyramid_jinja2`) serialize dicts; view predicates `route_name`, `request_method`, `accept`, `header`, `xhr`, custom; `pyramid.httpexceptions` and `@exception_view_config`.
**Lifecycle, security, and tooling** — `add_request_method` (services on `request`), tweens (middleware), subscribers (`NewRequest`, `BeforeRender`, `NewResponse`), request/response/finished callbacks; `pyramid_tm` transaction manager, `pyramid_retry`; security policies, ACLs (`Allow`, `Deny`, `Everyone`), `request.identity`, `has_permission`; INI settings via PasteDeploy (`pserve`/`pshell`); `pyramid_jinja2` or Chameleon for templates.

## Outline

Factory/config/settings → routes/views/renderers → validation/errors → persistence/transactions → services/tweens/events → traversal/security → async notes → testing → cheat sheet → deliberately missing → pitfalls.

## Application factory, configurator, and settings

```python
# myapp/__init__.py
def main(global_config, **settings) -> object:                  # PasteDeploy app factory
    config = Configurator(
        settings=settings,                                       # available as request.registry.settings
        root_factory=Root,
        session_factory=SignedCookieSessionFactory(settings["session.secret"]),
    )
    config.set_authentication_policy(TokenAuthenticationPolicy(settings["jwt.secret"]))
    config.set_authorization_policy(ACLAuthorizationPolicy())    # from pyramid.authorization (2.x location)
    config.add_request_method(get_payments_client, "payments", reify=True)   # request.payments
    config.include("pyramid_tm")                                 # one transaction per request
    config.add_route("health", "/health")
    config.add_route("items", "/api/v1/items")
    config.add_route("item", "/api/v1/items/{id}")
    config.scan("myapp")                                         # imports views/subscribers with @view_config/@subscriber
    return config.make_wsgi_app()
```

```ini
# development.ini — PasteDeploy configuration; pserve development.ini --reload; pshell development.ini
[app:main]
use = egg:myapp
session.secret = dev-only-secret
jwt.secret = dev-only-secret
sqlalchemy.url = postgresql+psycopg://app:app@localhost/app
[server:main]
use = wsgiref
port = 6543
```

## Routes, views, and renderers

```python
# myapp/views/api.py
class ItemCreate(BaseModel):                             # no built-in validation: Pydantic/marshmallow are manual
    name: str = Field(min_length=1, max_length=100)
    price: float = Field(gt=0)

# A view taking two arguments is called as view(context, request); a one-argument view gets (request,).
@view_config(route_name="items", request_method="GET", renderer="json")
def list_items(context, request):
    rows = request.db.execute(select(Item).order_by(Item.id).limit(50)).scalars().all()
    return [{"id": r.id, "name": r.name, "price": float(r.price)} for r in rows]

@view_config(route_name="items", request_method="POST", renderer="json")
def create_item(context, request):
    try:
        payload = ItemCreate.model_validate(request.json_body)   # json_body raises ValueError on bad JSON
    except (ValueError, ValidationError) as exc:
        raise HTTPBadRequest(detail=str(exc))                    # handled by the exception view below
    item = Item(name=payload.name, price=payload.price)
    request.db.add(item)
    request.db.flush()                                           # assigns item.id; pyramid_tm commits at request end
    request.response.status_code = 201
    request.response.headers["Location"] = request.route_url("item", id=item.id)
    return {"id": item.id, "name": item.name, "price": float(item.price)}

@view_config(route_name="item", request_method="GET", renderer="json")
def get_item(context, request):
    item = request.db.get(Item, int(request.matchdict["id"]))
    if item is None:
        raise HTTPNotFound()
    return {"id": item.id, "name": item.name, "price": float(item.price)}
```

## Validation and error handling

```python
# Exception views: render HTTPException subclasses and unexpected errors as JSON
@exception_view_config(context=HTTPException, renderer="json")
def http_exception_view(context: HTTPException, request):
    request.response.status_code = context.status_code          # keep the HTTP status from the exception
    return {"error": context.__class__.__name__.removesuffix("Exception").lower() or "http_error",
            "message": context.detail or context.explanation}   # e.g. 404 -> {"error": "httpnotfound", ...}

@exception_view_config(context=Exception, renderer="json")
def unhandled_exception_view(context: Exception, request):
    logger.exception("unhandled error", exc_info=context)
    request.response.status_code = 500
    return {"error": "internal_error", "message": "An unexpected error occurred"}   # never leak tracebacks
```

## Persistence and transactions

```python
# myapp/models.py — SQLAlchemy 2.0 ORM; Pyramid itself ships no ORM
class Base(DeclarativeBase):
    pass

class Item(Base):
    __tablename__ = "items"
    id: Mapped[int] = mapped_column(primary_key=True)
    name: Mapped[str] = mapped_column(String(100))
    price: Mapped[float] = mapped_column(Numeric(10, 2))
    created_at: Mapped[datetime] = mapped_column(server_default=func.now())

# myapp/db.py — a session-per-request request method
Session = sessionmaker()

def get_db_session(request):
    settings = request.registry.settings
    if "engine" not in settings:                             # build once per app; tests supply their own URL
        settings["engine"] = create_engine(settings["sqlalchemy.url"], pool_pre_ping=True)
    return Session(bind=settings["engine"])

# main(): config.add_request_method(get_db_session, "db", reify=True)  -> request.db
# pyramid_tm + zope.sqlalchemy join the session to the request transaction (commit on success, abort on error).
# Without pyramid_tm: commit in the view on success, roll back in an exception view or finished callback.
```

## Services, tweens, and events

```python
# Request methods are Pyramid's service locator: add_request_method(fn, "name", reify=True) -> request.name
def get_payments_client(request):
    return PaymentsClient(request.registry.settings["payments.api_key"])
# config.add_request_method(get_payments_client, "payments", reify=True)

# Tweens are Pyramid's middleware: a factory (handler, registry) -> tween(request) -> response
def timing_tween_factory(handler, registry):
    def timing_tween(request):
        started = time.perf_counter()
        response = handler(request)                           # exceptions propagate to exception views
        response.headers["X-Process-Time-ms"] = f"{(time.perf_counter() - started) * 1000:.1f}"
        return response
    return timing_tween
# config.add_tween("myapp.tweens.timing_tween_factory")  # order with over=/under= relative to MAIN/EXCVIEW

# Events: subscribers run in-process at lifecycle points
@subscriber(NewRequest)
def attach_request_id(event):
    incoming = event.request.headers.get("X-Request-Id")
    event.request.response.headers["X-Request-Id"] = incoming or "generated"
# config.add_subscriber(fn, NewRequest) is the imperative equivalent of @subscriber.
# request.add_response_callback(fn) / request.add_finished_callback(fn) handle per-request cleanup.
```

## Traversal and security

```python
# Traversal: the URL is a path through a resource tree; the found resource is the view's `context`
class Folder(dict):
    def __init__(self, name: str, parent=None):
        super().__init__()
        self.__name__, self.__parent__ = name, parent

class Root(Folder):
    def __init__(self, request):
        super().__init__("root")
        self["reports"] = Folder("reports", self)             # build per request if the tree is mutable

config.add_route("traverse", "/*traverse")                   # hybrid: traverse the star segment from root_factory

@view_config(route_name="traverse", context=Folder, name="", renderer="json")
def folder_view(context, request):
    return {"folder": context.__name__, "children": sorted(context)}

# Security: authentication maps credentials -> request.identity; authorization checks ACLs/permissions.
# Views enforce with @view_config(permission="view") or has_permission("view", context, request);
# failure raises HTTPForbidden (403) or HTTPUnauthorized (401), handled by exception views like any error.
class ReportsFolder(Folder):
    __acl__ = [(Allow, Authenticated, "view"), (Deny, Everyone, "edit")]   # Deny Everyone takes precedence
```

## Async and concurrency notes

```python
# Pyramid is WSGI and sync: view callables must return a value, not a coroutine. There is no async view support.
# For I/O-bound work use a WSGI server with threads/gevent workers and keep per-request DB sessions short:
#   gunicorn -w 4 -k gthread --threads 8 ...     (sync views block their worker thread until done)
# Blocking calls are expected; size worker threads to the connection pool. For WebSockets/SSE or async-native
# services, Pyramid is the wrong tool — use Starlette/FastAPI or run a separate real-time service.
# Request/response callbacks and pyramid_tm clean up on exceptions; do not spawn unmanaged threads per request.
```

## Testing

```python
# tests/test_api.py
def test_health_unit():
    config = testing.setUp()                                 # thread-local registry; always pair with tearDown
    try:
        assert health(None, testing.DummyRequest()) == {"status": "ok"}   # context first, request second
    finally:
        testing.tearDown()

def test_create_item_functional(tmp_path):
    app = main({}, **{"session.secret": "test", "jwt.secret": "test",
                      "sqlalchemy.url": f"sqlite:///{tmp_path / 'test.db'}"})
    client = TestApp(app)                                    # WebTest client runs the real WSGI stack in-process
    created = client.post_json("/api/v1/items", {"name": "Pen", "price": 1.5}, status=201)
    assert created.json["name"] == "Pen"
    missing = client.get("/api/v1/items/999", status=404)
    assert missing.json["error"] == "httpnotfound"
    bad = client.post_json("/api/v1/items", {"name": "", "price": -1}, status=400)
    assert bad.json["error"] == "httpbadrequest"
```

## Unique-syntax / API cheat sheet

| Feature | Syntax | Note |
|---|---|---|
| App factory | `def main(global_config, **settings): return config.make_wsgi_app()` | PasteDeploy entry point (`pserve`, gunicorn via `paste.deploy`) |
| Configurator | `Configurator(settings=..., root_factory=..., session_factory=...)` | `config.registry.settings` |
| Route | `config.add_route("item", "/api/v1/items/{id}")` | `request.matchdict["id"]` is a string; star segments `*traverse` |
| View | `@view_config(route_name="item", request_method="GET", renderer="json")` | predicate kwargs select when the view matches |
| Scan | `config.scan("myapp")` | imports modules so decorators register |
| Renderer | `renderer="json"` / `renderer="myapp:templates/home.jinja2"` | dict -> JSON with the built-in JSON renderer |
| Response | `request.response.status_code = 201`, `request.response.headers[...]` | or return a `Response`/`HTTPException` |
| URL building | `request.route_url("item", id=1)` | `route_name` + matchdict values |
| Error | `raise HTTPNotFound()` / `HTTPBadRequest(detail=...)` | `@exception_view_config(context=HTTPException, renderer="json")` |
| Request method | `config.add_request_method(fn, "db", reify=True)` | `request.db`; `reify=True` caches per request |
| Tween | `config.add_tween("myapp.tweens.timing_tween_factory")` | factory `(handler, registry) -> tween(request)` |
| Event | `@subscriber(NewRequest)` / `config.add_subscriber(fn, NewRequest)` | in-process lifecycle events |
| Security | `policy.identity(request)`, `@view_config(permission="view")`, `__acl__` | 2.x uses `request.identity`; `has_permission(...)` |
| Unit test | `testing.setUp()` / `testing.DummyRequest()` / `testing.tearDown()` | fake registry/request |
| Functional test | `TestApp(main({}, **settings))` | WebTest client, real WSGI stack |

## Deliberately missing

- No ORM, migrations, or database layer — SQLAlchemy + Alembic (or anything else) is added by the project; `pyramid_tm`/`zope.sqlalchemy` integrate transactions.
- No request-body validation or serialization — Colander/Deform are legacy Pylons-era tools; Pydantic/marshmallow are manual glue in views.
- No built-in authentication UI, user model, password hashing, or admin — policies and ACL integration only.
- No built-in OpenAPI schema or docs — add `pyramid_openapi3` or hand-maintain specs.
- No async views, ASGI interface, WebSockets, or SSE — WSGI-only; use a separate ASGI service for real-time needs.
- No built-in template engine (Jinja2 via `pyramid_jinja2`, Chameleon as an alternative); no background task queue; INI settings via PasteDeploy instead of env-first config.

## Pitfalls worth internalizing

- **`config.scan()` must see your view modules.** Decorators only register when their module is imported during the scan; a module not covered by `scan(package)` silently results in 404s.
- **Settings live in INI files.** `request.registry.settings` is a dict of strings; convert types explicitly and keep secrets out of committed INI files (use env expansion or secret stores).
- **`testing.setUp()`/`tearDown()` are global thread-local state.** Forgetting `tearDown` leaks registries between tests; prefer WebTest against `main(settings)` for functional tests.
- **Traversal vs URL dispatch confusion.** Route patterns use `{name}` while traversal uses resource objects and view names; mixing them (hybrid `*traverse`) makes lookup order hard to reason about without a clear convention.
- **ACL checks are deny-by-default only if you deny.** `__acl__` and `permission=` must cover every view; there is no automatic login-required middleware, and views without a `permission` predicate are public.
- **Exception views must set the status explicitly.** Returning a dict with `renderer="json"` defaults to 200; copy `context.status_code` onto `request.response`.
- **No async escape hatch.** A coroutine returned from a view is serialized/ignored rather than awaited; use threads/gevent workers or a separate async service.
- **SQLAlchemy session scope.** `reify=True` request methods cache one session per request; don't stash it on the registry or reuse it across requests/threads, and rely on `pyramid_tm` or explicit commit/rollback.
- **Tween ordering.** Tweens wrap each other and exception views sit inside the `EXCVIEW` tween; a timing/transaction tween in the wrong position misses errors or runs after the response is set.
- **Legacy 1.x APIs in old code.** `request.authenticated_userid` and older security helpers are deprecated in 2.x; older tutorials may not match 2.0 policies and exception-view APIs.
- **Small ecosystem means fewer guardrails.** No generated clients, admin, or modern starter conventions; document your project's structure early.
