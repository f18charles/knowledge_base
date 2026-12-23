---
title: CakePHP Syntax
type: framework
status: draft
confidence: medium
sources:
  - https://book.cakephp.org/5/en/index.html
  - https://book.cakephp.org/5/en/controllers.html
  - https://book.cakephp.org/5/en/orm.html
tags: [frameworks, php, cakephp, syntax]
created: 2026-12-23
updated: 2026-12-23
---

# CakePHP syntax

CakePHP 5 is a convention-over-configuration, full-stack PHP MVC framework: routes in `config/routes.php`, controllers using `fetchTable()`, a Table/Entity ORM with validation and application rules, PHP-template views with helpers (`FormHelper`, `HtmlHelper`), a middleware queue, the `bin/cake` console with `bake` code generation, and official Authentication/Authorization plugins. CakePHP 5 (5.0 in 2023, 5.4 in 2026) requires PHP 8.1+, uses strict types and named arguments, and added an opt-in built-in PSR-11 container in 5.4 (league/container remains the default).

## Brief history

- **2005–2013** — CakePHP 1 is created as a Rails-inspired PHP framework (conventions, scaffolding, ORM); 1.2/1.3 establish the console and helpers. CakePHP 2 modernizes PHP 5 support and becomes a popular full-stack choice for agencies and admin apps.
- **2014–2019** — CakePHP 3 (2014/2015) rewrites the ORM, adopts Composer/PSR-4, and adds the PSR-7-based HTTP layer; CakePHP 4 (2019) requires PHP 7.2+, adds typed properties and the Authentication/Authorization plugins; **5.0** (2023, PHP 8.1+) drops deprecated APIs, tightens types/named arguments, improves ORM and testing traits (5.1 in 2024).
- **2025–today** — 5.2–5.4 expand ORM/queue/plugin features and add `Cake\Container` as an opt-in built-in PSR-11 container (5.4); the 5.x line is actively maintained.

## Feature overview

- **MVC** — `config/routes.php` (scopes, `connect`, `resources`, pass/patterns/methods, JSON/XML extensions), controllers extending `AppController`, PHP-template views with helpers, layouts, elements, cells, `JsonView`/`XmlView` for APIs.
- **ORM** — `Cake\ORM\Table` + `Entity`, `belongsTo`/`hasMany`/`belongsToMany`, `contain()` eager loading, behaviors (`Timestamp`, `Tree`, `CounterCache`, `Translate`), `validationDefault()` + `buildRules()`, pagination.
- **Platform/security** — middleware queue in `src/Application.php`, PSR-11 container (`league/container`, or `Cake\Container` via `App.container => 'cake'`), plugins (Authentication, Authorization, Migrations, Queue, DebugKit), `bake` scaffolding, events, caching, i18n; CSRF middleware, `Security` component, policies, password hashing.

## Outline

Routes/controllers → middleware → container/DI → ORM tables/entities → migrations/queries → validation/errors → console/async → testing → cheat sheet → deliberately missing → pitfalls.

## Routes and controllers

```php
// config/routes.php
$routes->scope('/api/v1', function (RouteBuilder $builder): void {
    $builder->setExtensions(['json']);                                          // /api/v1/orders.json
    $builder->connect('/orders/{id}', ['controller' => 'Orders', 'action' => 'view'])
        ->setPass(['id'])->setPatterns(['id' => '[0-9]+'])->setMethods(['GET']);
    $builder->resources('Orders');                                              // RESTful route set (index/add/view/edit/delete)
});
```
```php
final class OrdersController extends AppController
{
    public function view(int $id): void
    {
        $order = $this->fetchTable('Orders')->find()->where(['Orders.id' => $id])->contain(['Customers'])->firstOrFail();
        $this->set(compact('order'));
        $this->viewBuilder()->setClassName('Json')->setOption('serialize', ['order']);   // JsonView renders JSON
    }
    public function add(): ?Response
    {
        $table = $this->fetchTable('Orders'); $order = $table->newEmptyEntity();
        if (! $this->request->is('post')) return null;
        $order = $table->patchEntity($order, $this->request->getData());
        if ($table->save($order)) return $this->response->withStatus(201);         // JSON view serializes the entity
        return $this->response->withStatus(422)->withType('application/json')->withStringBody(json_encode(['message' => 'Validation failed', 'errors' => $order->getErrors()]));
    }
}
```

`firstOrFail()` throws `RecordNotFoundException` (rendered as 404); `request->getData()` reads JSON/form bodies; `patchEntity()` only sets `_accessible` fields unless listed as the third argument.

## Middleware

```php
// src/Application.php — the middleware queue runs in order around every request
public function middleware(MiddlewareQueue $middlewareQueue): MiddlewareQueue
{
    return $middlewareQueue
        ->add(new ErrorHandlerMiddleware(Configure::read('Error')))
        ->add(new AssetMiddleware())->add(new RoutingMiddleware($this))->add(new BodyParserMiddleware())
        ->add(new AuthenticationMiddleware($this))
        ->add(new AuthorizationMiddleware($this));                 // cakephp/authentication + authorization plugins
}
// Custom middleware: PSR-15 process(ServerRequestInterface $request, RequestHandlerInterface $handler): ResponseInterface; hooks: beforeFilter/afterFilter/beforeRender.
```

## Container and configuration

```php
// src/Application.php — register application services (PSR-11 container; addShared() for singletons)
public function services(ContainerInterface $container): void
{
    $container->add(BillingService::class); $container->add(OrderRepositoryInterface::class, OrderRepository::class);
    $container->addShared(AuditLoggerInterface::class, fn () => new FileAuditLogger(Configure::read('App.auditPath')));
}
// config/app.php reads env('APP_*'); config/app_local.php holds local overrides (git-ignored). CakePHP 5.4+ can switch to
// the built-in auto-wiring container via 'App' => ['container' => 'cake']; league/container stays the default.
```

## ORM tables and entities

```php
final class OrdersTable extends Table
{
    public function initialize(array $config): void
    {
        $this->setTable('orders'); $this->addBehavior('Timestamp');
        $this->belongsTo('Customers', ['foreignKey' => 'customer_id', 'joinType' => 'INNER']);
        $this->hasMany('OrderLines', ['foreignKey' => 'order_id']);
    }
    public function validationDefault(Validator $validator): Validator
    {
        return $validator->notEmptyString('customer')->maxLength('customer', 80)
            ->integer('total_cents')->greaterThanOrEqual('total_cents', 1);
    }
    public function buildRules(RulesChecker $rules): RulesChecker
    {
        $rules->add($rules->existsIn('customer_id', 'Customers'), ['errorField' => 'customer_id']);
        return $rules;
    }
}
final class Order extends Entity
{
    protected array $_accessible = ['customer_id' => true, 'customer' => true, 'total_cents' => true, 'order_lines' => true, '*' => false];
}
// Queries: $table->find()->where([...])->contain(['Customers' => ['OrderLines']])->all();
// Writes: $table->save($order); $table->saveOrFail($order); $table->delete($order); $order->getErrors();
// Migrations: bin/cake migrations migrate   (bake migration CreateOrders; AbstractMigration::change() uses $this->table('orders')).
```

## Validation and errors

```php
// Validation = field-level rules in Table::validationDefault(); application rules = buildRules()/RulesChecker (DB-aware).
if (! $table->save($order)) {
    $errors = $order->getErrors();                                   // ['customer' => ['_empty' => '...'], ...]
    return $this->response->withStatus(422)->withType('application/json')->withStringBody(json_encode(['errors' => $errors]));
}
// API exceptions: throw new NotFoundException('Order not found'); throw new ForbiddenException(); throw new BadRequestException('Invalid payload');
// Error rendering: ErrorHandlerMiddleware + ErrorController; customize error templates or return JSON envelopes from actions.
// CSRF: CsrfProtectionMiddleware on web routes; JSON APIs typically skip CSRF and use token/policy authorization.
```

## Console commands and background work

```php
// src/Command/PruneOrdersCommand.php — bin/cake orders:prune (extends Cake\Command\Command)
final class PruneOrdersCommand extends Command
{
    public function execute(Arguments $args, ConsoleIo $io): int
    {
        $count = $this->fetchTable('Orders')->deleteAll(['created <' => new DateTimeImmutable('-90 days')]);
        $io->out("Deleted $count orders"); return static::CODE_SUCCESS;
    }
}

// Console: bin/cake bake all Orders; bin/cake migrations migrate; bin/cake routes; bin/cake cache clear_all. Async: HTTP is synchronous;
// use the cakephp/queue plugin (Redis/DB) + bin/cake queue worker under cron/supervisor; no websockets in core.
```

## Testing

```php
final class OrdersControllerTest extends TestCase
{
    use IntegrationTestTrait;
    protected array $fixtures = ['app.Orders', 'app.Customers'];
    public function testViewReturnsJson(): void
    {
        $this->get('/api/v1/orders/1.json');
        $this->assertResponseOk(); $this->assertContentType('application/json'); $this->assertResponseContains('"customer"');
    }
}
// IntegrationTestTrait: get()/post()/assertResponseOk()/assertResponseCode()/assertResponseContains(); fixtures roll back via TransactionStrategy.
```

## Unique-syntax / API cheat sheet

| Feature | Syntax | Note |
|---|---|---|
| Route | `$builder->connect('/orders/{id}', ['controller' => 'Orders', 'action' => 'view'])->setPass(['id'])->setPatterns(['id' => '[0-9]+']);` | `setMethods`, `resources('Orders')`, `setExtensions(['json'])` |
| Controller | `extends AppController`; `$this->fetchTable('Orders')`; `$this->set(compact('orders'))` | `$this->request->getData()`, `$this->paginate()`, `$this->response` |
| JSON view | `$this->viewBuilder()->setClassName('Json')->setOption('serialize', ['orders']);` | serializes view variables; needs no template |
| Middleware / container | `src/Application::middleware(MiddlewareQueue $q)` (`ErrorHandler`, `Routing`, `BodyParser`, `Authentication`, `Authorization`); `services(ContainerInterface $c)` with `add()`/`addShared()` | PSR-15-style queue order matters; league/container default, `Cake\Container` opt-in 5.4 (`App.container => 'cake'`) |
| ORM | `extends Table`; `initialize()`, `belongsTo`/`hasMany`, `validationDefault()`, `buildRules()`; `extends Entity`; `protected array $_accessible = [...]` | behaviors (`Timestamp`, `Tree`), `contain()`, `firstOrFail()`; `newEmptyEntity()`, `patchEntity()`, `getErrors()` |
| Console / bake | `bin/cake bake all Orders`; `bin/cake migrations migrate`; `Command` + `execute()` | `bin/cake routes`, `cache clear_all`; `cakephp/queue` plugin for jobs |
| Test | `$this->get('/api/v1/orders/1.json'); $this->assertResponseOk(); $this->assertContentType('application/json');` | `IntegrationTestTrait`, `$fixtures`, transaction fixture strategy |

## Deliberately missing

- No queue, scheduler, or websocket server in the core; `cakephp/queue`, cron, and external services are separate, and there is no maintained admin panel/CRUD dashboard (`bake` generates app-owned CRUD views).
- No full-page SPA framework or component model; views are PHP templates with helpers (Twig via plugin only).
- No native PHP 8 attributes routing in core: routes are configured imperatively in `config/routes.php`.
- No constructor-autowired controller DI by default: controllers are created by the framework and services are resolved from the container explicitly.

## Pitfalls worth internalizing

- **`_accessible` is strict in CakePHP 5** — fields not listed are silently dropped by `patchEntity()`/`newEntity()`; `'*' => true` opens mass assignment broadly.
- **Validation vs application rules** — `validationDefault()` checks shape/types; `buildRules()`/`existsIn`/`isUnique` hit the database. A failed rule sets `$entity->getErrors()` but may not be obvious from `save()` alone; use `saveOrFail()` when you want an exception.
- **Missing `contain()` = N+1** — associations are lazy; eager-load with `contain()` and `disableAutoFields()`/`select()` for large tables.
- **JsonView needs view variables** — `serialize` only includes variables passed via `set()`; forgetting `set(compact('order'))` produces an empty body or error, and entities must be visible in serialized fields.
- **Middleware order and CSRF** — `RoutingMiddleware` must run before route-specific middleware and `ErrorHandlerMiddleware` must be outermost; API scopes typically skip `CsrfProtectionMiddleware` or POST/PUT/DELETE fail with 400 without a token.
- **Migrations, schema cache, and conventions** — models cache column metadata in `tmp/cache` (clear with `bin/cake cache clear_all`/`orm_cache clear` after migrations); controller `OrdersController` ↔ `OrdersTable` ↔ `Order` naming is load-bearing, so renaming one without the others breaks `fetchTable()`/routing.
