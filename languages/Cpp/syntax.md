---
title: C++ Syntax
type: language
status: draft
confidence: medium
sources:
  - https://en.cppreference.com/w/cpp/language
  - https://isocpp.github.io/CppCoreGuidelines/
  - https://en.cppreference.com/w/cpp/23
tags: [languages, cpp, syntax]
created: 2026-12-23
updated: 2026-12-23
---

# C++ syntax

C++ is a statically typed, compiled, multi-paradigm systems language with manual memory management (via RAII and smart pointers), templates for generic programming, and almost no runtime overhead. It is essentially two languages in one: C-compatible low-level code with raw pointers and macros, and modern C++ (11–23) with value semantics, lambdas, concepts, ranges, and `constexpr`. Both still coexist in every codebase.

## Brief history

- **1979–1985** — Bjarne Stroustrup at Bell Labs extends C with classes ("C with Classes"), renamed C++ in 1983; the first commercial release (Cfront) ships in 1985. `std::cout`, classes, and references arrive.
- **1990–1998** — Templates, exceptions, namespaces, the STL (Alex Stepanov's generic algorithms) merge into C++; **C++98** is the first ISO standard.
- **2003** — C++03 is a bug-fix/technical update; the language then stagnates for nearly a decade.
- **2011** — **C++11** modernizes the language: move semantics, `auto`, range-for, lambdas, smart pointers, `nullptr`, `constexpr`, concurrency library. The biggest change since C++98.
- **2014–2017** — C++14 (generic lambdas, `make_unique`), C++17 (`std::optional`, `string_view`, `filesystem`, structured bindings, `if constexpr`).
- **2020** — **C++20**: concepts, ranges, coroutines, modules, `consteval`, `constinit`, designated initializers, `std::span`, `std::format` (later).
- **2023** — **C++23**: `std::expected`, `std::print`, deducing this, `if consteval`, ranges improvements, `flat_map`, multidimensional `mdspan`.
- **Today** — a 3-year release cycle; C++26 in progress (reflection, executors, contracts, `std::hazard_pointer`/RCU). Rust and safety concerns drive proposals for C++ "profiles."

## Feature overview

What C++ hands you, grouped. Each item is shown syntactically in the sections below.

**Memory and values**
- Value semantics, references `&`, pointers `*`, `const`/`constexpr`
- RAII: constructors/destructors, `std::unique_ptr`, `std::shared_ptr`, `std::weak_ptr`
- Move semantics (`std::move`), copy elision, rule of 0/3/5
- Templates with constraints (`concepts`, C++20), `auto`, `decltype`

**Data and control**
- `std::vector`, `std::string`, `std::map`/`unordered_map`, `std::algorithm`, ranges
- Classes/structs, inheritance, virtual dispatch, `override`/`final`
- `if`/`switch`/`for`/range-for, lambdas `[capture](args) { ... }`
- Exceptions (`throw`/`try`/`catch`), `std::optional`, `std::variant`, `std::expected`

**Modern C++20/23**
- Concepts, ranges, coroutines, modules (partial compiler support)
- `constexpr`/`consteval` compile-time evaluation, `std::span`, `std::format`
- Three-way comparison `<=>` ("spaceship"), designated initializers

**Tooling**
- Compilers: GCC, Clang, MSVC; build: CMake, Ninja, Bazel; deps: Conan, vcpkg
- Sanitizers (ASan/UBSan/TSan), static analysis (clang-tidy, cppcheck), debuggers (gdb/lldb), profilers

**Deliberately missing**
- No GC (manual/RAII), no reflection in the standard until C++26 (limited), no standard package manager
- No runtime type safety guarantees (UB exists), no built-in strings/regex? std has `std::string`, `std::regex` (slow)
- No memory safety enforcement (profiles proposed), no unified async/executors standard yet (C++26)

## Outline

- Build and translation units
- Variables, types, `auto`
- References, pointers, smart pointers
- Classes, RAII, rule of 5
- Templates and concepts
- Lambdas and algorithms
- `optional`/`variant`/`expected`, exceptions
- Concurrency
- Unique-syntax cheat sheet
- Pitfalls

## Build and translation units

```cpp
// foo.hpp — declarations (include guards or #pragma once)
#pragma once
int add(int a, int b);             // declaration

// foo.cpp — definitions; compiled separately then linked
#include "foo.hpp"
int add(int a, int b) { return a + b; }

// main.cpp
#include <iostream>
int main() {
    std::cout << add(1, 2) << '\n';
    return 0;
}
// g++ -std=c++20 -O2 main.cpp foo.cpp -o app   (or CMake/Bazel)
```

## Variables, types, `auto`

```cpp
int x = 5;                        // 32-bit int usually
auto name = std::string{"Ada"};   // type deduced from initializer
constexpr double kTax = 0.2;      // compile-time constant
const std::string id = "abc";     // immutable view
std::uint64_t big = 1ULL << 40;   // fixed-width integer types via <cstdint>

auto [a, b] = std::pair{1, "x"};  // structured binding (C++17)
std::vector<int> v{1, 2, 3};      // initializer list
std::array<int, 3> arr{1, 2, 3};  // fixed-size, stack
std::string_view sv = "hello";    // non-owning string view (C++17)

// class enums: scoped, strongly typed
enum class Color { Red, Green, Blue };
Color c = Color::Red;

// variant and optional
std::optional<int> maybe;         // nullopt or int
std::variant<int, std::string> v2 = "hi";  // type-safe union
```

## References, pointers, smart pointers

```cpp
void inc(int& x) { ++x; }          // reference: alias, cannot be null
int& ref = x;                      // must be bound at declaration

int* p = &x;                       // raw pointer: can be null, can dangle
if (p) ++(*p);                     // dereference
// raw pointers are non-owning views — avoid `new`/`delete`

#include <memory>
auto up = std::make_unique<int>(42);   // unique ownership, no copies, auto-delete
auto sp = std::make_shared<int>(42);   // shared ownership via ref-counting
std::weak_ptr<int> wp = sp;            // non-owning observer; lock() to use
auto sp2 = sp;                         // refcount 2, freed when last goes out of scope

// rule: prefer unique_ptr by default; shared_ptr only for true shared lifetime.
```

## Classes, RAII, rule of 5

```cpp
class Account {
public:
    explicit Account(std::string owner) : owner_(std::move(owner)) {}
    // RAII: resource tied to object lifetime, destructor cleans up automatically
    ~Account() = default;

    Account(const Account&) = default;             // copy ctor
    Account(Account&&) noexcept = default;         // move ctor
    Account& operator=(const Account&) = default;  // copy assign
    Account& operator=(Account&&) noexcept = default;

    void deposit(double n) { balance_ += n; }
    [[nodiscard]] double balance() const { return balance_; }

private:
    std::string owner_;
    double balance_ = 0.0;
};

struct Point { double x, y; };      // POD-ish struct: public by default

// inheritance and virtual dispatch
struct Shape {
    virtual ~Shape() = default;                  // virtual dtor for polymorphism
    virtual double area() const = 0;             // pure virtual
};
struct Circle final : Shape {
    explicit Circle(double r) : r_(r) {}
    double area() const override { return 3.14159 * r_ * r_; }
private:
    double r_;
};
```

## Templates and concepts

```cpp
template <typename T>
T max_of(T a, T b) { return a > b ? a : b; }     // instantiated per type

// concepts (C++20): constrained templates with readable errors
template <typename T>
concept Numeric = std::integral<T> || std::floating_point<T>;

template <Numeric T>
T add(T a, T b) { return a + b; }

// abbreviated function template
Numeric auto twice(Numeric auto x) { return x * 2; }

// constexpr: evaluate at compile time
constexpr int factorial(int n) {
    return n <= 1 ? 1 : n * factorial(n - 1);
}
static_assert(factorial(5) == 120);

// CRTP / type traits exist but prefer concepts + algorithms in modern code
#include <type_traits>
static_assert(std::is_integral_v<int>);
```

## Lambdas and algorithms

```cpp
#include <algorithm>
#include <ranges>

std::vector<int> v{1, 2, 3, 4};

auto doubled = std::vector<int>{};
std::transform(v.begin(), v.end(), std::back_inserter(doubled),
               [](int x) { return x * 2; });

auto evens = v | std::views::filter([](int x) { return x % 2 == 0; })
               | std::views::transform([](int x) { return x * 10; });
// lazy range pipeline; iterate `evens` when needed

int threshold = 2;
auto greater = [threshold](int x) { return x > threshold; };   // capture by value
auto by_ref   = [&threshold](int x) { return x > threshold; }; // capture by reference
auto all      = [=, &threshold] { /* ... */ };                 // capture everything
```

## `optional`/`variant`/`expected`, exceptions

```cpp
#include <optional>
#include <variant>
#include <expected>                  // C++23

std::optional<int> parse(const std::string& s);   // nullopt = absence

auto area = [](const Shape& s) {
    return std::visit([](const auto& shape) { return shape.area(); }, s); // variant
};

// C++23 expected: error as a value with `?`-like propagation via monadic ops
std::expected<int, std::string> to_int(const std::string& s) {
    try {
        return std::stoi(s);
    } catch (const std::exception& e) {
        return std::unexpected(std::string{e.what()});
    }
}

try {
    throw std::runtime_error("boom");
} catch (const std::exception& e) {
    std::cerr << e.what() << '\n';
}
// exceptions can be disabled (-fno-exceptions); then use expected/status codes
```

## Concurrency

```cpp
#include <thread>
#include <mutex>
#include <atomic>

std::mutex m;
long counter = 0;
auto work = [&] {
    for (int i = 0; i < 1000; ++i) {
        std::lock_guard lock(m);          // RAII lock
        ++counter;
    }
};
std::thread t1(work), t2(work);
t1.join(); t2.join();

std::atomic<int> flag{0};                 // lock-free atomic
flag.fetch_add(1, std::memory_order_relaxed);

// std::async / futures
#include <future>
auto fut = std::async(std::launch::async, [] { return 42; });
int answer = fut.get();
// C++20 coroutines and C++26 executors; C++23 has std::jthread (auto-join + stop_token)
```

## Unique-syntax cheat sheet

| Feature | Syntax | Note |
|---|---|---|
| Reference | `int& r = x;` | alias; cannot be null/reassigned |
| Smart pointer | `std::unique_ptr<T>` | RAII ownership; default choice |
| Move | `std::move(x)` | cast to rvalue; transfers resources |
| Structured binding | `auto [a, b] = pair;` | destructure tuples/structs (C++17) |
| Range-for | `for (auto& x : v)` | iterate containers |
| Lambda | `[&](int x) { return x + 1; }` | capture list + params + body |
| `constexpr` | `constexpr int f(int n)` | compile-time evaluation |
| Concept | `template <Numeric T>` | constrained template (C++20) |
| Range pipeline | `v \| views::filter(p)` | lazy adaptors (C++20) |
| `optional` | `std::optional<int>` | maybe-value, no sentinel |
| `variant` | `std::variant<A, B>` + `std::visit` | type-safe union |
| `expected` | `std::expected<T, E>` | value-or-error (C++23) |
| `<=>` | `auto operator<=>(const X&) const = default;` | three-way comparison (C++20) |
| `[[nodiscard]]` | `[[nodiscard]] int f();` | warn if return ignored |
| `override`/`final` | `void f() const override;` | catch bad virtual overrides |
| `using` alias | `using Id = std::uint64_t;` | better than `typedef` |
| `std::span` | `std::span<int> s{v};` | non-owning array view (C++20) |

## Things C++ does NOT have

- No garbage collector — memory is managed via RAII, smart pointers, and conventions.
- No runtime bounds checking on `operator[]` (use `.at()` or `std::span`/sanitizers).
- No memory safety guarantee — undefined behavior is legal and exploited by optimizers.
- No standard package manager; no standard build system (CMake is de facto, not standard).
- No reflection until C++26 (and it's static reflection, not Java-style); RTTI is limited.
- No built-in async/await runtime or standard executor until C++26 (coroutines are a language primitive without a runtime).
- No multiple dispatch, no default arguments? C++ has them; no named arguments.
- No built-in JSON/HTTP/DB in the standard library — third-party libraries required.

## Pitfalls worth internalizing

- **Dangling references/pointers** — returning references to locals or keeping pointers into a reallocated `std::vector` is UB; ASan catches some.
- **Iterator invalidation** — `push_back` on a vector invalidates iterators/references; `erase` invalidates from the erased point on.
- **Rule of 3/5/0** — if you define a destructor/copy/move, define all; prefer the Rule of 0 (no custom special members, use smart pointers).
- **`std::move` doesn't move** — it's just a cast; the moved-from object is valid but unspecified — don't read it.
- **`shared_ptr` cycles leak** — use `weak_ptr` to break cycles; prefer `unique_ptr`.
- **Implicit conversions** — `explicit` constructors and `-Wconversion` prevent surprising numeric/boolean conversions.
- **Signed/unsigned mixing** — `size_t` vs `int` comparisons and overflow in loops are classic bugs (`-Wall -Wextra -Wsign-compare`).
- **UB and optimizer assumptions** — signed overflow, uninitialized reads, strict aliasing, data races: the program can do anything; run with sanitizers.
- **Exceptions and destructors** — never let a destructor throw; exceptions in threads without catch call `std::terminate`.
- **Lifetime of temporaries in `auto&&`/views** — range views referencing temporaries can dangle; keep sources alive.
- **Build-system and macros hell** — preprocessor macros ignore scopes/types; prefer `constexpr`, inline, and templates.
- **ODR violations** — different definitions of the same inline/template entity across TUs cause subtle linker/UB bugs; keep ODR-safe headers.
