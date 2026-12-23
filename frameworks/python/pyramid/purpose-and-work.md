---
title: Pyramid Purpose and Work
type: framework
status: draft
confidence: medium
sources:
  - https://docs.pylonsproject.org/projects/pyramid/en/latest/
  - https://docs.pylonsproject.org/projects/pyramid/en/latest/narr/urldispatch.html
  - https://docs.pylonsproject.org/projects/pyramid/en/latest/narr/traversal.html
tags: [frameworks, python, pyramid, purpose]
created: 2026-12-23
updated: 2026-12-23
---

# Pyramid — purpose and work

## What it is / purpose

Pyramid is a general-purpose Python web framework from the Pylons Project, designed around the idea of starting small and growing without a rewrite. Its distinctive traits are **explicit, discoverable configuration** (a `Configurator` plus `@view_config` predicates), support for both **URL dispatch** and **traversal** (mapping URLs onto a tree of resource objects), and pluggable **authentication/authorization policies**. It does not try to be a product framework: there is no bundled ORM, admin, user system, form library, or template engine. Instead it offers a highly extensible core that product builders (CMS platforms like Kotti, research/enterprise web apps) can shape into their own framework. It is a reasonable choice when an application needs resource-level permissions, unusual URL structures, or long-term stability with small, carefully controlled dependencies.

## How it works

Pyramid is a WSGI framework. A PasteDeploy app factory (`main(global_config, **settings)`) builds a `Configurator`, which holds settings, a registry, routes, views, renderers, request methods, tweens, subscribers, and security policies. Calling `config.make_wsgi_app()` freezes that configuration into a router wrapped in tweens. Configuration is declarative in style — `config.scan("myapp")` imports packages so `@view_config` and `@subscriber` decorators can register themselves — but every decorator has an imperative `config.add_*` equivalent, so the full application configuration can be read from code.

**Request lifecycle**

1. The WSGI server (gunicorn, waitress, uWSGI) calls the router with an environ; the registry is set up so `request.registry.settings` and request methods are available.
2. Tweens run outermost-first; Pyramid's default tween chain includes exception-view handling (`EXCVIEW`), and `pyramid_tm` adds a transaction tween if included.
3. The router either matches a route pattern (`add_route`, with `{name}` placeholders captured into `request.matchdict`) or traverses the resource tree from the root factory using path segments to find a `context` resource. Hybrid setups use a `*traverse` star segment.
4. View lookup selects among registered views by `context`, `name` (view name / remaining traversal path), and route/predicates: `route_name`, `request_method`, `accept`, `header`, `xhr`, custom predicates. The most specific matching view wins; no match raises `HTTPNotFound` (404).
5. Before the view runs, the `NewRequest`/`ContextFound` events fire, and a callable view is invoked as `view(context, request)` (or `view(request)` if it takes one argument); `permission=` checks invoke the authorization policy against the context's ACLs and the request's identity.
6. The view returns a `Response` directly or a dict/object handled by the configured renderer (`json`, `string`, Jinja2, custom). The response is attached to `request.response` when the view sets status/headers imperatively.
7. Renderer events (`BeforeRender`), `NewResponse`, registered response callbacks, and finished callbacks run; `pyramid_tm` commits the transaction on success or aborts it on exception.
8. Exceptions are routed to exception views (`@exception_view_config`), which can render JSON/HTML error envelopes; unhandled exceptions propagate to the WSGI server's 500 behavior.

## Key concepts

| Concept | What it means in practice |
|---|---|
| `Configurator` | The central config object: settings, routes, views, renderers, policies, tweens, subscribers; `make_wsgi_app()` returns the WSGI app. |
| Registry & settings | `request.registry` is the application-wide component registry; `request.registry.settings` is a dict loaded from INI files. |
| Route (`URL dispatch`) | Named pattern (`/api/items/{id}`) with optional predicates; values land in `request.matchdict`; `request.route_url` builds URLs. |
| Traversal | URL segments walk a resource tree (`__getitem__`, `__parent__`, `__name__`); the found resource is the view `context`, and the remaining path is the view name. |
| View & predicates | A callable plus matching criteria (`route_name`, `request_method`, `accept`, `context`, `name`, custom); predicates make dispatch declarative. |
| Renderer | Serializes a view's return value (`json`, `string`, Jinja2 template, custom); registered via `add_renderer` or an add-on. |
| Exception view | A view registered for an exception class (`HTTPNotFound`, `HTTPException`, `Exception`), used for consistent error responses. |
| Request method | A function attached as `request.<name>` via `add_request_method`; Pyramid's service locator (use `reify=True` to cache per request). |
| Tween | Pyramid's middleware model: a factory wrapping the router; used by `pyramid_tm`, `pyramid_retry`, and custom cross-cutting code. |
| Subscriber / event | In-process hooks on `NewRequest`, `ContextFound`, `BeforeRender`, `NewResponse`; registered via `@subscriber` or `add_subscriber`. |
| Security policy | Authentication policy (`identity(request)`) + authorization policy (ACL checks) drive `request.identity` and `permission=` predicates. |
| ACL | `__acl__` lists `(Allow|Deny, principal, permission)` entries on resource contexts; enforced on views with `permission=`. |
| `pyramid_tm` | Add-on tween that opens a transaction per request and commits/aborts based on exceptions. |

## Typical stack & ecosystem

- **WSGI and serving**: gunicorn or waitress behind nginx; `pserve` for local development and `pshell` for interactive debugging; PasteDeploy INI files (`development.ini`, `production.ini`) with `use = egg:myapp`.
- **Data**: SQLAlchemy 2.0 + Alembic (often via `alembic` directly or `pyramid_alembic` helpers), `pyramid_tm` + `zope.sqlalchemy` for transaction-per-request sessions; any other Python data library works the same way through request methods.
- **Templates**: `pyramid_jinja2` for Jinja2; Chameleon for ZPT-style templates; JSON/string renderers built in.
- **APIs**: `pyramid_openapi3` for OpenAPI-driven APIs/validation, `cornice` for RESTful service definitions and schema validation, `webargs`/Pydantic/marshmallow for manual validation; no first-party OpenAPI or serializer.
- **Auth**: custom authentication policy (JWT, session, API key) plus `ACLAuthorizationPolicy`; `pyramid_jwt` for JWT policies; `pyramid_ldap`/third-party identity integrations are mostly legacy.
- **Forms**: `deform` + `colander` (Pylons-era stack), or plain Jinja2 + WTForms/Pydantic.
- **Ops & testing**: `pyramid_debugtoolbar`, `pyramid_retry`, `pyramid_mailer`, `webtest`, `pytest`, `pyramid.testing`; OpenTelemetry via WSGI middleware (e.g. `opentelemetry-instrumentation-wsgi`) wrapping the app.

## Deployment / runtime model

Pyramid apps are plain WSGI callables produced by `config.make_wsgi_app()` or a PasteDeploy factory, so deployment is conventional WSGI: gunicorn (sync/gthread/gevent workers) or waitress behind nginx/a load balancer, with multiple processes per container and external state in PostgreSQL/Redis. `pserve development.ini` is a development convenience; production uses a real WSGI server loading the factory (gunicorn's `paste.deploy` support or a small `app.py` wrapper). `pshell`/`pviews`/`proutes`/`ptweens` introspect the configured app and registry. There is no async runtime, no ASGI support, and no built-in background worker: transactions are per-request via `pyramid_tm`, sessions are signed cookies by default, and background jobs run in separate Celery/RQ workers that import the same configuration. Because the framework is sync, concurrency comes from WSGI workers/threads or gevent; each worker holds its own engine/connection pool (often created in the app factory or registry settings and shared within the process). Static assets and media are served by nginx, a CDN, or `static` views; there is no built-in asset pipeline. Instrumentation, request IDs, and health checks are custom tweens/views or WSGI middleware around the app.

## How it compares to siblings

Against **Django**, Pyramid provides no ORM, admin, auth UI, or conventions, but gives far more control over routing (traversal), view dispatch (predicates), and authorization (ACLs) and does not impose an app/project structure. Against **Flask**, both are bring-your-own-stack micro-ish frameworks; Flask is simpler, more popular, and extension-driven, while Pyramid offers explicit configuration, traversal, transaction integration, and more powerful view predicates out of the box. Against **FastAPI/Starlette**, Pyramid is sync WSGI with no async, validation, DI, or OpenAPI, but brings mature authorization policies and traversal; ASGI frameworks suit real-time and modern typed APIs better. Against **Tornado**, both are older-generation frameworks, but Pyramid is WSGI (so it runs under standard servers) while Tornado is asyncio-native with its own server.

## Dependencies and machine requirements

- **Runtime/SDK**: Pyramid 2.0.x metadata declares Python 3.6+ (`>=3.6`), but by 2026 the practical floor is Python 3.9+/3.10+ once current WebOb/plaster/translationstring releases are resolved; Pyramid 2.1 (current) requires Python 3.10+. Use `pip`/`venv` or `uv`; pure Python.
- **Framework packages**: `webob` (request/response), `venusian` (scanning/decorators), `hupper` (auto-reload), `plaster` + `plaster_pastedeploy` (INI/PasteDeploy config behind `pserve`/`pshell`), `zope.interface` and `zope.deprecation`, `translationstring`. `setuptools` is typically needed at runtime for entry points.
- **Typical stack additions (not required)**: a WSGI server (`gunicorn`, `waitress`), SQLAlchemy 2.x + Alembic, `pyramid_tm` + `zope.sqlalchemy` (transactions), `pyramid_jinja2` or Chameleon (templates), `webtest` + `pytest`, `pyramid_debugtoolbar`.
- **External services**: none required by Pyramid itself; PostgreSQL/Redis are application choices (SQLite works for development).
- **Dev machine**: 2 cores / 4 GB RAM; ~0.5–1 GB disk for the venv; no compiler is needed for the pure-Python core.
- **Production sizing**: ~80–250 MB RSS per WSGI worker (sync, one request per worker at a time); 1 vCPU / 1 GB is a minimal footprint; 2 vCPU / 2–4 GB for moderate traffic with threads/gevent workers.
- **OS/arch**: Linux, macOS, and Windows (WSGI; gunicorn is POSIX-only, waitress works everywhere); containers are standard. Dependencies are pure Python, and any C-accelerated drivers (e.g. psycopg binary) ship wheels for common platforms.

## Related notes

- `frameworks/python/pyramid/syntax.md` — configurator, routes, views, errors, traversal, security, testing, cheat sheet.
- `frameworks/python/pyramid/strengths-and-weaknesses.md` — fit, strengths, and when Pyramid is the wrong choice.
- `frameworks/python/django/purpose-and-work.md` — the batteries-included contrast.
- `frameworks/python/flask/purpose-and-work.md` — the simpler microframework contrast.
- `languages/python/syntax.md` — decorators, context managers, and type hints used in Pyramid code.
