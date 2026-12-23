---
title: FastAPI Syntax
type: framework
status: draft
confidence: medium
sources:
  - https://fastapi.tiangolo.com/
  - https://fastapi.tiangolo.com/tutorial/
  - https://docs.pydantic.dev/latest/
tags: [frameworks, python, fastapi, syntax]
created: 2026-12-23
updated: 2026-12-23
---

# FastAPI syntax

FastAPI is an async Python API framework built on **Starlette** (ASGI routing, requests, responses, middleware, WebSockets) and **Pydantic v2** (validation, serialization, JSON Schema). The syntax centres on typed function signatures: path, query, header, cookie, and body parameters are `Annotated[...]` parameters, dependencies are declared the same way with `Depends(...)`, and the OpenAPI document is derived from those signatures. Handlers are `async def` by default; plain `def` handlers run in a threadpool.

## Brief history

- **2018** — Created by Sebastián Ramírez (tiangolo) after APIStar was discontinued; 0.1.0 ships in December 2018, combining Starlette + Pydantic + dependency injection.
- **2020–2022** — `APIRouter`, security utilities, WebSockets, background tasks, and dependency `yield` teardown arrive across the 0.6x/0.7x lines.
- **2023** — 0.100 adds Pydantic v2 support; 0.95+ makes `Annotated[..., Depends(...)]` the recommended style (the old default-argument style still works).
- **2024–today** — 0.110 adds `Query()`/`Header()`/`Cookie()` parameter models; `lifespan` replaces the deprecated `@app.on_event` hooks; 0.115 refines parameter models and security dependencies. The 0.11x line is current, still 0.x, so pin minor versions.

## Feature overview

**Routing and handlers** — `@app.get/post/put/patch/delete`, `APIRouter(prefix=..., tags=...)`, `app.include_router(...)`; `async def` and plain `def` handlers; WebSockets via `@app.websocket`; `status_code=`, `response_model=`, `responses=`.
**Validation and serialization** — Pydantic v2 `BaseModel`, `Field` constraints, `field_validator`/`model_validator`, `ConfigDict`; automatic 422 responses; parameter extraction with `Annotated`: `Path`, `Query`, `Header`, `Cookie`, `Body`, `Form`, `File`.
**Dependencies and docs** — `Depends()` with sub-dependencies, generator (`yield`) dependencies, per-test `dependency_overrides`; `lifespan` for pools/clients on `app.state`; middleware, CORS, `BackgroundTasks`; OpenAPI at `/openapi.json`, Swagger UI at `/docs`, ReDoc at `/redoc`; `TestClient`/`httpx.ASGITransport` for tests.

## Outline

App/lifespan → path operations → Pydantic models → dependencies → persistence → errors → middleware/background/concurrency → testing → cheat sheet → deliberately missing → pitfalls.

## Application, lifespan, and path operations

```python
# app/main.py
@asynccontextmanager
async def lifespan(app: FastAPI):                        # preferred over @app.on_event("startup")
    engine = create_async_engine("postgresql+asyncpg://app:app@localhost/app", pool_pre_ping=True)
    app.state.session_factory = async_sessionmaker(engine, expire_on_commit=False)
    app.state.engine = engine
    yield                                                # app serves requests here
    await engine.dispose()                               # shutdown

app = FastAPI(title="Shop API", version="1.0.0", lifespan=lifespan)
app.add_middleware(CORSMiddleware, allow_origins=["https://shop.example.com"],
                   allow_methods=["*"], allow_headers=["*"])
app.include_router(items.router)                         # items.router = APIRouter(prefix="/items", tags=["items"])

# app/routers/items.py
@router.get("/{item_id}", response_model=ItemRead)
async def read_item(item_id: Annotated[int, Path(ge=1)],                # validated path parameter
                    session: SessionDep,                                # dependency (see below)
                    q: Annotated[str | None, Query(min_length=2, max_length=50)] = None):
    item = await session.get(Item, item_id)
    if item is None:
        raise HTTPException(status_code=status.HTTP_404_NOT_FOUND, detail="Item not found")
    return item                                          # filtered/serialized by ItemRead

@router.post("/", status_code=status.HTTP_201_CREATED, response_model=ItemRead)
async def create_item(payload: ItemCreate, session: SessionDep, user: CurrentUser):
    item = Item(**payload.model_dump(), owner_id=user.id)
    session.add(item)
    await session.commit()
    await session.refresh(item)                          # loads DB defaults (id, created_at)
    return item
```

## Pydantic models and validation

```python
# app/schemas.py — Pydantic v2
class ItemCreate(BaseModel):
    model_config = ConfigDict(extra="forbid")            # reject unknown fields (default is to ignore them)
    name: str = Field(min_length=1, max_length=100)
    price: Decimal = Field(gt=0, decimal_places=2)
    tags: list[str] = Field(default_factory=list)        # avoid mutable defaults

    @field_validator("name")
    @classmethod
    def strip_name(cls, value: str) -> str:
        if not (value := value.strip()):
            raise ValueError("name must not be blank")
        return value

class ItemRead(BaseModel):
    model_config = ConfigDict(from_attributes=True)      # lets FastAPI read ORM objects via attributes
    id: int
    name: str
    price: Decimal                                       # serialized as a string in JSON by default
    created_at: datetime
```

## Dependencies (DI) and wiring

```python
# app/deps.py — dependencies are callables; Annotated aliases keep signatures readable
async def get_session(request: Request) -> AsyncIterator[AsyncSession]:
    async with request.app.state.session_factory() as session:   # one session per request
        try:
            yield session                            # commit/rollback is the route's or a unit-of-work's job
        except Exception:
            await session.rollback()
            raise

SessionDep = Annotated[AsyncSession, Depends(get_session)]
bearer = HTTPBearer(auto_error=False)

async def get_current_user(session: SessionDep,
                           creds: Annotated[HTTPAuthorizationCredentials | None, Depends(bearer)]) -> User:
    if creds is None:
        raise HTTPException(status_code=401, detail="Not authenticated", headers={"WWW-Authenticate": "Bearer"})
    if (user := await lookup_user(session, creds.credentials)) is None:
        raise HTTPException(status_code=401, detail="Invalid token")
    return user

CurrentUser = Annotated[User, Depends(get_current_user)]
# Sub-dependencies resolve recursively, cached per request by default. Router-level:
#   APIRouter(dependencies=[Depends(verify_api_key)]).  Tests: app.dependency_overrides[get_session] = fake
```

## Persistence with SQLAlchemy async

```python
# app/db.py — PostgreSQL via SQLAlchemy 2.0 async (Alembic handles migrations)
class Base(DeclarativeBase):
    pass

class Item(Base):
    __tablename__ = "items"
    id: Mapped[int] = mapped_column(primary_key=True)
    name: Mapped[str] = mapped_column(String(100))
    price: Mapped[Decimal] = mapped_column(Numeric(10, 2))
    owner_id: Mapped[int] = mapped_column(ForeignKey("users.id"), index=True)
    owner: Mapped["User"] = relationship(back_populates="items")

# stmt = select(Item).where(Item.owner_id == user.id).options(selectinload(Item.owner))
# rows = (await session.scalars(stmt)).all()   — load relationships explicitly; no lazy IO in async mode
```

## Errors and exception handlers

```python
# Unify the error envelope: override validation handling and map domain exceptions
class DomainError(Exception):
    def __init__(self, code: str, message: str, status_code: int = 400):
        self.code, self.message, self.status_code = code, message, status_code

@app.exception_handler(RequestValidationError)
async def validation_exception_handler(request: Request, exc: RequestValidationError):
    return JSONResponse(status_code=status.HTTP_422_UNPROCESSABLE_ENTITY,
                        content={"error": "validation_error", "details": jsonable_encoder(exc.errors())})

@app.exception_handler(DomainError)
async def domain_exception_handler(request: Request, exc: DomainError):
    return JSONResponse(status_code=exc.status_code, content={"error": exc.code, "message": exc.message})

# Handlers raise HTTPException(status_code=404, detail="...") or DomainError("out_of_stock", "...")
```

## Middleware, background work, and concurrency

```python
@app.middleware("http")
async def add_timing_header(request: Request, call_next):
    started = time.perf_counter()
    response = await call_next(request)                  # passes through to the route
    response.headers["X-Process-Time-ms"] = f"{(time.perf_counter() - started) * 1000:.1f}"
    return response

# BackgroundTasks run after the response is sent, in-process — fine for email/audit, not a durable queue.
@router.post("/orders", status_code=201)
async def create_order(payload: OrderCreate, session: SessionDep, tasks: BackgroundTasks):
    order = await save_order(session, payload)
    tasks.add_task(send_confirmation_email, order.id)    # BackgroundTasks imported from fastapi
    return order

# async def runs on the event loop: only await async I/O; a blocking call stalls every request on the worker.
# def handlers run in a threadpool automatically — use them for blocking drivers or sync libraries.
from anyio import to_thread

@router.post("/import")
async def import_csv(payload: ImportRequest) -> ImportResult:
    return await to_thread.run_sync(parse_heavy_csv, payload.path)   # explicit offload from an async handler
# Streaming: StreamingResponse(gen(), media_type="text/plain"); docs at /docs, /redoc, /openapi.json.
```

## Testing

```python
# tests/test_items.py
@pytest.fixture
def client():
    with TestClient(app) as c:                           # context manager runs lifespan startup/shutdown
        yield c

def test_create_item_validation_error(client):
    response = client.post("/items/", json={"name": "", "price": "-5"})
    assert response.status_code == 422 and response.json()["error"] == "validation_error"   # custom envelope

def test_read_missing_item(client):
    response = client.get("/items/999")
    assert response.status_code == 404 and response.json() == {"detail": "Item not found"}   # default envelope

async def test_health_async():                           # httpx.AsyncClient(app=...) was removed in httpx 0.28
    async with httpx.AsyncClient(transport=httpx.ASGITransport(app=app), base_url="http://test") as ac:
        assert (await ac.get("/health")).status_code == 200
```

## Unique-syntax / API cheat sheet

| Feature | Syntax | Note |
|---|---|---|
| Path operation | `@router.get("/{item_id}", response_model=ItemRead)` | `@app.*` for the root app |
| Validated path param | `item_id: Annotated[int, Path(ge=1)]` | constraints become OpenAPI schema |
| Query param | `q: Annotated[str \| None, Query(min_length=2)] = None` | default makes it optional |
| Body model | `payload: ItemCreate` | Pydantic model parameter = JSON body |
| Embedded body | `payload: Annotated[ItemCreate, Body(embed=True)]` | expects `{"payload": {...}}` |
| Dependency | `Depends(get_session)` inside `Annotated[...]` | cached per request; recursive |
| Yield dependency | `async def dep(): ...; yield x; ...` | cleanup runs after the response (0.106+) |
| Override in tests | `app.dependency_overrides[dep] = fake` | clear after the test |
| Error | `raise HTTPException(404, detail="...")` | default body `{"detail": ...}` |
| Error envelope | `@app.exception_handler(RequestValidationError)` | replace default 422 body |
| Lifespan | `async def lifespan(app): yield` via `@asynccontextmanager` | pass as `FastAPI(lifespan=lifespan)` |
| Middleware | `@app.middleware("http")` + `await call_next(request)` | or Starlette/third-party middleware |
| Background job | `tasks.add_task(fn, arg)` | in-process, after response, not durable |
| Test client | `with TestClient(app) as client:` | triggers lifespan |
| Async test | `httpx.AsyncClient(transport=ASGITransport(app=app))` | httpx 0.28+ style |

## Deliberately missing

- No ORM, migrations, or database layer — pair with SQLAlchemy 2.0 + Alembic, SQLModel, or Tortoise ORM.
- No authentication system, user model, or admin UI — `OAuth2PasswordBearer`/`HTTPBearer` only extract tokens; you verify and store users.
- No task queue or scheduler — `BackgroundTasks` is in-process; Celery/RQ/Arq and a broker are separate.
- No rate limiting, caching, request signing, or templates-first workflow — middleware, gateway, or separate libraries.
- No server or worker manager included — run under uvicorn, hypercorn, or granian; no GraphQL without Strawberry/Ariadne.

## Pitfalls worth internalizing

- **Blocking the event loop.** A sync `requests`/`psycopg`/file call in `async def` serializes every request on that worker; use async drivers or `def` handlers/`to_thread`.
- **Unclosed resources.** Engines, HTTP clients, and Redis pools belong in `lifespan` with disposal; per-request clients leak connections.
- **`response_model` filters silently.** Unlisted fields are dropped (the security feature), but mismatches show up only at runtime for some types — test serialized JSON.
- **422 vs custom envelope.** The default validation body is `{"detail": [...]}` with Pydantic error objects; install a handler early.
- **Dependency caching and scope.** Results are cached per request (`use_cache=False` to disable); `yield` cleanup runs after the response, so closed sessions break `BackgroundTask`s and streaming generators.
- **`TestClient` and lifespan.** Without `with TestClient(app) as client:`, lifespan never runs and `app.state` pools are missing.
- **Pydantic v2 differences.** `model_dump()`/`model_validate()` replace `dict()`/`parse_obj()`; `orm_mode` is `from_attributes=True`; unknown fields are ignored unless `extra="forbid"`.
- **Sync `def` handlers share a small threadpool.** Slow blocking work saturates it; size it or move work to a queue/process pool.
- **Unbounded list endpoints and version spikes.** Pagination limits and sort whitelists must be explicit; FastAPI is pre-1.0 and coupled to Starlette/Pydantic — pin all three and re-run tests on upgrades.
