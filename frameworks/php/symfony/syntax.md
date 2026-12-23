---
title: Symfony Syntax
type: framework
status: draft
confidence: medium
sources:
  - https://symfony.com/doc/7.x/index.html
  - https://symfony.com/doc/7.x/controller.html
  - https://symfony.com/doc/7.x/service_container.html
tags: [frameworks, php, symfony, syntax]
created: 2026-12-23
updated: 2026-12-23
---

# Symfony syntax

Symfony is a component-first PHP framework: HTTP kernel and routing, controllers, a compiled service container with autowiring, attributes for routes/validation/security, Twig, Doctrine ORM, Messenger, and a console. Symfony 7 (7.0 November 2023 → 7.4 LTS November 2025) requires PHP 8.2+ and uses PHP 8 attributes as the default configuration style; Symfony 8 (November 2025) moves to PHP 8.4+. Code below is Symfony 7.

## Brief history

- **2005–2011** — Fabien Potencier releases Symfony 1; Symfony 2 (2011) rebuilds it on reusable, Composer-installed components (HttpFoundation, HttpKernel, Routing, Console, EventDispatcher).
- **2015–2019** — Symfony 3 (2015) and 4 (2017) trim legacy; Symfony Flex (2017) adds recipes and a minimal skeleton; 5.0 (2019) modernizes services and PHP requirements.
- **2021–2023** — 6.0 (2021) requires PHP 8.0 and pushes attributes over annotations; 6.4 LTS (November 2023); **7.0** (November 2023) requires PHP 8.2, drops legacy layers, adds native lazy objects and typed improvements.
- **2024–today** — 7.1–7.3 add `#[MapRequestPayload]` refinements, `#[Autowire]`/`#[AutowireLocator]`, improved AssetMapper/Importmap, Twig/UX updates; 7.4 LTS (November 2025) is the long-support line alongside Symfony 8 on PHP 8.4+. Yearly minors in May/November, LTS every two years with three years of support; Laravel, Drupal, and API Platform build on Symfony components.

## Feature overview

- **HTTP/controllers** — `AbstractController`, attribute routing (`#[Route]`), `Request`/`Response`, `#[MapRequestPayload]`/`#[MapQueryString]`, `#[IsGranted]`, `JsonResponse`, Twig.
- **DI/config** — compiled container, autowiring/autoconfiguration, `services.yaml`, attributes (`#[Autowire]`, `#[AsAlias]`, `#[AsDecorator]`, `#[AsEventListener]`, `#[AsCommand]`, `#[AsMessageHandler]`), env/secret config.
- **Data/async** — Doctrine ORM entities with attributes, repositories, DQL/QueryBuilder, migrations, fixtures/Foundry; Messenger (sync/Doctrine/Redis/AMQP), event dispatcher, rate limiter, mailer, serializer, validator, HttpClient, Workflow, Security, Runtime (FrankenPHP/RoadRunner).

## Outline

Routing/controllers → DI/config → Doctrine/migrations → validation/errors → events/security → Messenger/async → testing → cheat sheet → missing → pitfalls.

## Routing and controllers

```php
#[Route('/api/v1/orders', name: 'api_orders_', format: 'json')]
final class OrderController extends AbstractController
{
    public function __construct(private readonly OrderService $orders) {}     // autowired from the container
    #[Route('/{id}', name: 'show', methods: ['GET'], requirements: ['id' => '\d+'])]
    public function show(int $id): JsonResponse
        => $this->json($this->orders->find($id) ?? throw $this->createNotFoundException(), context: ['groups' => ['order:read']]);
    #[Route('', name: 'create', methods: ['POST'])]
    public function create(#[MapRequestPayload] StoreOrderRequest $payload): JsonResponse
    {
        return $this->json($this->orders->create($payload), 201);              // 422 on validation failure
    }
}
```

`config/routes.yaml` or attributes both work; attributes are the default in Symfony 7. Route parameters are converted to controller argument types automatically.

## DI and configuration

```yaml
# config/services.yaml — defaults apply to everything under src/
services:
    _defaults: { autowire: true, autoconfigure: true }
    App\: { resource: '../src/' }
    App\Orders\InvoiceRenderer:
        arguments: { $storage: '@App\Orders\Storage\S3Storage', $retries: '%env(int:INVOICE_RETRIES)%' }
```
```php
final class ReportService
{
    public function __construct(private readonly BillingClient $billing,       // autowired by type
        #[Autowire('%kernel.project_dir%')] private readonly string $projectDir,
        #[Autowire(service: 'app.tax_billing_client')] BillingClient $taxBilling) {}
}
// Also #[AsAlias], #[AsDecorator], #[AsTaggedItem]; services are private and resolved lazily when injected.
// Env in .env/.env.local; encrypted prod secrets live in config/secrets/{env} (bin/console secrets:set).
```

## Doctrine ORM and migrations

```php
#[ORM\Entity(repositoryClass: OrderRepository::class)] #[ORM\Table(name: 'orders')]
class Order
{
    #[ORM\Id, ORM\GeneratedValue, ORM\Column] private ?int $id = null;
    #[ORM\Column(length: 80)] private string $customerName;
    #[ORM\Column(type: Types::DECIMAL, precision: 18, scale: 2)] private string $total;
    #[ORM\ManyToOne(inversedBy: 'orders')] #[ORM\JoinColumn(nullable: false, onDelete: 'RESTRICT')] private Customer $customer;
}
final class OrderRepository extends ServiceEntityRepository
{
    public function __construct(ManagerRegistry $registry) { parent::__construct($registry, Order::class); }
    public function paginate(int $page): array
    {
        return $this->createQueryBuilder('o')->join('o.customer', 'c')->addSelect('c')   // eager fetch: avoids N+1
            ->orderBy('o.createdAt', 'DESC')->setFirstResult(($page - 1) * 20)->setMaxResults(20)->getQuery()->getResult();
    }
}
// Writes: $em->persist($order); $em->flush(); Transactions: $em->wrapInTransaction(fn () => ...)
// Schema: bin/console make:migration && bin/console doctrine:migrations:migrate (AbstractMigration::up()/down()).
```

## Validation and errors

```php
final class StoreOrderRequest
{
    #[Assert\NotBlank, Assert\Length(max: 80)] public string $customerName = '';
    #[Assert\Positive] public string $total = '0';
    #[Assert\Count(min: 1)] #[Assert\Valid] public array $lines = [];      // nested DTO validation
}
// #[MapRequestPayload] deserializes + validates; failures return 422 with the violation list (manual: $validator->validate($dto)).
#[AsEventListener(event: KernelEvents::EXCEPTION)]
final class DomainExceptionListener
{
    public function __invoke(ExceptionEvent $event): void
    {
        $e = $event->getThrowable();
        if (!$e instanceof DomainException) return;                        // default handling for the rest
        $event->setResponse(new JsonResponse(['error' => $e->getMessage()], 409));
    }
}
// HttpExceptions: throw new NotFoundHttpException(), BadRequestHttpException(), ConflictHttpException().
```

## Events, security, and middleware

```php
#[AsEventListener(event: KernelEvents::REQUEST, priority: 10)]
final class TenantListener
{
    public function __invoke(RequestEvent $event): void
    {
        $tenant = $event->getRequest()->headers->get('X-Tenant');         // kernel.request/response/exception = middleware hooks
        if ($tenant === null) { $event->setResponse(new JsonResponse(['error' => 'tenant required'], 400)); return; }
        TenantContext::set($tenant);
    }
}
// Security lives in config/packages/security.yaml: firewalls: { api: { stateless: true, jwt: ~ } }
// Controller checks: #[IsGranted('ROLE_ADMIN')] or $this->denyAccessUnlessGranted('order:manage').
```

## Messenger, async, and console

```php
final readonly class ShipOrder { public function __construct(public int $orderId) {} }
#[AsMessageHandler]
final class ShipOrderHandler
{
    public function __construct(private readonly ShippingService $shipping) {}
    public function __invoke(ShipOrder $message): void { $this->shipping->ship($message->orderId); }  // idempotent
}
// Dispatch: $bus->dispatch(new ShipOrder($order->getId()));  messenger.yaml maps ShipOrder to a transport.
// Worker: php bin/console messenger:consume async --time-limit=3600   (Supervisor/systemd keeps it running)
#[AsCommand(name: 'app:orders:prune')] final class PruneOrdersCommand extends Command
{
    protected function execute(InputInterface $input, OutputInterface $output): int { return Command::SUCCESS; }
}
```

## Testing

```php
final class OrderControllerTest extends WebTestCase
{
    public function testCreateOrderReturns201(): void
    {
        $client = static::createClient();
        $client->request('POST', '/api/v1/orders', server: ['CONTENT_TYPE' => 'application/json', 'HTTP_ACCEPT' => 'application/json'],
            content: json_encode(['customerName' => 'Ada', 'total' => '10.00', 'lines' => [['sku' => 'A1', 'quantity' => 1]]]));
        self::assertResponseStatusCodeSame(201);
    }
}
// KernelTestCase boots the container for service tests; separate test DB, Foundry fixtures, dama/doctrine-test-bundle for rollback, loginUser() for auth, MockHttpClient for HTTP.
```

## Unique-syntax / API cheat sheet

| Feature | Syntax | Note |
|---|---|---|
| Route / controller | `#[Route('/orders/{id}', methods: ['GET'], requirements: ['id' => '\d+'])]`; `extends AbstractController`; `$this->json($data, 201)` | class prefix + method routes; `createNotFoundException()`, `denyAccessUnlessGranted()` |
| Payload / query mapping | `#[MapRequestPayload] StoreOrderRequest $payload`; `#[MapQueryString] ListOrdersQuery $q` | deserializes + validates; 422 on violations |
| DI | constructor type-hints; `#[Autowire('%param%')]`, `#[Autowire(service: 'id')]` | autowire/autoconfigure in `services.yaml`; services private by default |
| Service attributes | `#[AsAlias]`, `#[AsDecorator]`, `#[AsEventListener]`, `#[AsCommand]`, `#[AsMessageHandler]` | autoconfigured via `_defaults: autoconfigure: true` |
| Entity / repository | `#[ORM\Entity]`, `#[ORM\Column]`, `#[ORM\ManyToOne]`; `extends ServiceEntityRepository`, `createQueryBuilder('o')` | PHP attributes; `->getQuery()->getResult()`; join-fetch to avoid N+1 |
| Migration / validation | `bin/console make:migration`; `doctrine:migrations:migrate`; `#[Assert\NotBlank]`, `#[Assert\Positive]`, `#[Assert\Valid]` | `AbstractMigration::up()/down()`; `symfony/validator`, `ValidationFailedException` |
| Messenger | `#[AsMessageHandler]`; `$bus->dispatch(new ShipOrder($id))`; `messenger:consume async` | transport per message class in `messenger.yaml` |

## Deliberately missing

- No built-in admin generator or starter CRUD UI, and no built-in ORM; EasyAdmin, Sonata, API Platform, and Doctrine are separate packages you install and configure.
- No single canonical directory structure or SPA starter kit; Flex recipes/bundles decide layout and front end (Twig+AssetMapper, Encore, Inertia, API Platform) is chosen per project.
- No persistent worker model in the default runtime; FrankenPHP/RoadRunner worker modes are opt-in and require kernel reset discipline.

## Pitfalls worth internalizing

- **Too many configuration styles** — YAML, PHP, attributes, and env vars all configure services; pick attribute-first for app code and YAML for infra, and document the split.
- **Doctrine identity map, N+1, and `flush()`** — associations are lazy by default (`join` + `addSelect` for lists, `clear()` in batch loops to bound memory); one `flush()` writes all pending managed entities, so avoid it in loops and use `wrapInTransaction`.
- **Service container compilation and autoconfigure magic** — private services cannot be fetched with `$container->get()` at runtime (inject them or expose aliases; run `bin/console lint:container` in CI); `_defaults` and Flex recipes wire tags/listeners you may not know about.
- **Validation only where you invoke it** — `#[MapRequestPayload]` validates DTOs, entities do not validate automatically; add `#[Assert\*]` + explicit `$validator->validate()` when needed.
- **Cache and env in production** — `APP_ENV=prod` with `cache:clear`/`cache:warmup`; changing env vars or YAML requires cache rebuild, and `APP_DEBUG=1` leaks stack traces.
- **Migrations vs entity changes** — `doctrine:schema:update` is for dev only; production schema changes go through reviewed migrations and `doctrine:migrations:migrate --no-interaction`.
