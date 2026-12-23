# Python — backend frameworks

Python web frameworks split cleanly into "full-stack batteries included" (Django), "typed API-first" (FastAPI), "micro" (Flask), and a layer of ASGI/toolkit foundations. The choice usually comes down to how much convention and async you want.

## What each framework is mostly for

| Framework | Mostly for | Notes |
|---|---|---|
| Django | Full-stack content/data-driven web apps, admin-heavy backends, SaaS | ORM, migrations, templates, auth, admin; WSGI/ASGI; very mature |
| FastAPI | Typed JSON APIs and microservices | Pydantic v2 validation, OpenAPI by default, async-native (Starlette + ASGI) |
| Flask | Small apps, internal services, prototypes, microservices | Microframework, huge extension ecosystem, sync by default |
| Starlette | ASGI APIs/toolkits where you want control | Foundation under FastAPI; routing, middleware, WebSockets, ASGI-native |
| Tornado | Async I/O services, WebSockets, long-lived connections | Mature asyncio-based framework; strong WebSocket story |
| Pyramid | Highly configurable apps, legacy products, traversal/ACL needs | Explicit configuration, traversal routing, resource-level authorization |

## Popularity and employability

**Ranked (most → least):**

1. **Django** — highest install/usage and the most Python backend job postings; default full-stack Python web framework.
2. **FastAPI** — fastest-growing and now appears nearly as often as Django in modern API job listings; the default for new Python APIs.
3. **Flask** — still very widely used (internal tools, prototypes, legacy services); slightly behind in growth.
4. **Starlette** — popular as a dependency/infrastructure layer; rare as a standalone job keyword.
5. **Tornado** — legacy async/WebSocket apps; niche job mentions.
6. **Pyramid** — niche; seen mostly in older, large, highly configurable products.

## Learning curve (hardest → easiest)

1. **Django** — most to learn: ORM, migrations, settings, middleware, templates, forms, admin, DRF; conventions must be learned before you're productive.
2. **Pyramid** — explicit configuration, predicates, traversal and ACL concepts; flexible but you must design the architecture yourself.
3. **Tornado** — async mental model plus its own request/websocket patterns; less modern documentation than Django/FastAPI.
4. **FastAPI** — easy start, but requires Pydantic/type-hint fluency, dependency injection model, and async correctness (blocking calls in async handlers).
5. **Starlette** — small API, but ASGI/await plumbing is required; less magic to fall back on.
6. **Flask** — easiest to start: minimal routing and templates; you add extensions as needed.

## Best overall

There is no single winner — it depends on the job:

- **Best for full-stack/products and classic employability: Django.** Reasons: complete out-of-the-box stack (ORM, admin, auth, migrations), massive ecosystem and job base, strong conventions, decade-plus stability.
- **Best for modern APIs and momentum: FastAPI.** Reasons: type-hint-driven validation and serialization, automatic OpenAPI docs, async performance, and the fastest-growing adoption in new Python backend jobs.

**Flask** remains the best small-tool/microframework choice; **Starlette** when you want the ASGI toolkit without FastAPI's Pydantic contract; **Tornado** for existing WebSocket/async systems; **Pyramid** only when its traversal/ACL model is a hard requirement.
