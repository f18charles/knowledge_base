---
title: Yii 2 Syntax
type: framework
status: draft
confidence: medium
sources:
  - https://www.yiiframework.com/doc/guide/2.0/en
  - https://www.yiiframework.com/doc/guide/2.0/en/structure-controllers
  - https://www.yiiframework.com/release-cycle
tags: [frameworks, php, yii2, syntax]
created: 2026-12-23
updated: 2026-12-23
---

# Yii 2 syntax

Yii 2 is a full-stack, performance-oriented PHP MVC framework built around configuration arrays, the `Yii::$app` application object, Active Record with relations, Gii code generation, RBAC, and action filters called behaviors. The 2.0 line (2.0.56 in December 2026, PHP 7.4–8.5) is in **security-fixes-only** maintenance since 23 November 2026 with end of life on 23 November 2027; Yii3 (released 31 December 2025, PHP 8.2+, package-based) is a separate rewrite, not a drop-in upgrade. Code below is Yii 2.0.

## Brief history

- **2008–2014** — Qiang Xue releases Yii 1.0 (2008) as a fast, component-based PHP framework; Yii 1.1 becomes the long-lived legacy line. Yii 2.0 ships in 2014 with Composer/PSR-4, namespaces, traits, PSR-3 logging, improved ActiveRecord, migrations, Gii, and RBAC.
- **2015–2023** — 2.0.x adds REST controllers (`yii\rest\*`), HTTP caching, rate limiting, queue extension (`yii2-queue`), Bootstrap 4/5 assets; PHP 8 support arrives through the 2.0.4x series.
- **2024–today** — 2.0.50+ (PHP 7.4+; 8.5 support from 2.0.54) moves to security fixes only on 23 November 2026, EOL 23 November 2027; 2.0.52–2.0.56 add PHP 8.4/8.5 compatibility and security fixes. Yii3 is released on 31 December 2025 as >130 independent packages (supported through 2035). Yii 2 is now a maintenance/legacy platform: keep apps patched and plan a rebuild, not an upgrade, onto Yii3 or another framework.

## Feature overview

- **MVC/config** — entry script + `config/web.php` array configuration, `yii\web\Application`, controllers with `action*` methods, views/layouts/widgets, modules, URL rules in `urlManager`.
- **Data** — Active Record (relations, eager loading `with()`, rules/scenarios, events/behaviors), Query Builder, migrations (`yii migrate`), fixtures, schema caching.
- **HTTP pipeline** — action filters/behaviors (`AccessControl`, `VerbFilter`, `ContentNegotiator`, `RateLimiter`, `Cors`, `HttpCache`), REST controllers, `ErrorHandler`, CSRF validation, sessions/cookies.
- **Platform** — DI/container (`Yii::$container`, `Yii::createObject`), RBAC (`yii\rbac\DbManager`), caching (data/schema/page/fragment/HTTP), Gii generators, console controllers (`yii` script), and the separate `yii2-queue` extension for background jobs.

## Outline

Entry script/config → controllers/URLs → Active Record/migrations → filters/behaviors → validation/errors → DI/RBAC → console/async → testing → cheat sheet → deliberately missing → pitfalls.

## Entry script and configuration

```php
// web/index.php — front controller
require __DIR__ . '/../vendor/autoload.php';
require __DIR__ . '/../vendor/yiisoft/yii2/Yii.php';
(new yii\web\Application(require __DIR__ . '/../config/web.php'))->run();
```
```php
// config/web.php — array configuration for the application and its components
return [
    'id' => 'shop', 'basePath' => dirname(__DIR__), 'bootstrap' => ['log'],
    'components' => [
        'db' => ['class' => yii\db\Connection::class, 'dsn' => 'pgsql:host=localhost;dbname=shop',
                 'username' => 'app', 'password' => getenv('DB_PASSWORD'), 'charset' => 'utf8'],
        'request' => ['cookieValidationKey' => getenv('APP_KEY')],
        'urlManager' => ['enablePrettyUrl' => true, 'showScriptName' => false,
                         'rules' => ['orders/<id:\d+>' => 'order/view', 'api/orders' => 'api/order/index']],
    ],
];
```

## Controllers and routing

```php
// URL rule orders/<id:\d+> => order/view maps to OrderController::actionView($id)
final class OrderController extends yii\web\Controller
{
    public function behaviors(): array
    {
        return [
            'verbs' => ['class' => yii\filters\VerbFilter::class, 'actions' => ['create' => ['POST'], 'delete' => ['POST']]],
            'access' => ['class' => yii\filters\AccessControl::class, 'rules' => [['allow' => true, 'actions' => ['index', 'view']],
                ['allow' => true, 'actions' => ['create'], 'roles' => ['@']]]],
        ];
    }
    public function actionView(int $id): string
    {
        $model = Order::findOne($id) ?? throw new NotFoundHttpException('Order not found');
        return $this->render('view', ['model' => $model]);                 // views/order/view.php
    }
}
```

`actionIndex()` is the default `index` route; `Yii::$app->request->get('id')`/`post()` read input, `getBodyParams()` parses JSON, and `Yii::$app->response->format`/`ContentNegotiator` picks JSON vs HTML.

## Active Record and migrations

```php
final class Order extends yii\db\ActiveRecord
{
    public static function tableName(): string { return '{{%order}}'; }
    public function rules(): array
    {
        return [
            [['customer_id', 'total_cents', 'status'], 'required'],
            [['customer_id', 'total_cents'], 'integer'],
            ['total_cents', 'compare', 'compareValue' => 0, 'operator' => '>'],
            ['status', 'in', 'range' => ['open', 'paid', 'shipped']],
        ];
    }
    public function getCustomer(): yii\db\ActiveQuery { return $this->hasOne(Customer::class, ['id' => 'customer_id']); }
    public function getLines(): yii\db\ActiveQuery { return $this->hasMany(OrderLine::class, ['order_id' => 'id']); }
}
// Eager loading: Order::find()->with('customer', 'lines')->all();   Write: $order->load(Yii::$app->request->getBodyParams(), ''); $order->save();
```
```php
final class m261223_000000_create_order_table extends yii\db\Migration        // php yii migrate/create create_order_table
{
    public function safeUp(): void
    {
        $this->createTable('{{%order}}', ['id' => $this->primaryKey(), 'customer_id' => $this->integer()->notNull(),
            'total_cents' => $this->integer()->notNull(), 'status' => $this->string(20)->notNull()->defaultValue('open'),
            'created_at' => $this->dateTime()->notNull()]);
        $this->addForeignKey('fk_order_customer', '{{%order}}', 'customer_id', '{{%customer}}', 'id', 'RESTRICT', 'CASCADE');
    }
    public function safeDown(): void { $this->dropTable('{{%order}}'); }
}
// php yii migrate --interactive=0   Query Builder: (new Query())->from('order')->where(['status' => 'open'])->all();
// Transactions: Yii::$app->db->transaction(function () use ($order) { $order->save(); });
```

## Validation and errors

```php
// Active Record: $order->save() runs rules(); on failure returns false and fills $order->errors().
$order = new Order(); $order->load(Yii::$app->request->getBodyParams(), '');    // JSON payloads
if (! $order->save()) {
    Yii::$app->response->format = yii\web\Response::FORMAT_JSON;
    Yii::$app->response->statusCode = 422;
    return ['errors' => $order->getErrors()];                      // { field: [message, ...] }
}
// Only selected attributes: $order->validate(['total_cents']).
// Errors: throw new NotFoundHttpException(); BadRequestHttpException; ForbiddenHttpException; new HttpException(409, 'Already shipped').
// Yii negotiates format from Accept: JSON clients get an error payload (name/message/code/status/type), browsers get the error view.
```

## DI, RBAC, and behaviors

```php
Yii::$container->set(OrderRepositoryInterface::class, OrderRepository::class);   // map at bootstrap
$repo = Yii::createObject(OrderRepositoryInterface::class);         // constructor dependencies auto-injected
// RBAC: authManager component (yii\rbac\DbManager); permissions assigned to roles, then:
if (Yii::$app->user->can('order.create')) { /* ... */ }               // also AccessControl rules and $this->asJson()
// Yii::$app is a global service locator (avoid in domain code); prefer Yii::$container/constructors for testability.
```

## Console commands and background work

```php
final class OrderController extends yii\console\Controller             // commands/OrderController.php
{
    public function actionPrune(): int
    {
        $deleted = Order::deleteAll(['<', 'created_at', date('Y-m-d', strtotime('-90 days'))]);
        $this->stdout("Deleted $deleted orders\n"); return yii\console\ExitCode::OK;
    }
}
// php yii order/prune (cron/systemd timer); php yii migrate; php yii gii/model --tableName=order
// Async: HTTP is synchronous; use the yii2-queue extension (Redis/DB/file drivers) with php yii queue/listen
// (or queue/run from cron) for jobs; yii2-queue is not part of the core framework.
```

## Testing

```php
final class OrderTest extends \Codeception\Test\Unit                      // Codeception + codeception/module-yii2
{
    public function testRejectsNegativeTotal(): void
    {
        $order = new Order(['customer_id' => 1, 'total_cents' => -1, 'status' => 'open']);
        $this->assertFalse($order->validate(['total_cents']));       // runs only the listed rules (no DB needed)
        $this->assertArrayHasKey('total_cents', $order->getErrors());
    }
}
// FunctionalTester: $I->amOnRoute('order/view', ['id' => 1]); $I->seeResponseCodeIs(200); Fixtures: yii\test\ActiveFixture.
```

## Unique-syntax / API cheat sheet

| Feature | Syntax | Note |
|---|---|---|
| Config / entry | `config/web.php` returns arrays: `'components' => ['db' => ['class' => ..., 'dsn' => ...]]`; `(new yii\web\Application($config))->run();` | `web/index.php` is the front controller |
| Route | `'orders/<id:\d+>' => 'order/view'` in `urlManager['rules']` | maps to `OrderController::actionView($id)` |
| Controller | `class OrderController extends yii\web\Controller`; `actionView(int $id)` | `$this->render()`, `$this->asJson()`, `Yii::$app->request` |
| Behavior/filter | `public function behaviors(): array { return ['verbs' => [...], 'access' => [...]]; }` | `VerbFilter`, `AccessControl`, `ContentNegotiator`, `RateLimiter`, `Cors`, `HttpCache` |
| Active Record | `extends yii\db\ActiveRecord`; `rules()`, `tableName()`, `getCustomer()` (`hasOne`/`hasMany`) | `find()->with('customer')->all()`, `findOne()`, `save()`, `validate()` |
| Mass assignment / errors | `$model->load(Yii::$app->request->getBodyParams(), '');`; `throw new NotFoundHttpException()`; `new HttpException(409, '...')` | uses `safe` attributes from `rules()`; JSON-negotiated requests get a structured error payload |
| DI / RBAC | `Yii::$container->set(Interface::class, Impl::class)`; `Yii::$app->user->can('order.create')` | `Yii::createObject()`; `authManager` = `yii\rbac\DbManager` |
| Migration | `php yii migrate/create create_order_table`; `$this->createTable()`, `addForeignKey()`; `php yii order/prune` console commands | `php yii migrate`; `safeUp()`/`safeDown()`; cron/systemd timer; `yii2-queue` extension for real queues |

## Deliberately missing

- No PSR-7/PSR-15 middleware or PSR-11-native container integration: the pipeline is behaviors/action filters around `Yii::$app`, not middleware.
- No native async/event loop or WebSockets: PHP-FPM per request; background jobs require the separate `yii2-queue` extension (Redis/DB/AMQP/file), and no admin/billing/search packages ship in core.
- No active feature development: Yii 2.0 is security-fixes-only (EOL 23 November 2027) and Yii3 is a package-based rewrite, not a 2.0 upgrade path; the framework targets PHP 7.4–8.5 with its own request/response classes.

## Pitfalls worth internalizing

- **`Yii::$app` is a global service locator and `save(false)` skips validation** — it couples domain code and tests to the application singleton (inject via `Yii::$container`/constructors where it matters), and `save(false)` trusts unvalidated data.
- **Mass assignment needs `rules()`** — only attributes declared `safe` (or in `scenarios`) are loaded via `load()`; missing rules silently drop fields.
- **N+1 relations** — accessing `$order->customer` lazily queries per row; use `with('customer')` / `with(['lines' => ...])` for lists, and `asArray()` for read-only lists.
- **Filters are opt-in per controller** — `AccessControl`/`VerbFilter` must be declared in `behaviors()`; actions without them are open (CSRF only applies to unsafe verbs when `enableCsrfValidation` is on).
- **Error format and table prefixes** — without `Accept: application/json` or `ContentNegotiator`, API exceptions render HTML error views (configure `errorHandler`/`response` for a stable JSON envelope); `{{%order}}` applies `tablePrefix`, so migrations with hard-coded names break on prefixed databases.
- **Security-only support** — the 2.0 branch gets no new features and ends 23 November 2027; new projects should start on Yii3 or another framework, and existing apps need a migration plan.
