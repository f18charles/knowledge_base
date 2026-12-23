---
title: CodeIgniter Purpose and Work
type: framework
status: draft
confidence: medium
sources:
  - https://codeigniter.com/user_guide/
  - https://codeigniter.com/user_guide/incoming/routing.html
  - https://codeigniter.com/user_guide/concepts/autoloader.html
tags: [frameworks, php, codeigniter, purpose]
created: 2026-12-23
updated: 2026-12-23
---

# CodeIgniter — purpose and work

## What it is / purpose

CodeIgniter 4 is a small, explicit MVC framework for PHP web applications and JSON APIs. It provides routing, controllers, views, filters (middleware), a thin Model/Query Builder data layer, migrations and seeds, validation, a service locator, and the `spark` CLI — without the breadth of Laravel's ecosystem or Symfony's component stack.

Its purpose is **low-ceremony web development with a small footprint**: shared-hosting-friendly deployment, fast boot, readable code, and enough structure (routing, MVC, filters, migrations, tests) to build and maintain CRUD apps and APIs. It is also the modern successor to CodeIgniter 3, giving long-lived CI3 shops a path to namespaces, Composer, PHP 8, and testable code.

## How it works

### Architecture

- **Front controller** — `public/index.php` loads `app/Config/Paths.php` and `system/Boot.php`, boots the framework, and runs the application. All requests go through `public/.htaccess`/web-server rewrite rules.
- **Routing** — `app/Config/Routes.php` is executed to collect routes; placeholders (`(:num)`, `(:segment)`, `(:any)`) and regex compile to a route collection. Routing supports HTTP-verb routes, groups with filters/namespaces, `resource()` (RESTful) and `presenter()` route sets, and named routes via `route_to()`/`url_to()`.
- **HTTP pipeline** — `CodeIgniter\HTTP\Request`/`Response` wrap the PSR-7-compatible `IncomingRequest` and `Response`. The framework runs `before` filters (global, then route-group/route filters) around the controller and `after` filters on the response. Filters short-circuit by returning a `Response`.
- **Controllers** — classes extending `BaseController` (or `ResourceController` for REST) get `$this->request`, `$this->response`, `$this->logger`, and helpers like `validate()`, `view()`, and `redirect()`. `ResponseTrait` adds `respond()`/`fail*()` JSON helpers.
- **Model layer** — `CodeIgniter\Model` is a thin gateway around a table: allowed fields, timestamps, soft deletes, callbacks, validation rules, and CRUD helpers (`find`, `insert`, `update`, `save`, `delete`, `paginate`). There are no relationships; joins and related data use the Query Builder or raw SQL. Optional Entity classes cast row arrays into objects.
- **Services/config** — `Config\Services` (and the `service()` helper) is a service locator for shared objects; `Config\*` classes hold typed configuration populated from `.env`/environment.
- **CLI** — `spark` runs framework commands and app commands in `app/Commands` (generators, migrations, seeds, route listing, custom tasks). Migrations use `Forge` to describe tables in PHP; seeds populate data via Factories/Faker.
- **No container autowiring** — controllers and filters are instantiated by the framework; dependencies come from `service()` or explicit construction, not constructor injection.

### Request lifecycle

1. Web server rewrites the request to `public/index.php`; `Boot` loads Composer, `.env`, `Config\Paths`, and detects `ENVIRONMENT` (development/testing/production).
2. The framework builds the `IncomingRequest`/`Response`, loads routes, and builds the filter list from `Config\Filters`.
3. Global `before` filters run (CSRF, invalid chars, secure headers, throttle, toolbar, or custom aliases); a returned `Response` short-circuits the request.
4. Routing matches URL + method to a controller action; route/group filters run; `ControllerFactory` instantiates the controller and calls `initController()`.
5. The action reads input (`$this->request`), calls `$this->validate()`, services, and models/Query Builder, then returns a `Response`/view/JSON.
6. `after` filters run on the response (e.g., secure headers); the response is sent; the request ends (PHP-FPM), with optional debug toolbar output in development.
7. Schema changes and batch work happen out-of-band via `php spark migrate`, `db:seed`, and custom `spark` commands triggered by cron.

### Core building blocks

| Block | Role |
|---|---|
| `public/index.php` + `Boot` | Front controller and framework bootstrap |
| `Config\Routes` | Route definitions, groups, resource routes, filters |
| `Config\Filters` | Global/route filters (`before`/`after`) and aliases |
| `BaseController` / `ResourceController` | Controller helpers and RESTful action set |
| `ResponseTrait` | JSON `respond()`/`fail*()` API responses |
| `CodeIgniter\Model` | Table gateway: allowed fields, callbacks, validation, CRUD |
| Query Builder / `BaseConnection` | SQL building, bindings, transactions |
| `Forge` + `Migration` | Schema definition and versioned migrations |
| `Config\Services` + `service()` | Shared service locator and typed config |
| `spark` CLI + `BaseCommand` | Generators, migrations, seeds, custom tasks |

## Key concepts

- **Explicit over magic.** Routes, filters, services, and config are plain PHP files under `app/Config`; there is little convention-based auto-discovery.
- **Filters are middleware, with CI4 semantics.** Each filter has `before()` and `after()`; returning a `Response` from `before()` stops the pipeline. Aliases and globals live in `app/Config/Filters.php`.
- **Model is a gateway, not an ORM.** No relations, no identity map, no lazy loading; `allowedFields` and callbacks are the core features, and complex queries go to Query Builder/SQL.
- **Service locator, not constructor DI.** `service('name')`/`Config\Services::name()` returns shared instances; pass dependencies explicitly into services you write.
- **Config classes + `.env`.** Each `Config\*` class maps environment keys (`payments.apiKey` → `app/Config/Payments.php` `$apiKey`).
- **Environments matter.** `development` shows the toolbar/errors; `production` hides details; `testing` swaps the database group for `DatabaseTestTrait`.
- **Small public API surface.** Easier to read the framework source than in Laravel/Symfony; debugging often means following `system/` files.

## Typical stack & ecosystem

- **Runtime** — PHP 8.2+ (CI 4.7; PHP 8.4 needs 4.6+, PHP 8.5 needs 4.7+), PHP-FPM + Nginx/Apache; `spark serve` for local dev.
- **Data** — MySQL/MariaDB, PostgreSQL, SQLite; Query Builder + `Model`; migrations via `Forge`; seeds via Faker; no bundled ORM.
- **Auth** — `codeigniter4/shield` (official package: session/token auth, groups, permissions), `myth/auth` (community) for older apps.
- **API** — `ResourceController` + `ResponseTrait`; API token filters custom or Shield tokens; OpenAPI via community packages or hand-written spec.
- **Views/UI** — plain PHP views with layouts/sections (`$this->extend`, `$this->section`), view cells, helpers; Bootstrap/Tailwind manually; no official component/SPA layer.
- **Async** — cron + spark commands; queue packages (e.g., `codeigniter4/queue`-style community packages) or external brokers; no core worker.
- **Quality** — PHPUnit with `CIUnitTestCase`, `FeatureTestTrait`, `DatabaseTestTrait`; PHPStan/Psalm with community extensions; PHP-CS-Fixer.
- **Hosting** — shared hosting/cPanel (public folder rewrite, cron), any PHP VPS/container; Forge/Ploi/etc. work without special integration.

## Deployment / runtime model

- **Deploy** — upload/checkout code, `composer install --no-dev --optimize-autoloader`, point the document root at `public/`, set `CI_ENVIRONMENT=production` and `.env` values, make `writable/` writable for cache/logs/session/uploads.
- **Migrations/seeds** — run `php spark migrate` and `php spark db:seed` as a deploy step; never rely on app startup to migrate across multiple replicas.
- **Cache/config** — config is compiled per request from PHP classes (fast); file cache lives in `writable/cache`; `php spark cache:clear` when needed. Remove the `toolbar` filter in production.
- **Cron** — one or more crontab entries run `php spark <command>` for pruning, reports, and other batch work; there is no framework scheduler daemon.
- **Scaling** — stateless PHP-FPM workers behind a load balancer; sessions default to files (use database/Redis handler for multi-node), and uploads/cache need shared storage.
- **Shared hosting** — a key differentiator: no long-running processes or special PHP extensions required; the document root and `writable/` permissions are the main setup steps.

## How it compares to siblings

Against **Laravel**, CodeIgniter 4 is smaller and more explicit: no Eloquent relationships, queues/Horizon, Blade components, or first-party ecosystem, but lower boot overhead and fewer concepts; Laravel wins on product velocity and hiring. Against **Symfony**, CI4 is a lightweight MVC with a service locator rather than a compiled container, events, Doctrine, and bundles; Symfony wins on architecture and long-term LTS for complex systems. Against **Slim**, CI4 is a small full-stack MVC (models, views, migrations, validation, CLI) where Slim is only a router + middleware kernel. Against **Yii 2** (security-only maintenance, EOL 2027) and **CakePHP 5** (conventions, bake, stronger ORM/validation plugins), CI4 sits in the middle: simpler than CakePHP, actively maintained unlike Yii 2, and easier to host on shared infrastructure.

## Dependencies and machine requirements

- **Runtime/toolchain** — CodeIgniter 4.7 requires PHP 8.2+ (PHP 8.4 needs CI 4.6+, PHP 8.5 needs CI 4.7+; PHP 8.1 projects must stay on an older 4.x line such as 4.1.6+). Composer 2.x for the standard app starter (manual ZIP installs exist but Composer is the normal workflow); `php spark` is the CLI and `php spark serve` is development-only.
- **PHP extensions** — `intl` and `mbstring` are mandatory in 4.7; `json` is built in. Add `pdo` plus the driver for your database (`pdo_mysql`, `pdo_pgsql`, `pdo_sqlite`; `mysqli`/`sqlsrv` also work), `openssl` for encryption/TLS, `fileinfo` for uploads, `xml`/`dom`/`simplexml` for XML, `curl` for outbound HTTP, `sqlite3` for SQLite, and `opcache` in production; `apcu`/`redis` only for those cache/session handlers.
- **Composer packages** — `codeigniter4/framework` (^4.7) via `codeigniter4/appstarter`, plus optional `codeigniter4/shield` (official auth: session/token, groups, permissions). Dev: `phpunit/phpunit`; seed data via `fakerphp/faker`. No ORM package is required (the built-in Model/Query Builder suffices); queue and websocket support come from separate packages.
- **External services** — none required: SQLite is enough for dev and small apps. Typical production: MySQL 8+/MariaDB 10.6+ or PostgreSQL 13+, optional Redis for cache/sessions, SMTP/Sendmail for mail, and cron for `php spark` commands. There is no queue worker or websocket server in core; use packages or external services if needed.
- **Dev machine (guidance, workload-dependent)** — 4 GB RAM minimum, 8 GB recommended with IDE, database, and browser; 1–2 GB free disk (vendor ~30–60 MB plus DB images); `composer install` uses 512 MB–1 GB.
- **Production sizing (guidance)** — PHP-FPM workers roughly 20–40 MB RSS each; a small app fits in a 512 MB–1 GB node and runs on shared hosting (1 CPU, 512 MB–1 GB) for low traffic; database 512 MB–1 GB+ if self-hosted. Disk needs writable `writable/` for cache, logs, sessions, and uploads, with `public/` as document root.
- **OS/architecture** — Linux, macOS, and Windows (XAMPP/Laragon/WSL2) for development; Linux shared hosting or VPS (Apache with rewrite rules, or Nginx) + PHP-FPM is typical; x64/ARM64; Docker works. `ext-intl` requires ICU data in the image/host.
- **Caveats** — only the latest 4.x minor is supported, so PHP upgrades can force a framework upgrade; 4.7 requires PHP 8.2+ (8.1 is not supported there); Apache needs `public/.htaccess` + `mod_rewrite`, Nginx needs a `try_files` rewrite, and `writable/` must be writable by the PHP-FPM user.

## Related notes

- `frameworks/php/codeigniter/syntax.md` — routes, filters, models, migrations, validation, and testing syntax.
- `frameworks/php/codeigniter/strengths-and-weaknesses.md` — fit, strengths, and ecosystem limits.
- `frameworks/php/laravel/purpose-and-work.md` — batteries-included PHP alternative.
- `frameworks/php/yii2/purpose-and-work.md` — older Active Record/full-stack alternative.
- `languages/php/syntax.md` — PHP 8.x syntax used throughout.
