---
title: Java syntax
type: language
status: draft
confidence: medium
sources:
  - https://docs.oracle.com/javase/specs/
  - https://openjdk.org/jeps/
  - https://blogs.oracle.com/java/post/modern-java-missing-milestones
tags: [languages, java, syntax]
created: 2026-12-23
updated: 2026-12-23
---

# Java syntax

Java is a static, class-based language that compiles to JVM bytecode: the language is one opinion, the runtimes (HotSpot, GraalVM) are where the actual work happens. Modern Java (21/25 LTS) is a very different place than 2010 Java — records, sealed classes, pattern matching, virtual threads and text blocks are now everyday syntax.

## Brief history

- **1991–95** — Started at Sun Microsystems by James Gosling et al. (as "Green", then "Oak"). Shipped in 1995 as Java 1.0 with the "write once, run anywhere" promise: you compile to bytecode, any JVM runs it.
- **1996–2004** — Java 1.2 brings collections, Swing; the "Java 2" era (1.3/1.4) adds networking and the JSP/JDBC world.
- **2004 — Java 5 (1.5)**: the last pre-JEP feature wave — generics, enums, annotations, autoboxing. Generics is the only way Java ever did parameterized types.
- **2006** — Oracle acquires Sun; the OpenJDK project becomes the reference implementation.
- **2012 — Java 8**: lambdas, Streams, `Optional`, default interface methods. The line between "old Java" and "modern Java" is usually drawn here.
- **2014–** — JEP process + semi-annual (later annual) releases; Java 9 adds modules.
- **2017 / 2021 / 2023 / 2025** — LTS cadence: Java 11, 17, 21, 25. Records (16), sealed classes + pattern matching (17/21), **virtual threads (21)**, Generational ZGC.
- **Today** — LTS releases every ~2 years; the language is still being extended every 6 months via JEPs, but the core is boring on purpose.

## Feature overview

What Java hands you, grouped. Each item is shown syntactically in the sections below.

**Object system**
- Classes, interfaces (with default/static methods), enums, annotations
- Generics with erasure — the only parameterization model the language has
- `record` — value types with generated accessors, `equals`, `hashCode`, `toString`
- `sealed` / `non-sealed` — closed inheritance hierarchies
- Pattern matching: `instanceof` with binding, switch expressions over sealed types

**Functional style**
- Lambdas + functional interfaces (one abstract method = a "SAM")
- Streams API: map/filter/reduce pipelines
- `Optional<T>` — the "maybe a value" type, sentinel-free
- Method references (`String::length`)

**Concurrency**
- Plain threads, `ExecutorService`, `CompletableFuture`
- **Virtual threads (21+)** — a million cheap threads, the platform answer to async/await
- `synchronized`, `ReentrantLock`, `ConcurrentHashMap`

**Memory and I/O**
- GC only (G1 default; ZGC/Shenandoah for low latency) — no manual memory
- `try-with-resources` — RAII in a keyword
- NIO channels, text blocks for literals

**Tooling (the real moat)**
- Maven / Gradle, one of the largest dependency ecosystems on earth
- JUnit 5, Mockito, Spring Boot's test support
- GraalVM native images for cold-start workloads

**Deliberately missing**
- No operator overloading (ever — since 1995), no multiple inheritance of implementation, no default arguments, no multiple return values, no closures that capture mutable locals
- No `defer`/RAII outside `try-with-resources`; no explicit memory control
- Class-based: no top-level code, no raw functions at file scope

## Classes, generics, records

```java
public interface Shippable { /* SAM-style: one abstract method */ }

// Generics: <T> is erased at runtime — List<String> and List<Integer> are the
// same class at runtime, which is why no two List<T> types can coexist cleanly.
public class Box<T> {
    private final T item;
    public Box(T item) { this.item = item; }
    public T get() { return item; }
}

// record: a value type in one line — constructor, accessors named after fields
// (not getters), value-based equals/hashCode/toString, all generated.
public record Product(long id, String name, double price, List<String> tags) {}
// unique: the accessor is price(), not getPrice() — records don't follow
// the bean convention, and that mismatch bites when mixing the two worlds.
```

## Sealed classes and pattern matching (17/21)

```java
// sealed: this hierarchy is closed — only these subtypes can exist.
public sealed interface Shape permits Circle, Rectangle, Triangle {}
public final record Circle(double radius) implements Shape {}
public final record Rectangle(double w, double h) implements Shape {}
public final record Triangle(double a, double b, double c) implements Shape {}

// switch expressions + pattern guards: the compiler checks exhaustiveness
// against the sealed set — add a subtype and every non-exhaustive switch breaks.
static double area(Shape s) {
    return switch (s) {
        case Circle c -> Math.PI * c.radius() * c.radius();
        case Rectangle r -> r.w() * r.h();
        case Triangle t -> (t.a() + t.b() + t.c()) * t.a() / 4;
        // no default needed: the compiler proves the cases cover every Shape.
    };
}
```

This is Java's answer to algebraic data types; sealed + switch expressions are what makes it usable.

## Lambdas, streams, Optional

```java
List<String> top = orders.stream()
        .filter(o -> o.total() > 100)          // SAM: Predicate<T> in disguise
        .map(Order::customerName)              // method reference: Order::customerName
        .sorted(Comparator.reverseOrder())
        .toList();

// Optional: the "maybe a value" type. It is NOT a nullable pointer — it is
// explicit absence with no sentinel. Note: it is meant to be returned,
// not used as a field or a parameter.
public Optional<CartItem> findItem(long orderId, long itemId) {
    return Optional.empty();
}

long count = top.stream().filter(n -> n.startsWith("a")).count();
```

Lambdas capture only effectively-final locals — no closure mutation, which is a hard rule, not a lint.

## try-with-resources, annotations, text blocks

```java
// try-with-resources: the Java RAII — anything implementing AutoCloseable
// is closed at the end, even on exceptions, in reverse declaration order.
try (var conn = dataSource.getConnection();
     var ps = conn.prepareStatement("SELECT * FROM orders WHERE id = ?")) {
    ps.setLong(1, orderId);
    try (var rs = ps.executeQuery()) { /* ... */ }
}

// annotations: user-defined metadata processed by reflection (and by the
// compiler for @Override). @Bean, @Transactional, @RequestMapping — the
// whole Spring world is annotations + reflection + proxies.
@Override            // compile-checked: without it the compiler warns the
public String toString() { return "…"; }   // override may not exist

// text blocks: multi-line strings with real newlines (15+).
String json = """
        {"name": "gizmo", "tags": ["toys"]}
        """;
```

## Virtual threads (21+)

```java
// A virtual thread is a ~kilobyte thread multiplexed onto platform threads
// — the JVM's answer to "spawn a goroutine". The API is deliberately just
// "threads that are cheap": you write blocking code and scale anyway.
try (var executor = Executors.newVirtualThreadPerTaskExecutor()) {
    for (var order : orders) {
        executor.submit(() -> ship(order)); // blocking calls no longer hurt
    }
}
```

No channels, no `select`, no CSP — just very cheap threads. That is a design choice, not an oversight.

## Unique-syntax cheat sheet

| Feature | Syntax | Note |
|---|---|---|
| Record | `record Point(int x, int y)` | value class, one line |
| Sealed | `sealed interface X permits A, B` | closed hierarchies |
| Pattern switch | `case String s -> …` | binding in case arms |
| Switch expression | `int n = switch (…) { … };` | value-producing switch (14+) |
| Lambda | `(a, b) -> a > b` | SAM types only |
| Method ref | `String::length` | shorthand for a lambda |
| try-with-resources | `try (var r = …) {}` | auto-close |
| Text block | `"""…"""` | real newlines in literals |
| var | `var l = List.of(1);` | local inference only (10+) |
| Annotation | `@Transactional` | metadata as syntax |
| module-info | `requires java.sql;` | JPMS (9+) |

## Things Java does NOT have

- No operator overloading — ever. `+` on a money type is illegal; pick a method.
- No multiple inheritance of implementation (interfaces only, and they can't hold instance state without fields being static).
- No default arguments, no named parameters, no multiple return values.
- No closures that capture mutable locals; no `defer`; no raw function pointers.
- No raw C interop: JNI exists but is a swamp; FFM (22+) is the modern path.
- Semicolons are mandatory and the compiler enforces them — no auto-insertion games.

## Pitfalls worth internalizing

- **`==` on references** — `a.equals(b)` vs `a == b`; the classic null-safety mistake, and `Optional` does not save you from it.
- **Checked exceptions** — the compiler forces you to handle or declare; most new code finds this noise, and Spring's proxy layer adds one more layer of `RuntimeException`-vs-checked friction.
- **Generics erasure** — `Class<T>` cannot be instantiated; `new T()` is impossible; `List<T>` and `List<Object>` are the same at runtime.
- **String is immutable** — every `+` makes a new object; use `StringBuilder` in loops.
- **Interfaces + proxies** — Spring's AOP, transactions, and DI all lean on JDK/CGLIB proxies; you cannot proxy `final` classes or non-abstract methods.
- **Lambdas capture, not alias** — a captured local is a snapshot of the value; mutating the variable, not the object, is the source of most lambda bugs.
