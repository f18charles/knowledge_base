---
title: Yii 2 Purpose and Work
type: framework
status: draft
confidence: medium
sources:
  - https://www.yiiframework.com/doc/guide/2.0/en
  - https://www.yiiframework.com/doc/guide/2.0/en/structure-applications
  - https://www.yiiframework.com/release-cycle
tags: [frameworks, php, yii2, purpose]
created: 2026-12-23
updated: 2026-12-23
---

# Yii 2 — purpose and work

## What it is / purpose

Yii 2 is a full-stack PHP MVC framework designed for **performance and code generation**: an array-configured application (`Yii::$app`), controllers and views, Active Record with relations, Query Builder, migrations, RBAC, caching layers, behaviors/filters, REST controllers, and Gii scaffolding.

Its purpose was to give teams a fast, complete framework with less overhead than Symfony/Zend and more built-in tooling than CodeIgniter: ActiveRecord and Gii make CRUD/admin apps quick, RBAC and caching are core, and array configuration keeps boot light. Today the purpose is mostly **maintaining and extending existing Yii 2 systems**: the 2.0 line is security-fixes-only since 23 November 2026 and reaches end of life on 23 November 2027. Yii3 (released 31 December 2025, PHP 8.2+, package-based PSR-oriented architecture) is the successor, but migrating is a rebuild rather than a version bump.

## How it works

### Architecture

- **Application singleton** — `web/index.php` or `yii` (console) builds `yii\web\Application`/`yii\console\Application` from a `config/*.php` array. `Yii::$app` exposes application components (`request`, `response`, `urlManager`, `db`, `user`, `cache`, `authManager`, `errorHandler`, `view`, `log`).
- **Components and behaviors** — most framework features are components configured by array (`'class' => ..., property => value`); classes can attach `yii\base\Behavior`s to extend them (controllers attach `VerbFilter`, `AccessControl`, `ContentNegotiator`, `RateLimiter`, `HttpCache`, `Cors` in `behaviors()`).
- **Request flow** — `Application::run()` → `handleRequest()` → `request` component wraps PHP globals (`yii\web\Request`) → `urlManager` parses the path into a route (`order/view`) and params → application creates a controller + action → `beforeAction` runs filters/behaviors → action executes.
- **Controllers and views** — controllers (`yii\web\Controller`) expose `action*` methods; `$this->render()` runs a view file with a layout and widgets. `yii\rest\Controller` adds content negotiation and HTTP verb handling for APIs.
- **Active Record** — `yii\db\ActiveRecord` maps a class to a table; `rules()` drives validation and mass assignment, `hasOne`/`hasMany` define relations, `find()->with()` eager-loads, and events/behaviors hook lifecycle. Query Builder and `createCommand()` cover raw/relational queries.
- **DI container** — `Yii::$container` (a light `yii\di\Container`) resolves class dependencies for `Yii::createObject()`; controllers/actions are still created through the application's service locator rather than a compiled container.
- **Migrations** — `yii\db\Migration` subclasses describe schema changes with query-builder-like column helpers (`primaryKey()`, `string()`, `addForeignKey()`); `php yii migrate` applies them and records versions in the `migration` table.
- **Extensions** — Composer packages under `yiisoft/` (e.g., `yii2-queue`, `yii2-httpclient`, `yii2-bootstrap5`, `yii2-redis`, `yii2-swiftmailer`→symfony mailer); many are maintained separately from the core.

### Request lifecycle

1. Web server rewrites requests to `web/index.php`; Composer autoload and `Yii.php` are loaded; `Yii::$app` is created with `config/web.php`.
2. `urlManager` parses the path and matches rules to a route + parameters; `request` resolves the controller ID and action ID.
3. `yii\web\Application` instantiates the controller, runs the action, and triggers `EVENT_BEFORE_ACTION` for each attached behavior/filter (verbs, access control, negotiation, rate limits, HTTP cache).
4. Argument binding calls the action (`actionView($id)`); the action reads input, queries ActiveRecord/DB, and returns a string/array/Response or renders a view.
5. `response` formats data according to `format`/`ContentNegotiator` (HTML via view, JSON, XML), sends headers and body, and emits `yii\web\Response::EVENT_AFTER_SEND`.
6. Exceptions are handled by the `errorHandler` component: an error view for HTML clients or a JSON error payload for negotiated JSON, with `YII_DEBUG` controlling trace detail.
7. `EVENT_AFTER_REQUEST` runs; console commands (`php yii ...`) share the same config/components through `yii\console\Application`.

### Core building blocks

| Block | Role |
|---|---|
| `config/web.php` | Array configuration of `id`, `components`, `modules`, `bootstrap` |
| `Yii::$app` | Global application/service locator for components |
| `urlManager` | URL rules → routes and parameters; `Url::to()` generation |
| Controllers/actions | `action*` methods, `behaviors()`, `render()`, `redirect()` |
| Active Record | Validation `rules()`, relations, events, `save()`, `find()` |
| Query Builder / `Migration` | SQL building and schema versioning (`yii migrate`) |
| Behaviors/filters | `AccessControl`, `VerbFilter`, `ContentNegotiator`, `HttpCache`, `RateLimiter`, `Cors` |
| `yii\rbac\DbManager` | Roles/permissions with `Yii::$app->user->can()` |
| Gii | Web/CLI code generator for models, controllers, CRUD, forms, modules |
| `yii` console script | Migrations, custom commands, queue/cron jobs |

## Key concepts

- **Configuration is code.** Everything in Yii 2 is an array-configured component; `config/web.php` (and `config/main.php`, `config/console.php` in the advanced template) is the composition root.
- **`Yii::$app` everywhere.** Controllers, views, and helpers read components from the global application; convenient, but it couples code to the global state and shows up in tests.
- **Behaviors as middleware.** Filters are attached per controller/module via `behaviors()`; there is no global middleware stack like PSR-15.
- **Active Record + rules.** `rules()` defines validation, safe attributes, and scenarios; `load()` only assigns safe attributes, and `save()` validates unless told otherwise.
- **Gii and conventions.** CRUD, models, controllers, forms, and modules are generated from table schemas; conventions (e.g., `order/view` → `OrderController::actionView`) keep routes short.
- **Migrations own the schema.** No entity-to-schema diff tool: developers write `safeUp()`/`safeDown()` explicitly and apply with `yii migrate`.
- **Caching is first-class.** Data cache (`Yii::$app->cache`), schema cache, page cache, fragment cache, and HTTP cache filters are built in; performance tuning often centers on them.

## Typical stack & ecosystem

- **Runtime** — PHP 7.4–8.5; PHP-FPM + Nginx/Apache; `web/` as document root; `assets/` and `runtime/` writable. Works on shared hosting and VPS.
- **Template** — `yii2-app-basic` (single app) or `yii2-app-advanced` (frontend/backend/console/common with environment configs); Composer + `yiisoft` extensions.
- **Data** — MySQL/MariaDB, PostgreSQL, SQLite, SQL Server, Oracle via PDO; Redis cache/session via `yii2-redis`; Elasticsearch via `yii2-elasticsearch`.
- **UI** — server-rendered PHP views, layouts, widgets, `GridView`/`ActiveForm`/`DetailView`, Bootstrap 4/5 assets (`yii2-bootstrap5`), `yii2-datetimepicker`/Select2 extensions; no first-party SPA layer.
- **API** — `yii\rest\Controller`/`ActiveController` with `ContentNegotiator`, `HttpBearerAuth`/`QueryParamAuth`/`HttpBasicAuth`, `RateLimiter`, and `yii\rest\Serializer` for collections.
- **Auth** — `yii\web\User` + `IdentityInterface`, session or token auth, `yii\rbac\DbManager` RBAC, `AccessControl` filters.
- **Queues/async** — `yiisoft/yii2-queue` extension (DB/Redis/AMQP/Beanstalk/File drivers), `yii2-httpclient` for outbound calls.
- **Dev tooling** — Gii (web/CLI), Debug toolbar (`yii2-debug`), Codeception for unit/functional/acceptance tests, PHPStan/Psalm with Yii extensions, PHP-CS-Fixer.
- **Hosting/deploy** — any PHP host; Forge/Ploi/VPS; `yii migrate --interactive=0`, asset publishing, opcache, `YII_ENV=prod`/`YII_DEBUG=false`.

## Deployment / runtime model

- **Build/deploy** — `composer install --no-dev --optimize-autoloader`, point the web root at `web/` (never the project root), make `runtime/` and `web/assets/` writable, set `YII_ENV=prod` and `YII_DEBUG=false` in `web/index.php`/env.
- **Migrations** — `php yii migrate --interactive=0` as a deployment step; schema cache is invalidated/refreshed (`yii cache/flush-schema` or automatic in debug) when tables change.
- **Queue workers** — with `yii2-queue`, run `php yii queue/listen` under Supervisor/systemd (or `queue/run` from cron); the core has no worker.
- **Cron** — `php yii <controller>/<action>` entries for scheduled tasks.
- **Static assets** — Yii publishes `AssetBundle`s from `vendor/`/`@webroot` into `web/assets/` on demand; pre-publish or clear the published directory on deploy when asset versions change.
- **Sessions/cache** — default file-based; use DB or Redis for multi-node deployments; `yii\web\Session`/`Cache` components configured in `config/web.php`.
- **Long-running runtimes** — not supported by the core (no official RoadRunner/FrankenPHP integration); PHP-FPM remains the runtime model.
- **Support horizon** — Yii 2.0.50+ gets security fixes only until 23 November 2027; plan upgrades/patches accordingly and budget a Yii3/other-framework rebuild.

## How it compares to siblings

Against **Laravel** and **Symfony**, Yii 2 is an older generation: array-configured components and a global `Yii::$app` instead of Laravel's container/facades or Symfony's compiled container/events, no PSR-7/PSR-15 middleware, and a smaller modern ecosystem. It still wins on lightweight boot, built-in Gii CRUD generation, native RBAC, and ActiveRecord with relations. Against **CodeIgniter 4**, Yii 2 offers a richer ORM (relations, eager loading, rules/scenarios), RBAC, Gii, and REST controllers, while CI4 is actively maintained and PSR-friendly. Against **CakePHP 5**, both are convention-heavy full-stack frameworks; CakePHP is actively developed and PSR-oriented, whereas Yii 2 is in security-only maintenance and its successor Yii3 is a package-based rewrite. Against **Slim**, Yii 2 is a full MVC stack with ORM and code generation where Slim is only routing and middleware.

## Dependencies and machine requirements

- **Runtime/toolchain** — PHP 7.4+ for Yii 2.0.50+ (2.0.54 raised the minimum from 7.3 to 7.4 and added PHP 8.5 support; the supported range is roughly 7.4–8.5, and PHP 8.6 is not supported). Composer 2.x with the `yiisoft/yii2-composer` plugin allowed (`allow-plugins` in `composer.json`); the `yii` console script is the CLI (`php yii migrate`, `php yii gii/model`). Yii 2.0.50+ is security-fixes-only with EOL 23 November 2027.
- **PHP extensions** — required by `yiisoft/yii2`: `mbstring`, `ctype` (plus PCRE, built in); typical additions: `pdo` + driver (`pdo_mysql`, `pdo_pgsql`, `pdo_sqlite`), `intl` for `Formatter`/i18n, `openssl`, `fileinfo`, `dom`/`xml` for XML, `curl`, `json` (built in), and `apcu`/`redis` only for those cache/session drivers. Asset publishing needs a writable `web/assets` directory.
- **Composer packages** — `yiisoft/yii2` (^2.0.50+, latest 2.0.56), plus optional `yiisoft/yii2-bootstrap5` (UI), `yiisoft/yii2-debug` and `yiisoft/yii2-gii` (dev), `yiisoft/yii2-faker` (dev), and `yiisoft/yii2-queue`/`yiisoft/yii2-redis` (background jobs/cache). Dev testing: `codeception/codeception` with `codeception/module-yii2` (plus PHPUnit for pure unit tests) and `phpstan/phpstan`.
- **External services** — none for a basic app (SQLite works). Typical production: MySQL 8+/MariaDB 10.6+ or PostgreSQL 13+, optional Redis for cache/session/queue, `yii2-queue` with the DB driver (no Redis needed) or Redis/AMQP, Supervisor/systemd for `php yii queue/listen` and cron for `php yii <route>` jobs, SMTP for mail.
- **Dev machine (guidance, workload-dependent)** — 4 GB RAM minimum, 8 GB recommended with IDE, database, and Docker; 2+ GB free disk (vendor ~50–100 MB plus assets); `composer install` uses 512 MB–1 GB.
- **Production sizing (guidance)** — PHP-FPM workers roughly 20–50 MB RSS each; a small Yii 2 app fits in 1 GB RAM/1–2 vCPU and also runs on shared hosting for low traffic; database 512 MB–1 GB+; each `yii2-queue` worker 50–100 MB. Disk: app + vendor + `runtime/` logs/cache + `web/assets/`.
- **OS/architecture** — Linux, macOS, and Windows (native PHP or WSL2), x64/ARM64; Apache/Nginx + PHP-FPM or mod_php; Docker. `pcntl` is optional and only needed by long-running `yii2-queue` workers for signal handling (POSIX); the DB-driven queue can run via cron (`queue/run`) without it.
- **Caveats** — no official long-running runtime support (RoadRunner/FrankenPHP are not core); PHP 8.6+ is unsupported on 2.0, so stay on PHP 7.4–8.5 and keep 2.0.50+ patched; Yii3 (PHP 8.2+) is a separate package-based rewrite, not a drop-in dependency.

## Related notes

- `frameworks/php/yii2/syntax.md` — config, controllers, Active Record, migrations, behaviors, and testing syntax.
- `frameworks/php/yii2/strengths-and-weaknesses.md` — fit, support horizon, and trade-offs.
- `frameworks/php/codeigniter/purpose-and-work.md` — actively maintained lightweight MVC alternative.
- `frameworks/php/cakephp/purpose-and-work.md` — convention-heavy PHP alternative.
- `languages/php/syntax.md` — PHP 8.x syntax used in Yii 2 code.
