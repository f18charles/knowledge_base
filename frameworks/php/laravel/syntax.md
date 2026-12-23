---
title: Laravel Syntax
type: framework
status: draft
confidence: medium
sources:
  - https://laravel.com/docs/12.x
  - https://laravel.com/docs/12.x/lifecycle
  - https://laravel.com/docs/12.x/releases
tags: [frameworks, php, laravel, syntax]
created: 2026-12-23
updated: 2026-12-23
---

# Laravel syntax

Laravel is a batteries-included PHP web framework (MVC + API) built around expressive routing, the Eloquent ORM, Blade templates, a service container, queues, events, validation, and first-party packages. Laravel 11/12 require PHP 8.2+ and use a slim skeleton: `bootstrap/app.php` configures routing, middleware, and exceptions instead of `app/Http/Kernel.php`. Code below follows Laravel 11/12 idioms (Pest, FormRequests, typed Eloquent casts, `routes/console.php` scheduling).

## Brief history

- **2011** — Taylor Otwell releases Laravel 1 as a CodeIgniter-inspired MVC framework; 2013 Laravel 4 rebuilds it on Symfony components and Composer.
- **2015–2019** — Laravel 5 brings the current directory layout and service providers; Laravel 6 (2019) adopts semantic versioning and adds LTS releases.
- **2020–2023** — 7 (Blade components), 8 (models directory, job batching, anonymous migrations), 9 (PHP 8, anonymous stubs), 10 (typed stubs, invokable validation rules, native column modifying).
- **2024–2025 (Laravel 11/12)** — 11: PHP 8.2+, slim skeleton, `bootstrap/app.php` replaces HTTP/Console kernels, health endpoint `/up`, `php artisan install:api` for Sanctum, per-second rate limiting; 12: refreshed React/Vue/Livewire starter kits with Inertia 2 and Wayfinder, updated Symfony/Carbon dependencies, continued first-party ecosystem (Octane, Horizon, Reverb, Pulse, Cloud).
- **Today** — yearly Q1 major releases with ~2 years of bug/security support; LTS-style support is offered through ecosystem partners (Forge/Cloud) rather than a separate LTS train.

## Feature overview

- **HTTP/MVC** — `routes/web.php` + `routes/api.php` (`install:api`), route groups, resource controllers, invokable controllers, implicit route model binding, middleware, Blade templates and components.
- **Data/validation/auth** — Eloquent models, relationships, casts, accessors, soft deletes, observers, migrations, factories, seeders, pagination, Redis/database cache; FormRequests and validation rules, API Resources, Sanctum tokens, session auth, policies/gates, Fortify, Socialite.
- **Async/ops** — queues (database/Redis/SQS), Horizon, events/listeners, notifications, broadcasting/Reverb, scheduler in `routes/console.php`, Octane, Pint, Telescope, Pulse.

## Outline

Routes/controllers → `bootstrap/app.php` → DI/config/providers → Eloquent/migrations → middleware → validation/errors → queues/events/scheduling → testing → cheat sheet → deliberately missing → pitfalls.

## Routes and controllers

```php
// routes/api.php  (php artisan install:api adds Sanctum + this file)
Route::middleware('auth:sanctum')->prefix('v1')->group(function () {
    Route::get('/orders', [OrderController::class, 'index']);
    Route::apiResource('orders', OrderController::class)->except(['edit', 'create']);
    Route::get('/orders/{order}/invoice', InvoiceController::class);   // invokable controller
});
```
```php
final class OrderController extends Controller
{
    public function __construct(private readonly OrderService $orders) {}      // auto-injected from the container
    public function index(ListOrdersRequest $r): AnonymousResourceCollection
        => OrderResource::collection($this->orders->paginate($r->validated()));
    public function store(StoreOrderRequest $request): JsonResponse
    {
        $order = $this->orders->create($request->validated());                 // validated() only
        return response()->json(OrderResource::make($order), 201);
    }
    public function show(Order $order): OrderResource                          // route model binding; 404 if missing
        => new OrderResource($order->load('lines'));
}
```

## Bootstrap, middleware, and exceptions

```php
// bootstrap/app.php — the Laravel 11+ replacement for HTTP/Console Kernel classes
return Application::configure(basePath: dirname(__DIR__))
    ->withRouting(web: __DIR__.'/../routes/web.php', api: __DIR__.'/../routes/api.php',
                  commands: __DIR__.'/../routes/console.php', health: '/up')
    ->withMiddleware(function (Middleware $middleware) {
        $middleware->api(prepend: [EnsureJsonResponse::class]);
        $middleware->alias(['tenant' => EnsureTenant::class]);
    })
    ->withExceptions(function (Exceptions $exceptions) {
        $exceptions->render(fn (OrderAlreadyShipped $e) => response()->json(['message' => $e->getMessage()], 409));
    })->create();
```
```php
final class EnsureTenant                                        // app/Http/Middleware/EnsureTenant.php
{
    public function handle(Request $request, Closure $next): Response
    {
        $tenant = $request->user()?->tenant; abort_if($tenant === null, 403, 'No tenant');
        app()->instance('tenant', $tenant); return $next($request);
    }
}
```

## DI, configuration, and providers

```php
// app/Providers/AppServiceProvider.php
public function register(): void
{
    $this->app->singleton(PaymentGateway::class, StripeGateway::class);
    $this->app->bind(InvoiceRenderer::class, fn ($app) => new PdfInvoiceRenderer($app->make('dompdf.wrapper')));
    $this->app->when(ReportService::class)->needs(BillingClient::class)->give(TaxBillingClient::class);  // contextual
}
// config/services.php reads env('STRIPE_KEY'); app code reads config('services.stripe.key') — never env() at runtime.
// php artisan config:cache / optimize in production; clear with config:clear / optimize:clear
```

## Eloquent, migrations, and queries

```php
final class Order extends Model
{
    use HasFactory, SoftDeletes;
    protected $fillable = ['customer_id', 'status', 'total_cents'];
    protected function casts(): array { return ['status' => OrderStatus::class, 'total_cents' => 'integer']; }
    public function customer(): BelongsTo { return $this->belongsTo(Customer::class); }
    public function lines(): HasMany { return $this->hasMany(OrderLine::class); }
}
Schema::create('orders', function (Blueprint $table) {           // database/migrations/*_create_orders_table.php
    $table->id(); $table->foreignId('customer_id')->constrained()->restrictOnDelete();
    $table->string('status', 20)->index(); $table->unsignedInteger('total_cents');
    $table->timestamps(); $table->softDeletes();
});
$order = Order::with('customer')->findOrFail($id);               // ModelNotFoundException -> 404; paginate(20) for lists
$order->lines()->createMany($data); $order->save();
DB::transaction(function () use ($order) { $order->update(['status' => OrderStatus::Paid]); });
```

Migrations run with `php artisan migrate` (production with `--force`), and factories/seeders (`Order::factory()->count(10)->create()`) fill tests and local data.

## Validation and errors

```php
final class StoreOrderRequest extends FormRequest
{
    public function authorize(): bool { return $this->user()->can('create', Order::class); }
    public function rules(): array
    {
        return [
            'customer_id' => ['required', 'integer', 'exists:customers,id'],
            'lines' => ['required', 'array', 'min:1'],
            'lines.*.quantity' => ['required', 'integer', 'min:1', 'max:99'],
        ];
    }
}
// Failure throws ValidationException: JSON 422 { message, errors: { field: [..] } }; web requests redirect back with errors.
// Domain errors: throw new OrderAlreadyShipped($order) and render it in bootstrap/app.php withExceptions; abort(404)/abort(409) map to JSON when the request expects JSON.
```

## Queues, events, and scheduling

```php
final class ShipOrder implements ShouldQueue
{
    use Dispatchable, InteractsWithQueue, Queueable, SerializesModels;
    public int $tries = 3; public array $backoff = [10, 30, 60];
    public function __construct(public readonly int $orderId) {}
    public function handle(ShippingService $shipping): void { /* idempotent: may be retried */ }
}
ShipOrder::dispatch($order->id);                 // queue driver: database/redis/sqs; php artisan queue:work / Horizon
ShipOrder::dispatchAfterResponse($order->id);    // run after response; Schedule::command(...) lives in routes/console.php (Laravel 11+)
// Concurrency::run([...]) runs closures in parallel child processes; defer() runs a closure after the response.
```

## Testing

```php
// tests/Feature/CreateOrderTest.php — Pest
it('creates an order', function () {
    $customer = Customer::factory()->create();
    $this->actingAs(User::factory()->create(), 'sanctum')   // Sanctum guard
        ->postJson('/api/v1/orders', ['customer_id' => $customer->id, 'lines' => [['sku' => 'A1', 'quantity' => 1]]])
        ->assertCreated()->assertJsonPath('data.status', 'open');
    $this->assertDatabaseHas('orders', ['customer_id' => $customer->id]);
});
// RefreshDatabase wraps each test in a transaction; fakes: Queue::fake(), Event::fake(), Http::fake(), Storage::fake('invoices').
```

## Unique-syntax / API cheat sheet

| Feature | Syntax | Note |
|---|---|---|
| Route / binding | `Route::get('/orders', [OrderController::class, 'index']);`; `show(Order $order)` | groups, prefix, middleware; implicit model binding, 404 when absent |
| Container / config | `$this->app->singleton(...)`, `->bind(...)`, `->when(...)->needs(...)->give(...)`; `config('services.stripe.key')` | contextual binding; `env()` only inside `config/*.php` |
| Eloquent / migration | `Order::with('lines')->findOrFail($id)`; `Schema::create('orders', fn (Blueprint $t) => ...)` | casts, soft deletes; `php artisan make:migration`, `migrate --force` |
| Validation / resources | `FormRequest` + `rules()`; `$request->validated()`; `OrderResource::collection(...)` | 422 JSON `{ message, errors }`; `whenLoaded()` avoids N+1 |
| Queue job | `class ShipOrder implements ShouldQueue`; `ShipOrder::dispatch($id)` | retries/backoff, `SerializesModels`, Horizon; `Schedule::command(...)` in `routes/console.php` |
| Tests | `$this->actingAs($user, 'sanctum')->postJson(...)->assertCreated()` | `RefreshDatabase`, `Queue::fake()`, `Http::fake()` |

## Deliberately missing

- No strict static type system or generics; PHPStan/Larastan are needed for compile-time-like guarantees.
- No built-in WebSocket server, admin panel, or queue dashboard in core (Reverb, Nova/Filament, Horizon are packages/first-party add-ons); no persistent worker or in-memory state in the default PHP-FPM model (Octane changes that at a cost).
- No process manager (Supervisor/systemd is external); no modular/DDD package structure by default beyond the `app/` tree; no API scaffolding until `php artisan install:api` adds Sanctum and `routes/api.php`.

## Pitfalls worth internalizing

- **`env()` outside config** — after `php artisan config:cache`, `env()` returns `null`; only call it in `config/*.php`, and read everywhere else via `config()`.
- **N+1 queries** — lazy loading is the default; enable `Model::preventLazyLoading(!app()->isProduction())` and eager-load with `with()`; use `whenLoaded()` in resources.
- **Mass assignment** — never pass `$request->all()` to `create()`/`update()`; use FormRequest `validated()` and explicit `$fillable`/`$guarded`.
- **Validation needs the right accept header** — API clients must send `Accept: application/json` (or configure `shouldRenderJsonWhen`) or validation failures redirect instead of returning 422.
- **Jobs/events before commit** — dispatching inside a transaction can publish before the row commits; use `afterCommit()`/`DB::afterCommit` for jobs and listeners.
- **Stale caches** — `config:cache`, `route:cache`, and `view:cache` hide `.env`/route changes; clear with `php artisan optimize:clear` when behavior is inexplicable.
- **Soft deletes + unique indexes** — a soft-deleted row still occupies unique keys; use partial unique indexes or restore/force-delete deliberately; **Octane** keeps singletons/static state across requests, so reset request-scoped state.
- **Middleware/guard mismatch** — `auth:sanctum` on API routes versus session `auth` on web; mixing them yields unexpected 401/redirect behavior.
