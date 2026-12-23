---
title: Laravel Purpose and Work
type: framework
status: draft
confidence: medium
sources:
  - https://laravel.com/docs/12.x
  - https://laravel.com/docs/12.x/lifecycle
  - https://laravel.com/docs/12.x/architecture
tags: [frameworks, php, laravel, purpose]
created: 2026-12-23
updated: 2026-12-23
---

# Laravel — purpose and work

## What it is / purpose

Laravel is a full-stack PHP web framework for building server-rendered sites, JSON APIs, and BFFs. It bundles the pieces most web applications need — router, MVC controllers, Blade templates, Eloquent ORM and migrations, validation, auth, queues, events, notifications, caching, and a CLI (`artisan`) — behind a service container and a set of facades.

Its purpose is **developer speed with batteries included**: one framework, one directory layout, and first-party packages for the parts that usually require gluing libraries together (queues/Horizon, auth/Sanctum/Fortify, websockets/Reverb, search/Scout, billing/Cashier, observability/Telescope and Pulse). Laravel 11/12 slimmed the skeleton so a new app starts with less boilerplate, while keeping the same runtime architecture: PHP request → front controller → container → router → middleware → controller → response.

## How it works

### Architecture

- **Front controller** — every request enters `public/index.php`, loads Composer autoloading, boots `bootstrap/app.php`, and hands the request to the application (`Illuminate\Foundation\Application`).
- **Application + container** — the app is a service container with service providers registered from `bootstrap/providers.php` (Laravel 11+). Providers bind interfaces, singletons, and event listeners during `register()` and `boot()`.
- **HTTP kernel/pipeline** — in Laravel 11/12 the kernel is configured compositionally in `bootstrap/app.php` (`withRouting`, `withMiddleware`, `withExceptions`). Global middleware runs first, then routing resolves the route, then route middleware runs, then the controller/closure executes.
- **Routing** — `routes/web.php` (session, CSRF, cookies), `routes/api.php` (stateless, added via `php artisan install:api`), `routes/console.php` (scheduled tasks and closures). Route model binding resolves `{order}` into an `Order` instance or 404s.
- **Eloquent** — Active Record ORM: each model maps to a table with a query builder, relationships, casts, events/observers, soft deletes, factories, and migrations; `php artisan migrate` applies schema changes.
- **Blade** — server-side templating with components, layouts, slots, and directives; compiled to PHP and cached. Livewire/Inertia are optional first-party-ish layers for interactive UI without a full SPA.
- **Queues/events/scheduler** — jobs implement `ShouldQueue` and run in a worker (`queue:work`/Horizon); events dispatch listeners; the scheduler is a single `schedule:run` cron entry reading `routes/console.php`.
- **Facades** — static-looking proxies (`DB::`, `Cache::`, `Queue::`, `Log::`) resolving services from the container; convenient, but hide dependencies and can make testing require fakes.

### Request lifecycle

1. Web server (Nginx/Apache/Caddy or Octane) forwards the request to `public/index.php`.
2. Composer autoloader, `.env`/config loading, and exception handling are bootstrapped; `bootstrap/app.php` builds the application.
3. HTTP middleware (global stack: trust proxies, CORS, maintenance mode, etc.) wraps the request; the router matches a route or returns 404.
4. Route middleware (auth, throttle, bindings, tenant, custom aliases) runs; route model binding resolves typed parameters.
5. The controller/closure resolves dependencies from the container; a `FormRequest` validates and authorizes the input before the action runs.
6. The action calls services/Eloquent, wraps work in a transaction if needed, and returns a response, view, or API Resource.
7. Response middleware unwinds; the response is sent. `terminate()` work, deferred closures, and after-response jobs run after the client receives it.
8. Queue workers, the scheduler cron, and broadcast servers run as separate processes on the same codebase.

### Core building blocks

| Block | Role |
|---|---|
| `public/index.php` + `bootstrap/app.php` | Front controller and application/middleware/exception configuration |
| Router (`routes/*.php`) | Maps URLs to controllers/closures; route groups, resources, bindings |
| Service container + providers | Dependency injection, bindings, singletons, bootstrapping |
| Middleware stack | Request/response interception; auth, throttle, tenancy, CORS |
| FormRequest + Validator | Authorization and input validation before actions |
| Eloquent models + migrations | Active Record data access, relationships, schema evolution |
| API Resources | Response transformation layer for JSON APIs |
| Blade / Livewire / Inertia | Server-rendered or interactive UI layers |
| Jobs, events, scheduler | Background work, domain events, cron-style tasks |
| Facades (`DB`, `Cache`, `Queue`) | Terse access to container services |

## Key concepts

- **Convention + configuration** — directories (`app/Models`, `app/Http/Controllers`, `database/migrations`, `routes/`) and artisan generators (`make:model -m`, `make:controller --resource`, `make:request`) define the default workflow.
- **Container-first DI** — constructor injection works everywhere; bind implementations in service providers; avoid resolving from `app()` in domain code where injection is possible.
- **Eloquent is Active Record, not a data mapper** — models carry queries and relationships; keep business workflows in services/actions, not model methods, for larger domains.
- **Validation at the boundary** — FormRequests (or `$request->validate()`) produce a consistent 422 error shape and keep controllers small.
- **Queues for anything slow** — mail, PDFs, third-party calls, and fan-out belong in jobs with retries/backoff and idempotent handlers; Horizon monitors Redis queues.
- **Laravel 11/12 skeleton** — no `app/Http/Kernel.php` or `app/Console/Kernel.php`; middleware aliases, exception rendering, and schedule are configured in `bootstrap/app.php` and `routes/console.php`.
- **Runtime state is per request** — under PHP-FPM each request is isolated; Octane keeps workers alive and requires resetting singletons/static state.

## Typical stack & ecosystem

- **Runtime** — PHP 8.2+ (8.3/8.4 common), PHP-FPM + Nginx, or Octane with Swoole/FrankenPHP/RoadRunner; Composer for dependencies; Laravel Sail (Docker) for local development.
- **Data** — MySQL/MariaDB, PostgreSQL, SQLite (default for new Laravel 11+ apps), Redis for cache/queues/sessions; Eloquent plus the query builder/`DB::` for raw SQL.
- **APIs/auth** — Sanctum (token/SPA), Fortify (auth backend), Socialite (OAuth), Passport (OAuth2 server); API Resources; Breeze/Starter kits (React/Vue/Livewire + Inertia).
- **Async** — Horizon (Redis queues), Reverb (WebSockets), Pulse (observability), Telescope (dev debugging), Mail/Notifications, Scout (search), Cashier (billing).
- **UI** — Blade + Tailwind, Livewire, Inertia + React/Vue; Filament/Nova for admin panels.
- **Quality** — Pest/PHPUnit, Pint (style), Larastan/PHPStan (static analysis), Dusk/Playwright for browser tests, GitHub Actions via `laravel/ci` package.
- **Hosting** — Laravel Forge/Cloud, Envoyer (zero-downtime), Ploi, or any VPS/container platform with PHP-FPM + workers + cron.

## Deployment / runtime model

- **Build/deploy** — `composer install --no-dev --optimize-autoloader`, `php artisan migrate --force`, `php artisan optimize` (config/route/view/event cache), restart queue workers (`php artisan queue:restart`).
- **Processes** — PHP-FPM serves HTTP; Supervisor/systemd keeps `queue:work` (or Horizon) workers alive; one cron entry runs `schedule:run` every minute; Reverb runs as a long-lived server when broadcasting.
- **Shared hosting** — works with cron + `dispatchAfterResponse` or sync queues, but Horizon/Reverb/Octane need a VPS/container.
- **Octane** — boots the app once per worker and serves requests from memory; much faster, but singletons/static state must be request-safe and services like custom DB connections need flushing between requests.
- **Storage** — local `storage/`, S3-compatible disks via Flysystem (`Storage::disk('s3')`), public disk symlink (`storage:link`).
- **Zero-downtime** — Forge/Envoyer-style symlink releases with migrations run before traffic switches (expand/contract for destructive changes).

## How it compares to siblings

Against **Symfony**, Laravel is more opinionated and batteries-included (Eloquent, Blade, queues, auth scaffolding, first-party packages), while Symfony offers reusable components, a stricter bundle/DI model, and more architectural freedom for large or long-lived systems — Laravel itself is built on Symfony components. Against **Slim**, Laravel is a full framework where Slim is a router/middleware micro-kernel: Slim is smaller and faster to boot, Laravel is faster to ship complete applications. Against **CodeIgniter 4** and **Yii 2**, Laravel has the larger ecosystem, better first-party async/auth tooling, and a more active release train; CI4 is simpler and shared-hosting-friendly, Yii 2 is legacy-maintenance today. Against **CakePHP**, Laravel has more ecosystem momentum; CakePHP keeps stronger built-in conventions (bake, form helper, auth plugins) and a longer upgrade history.

## Dependencies and machine requirements

- **Runtime/toolchain** — PHP 8.2+ for Laravel 11 and 12 (PHP 8.3/8.4 recommended with current patches); Composer 2.x (`composer-runtime-api ^2.2`). Node.js 20+ with npm is optional, needed only for Vite/Tailwind/starter-kit asset builds; `php artisan` is the CLI.
- **PHP extensions** — required by `laravel/framework`: `ctype`, `filter`, `hash`, `mbstring`, `openssl`, `session`, `tokenizer`; add `pdo` plus the driver for your database (`pdo_sqlite`, `pdo_pgsql`, `pdo_mysql`) for any DB work. Optional per feature: `fileinfo` (uploads/filesystem), `intl` (localization/number formatting), `pcntl`+`posix` (queue-worker signals, Horizon), `redis` or `predis/predis`, `gd`/`imagick` (images), `bcmath`/`gmp` (precise math).
- **Composer packages** — `laravel/framework` (^11/^12), `laravel/tinker`; add `laravel/sanctum` for API tokens; dev tools `pestphp/pest` or `phpunit/phpunit`, `laravel/pint`, `larastan/larastan`, `fakerphp/faker`, `mockery/mockery`. First-party packages (`laravel/fortify`, `breeze`, `horizon`, `reverb`, `octane`, `telescope`, `pulse`) are optional per feature; Octane additionally needs Swoole, RoadRunner, or FrankenPHP.
- **External services** — none to start: Laravel 11/12 default to SQLite, file cache, and `database`/`sync` queues. Typical production: PostgreSQL 13+/MySQL 8+ (MariaDB 10.6+), Redis 7+ for cache/queues/sessions/Horizon, Supervisor/systemd for `queue:work`, one cron entry for `schedule:run`, SMTP/SES/Postmark for mail, and optional S3-compatible storage.
- **Dev machine (guidance, workload-dependent)** — 4 GB RAM minimum, 8 GB recommended with an IDE, Docker/Sail, Node, and a local database; 2+ GB free disk (vendor + Node modules + images); `composer install` and asset builds use 1–2 GB RAM.
- **Production sizing (guidance)** — PHP-FPM/Laravel workers run roughly 20–60 MB RSS each; size `pm.max_children` from available RAM and CPU (e.g., 8–16 workers on a 2 GB/2 vCPU node for light traffic), plus 64–256 MB per queue worker and 512 MB–1 GB+ for the database. Disk: app + vendor ~50–150 MB plus logs/storage.
- **OS/architecture** — Linux is the production norm (x64/ARM64; Nginx/Apache/Caddy + PHP-FPM), with macOS and Windows via WSL2/Herd/Laragon for development; Docker via Sail. Horizon, Octane, Reverb workers, and queue signal handling rely on POSIX extensions (`pcntl`/`posix`) and are effectively Linux/macOS (or WSL2 on Windows).
- **Caveats** — native Windows PHP lacks `pcntl`/`posix`, so queue workers and Octane need WSL2/Linux; `ext-intl` needs ICU libraries on minimal Linux images; `composer install --no-dev`, `php artisan optimize`, and `queue:restart` are deploy prerequisites.

## Related notes

- `frameworks/php/laravel/syntax.md` — routes, Eloquent, validation, queues, testing idioms.
- `frameworks/php/laravel/strengths-and-weaknesses.md` — fit, ecosystem strengths, and costs.
- `frameworks/php/symfony/purpose-and-work.md` — component-based alternative.
- `frameworks/php/slim/purpose-and-work.md` — micro-framework alternative.
- `languages/php/syntax.md` — PHP 8.x syntax used throughout.
