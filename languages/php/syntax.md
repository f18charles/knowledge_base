---
title: PHP Syntax
type: language
status: draft
confidence: medium
sources:
  - https://www.php.net/manual/en/language.types.php
  - https://www.php.net/releases/
  - https://www.php.net/manual/en/language.enumerations.php
tags: [languages, php, syntax]
created: 2026-12-23
updated: 2026-12-23
---

# PHP syntax

PHP is a dynamically typed, interpreted language designed for the web: code is embedded between `<?php ... ?>` tags, every request runs a fresh script, and types are optional and gradual. Modern PHP (8.0–8.4) is far from its 5.x reputation: constructor property promotion, enums, `match`, named arguments, readonly properties, union/intersection types, fibers, and typed class constants are standard.

## Brief history

- **1994–95** — Rasmus Lerdorf writes PHP ("Personal Home Page Tools") as a set of C CGI scripts to track résumés. PHP/FI 2.0 follows in 1997.
- **1997–2000** — Zeev Suraski and Andi Gutmans rewrite the parser → PHP 3 (1998) and PHP 4 (2000) with the Zend Engine; PHP becomes the dominant web language.
- **2004–2008** — PHP 5 brings proper OOP (classes, interfaces, exceptions, PDO). The 5.x era lasts until 2018 and defines "legacy PHP".
- **2015** — PHP 7: the Zend Engine rewrite doubles performance, adds scalar/return type hints, null coalescing `??`, spaceship `<=>`.
- **2016–2020** — PHP 7.1–7.4: nullable types, `void`, arrow functions `fn`, typed properties, `??=`, spread in arrays.
- **2020–2022** — PHP 8.0: JIT, union types, named arguments, attributes, constructor promotion, `match`. 8.1: enums, readonly properties, fibers, intersection types.
- **2023–2025** — PHP 8.2: readonly classes, `true`/`false`/`null` types, DNF types. 8.3: typed class constants, `#[Override]`, dynamic class constant fetch. 8.4: property hooks, asymmetric visibility, `new` without parentheses. PHP 8.5 continues the cleanup.
- **Today** — annual November releases, 2 years active + 2 years security support per version; Laravel and Symfony are the dominant frameworks.

## Feature overview

What PHP hands you, grouped. Each item is shown syntactically in the sections below.

**Types and data**
- Dynamically typed with optional scalar/return/property types; `declare(strict_types=1)` enables strict checks
- Arrays are ordered hash maps — they serve as lists, maps, sets, and stacks
- `enum` (8.1+, backed or pure), `readonly` properties/classes, union/intersection/DNF types
- `match` expressions, nullsafe `?->`, named arguments

**Functions and OOP**
- Functions, closures, arrow functions `fn`, first-class callable syntax `strlen(...)`
- Classes, interfaces, traits, abstract classes, single inheritance
- Constructor property promotion; attributes `#[...]`; `static`/`self`/`parent`
- Generators (`yield`), fibers (8.1+) for cooperative concurrency

**Web model**
- Shared-nothing request lifecycle; superglobals `$_GET`/`$_POST`/`$_SESSION`, or PSR-7/PSR-15 requests in frameworks
- PDO / mysqli for databases (frameworks wrap them: Eloquent, Doctrine)
- Sessions, cookies, headers, output buffering; PHP-FPM + OPcache

**Tooling**
- Composer (dependencies + PSR-4 autoloading), Packagist
- PHPUnit/Pest, PHPStan/Psalm (static analysis), PHP-CS-Fixer/Pint, Xdebug, Rector
- Laravel (Eloquent, Artisan, Blade, Horizon, Sanctum), Symfony components, Slim

**Deliberately missing**
- No true multi-threading in core (fibers are cooperative; parallelism via processes/extensions)
- No native generics (PHPStan/Psalm docblock generics are analysis-only)
- No compile step or persistent in-memory model by default; no operator overloading
- No checked exceptions; no `defer` (use `try`/`finally` or framework cleanup)

## Outline

- Files and namespaces
- Variables, arrays, types
- Strings and interpolation
- Control flow and match
- Functions and closures
- Classes, interfaces, traits, enums
- Generators and fibers
- Unique-syntax cheat sheet
- Pitfalls

## Files and namespaces

```php
<?php
declare(strict_types=1);            // strict scalar type checks per file (recommended)
namespace App\Orders;

use App\Money;

require __DIR__ . '/vendor/autoload.php'; // Composer autoloader

// composer.json maps App\ -> src/ via PSR-4; one class per file by convention
```

## Variables, arrays, types

```php
$name = "Ada";                      // variables start with $
$count = 3;
$price = 9.99;
$active = true;
$nothing = null;

const MAX_RETRIES = 3;              // class/namespace constant; `define()` exists in legacy code

$list = [1, 2, 3];                  // indexed array
$map = ['a' => 1, 'b' => 2];        // associative array (ordered hash map)
$nested = ['x' => ['y' => 1]];
echo $nested['x']['y'];             // 1

$list[] = 4;                        // append
array_map(fn($n) => $n * 2, $list); // array_* functions everywhere

// types: optional, checked at runtime depending on strict_types
function greet(string $name, int|float $times = 1): string {
    return str_repeat("Hi $name. ", $times);
}

$value = something();
$len = strlen($value ?? 'default'); // null coalescing
$upper = $user?->profile?->name;    // nullsafe chain: null propagates (8.0+)

$typed = match (true) {             // match: strict comparison, expression-valued (8.0+)
    $count > 10 => 'many',
    $count > 0  => 'some',
    default     => 'none',
};
```

## Strings and interpolation

```php
$name = "Ada";
echo "Hello, $name\n";              // double quotes interpolate variables
echo "Total: {$order->total}\n";    // braces for property access
echo 'Literal $name\n';             // single quotes: no interpolation, only \' and \\
echo "Half: " . (50 / 100) . "\n";  // . concatenates (vs + for numbers)

$text = <<<EOT
    Multi-line heredoc with $name
    EOT;                            // heredoc interpolates; nowdoc <<<'EOT' does not
```

## Control flow and match

```php
if ($ok && $count > 0) {
    // ...
} elseif ($alt) {
} else {
}

foreach ($orders as $order) {        // values
    echo $order->id;
}
foreach ($map as $key => $value) {   // keys and values
}

for ($i = 0; $i < 3; $i++) {}
while ($cond) { break; }
do { } while ($cond);

$label = match ($status) {           // strict match, no fallthrough, must be exhaustive
    'new', 'open' => 'active',
    'done' => 'closed',
    default => throw new InvalidArgumentException("bad status"),
};

$result = $condition ? 'yes' : 'no';           // ternary
$value = $input ?? 'fallback';                 // ?? (null coalescing)
$input ??= 'fallback';                         // ??= assigns if null (7.4+)
```

## Functions and closures

```php
function sum(int ...$nums): int        // variadic
{
    return array_sum($nums);
}

$double = fn(int $n): int => $n * 2;   // arrow function (auto-captures by value)
$factor = 3;
$mul = function (int $n) use ($factor): int {  // closure: explicit use(), by-value
    return $n * $factor;
};

function apply(callable $f, int $x): int { return $f($x); }
apply(strlen(...), 5);                 // first-class callable syntax (8.1+), or 'strlen'

function greet(string $name, string $greeting = 'Hi'): string { ... }
greet(name: 'Ada', greeting: 'Hello'); // named arguments (8.0+)

// generators: lazy iteration without building the array
function rangeGen(int $n): Generator
{
    for ($i = 0; $i < $n; $i++) {
        yield $i;                      // yields values (and optionally keys)
    }
}
foreach (rangeGen(3) as $i) { echo $i; }
```

## Classes, interfaces, traits, enums

```php
#[Attribute]                          // attributes: metadata (8.0+); read via Reflection
class Route {}

interface Repository
{
    public function find(int $id): ?Order;
}

trait Loggable                         // horizontal reuse, not inheritance
{
    public function log(string $msg): void { error_log($msg); }
}

final class OrderService implements Repository
{
    use Loggable;

    public function __construct(        // constructor property promotion (8.0+)
        private readonly OrderStore $store,
        private string $currency = 'USD',
    ) {}

    public function find(int $id): ?Order
    {
        return $this->store->get($id);
    }

    public function __toString(): string { return $this->currency; } // magic method
}

enum Status: string                    // backed enum (8.1+)
{
    case New = 'new';
    case Done = 'done';

    public function label(): string
    {
        return match ($this) {
            Status::New => 'New',
            Status::Done => 'Done',
        };
    }
}

echo Status::from('new')->label();     // tryFrom() returns null instead of throwing
```

## Generators, fibers, request model

```php
// fibers (8.1+): cooperative lightweight concurrency inside one thread
$fiber = new Fiber(function (): void {
    $x = Fiber::suspend('first');
    echo "resumed with $x\n";
});
$value = $fiber->start();              // 'first'
$fiber->resume('hello');               // prints "resumed with hello"

// typical web entry point (framework-less sketch)
$id = (int) ($_GET['id'] ?? 0);        // superglobals; frameworks give you Request objects
header('Content-Type: application/json');
echo json_encode(['id' => $id]);

// PDO with prepared statements — never interpolate user input
$stmt = $pdo->prepare('SELECT * FROM orders WHERE id = ?');
$stmt->execute([$id]);
$order = $stmt->fetch(PDO::FETCH_ASSOC);
```

## Unique-syntax cheat sheet

| Feature | Syntax | Note |
|---|---|---|
| Variable | `$name = "x";` | `$` sigil, no declaration |
| Associative array | `['k' => 'v']` | ordered map; doubles as list/dict |
| Interpolation | `"Hi {$user->name}"` | `{}` for complex access |
| Heredoc/nowdoc | `<<<EOT ... EOT;` | nowdoc `<<<'EOT'` is literal |
| `??` / `??=` | `$x ?? 'default'` | null coalescing / assign-if-null |
| Nullsafe | `$a?->b` | short-circuits on null (8.0+) |
| Match | `match ($x) { 'a' => 1, default => 0 }` | strict, exhaustive, no fallthrough |
| Arrow fn | `fn($x) => $x * 2` | captures by value automatically |
| Closure `use` | `function () use ($x) {}` | explicit capture |
| Constructor promotion | `__construct(private int $id)` | declares + assigns property (8.0+) |
| Trait | `use SomeTrait;` | method reuse outside inheritance |
| Backed enum | `enum Status: string { case A = 'a'; }` | `from`/`tryFrom` (8.1+) |
| Attribute | `#[Route('/x')]` | metadata via Reflection (8.0+) |
| First-class callable | `strlen(...)` | callable from function name (8.1+) |
| Fibers | `Fiber::suspend()` / `resume()` | cooperative concurrency (8.1+) |
| Spread | `[...$a, ...$b]` / `f(...$args)` | array unpacking and variadic calls |

## Things PHP does NOT have

- No native generics; `@template` docblocks power PHPStan/Psalm only.
- No true threads in core; fibers are cooperative, parallelism needs processes/extensions (Swoole, parallel ext).
- No compile step and no persistent in-memory state by default (shared-nothing request model).
- No operator overloading; no multiple inheritance (traits + interfaces instead); no method overloading by signature (defaults/variadics).
- No checked exceptions; no `defer` (use `try`/`finally`).
- No structs/value types (arrays and objects; arrays are copy-on-write value semantics).
- No built-in async/await; ReactPHP/Amp/Swoole provide event loops as libraries.
- No `let`/`const` variables — variables are always mutable; only constants and `readonly` properties are immutable.

## Pitfalls worth internalizing

- **Loose comparison (`==`)** — `"0" == false`, `0 == "a"` history, numeric strings; use `===` always.
- **Array functions vs operators** — `+` unions arrays (keeps left keys), `array_merge` renumbers numeric keys; know which you want.
- **Copy-on-write arrays** — arrays are values; passing a huge array by value copies lazily on write; use references carefully.
- **`isset` vs `array_key_exists` vs null** — `isset($a['k'])` is false for `null` values; `??` matches `isset` semantics.
- **Type juggling without `strict_types`** — `"5" + "5"` silently coerces; put `declare(strict_types=1)` at the top of every file.
- **`include`/`require` paths** — path traversal via user input is a classic RCE; never include dynamic paths from requests.
- **SQL injection** — never interpolate into queries; use PDO prepared statements or an ORM.
- **`unserialize()` on user data** — object injection vulnerability; use `json_decode` at boundaries.
- **Static state leaks under PHP-FPM?** — mostly safe per request, but long-running workers (queue workers, Swoole) keep statics and connections alive; reset them.
- **`header()` after output** — headers must be sent before body; use output buffering/framework responses.
