---
title: Slim Purpose and Work
type: framework
status: draft
confidence: medium
sources:
  - https://www.slimframework.com/docs/v4/
  - https://www.slimframework.com/docs/v4/concepts/middleware.html
  - https://github.com/slimphp/Slim
tags: [frameworks, php, slim, purpose]
created: 2026-12-23
updated: 2026-12-23
---

# Slim — purpose and work

## What it is / purpose

Slim is a PHP **micro-framework**: it gives you a router, PSR-7 request/response objects, a PSR-15 middleware pipeline, and an optional PSR-11 container hook, and deliberately stops there. Validation, ORM, auth, sessions, templating, queues, and templating are not in the box — you choose standalone libraries or write small layers yourself.

Its purpose is **explicit, small APIs**: JSON APIs, webhooks, small services, and legacy-compatible endpoints where the team wants full control of every component, minimal framework magic, and fast boot. Slim is also a natural building block when migrating away from a legacy PHP app endpoint by endpoint: a new Slim route can sit beside old scripts while sharing PDO or an existing service layer.

## How it works

### Architecture

- **App (`Slim\App`)** — created by `AppFactory::create()`; owns the router (`RouteCollector`), the middleware dispatcher, the callable resolver, the response factory, and the optional container. Calling `$app->run()` builds a request from globals, handles it, and emits the response.
- **Router (FastRoute)** — registers routes (`get`/`post`/`put`/`patch`/`delete`/`any`/`map`), route groups with a shared prefix and middleware (`RouteCollectorProxy`), and named routes. Dispatch extracts route arguments, e.g. `['id' => '42']`.
- **PSR-7 / PSR-17** — `ServerRequestInterface` and `ResponseInterface` are immutable; handlers declare return types and should use `slim/psr7` (default) or another PSR-7 implementation. `ResponseEmitter` sends the response to the client.
- **Middleware (PSR-15)** — global middleware via `$app->add()`, route/group middleware via `->add()` on routes/groups. Each receives `(ServerRequestInterface $request, RequestHandlerInterface $handler)` and returns a `ResponseInterface`; order is LIFO for `$app->add()`.
- **Callable resolver** — resolves route callables: closures, invokable class names, `'Class:method'` strings, and callables; class names are resolved from the PSR-11 container when present (PHP-DI autowiring is the common setup).
- **Error handling** — `ErrorMiddleware` catches throwables, invokes `HttpErrorHandler`/custom handlers, and renders HTML/JSON/XML/plain error responses based on `Accept` and `displayErrorDetails`.
- **No kernel services** — there is no ORM, template engine, event dispatcher, queue, or session manager; the `App` is the whole framework surface.

### Request lifecycle

1. Web server routes all requests to `public/index.php` (with rewrite rules) or a front controller; `AppFactory::create()` builds the app with middleware and routes registered.
2. `$app->run()` creates a PSR-7 `ServerRequest` from globals and calls `$app->handle($request)`.
3. Global middleware runs outermost-first: last added runs first, so `ErrorMiddleware` (outermost) catches everything; `BodyParsingMiddleware` parses JSON/form/XML into `getParsedBody()`.
4. `RoutingMiddleware` performs FastRoute dispatch, attaching the route result/arguments as request attributes and throwing `HttpNotFoundException`/`HttpMethodNotAllowedException` on misses.
5. Route/group middleware run around the handler; handlers read `$args`, query/body/attributes, call services, and return a `Response`.
6. Handler/controller resolution: invokable class or `Class:method` resolved via container, otherwise closure/callable.
7. Response unwinds through middleware (e.g., CORS, output buffering, content length); `ErrorMiddleware` converts any thrown exception into the configured error response.
8. `ResponseEmitter` emits status, headers, and body; PHP-FPM ends the request. There is no post-response job system unless you add one.

### Core building blocks

| Block | Role |
|---|---|
| `AppFactory` / `Slim\App` | Composition root, routing, middleware, run/handle |
| `RouteCollector` / `RouteCollectorProxy` | Route registration, groups, names, route middleware |
| PSR-7 `Request` / `Response` | Immutable HTTP messages passed through the pipeline |
| PSR-15 middleware | Global, group, and route middleware |
| `BodyParsingMiddleware`, `RoutingMiddleware`, `ErrorMiddleware` | Built-in stack forming the standard pipeline |
| PHP-DI container (optional) | Autowiring controllers/handlers; `$this->get()` in route closures |
| `HttpSpecializedException` subclasses | Typed 4xx/5xx exceptions rendered by `ErrorMiddleware` |
| Custom error handler | JSON envelope mapping for domain/DB exceptions |

## Key concepts

- **You own the architecture.** Slim supplies routing + middleware + PSR-7; project structure, validation, persistence, and auth are explicit choices (and explicit code).
- **Everything is middleware or a handler.** Cross-cutting concerns (auth, CORS, request IDs, JSON error shaping) are PSR-15 middleware; business logic lives in handlers/services.
- **LIFO ordering.** `$app->add()` is last-in-first-out; the built-in stack order is easy to get wrong and is the most common Slim bug.
- **PSR-first interop.** Any PSR-7/PSR-11/PSR-15 library works; `slim/psr7`, PHP-DI, `slim/twig-view`, `symfony/validator`, Doctrine/Eloquent coexist.
- **Stateless by default.** Per-request lifecycle like any PHP-FPM app; long-running adapters (RoadRunner/Swoole/FrankenPHP) are community integrations.
- **Test via `handle()`.** `$app->handle($request)` exercises the full pipeline without a web server; reset the static `AppFactory` container between tests.

## Typical stack & ecosystem

- **HTTP** — `slim/slim` 4.x, `slim/psr7`, `php-di/php-di`, optional `slim/twig-view` or `slim/http` helpers.
- **Validation** — `symfony/validator`, `respect/validation`, or hand-written DTO validation; errors via `HttpBadRequestException`/custom handler.
- **Data** — PDO with repositories, Doctrine DBAL/ORM, or Eloquent standalone (`illuminate/database`); migrations via Phinx, Doctrine Migrations, or SQL scripts.
- **Auth** — `firebase/php-jwt` or `lcobucci/jwt` middleware, `slim/csrf` + `slim/session` for cookie-based flows, OAuth2 server libraries (`league/oauth2-server`) where needed.
- **OpenAPI/docs** — `zircote/swagger-php` attributes or hand-written OpenAPI; no built-in docs UI.
- **Quality** — PHPUnit/Pest with `$app->handle()` requests; PHPStan/Psalm; PHP-CS-Fixer/Pint.
- **Long-running** — community bridges for RoadRunner, Swoole, and FrankenPHP; not part of the Slim release.
- **Hosting** — any PHP-FPM host or container; rewrite all non-file requests to `public/index.php`.

## Deployment / runtime model

- **Front controller only** — `public/` is the document root; Nginx/Apache rewrite rules send everything to `public/index.php`. `$app->setBasePath('/subdir')` when mounted under a path.
- **Build/deploy** — `composer install --no-dev --optimize-autoloader`; no cache warmup or framework build step; environment via real env vars or a config file (never committed secrets).
- **PHP-FPM** — the standard runtime; opcache enabled. Because Slim boots quickly and bundles little, per-request overhead is low compared with full frameworks.
- **RoadRunner/Swoole/FrankenPHP** — optional for throughput; they keep the app in memory, so avoid mutable globals/static caches and reset per-request state yourself. Slim does not ship an official worker runtime.
- **Observability** — add PSR-15 middleware or PSR-3 logger; no profiler/telescope equivalent in the box.
- **Scaling** — stateless PHP-FPM workers behind a load balancer; files/sessions in Redis or DB if multiple nodes; no framework-level clustering concerns.

## How it compares to siblings

Against **Laravel** and **Symfony**, Slim is the smallest unit of framework: routing, PSR-7, PSR-15, and nothing else. Laravel ships ORM, auth, queues, validation, Blade, and conventions; Symfony ships the full kernel/container/security/Doctrine integration. Slim wins on boot time, clarity, and freedom from magic; it loses on the amount of glue you must build (auth, validation, serialization, error envelopes, migrations). Against **CodeIgniter 4**, Slim has no ORM/models/views/helpers at all — CI4 is a small full-stack MVC, Slim is a router + middleware kernel. Against **ASP.NET Core Minimal APIs** or **Express/Fastify**, Slim occupies the same "minimal HTTP surface" niche with idiomatic PHP tooling and PSR interop.

## Dependencies and machine requirements

- **Runtime/toolchain** — Slim 4.16 declares PHP 7.4–8.6 support (Composer constraint), but new projects should target PHP 8.1+ and preferably 8.2/8.3 with current patches. Composer 2.x is required; there is no framework CLI (local serving uses `php -S`, Docker, or community runtime adapters).
- **PHP extensions** — `ext-json` (required by `slim/slim`; built into PHP 8) and PSR-7 implementation requirements (`slim/psr7` needs `ext-json`; `ext-fileinfo` is common for uploads); add `pdo` + the driver (`pdo_sqlite`, `pdo_pgsql`, `pdo_mysql`) for your repository layer, `ext-simplexml`/`ext-xml`/`ext-dom` only if you parse XML, and `openssl` for JWT/TLS work. `mbstring` is typical for text handling.
- **Composer packages** — `slim/slim` (^4.16), `slim/psr7` (PSR-7/PSR-17 implementation), `php-di/php-di` (recommended PSR-11 container/autowiring); optional per feature: `slim/twig-view`, `symfony/validator`, `firebase/php-jwt` or `lcobucci/jwt`, `monolog/monolog`, `vlucas/phpdotenv`; dev: `phpunit/phpunit`, `phpstan/phpstan`, `squizlabs/php_codesniffer`.
- **External services** — none required; an in-memory or array repository suffices for tests and SQLite/PDO for a single-node app. Typical production: PostgreSQL 13+/MySQL 8+ (or SQLite), Redis only if you add caching/sessions, and an external worker/broker (e.g., Symfony Messenger, Redis queue) because Slim has no queue or scheduler; SMTP for mail is application-supplied.
- **Dev machine (guidance, workload-dependent)** — 4 GB RAM minimum, 8 GB recommended with IDE, database, and Docker; 2+ GB free disk (vendor is small, ~20–50 MB); `composer install` uses 512 MB–1 GB.
- **Production sizing (guidance)** — Slim boots very little code: PHP-FPM workers typically 20–40 MB RSS each plus opcache; a 1–2 GB RAM, 1–2 vCPU node runs a small API comfortably (size `pm.max_children` from memory). Database 512 MB–1 GB+; no persistent app processes unless you add RoadRunner/FrankenPHP/Swoole adapters.
- **OS/architecture** — any PHP-capable OS (Linux, macOS, Windows, WSL2), x64/ARM64; Nginx/Apache/Caddy rewriting all non-file requests to `public/index.php` with PHP-FPM (or mod_php on shared hosting); Docker is common. Community adapters for RoadRunner/FrankenPHP/Swoole exist but are not core Slim and need their runtime extensions.
- **Caveats** — Slim 4 is in slow maintenance (mostly fixes); no `pcntl` requirement for PHP-FPM, but long-running adapters need it plus stateless handlers; `displayErrorDetails` must be `false` in production; `ext-json` is the only hard extension the framework itself requires.

## Related notes

- `frameworks/php/slim/syntax.md` — routing, middleware, DI, errors, and testing syntax.
- `frameworks/php/slim/strengths-and-weaknesses.md` — when micro-framework fits and where you pay for it.
- `frameworks/php/laravel/purpose-and-work.md` — batteries-included alternative.
- `frameworks/php/symfony/purpose-and-work.md` — component-based full framework.
- `languages/php/syntax.md` — PHP 8.x syntax and PSR conventions.
