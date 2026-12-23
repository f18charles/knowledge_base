---
title: Slim Syntax
type: framework
status: draft
confidence: medium
sources:
  - https://www.slimframework.com/docs/v4/
  - https://www.slimframework.com/docs/v4/concepts/middleware.html
  - https://github.com/slimphp/Slim/blob/4.x/CHANGELOG.md
tags: [frameworks, php, slim, syntax]
created: 2026-12-23
updated: 2026-12-23
---

# Slim syntax

Slim is a PHP micro-framework for small applications and APIs: a FastRoute-based router, PSR-7 request/response objects, a PSR-15 middleware pipeline, and optional PSR-11 container integration (PHP-DI is the usual choice). Everything else — validation, ORM, auth, templating — is added by you. Slim 4 (4.16.x as of late 2026, PHP 7.4–8.6) is the stable line; Slim 5 is still an early proof of concept, so examples below target Slim 4.

## Brief history

- **2010–2012** — Josh Lockhart releases Slim 1 and Slim 2 as a tiny RESTful micro-framework with its own request/response abstractions.
- **2015–2016** — Slim 3 adopts PSR-7 (`Request`/`Response`), a container abstraction, and route/group middleware.
- **2019** — Slim 4 rewrites around PSR-15 middleware, drops the bundled container (PHP-DI recommended), and adds `AppFactory`, `RoutingMiddleware`, `ErrorMiddleware`, and `BodyParsingMiddleware`.
- **2024–2026** — Slim 4 keeps a slow, stable cadence (4.13–4.16): PHP 8.4/8.5/8.6 support, security fixes for XML parsing and `_METHOD` overrides; Slim 5 remains under development and not production-ready.

## Feature overview

- **Routing** — FastRoute patterns with regex constraints (`{id:[0-9]+}`), named routes, route groups and prefixes (`RouteCollectorProxy`), route/group middleware, `RouteContext`.
- **HTTP** — PSR-7 (`slim/psr7` by default, any PSR-7 implementation works), PSR-15 middleware, `BodyParsingMiddleware` (JSON/form/XML), `MethodOverrideMiddleware`, `OutputBufferingMiddleware`, `ContentLengthMiddleware`, `CorsMiddleware`.
- **Architecture / not included** — `AppFactory::create()`, optional container (`AppFactory::setContainer`), invokable or `Class:method` controllers, `ErrorMiddleware` with custom handlers; no ORM, validation, auth, sessions, templating (Twig via `slim/twig-view`), queues, or events — pick standalone libraries.

## Outline

Bootstrap/routes → controllers/groups → DI/config → middleware → persistence → validation/errors → testing → cheat sheet → deliberately missing → pitfalls.

## Bootstrap and routing

```php
require __DIR__ . '/../vendor/autoload.php';               // public/index.php
$app = AppFactory::create();
$app->addBodyParsingMiddleware();                         // JSON/form/XML bodies -> getParsedBody()
$app->addRoutingMiddleware();
$app->addErrorMiddleware(displayErrorDetails: false, logErrors: true, logErrorDetails: true);  // outermost (LIFO)
$app->get('/orders/{id:[0-9]+}', function (Request $request, Response $response, array $args): Response {
    $order = $this->get(OrderRepository::class)->find((int) $args['id']);    // $this is the container inside closures
    if ($order === null) throw new HttpNotFoundException($request, 'Order not found');
    $response->getBody()->write(json_encode($order)); return $response->withHeader('Content-Type', 'application/json');
})->setName('orders.show');
$app->run();
```

`$app->add()` is LIFO (last added runs first), so add `ErrorMiddleware` last to make it outermost. `$app->addRoutingMiddleware()` must run before route-level middleware and handlers.

## Route groups and controllers

```php
$app->group('/api/v1', function (RouteCollectorProxy $group): void {        // Slim\Routing\RouteCollectorProxy
    $group->get('/orders', ListOrdersController::class);                    // invokable controller
    $group->post('/orders', CreateOrderController::class);
    $group->get('/orders/{id:[0-9]+}', ShowOrderController::class);
})->add(new RequireApiToken());
```
```php
final class ShowOrderController
{
    public function __construct(private readonly OrderRepository $orders) {}   // autowired by PHP-DI
    public function __invoke(Request $request, Response $response, array $args): Response
    {
        $order = $this->orders->find((int) $args['id']) ?? throw new HttpNotFoundException($request);
        $response->getBody()->write(json_encode($order, JSON_THROW_ON_ERROR));
        return $response->withHeader('Content-Type', 'application/json');
    }
}
```

Controllers are resolved through the container by class name (invokable) or `'OrderController:show'` string; array callables need the class to be constructible without container resolution, so invokable classes are the simplest style.

## DI and configuration

```php
// config/bootstrap.php — PHP-DI (DI\ContainerBuilder, DI\autowire())
$builder = new ContainerBuilder();
$builder->addDefinitions([
    PDO::class => fn () => new PDO(getenv('DATABASE_URL') ?: 'sqlite:' . __DIR__ . '/../var/app.db',
        options: [PDO::ATTR_ERRMODE => PDO::ERRMODE_EXCEPTION]),
    OrderRepository::class => autowire(OrderRepository::class),
]);
AppFactory::setContainer($builder->build());              // must be called before AppFactory::create()
// Config: read getenv()/$_ENV in a config file and inject values; avoid globals inside handlers.
```

## Middleware

```php
// PSR-15 interfaces: ResponseInterface, ServerRequestInterface, MiddlewareInterface, RequestHandlerInterface
final class RequireApiToken implements MiddlewareInterface
{
    public function process(ServerRequestInterface $request, RequestHandlerInterface $handler): ResponseInterface
    {
        $token = $request->getHeaderLine('Authorization');
        if (!str_starts_with($token, 'Bearer ')) {
            return new \Slim\Psr7\Response(401, ['Content-Type' => 'application/json'], '{"error":"unauthorized"}');
        }
        return $handler->handle($request->withAttribute('api_token', substr($token, 7)));   // pass data downstream
    }
}
// Global: $app->add(new RequireApiToken());   Route/group: ->add(new RequireApiToken());   Order still LIFO.
```

## Persistence with PDO

```php
final class OrderRepository
{
    public function __construct(private readonly PDO $pdo) {}
    public function find(int $id): ?array
    {
        $stmt = $this->pdo->prepare('SELECT id, customer_name, total_cents FROM orders WHERE id = :id');
        $stmt->execute(['id' => $id]); return $stmt->fetch(PDO::FETCH_ASSOC) ?: null;
    }
    public function create(string $name, int $cents): int
    {
        $this->pdo->prepare('INSERT INTO orders (customer_name, total_cents) VALUES (:n, :t)')->execute(['n' => $name, 't' => $cents]);
        return (int) $this->pdo->lastInsertId();                 // always prepared statements, never string interpolation
    }
}
// Alternatives: Doctrine ORM/DBAL, Eloquent standalone (illuminate/database), or plain PDO with a repository layer.
```

## Validation and errors

```php
// No validator ships with Slim: use symfony/validator, respect/validation, or explicit checks in a handler.
$data = (array) $request->getParsedBody();
if (trim((string) ($data['customer_name'] ?? '')) === '' || !is_int($data['total_cents'] ?? null) || $data['total_cents'] <= 0) {
    throw new HttpBadRequestException($request, 'customer_name and positive total_cents are required');
}
$errorMiddleware = $app->addErrorMiddleware(false, true, true);     // map domain errors to a consistent JSON envelope
$errorMiddleware->setDefaultErrorHandler(function (Request $request, Throwable $e) use ($app) {
    $status = match (true) { $e instanceof DomainConflictException => 409, $e instanceof HttpNotFoundException => 404,
        $e instanceof HttpBadRequestException => 400, default => 500 };
    $response = $app->getResponseFactory()->createResponse($status);
    $response->getBody()->write(json_encode(['error' => $status === 500 ? 'Internal error' : $e->getMessage()]));
    return $response->withHeader('Content-Type', 'application/json');
});
// Specialized exceptions: HttpBadRequest/Unauthorized/Forbidden/NotFound/MethodNotAllowed/Gone/NotImplementedException.
```

## Async and concurrency

Slim is synchronous per request like any PHP-FPM app: no queues, jobs, or event loop in the framework. Background work goes to a worker (Symfony Messenger, Redis queue + worker, cron, or a broker). Long-running runtimes (FrankenPHP/RoadRunner/Swoole adapters) exist as community integrations, not Slim features; keep handlers stateless and avoid request data in singletons.

## Testing

```php
final class ShowOrderTest extends TestCase
{
    public function testMissingOrderReturns404(): void
    {
        $builder = new ContainerBuilder();
        $builder->addDefinitions([OrderRepository::class => fn () => new FakeOrderRepository(null)]);
        AppFactory::setContainer($builder->build());          // reset in tearDown() to isolate tests
        $app = AppFactory::create();
        $app->addRoutingMiddleware(); $app->addErrorMiddleware(false, true, true);
        (require __DIR__ . '/../../routes/api.php')($app);    // route file returns a callable registering routes
        $request = (new ServerRequestFactory())->createServerRequest('GET', '/api/v1/orders/42');
        $response = $app->handle($request);                   // no HTTP server needed
        $this->assertSame(404, $response->getStatusCode());
    }
}
// POST JSON: request with Content-Type: application/json + StreamFactory body; BodyParsingMiddleware parses it.
```

## Unique-syntax / API cheat sheet

| Feature | Syntax | Note |
|---|---|---|
| Route | `$app->get('/orders/{id:[0-9]+}', handler)->setName('orders.show');` | FastRoute regex constraints; `[{id}]` optional parts |
| Controller | `final class ShowOrderController { public function __invoke(Request $r, Response $res, array $args) }` | resolvable from container; or `'Class:method'`; `$args` holds route placeholders |
| Middleware | `implements MiddlewareInterface { process($request, $handler): ResponseInterface }` | `return $handler->handle($request)`; LIFO order; global/group/route `->add()` |
| Stack order | BodyParsing → Routing → Error (added in that order) | Error must be outermost; Routing before route middleware |
| Body parsing | `$request->getParsedBody()`; `$app->addBodyParsingMiddleware()` | JSON/form/XML when Content-Type matches |
| Container | `AppFactory::setContainer($container)` before `AppFactory::create()` | PHP-DI autowiring; `$this->get()` in route closures |
| Error / test | `throw new HttpNotFoundException($request)`; `$errorMiddleware->setDefaultErrorHandler(fn)`; `$app->handle($request)` | specialized exceptions + custom JSON envelope; no server needed, reset static container per test |

## Deliberately missing

- No ORM, query builder, or migrations (PDO, Doctrine, Eloquent standalone are separate).
- No validation, auth/authorization, CSRF, rate limiting, or sessions in the core (separate libraries/middleware).
- No templating engine (Twig via `slim/twig-view`), no queue/async/event system, and no built-in DI container (PHP-DI is a recommendation; you can run without one).
- No auto-discovery/convention layer: every route, middleware, and service definition is explicit.

## Pitfalls worth internalizing

- **Middleware order is LIFO** — the last `$app->add()` runs first; add `ErrorMiddleware` last and `RoutingMiddleware` before route middleware, or errors/404s bypass your handler.
- **Static `AppFactory` container** — `setContainer()` persists for the PHP process; reset it between tests and call it before `create()`.
- **`getParsedBody()` returns null** — without `BodyParsingMiddleware` or a matching `Content-Type`, JSON/form bodies are empty; `$_POST` is not the PSR-7 way.
- **`$this->get()` in closures and raw PDO exceptions** — route closures are bound to the container (static closures or `fn` used outside that binding lose `$this`); map `PDOException`/domain exceptions to safe JSON and never expose `displayErrorDetails: true` in production.
- **Route regex is unanchored by FastRoute** — `{id:[0-9]+}` matches partially unless anchored; non-matching methods surface as 405, not 404.
- **No CSRF/session/auth by default and slow maintenance** — session forms need Slim-CSRF/Slim-Session or equivalent and APIs need token/JWT middleware you add yourself; pin `slim/slim` and review PSR-7/PSR-15 package majors separately.
