---
title: Flask Syntax
type: framework
status: draft
confidence: medium
sources:
  - https://flask.palletsprojects.com/en/stable/
  - https://flask.palletsprojects.com/en/stable/patterns/
  - https://flask.palletsprojects.com/en/stable/api/
tags: [frameworks, python, flask, syntax]
created: 2026-12-23
updated: 2026-12-23
---

# Flask syntax

Flask is a WSGI microframework: a small core over Werkzeug (routing, WSGI, debugging) and Jinja2 (templates) that gives you routing, request/response handling, sessions, blueprints, and a CLI. Everything else — database access, validation, authentication, admin, API docs — comes from extensions or your own code. The syntax revolves around decorators on module functions, request-context proxies (`request`, `g`, `session`, `current_app`), blueprints for modular apps, and the application-factory pattern for configuration and testing. Flask 3.x is sync-first; `async def` views need the `flask[async]` extra and still run on a WSGI server.

## Brief history

- **2010** — Armin Ronacher creates Flask from an April Fools' joke project ("Denied") combining Werkzeug and Jinja2; 0.1 ships in April 2010.
- **2013–2017** — Blueprints and the application-factory pattern arrive (0.9), followed by the CLI groundwork and broad startup adoption.
- **2018–2019** — Flask 1.0 standardizes `flask run`/`FLASK_APP` and the Click-based CLI; Pallets maintains the project.
- **2020–2022** — 2.0 drops Python 2 and adds async views via `asgiref`; 2.1–2.3 add JSON provider and typing improvements.
- **2023–today** — 3.0 (Sept 2023) drops Python 3.7 and removes deprecated APIs (`before_first_request`, `ENV`, JSON encoder hooks); 3.1 (Nov 2024) is the current 3.x line, requiring Python 3.9+.

## Feature overview

**Core request/response** — `@app.route` and `@app.get/post/put/patch/delete`, typed converters (`<int:id>`, `<uuid:id>`, `<path:subpath>`); `request` proxy for args/form/JSON/headers/files; automatic return conversion (str, dict, tuple, `Response`); `render_template`, `jsonify`, `send_file`, `redirect`, `url_for`, `abort`.
**Modularity and config** — `Blueprint` with `url_prefix`, blueprint-level hooks and nesting; application factory `create_app()` + config mapping/objects; `MethodView` class-based views; request/app contexts backed by `contextvars`; `g` for per-request values.
**Lifecycle and ecosystem** — `before_request`/`after_request`/`teardown_*` hooks instead of middleware (WSGI middleware wraps `app.wsgi_app`); extensions: Flask-SQLAlchemy + Flask-Migrate (Alembic), Flask-Login, Flask-WTF, Flask-CORS, Flask-Limiter; `flask run`, `@app.cli.command()`, `app.test_client()`.

## Outline

Factory/config/blueprints → routing/MethodView → validation/errors → persistence → config/DI → hooks/middleware → async/streaming → testing → cheat sheet → deliberately missing → pitfalls.

## Application factory, config, and blueprints

```python
# app/__init__.py
class Base(DeclarativeBase):
    pass

db = SQLAlchemy(model_class=Base)                        # extension object, bound to the app in create_app
migrate = Migrate()

def create_app(config: dict | None = None) -> Flask:
    app = Flask(__name__)
    app.config.from_mapping(
        SECRET_KEY=os.environ["FLASK_SECRET_KEY"],       # required for sessions; keep out of source control
        SQLALCHEMY_DATABASE_URI=os.environ["DATABASE_URL"],
        SQLALCHEMY_ENGINE_OPTIONS={"pool_pre_ping": True},
        MAX_CONTENT_LENGTH=2 * 1024 * 1024,              # reject bodies > 2 MB with 413
    )
    if config:
        app.config.update(config)                        # tests pass {"TESTING": True, ...}
    db.init_app(app)
    migrate.init_app(app, db)
    from .users.routes import bp as users_bp
    app.register_blueprint(users_bp)                     # Blueprint("users", __name__, url_prefix="/api/v1/users")
    from .errors import register_error_handlers
    register_error_handlers(app)
    return app

# WSGI entry point: gunicorn -w 4 -b 0.0.0.0:8000 "app:create_app()"
```

```python
# app/users/routes.py
bp = Blueprint("users", __name__, url_prefix="/api/v1/users")

@bp.get("/<int:user_id>")                                # converters validate the segment before the view runs
def get_user(user_id: int):
    user = db.session.get(User, user_id)
    if user is None:
        abort(404)                                       # raises HTTPException -> 404 error handler
    return jsonify(id=user.id, email=user.email, name=user.name)

@bp.post("")
def create_user():
    payload = UserCreate.model_validate(request.get_json())      # Pydantic v2; ValidationError handled in errors.py
    if db.session.scalar(db.select(User).where(User.email == payload.email)):
        raise ApiError("email_taken", "Email already registered", 409)
    user = User(email=payload.email, name=payload.name)
    db.session.add(user)
    db.session.commit()
    return jsonify(id=user.id, email=user.email, name=user.name), 201
```

## Routing, views, and class-based views

```python
app = Flask(__name__)

@app.get("/")
def index():
    return render_template("index.html", title="Home")   # Jinja2 autoescapes HTML

@app.get("/items/<int:item_id>")
def item(item_id: int):
    return {"item_id": item_id}                          # dict -> JSON in Flask 2.x/3.x

@app.post("/legacy")
def legacy():
    return redirect(url_for("index"))                    # 302; url_for builds URLs by endpoint name

class ItemAPI(MethodView):                               # class-based view: one method per HTTP verb
    def get(self, item_id: int):
        return jsonify(item_id=item_id)
    def delete(self, item_id: int):
        return "", 204

app.add_url_rule("/api/items/<int:item_id>", view_func=ItemAPI.as_view("item_api"))
```

## Validation and error handling

```python
# app/users/schemas.py — Flask has no built-in body validation; Pydantic (or marshmallow) fills the gap
class UserCreate(BaseModel):
    model_config = ConfigDict(extra="forbid")
    email: str = Field(pattern=r"^[^@\s]+@[^@\s]+\.[^@\s]+$")
    name: str = Field(min_length=1, max_length=80)

# app/errors.py
class ApiError(Exception):
    def __init__(self, code: str, message: str, status: int = 400):
        super().__init__(message)
        self.code, self.message, self.status = code, message, status

def register_error_handlers(app: Flask) -> None:
    @app.errorhandler(ApiError)
    def handle_api_error(err: ApiError):
        return jsonify(error=err.code, message=err.message), err.status

    @app.errorhandler(ValidationError)
    def handle_validation_error(err: ValidationError):
        return jsonify(error="validation_error", details=json.loads(err.json(include_url=False))), 422

    @app.errorhandler(HTTPException)                     # 404, 405, 413 and other Werkzeug HTTP errors
    def handle_http_exception(err: HTTPException):
        return jsonify(error=err.name.lower().replace(" ", "_")), err.code

# request.get_json() raises BadRequest (400) for malformed JSON and UnsupportedMediaType (415) for a wrong
# Content-Type; both are HTTPException subclasses handled above.
```

## Persistence with Flask-SQLAlchemy

```python
# app/users/models.py — Flask-SQLAlchemy 3.x with SQLAlchemy 2.0 typed models
class User(db.Model):
    __tablename__ = "users"
    id: Mapped[int] = mapped_column(primary_key=True)
    email: Mapped[str] = mapped_column(String(255), unique=True, index=True)
    name: Mapped[str] = mapped_column(String(80))
    created_at: Mapped[datetime] = mapped_column(server_default=func.now())
    posts: Mapped[list["Post"]] = relationship(back_populates="author", cascade="all, delete-orphan")

# Queries use SQLAlchemy 2.0 style:
#   user = db.session.get(User, 1)
#   users = db.session.scalars(db.select(User).order_by(User.id)).all()
# Schema changes are Alembic migrations: flask db init / migrate -m "..." / upgrade
# Sessions are scoped to the app context; remove them in teardown_appcontext (see below).
```

## Configuration, app context, and DI-style wiring

```python
# There is no DI container: the app object and extensions are the registry.
def get_payments_client():
    client = getattr(g, "payments_client", None)         # per-request cache on the app-context globals
    if client is None:
        client = PaymentsClient(api_key=current_app.config["PAYMENTS_API_KEY"],
                                timeout=current_app.config.get("PAYMENTS_TIMEOUT", 2.0))
        g.payments_client = client
    return client

# Shared services live in app.extensions (set in create_app or an init_app method):
#   app.extensions["storage"] = S3Storage(app.config["BUCKET"]); storage = current_app.extensions["storage"]
# Tests build a fresh app from create_app({"TESTING": True, ...}) instead of patching a global.
```

## Hooks and WSGI middleware

```python
logger = logging.getLogger(__name__)

@app.before_request
def start_timer():
    g.started_at = time.perf_counter()

@app.after_request
def add_timing_header(response):                         # runs on the way out for every response
    elapsed = (time.perf_counter() - g.get("started_at", time.perf_counter())) * 1000
    response.headers["X-Process-Time-ms"] = f"{elapsed:.1f}"
    logger.info("%s %s -> %s", request.method, request.path, response.status_code)
    return response

@app.teardown_appcontext
def close_session(exception):                            # always runs when the app context pops
    db.session.remove()

# Flask has no middleware API; a real WSGI middleware wraps the WSGI callable:
app.wsgi_app = ProxyFix(app.wsgi_app, x_for=1, x_proto=1)  # trust one reverse proxy for client IP/scheme
```

## Async views, streaming, and concurrency

```python
# pip install "flask[async]": Flask wraps the coroutine with asgiref per request. On a sync WSGI worker
# the request still occupies the worker; async pays off only when awaiting async libraries or under an ASGI wrapper.
@app.get("/async-health")
async def async_health():
    await asyncio.sleep(0.01)
    return {"status": "ok"}

# Streaming / SSE: a generator response; stream_with_context keeps request context alive while iterating
@app.get("/events")
def events():
    def generate():
        for i in range(3):
            yield f"data: {i}\n\n"
            time.sleep(1)                                # blocks this worker thread — use a queue/async in production
    return Response(stream_with_context(generate()), mimetype="text/event-stream")
```

## Testing

```python
# tests/conftest.py
@pytest.fixture
def app(tmp_path):
    app = create_app({"TESTING": True, "SQLALCHEMY_DATABASE_URI": f"sqlite:///{tmp_path / 'test.db'}"})
    with app.app_context():                              # creates the DB inside an application context
        db.create_all()
        yield app
        db.session.remove()
        db.drop_all()

@pytest.fixture
def client(app):
    return app.test_client()                             # in-process test client, no socket needed

# tests/test_users.py
def test_create_user_rejects_bad_email(client):
    response = client.post("/api/v1/users", json={"email": "nope", "name": "Ada"})
    assert response.status_code == 422 and response.get_json()["error"] == "validation_error"

def test_missing_user_is_json_404(client):
    response = client.get("/api/v1/users/999")
    assert response.status_code == 404 and response.get_json()["error"] == "not_found"
```

## Unique-syntax / API cheat sheet

| Feature | Syntax | Note |
|---|---|---|
| Route decorator | `@bp.get("/<int:user_id>")` | converters: `int`, `float`, `uuid`, `path`, `string` |
| Return value | `return {"ok": True}`, `return body, 201` | dicts become JSON; tuples become `(body, status[, headers])` |
| Blueprint | `Blueprint("users", __name__, url_prefix="/api/v1/users")` | `app.register_blueprint(bp)` |
| App factory | `def create_app(config=None) -> Flask` | preferred over module-level `app` for tests/configs |
| Config | `current_app.config["KEY"]`, `app.config.from_mapping(...)` | env vars via `os.environ` or `from_object` |
| Request data | `request.args`, `request.get_json()`, `request.files`, `request.headers` | proxies need an active request context |
| Per-request storage | `g.user = ...`, `g.get("key")` | lives on the app context; gone after the request |
| Session | `session["user_id"] = 1` | signed client-side cookie; needs `SECRET_KEY`, not encrypted |
| Error | `abort(404)` or `raise ApiError(...)` + `@app.errorhandler` | `HTTPException` catches Werkzeug HTTP errors |
| Hooks | `@app.before_request` / `@app.after_request` / `@app.teardown_appcontext` | teardown always runs, even on exceptions |
| CLI command | `@app.cli.command("seed")` then `flask --app app seed` | Click-based |
| Test client | `app.test_client()`, `client.post(..., json=...)` | `response.get_json()`, `response.status_code` |

## Deliberately missing

- No ORM, migrations, or database abstraction — Flask-SQLAlchemy + Alembic/Flask-Migrate are extensions.
- No request-body validation or serializer layer — use Pydantic, marshmallow, or Flask-WTF forms yourself.
- No built-in authentication, authorization, user model, or admin — Flask-Login, Flask-Security, Flask-Admin are add-ons.
- No OpenAPI generation — add `flask-smorest`, `apispec`, or `flask-restx`.
- No middleware abstraction — `before_request`/`after_request` hooks plus WSGI middleware on `app.wsgi_app`.
- No async-native server or concurrency model, no built-in task queue/caching/rate limiting/CORS/service container.

## Pitfalls worth internalizing

- **"Working outside of application context".** `current_app`, `g`, and `db.session` need an active request/CLI/test context; push `with app.app_context():` in scripts, background threads, and pytest fixtures.
- **Context proxies and threads.** `request`/`g` are bound to the active context; copy the values you need before handing work to another thread.
- **Global mutable state.** Module-level dicts and a single shared `app` leak between requests and test configs; prefer the factory and context-local storage.
- **Sessions are signed, not secret.** Cookie contents are readable by clients; never store secrets or trusted authorization flags, and always set a strong `SECRET_KEY`.
- **SQLAlchemy session lifecycle.** `db.session` is scoped to the app context; call `db.session.remove()` in `teardown_appcontext`, commit/rollback explicitly, never share sessions across threads.
- **N+1 queries.** Lazy relationships fire per item in templates/serializers; use `selectinload`/`joinedload`.
- **`request.get_json()` surprises.** It raises 415 on the wrong content type and 400 on malformed JSON (HTML pages unless handled); `silent=True` returns `None`.
- **Error handlers must cover framework errors.** Register `HTTPException`/404/405/413 handlers for JSON clients; blueprint handlers only cover that blueprint.
- **Dev server and debug mode are not production.** Use gunicorn/waitress/uWSGI, `DEBUG=False`, and configure `ProxyFix` only for trusted proxies.
- **Unbounded bodies and streams.** Set `MAX_CONTENT_LENGTH`; `stream_with_context` is needed for generator responses that touch `request`; async views without `flask[async]` fail at runtime and still do not make a WSGI worker concurrent.
