---
title: CodeIgniter Syntax
type: framework
status: draft
confidence: medium
sources:
  - https://codeigniter.com/user_guide/
  - https://codeigniter.com/user_guide/incoming/routing.html
  - https://codeigniter.com/user_guide/models/model.html
tags: [frameworks, php, codeigniter, syntax]
created: 2026-12-23
updated: 2026-12-23
---

# CodeIgniter syntax

CodeIgniter 4 is a lightweight PHP MVC framework: route files, controllers, `CodeIgniter\Model` gateways for basic CRUD, its own Query Builder, migrations/seeds, filters as middleware, `Config\*` classes, and the `spark` CLI. It targets PHP 8.2+ (CI 4.7.7 is the current release, late 2026) and keeps a small footprint that runs comfortably on shared hosting. APIs are usually built with `ResourceController`/`ResponseTrait`; validation, auth, and queues are lighter than in Laravel or Symfony.

## Brief history

- **2006–2011** — EllisLab releases CodeIgniter 1 (PHP 4-era MVC, tiny footprint, no Composer/namespaces); 2.x follows in 2011.
- **2014–2016** — The framework moves to community stewardship (BCIT, then the CodeIgniter Foundation); CodeIgniter 3 (2015) is the last EllisLab-led release and stays in maintenance.
- **2020** — CodeIgniter 4.0 (24 February) is a full rewrite: namespaces and Composer, PSR-4, `spark` CLI, filters, services, migrations/seeds, Entity classes, and a rewritten Model/Query Builder.
- **2021–today** — 4.1–4.7 add PHP 8 support, `ResponseTrait`/`ResourceController`, better testing traits, Shield auth (separate package); 4.6 adds PHP 8.4 support, 4.7 requires PHP 8.2+ and adds PHP 8.5 support. Small, active community; only the latest 4.x is maintained.

## Feature overview

- **Routing/MVC** — `app/Config/Routes.php` with `(:num)`/`(:segment)`/`(:any)` placeholders, groups, `resource()`/`presenter()` routes, `BaseController`, `ResourceController`, `ResponseTrait` for JSON API responses.
- **Data** — `CodeIgniter\Model` (thin Active Record gateway, no relations), Entity classes with casts, Query Builder, migrations/seeds, transactions, `DatabaseTestTrait`.
- **HTTP plumbing** — Filters (`before`/`after`) as middleware with aliases/globals, CSRF, secure headers, throttle, honeypot, invalidchars; `Request`/`Response` objects; views and helpers.
- **Platform** — `Config\Services`/`service()` service locator, typed `Config\*` classes, `.env`, `spark` generators (`make:controller`, `make:model`, `make:migration`), migrations/seeds, debug toolbar, `ENVIRONMENT` modes.

## Outline

Routes/controllers → filters/middleware → services/config → models/migrations → validation/errors → CLI/async → testing → cheat sheet → deliberately missing → pitfalls.

## Routes and controllers

```php
// app/Config/Routes.php
$routes->group('api/v1', ['filter' => 'api-auth'], static function ($routes) {
    $routes->get('orders', 'Orders::index');
    $routes->post('orders', 'Orders::create');
    $routes->get('orders/(:num)', 'Orders::show/$1');            // (:num), (:segment), (:any), or regex
    $routes->resource('invoices', ['controller' => 'Invoices']); // RESTful resource routes
});
```
```php
final class Orders extends BaseController
{
    use ResponseTrait;                                            // CodeIgniter\API\ResponseTrait
    public function show(int $id): ResponseInterface
        => $this->respond(model(OrderModel::class)->find($id) ?? throw new PageNotFoundException());
    public function create(): ResponseInterface
    {
        $rules = ['customer' => 'required|max_length[80]', 'total_cents' => 'required|integer|greater_than[0]'];
        if (! $this->validate($rules)) return $this->failValidationErrors($this->validator->getErrors());
        $id = model(OrderModel::class)->insert(['customer' => $this->request->getJSON(true)['customer'], 'total_cents' => 0]);
        return $this->respondCreated(['id' => $id]);
    }
}
```

`BaseController` exposes `$this->request`, `$this->response`, `$this->validate()`, `$this->validator`, and `$this->pager`. For JSON bodies use `$this->request->getJSON(true)` (assoc array) instead of `getPost()`.

## Filters (middleware)

```php
final class ApiAuth implements FilterInterface                           // app/Filters/ApiAuth.php
{
    public function before(RequestInterface $request, $arguments = null)
    {
        $token = $request->getHeaderLine('Authorization');
        if (!str_starts_with($token, 'Bearer ') || !service('authTokens')->isValid(substr($token, 7))) {
            return service('response')->setStatusCode(401)->setJSON(['error' => 'unauthorized']);   // short-circuit
        }
        return $request;                                          // continue to the route
    }
    public function after(RequestInterface $request, ResponseInterface $response, $arguments = null) { return $response; }
}
// app/Config/Filters.php: $aliases = ['api-auth' => ApiAuth::class, 'throttle' => Throttle::class];
// $globals before: ['csrf' => ['except' => ['api/*']], 'invalidchars' => ['except' => ['api/*']]];
// Route options: ['filter' => 'api-auth'] or ['filter' => 'role:admin'] (arguments after ':').
```

## Services, DI, and configuration

```php
// app/Config/Services.php — service locator, not constructor autowiring (controllers get no injected constructor args)
final class Services extends BaseService
{
    public static function orderService(bool $getShared = true): OrderService
    {
        if ($getShared) return static::getSharedInstance('orderService');
        return new OrderService(model(OrderModel::class), service('validation'));
    }
}
// Usage: service('orderService') / Config\Services::orderService(); config: config('Payments')->apiKey (.env: payments.apiKey=...)
```

## Models, migrations, and queries

```php
final class OrderModel extends Model
{
    protected $table = 'orders'; protected $primaryKey = 'id';
    protected $allowedFields = ['customer', 'total_cents', 'status', 'created_at'];
    protected $returnType = Order::class; protected $useTimestamps = true; protected $useSoftDeletes = true;
    protected $validationRules = ['customer' => 'required|max_length[80]', 'total_cents' => 'required|integer|greater_than[0]'];
    protected $beforeInsert = ['defaultStatus'];                  // model callbacks (afterFind, beforeUpdate, ...)
    protected function defaultStatus(array $data): array { $data['data']['status'] ??= 'open'; return $data; }
}
final class CreateOrders extends Migration                                 // app/Database/Migrations/
{
    public function up(): void
    {
        $this->forge->addField(['id' => ['type' => 'INT', 'auto_increment' => true], 'customer' => ['type' => 'VARCHAR', 'constraint' => 80],
            'total_cents' => ['type' => 'INT'], 'status' => ['type' => 'VARCHAR', 'constraint' => 20], 'created_at' => ['type' => 'DATETIME', 'null' => true]]);
        $this->forge->addKey('id', true); $this->forge->createTable('orders');
    }
    public function down(): void { $this->forge->dropTable('orders'); }
}
// Queries: model(OrderModel::class)->where('status', 'open')->findAll(); $m->save($data); $m->delete($id);
// Query Builder: $db->table('orders')->where('total_cents >', 100)->get()->getResultArray();
// Transactions: $db->transStart(); ... $db->transComplete();   Migrate: php spark migrate (and php spark db:seed OrderSeeder).
```

## Validation and errors

```php
$rules = ['customer' => 'required|max_length[80]', 'lines' => 'required',              // lines.*.quantity for nested fields
    'lines.*.quantity' => 'required|integer|greater_than[0]'];
if (! $this->validate($rules)) {
    return $this->failValidationErrors($this->validator->getErrors());   // ResponseTrait: structured error payload
}
// Manual validation: $v = service('validation'); $v->setRules($rules); if (! $v->run($data)) { $errors = $v->getErrors(); }
// Model rules run on insert/update; check $model->errors() when save()/insert() returns false.
// Errors: throw new PageNotFoundException() (404); return $this->response->setStatusCode(409)->setJSON(['error' => 'already shipped']).
// Config\Exceptions controls logging/ignoring; production hides stack traces when CI_ENVIRONMENT=production.
```

## CLI, background work, and concurrency

```php
final class PruneOrders extends BaseCommand                              // app/Commands/PruneOrders.php
{
    protected $group = 'Orders'; protected $name = 'orders:prune'; protected $description = 'Prune old orders';
    public function run(array $params) { model(OrderModel::class)->where('created_at <', date('Y-m-d', strtotime('-90 days')))->delete(); }
}
// php spark orders:prune (cron/systemd timer); php spark routes; php spark serve (dev-only).
// No queue or worker in the core: use a queue package/service or cron + spark commands; HTTP stays synchronous per request.
```

## Testing

```php
final class OrdersApiTest extends CIUnitTestCase
{
    use DatabaseTestTrait, FeatureTestTrait;
    protected $refresh = true; protected $namespace = 'App';
    public function testCreateOrder(): void
    {
        $result = $this->withBodyFormat('json')->post('/api/v1/orders', ['customer' => 'Ada', 'total_cents' => 100]);
        $result->assertStatus(201);
        $result->assertJSONFragment(['customer' => 'Ada']);
        $this->seeInDatabase('orders', ['customer' => 'Ada']);
    }
}
// FeatureTestTrait: get()/post()/withHeaders()/withSession()/withBodyFormat('json'); $result->assertOK/assertStatus/assertJSONFragment.
// DatabaseTestTrait: $refresh = true reseeds per test; configure the "tests" DB group (SQLite :memory: or MySQL/Postgres).
```

## Unique-syntax / API cheat sheet

| Feature | Syntax | Note |
|---|---|---|
| Route / group | `$routes->get('orders/(:num)', 'Orders::show/$1');`; `$routes->group('api/v1', ['filter' => 'api-auth'], fn ($routes) => ...);` | placeholders `(:num)`, `(:segment)`, `(:any)`; `resource()`/`presenter()`; filter args after `:` |
| Controller | `extends BaseController`; `use ResponseTrait;` | `$this->request`, `$this->validate()`, `$this->respond()`, `respondCreated()`, `failValidationErrors()`, `failNotFound()` |
| Filter | `implements FilterInterface { before($request, $args); after($request, $response, $args); }` | return a response from `before()` to short-circuit; `app/Config/Filters.php` `$aliases`/`$globals` (`csrf`, `invalidchars`, `secureheaders`, `throttle`) |
| Service / config | `service('orderService')` / `Config\Services::orderService()`; `config('Payments')->apiKey` | service locator; `.env` `payments.apiKey=...` |
| Model | `extends Model`; `$table`, `$allowedFields`, `$returnType`, `$validationRules`, `$useSoftDeletes` | `find()`, `findAll()`, `insert()`, `save()`, `delete()`, `paginate()`, `errors()` |
| Migration / Query Builder | `php spark make:migration CreateOrders`; `$this->forge->addField([...])`, `createTable('orders')`; `$db->table('orders')->where(...)->get()->getResultArray()` | `php spark migrate`; `down()` drops; bindings for user input |
| Test | `withBodyFormat('json')->post('/api/v1/orders', [...])->assertStatus(201)` | `FeatureTestTrait`, `DatabaseTestTrait` (`$refresh = true`) |

## Deliberately missing

- No queue/worker/event system or scheduler in core; background work is cron + spark commands or separate packages/services.
- No full ORM: `Model` is a thin gateway with no relationships or lazy/eager loading (joins and related data are manual Query Builder work), and there is no constructor-autowiring DI container — controllers resolve collaborators through `service()`/`Config\Services`.
- No admin panel, built-in auth UI, or WebSocket server in core; `codeigniter4/shield` is the official (separate) auth package.
- No core route attributes or auto-discovery: routes are registered in `app/Config/Routes.php`.

## Pitfalls worth internalizing

- **Filters are global by default for CSRF/invalidchars** — JSON API POSTs fail with 403 unless `api/*` is excluded from the `csrf` filter or CSRF is disabled for the group.
- **Route order matters** — a generic `orders/(:segment)` before `orders/(:num)` swallows the numeric route; place specific routes first.
- **`allowedFields` silently drops data** — fields missing from the list never reach the database; an empty list with `protectFields` on throws.
- **`getPost()` does not read JSON** — use `$this->request->getJSON(true)` (assoc) or `getRawInput()` for JSON bodies; form/JSON helpers are distinct.
- **Model validation errors are on the model** — `save()`/`insert()` returning false sets `$model->errors()`; `$this->validator` only reflects `$this->validate()`.
- **Query Builder escaping and soft deletes** — use bindings (`where('id', $id)`) or Query Builder methods (raw `query()` with interpolation is an injection); validation `is_unique` rules and unique indexes do not see soft-deleted rows the way you might expect, so design partial/unique indexes per database.
- **Production config** — `CI_ENVIRONMENT=production`, remove the `toolbar` filter, disable `display_errors`, set `baseURL`, make `writable/` writable; `spark serve` is development-only and migrations do not run automatically on deploy.
