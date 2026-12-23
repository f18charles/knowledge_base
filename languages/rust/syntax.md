---
title: Rust Syntax
type: language
status: draft
confidence: medium
sources:
  - https://doc.rust-lang.org/book/
  - https://doc.rust-lang.org/reference/
  - https://course.rs/about-book.html
tags: [languages, rust, syntax]
created: 2026-12-23
updated: 2026-12-23
---

# Rust syntax

Rust is a statically typed, compiled systems language with no GC and no runtime: memory is managed through compile-time ownership and borrowing rules. It is multi-paradigm (imperative, functional, generic), but the distinctive syntax is about lifetimes, ownership, and pattern matching — the features that let the compiler prove safety rather than trust the programmer.

## Brief history

- **2006** — Graydon Hoare starts Rust at Mozilla as a personal project; the first compiler (rustc) is written in Rust (self-hosting from early on).
- **2010–2012** — Rust is announced at Mozilla; the language changes radically several times (managed pointers, then ownership).
- **2015** — Rust 1.0 released: ownership/borrowing, traits, `Result` error handling, Cargo 1.0. The backwards-compatibility promise starts here.
- **2018** — Rust 2018 edition: `async`/`await` groundwork, NLL (non-lexical lifetimes), path clarity, `dyn Trait`.
- **2019–2021** — `async`/`await` stabilizes (1.39, 2019); Rust 2021 edition (disjoint captures, IntoIterator for arrays, `TryFrom`/`TryInto` in prelude); foundation (Rust Foundation) launches.
- **2022–2024** — Let-else (1.65), `impl Trait` in return positions, generic associated types (GATs, 1.65), `async fn` in traits (1.75), Rust 2024 edition (2025: RPIT lifetime capture, `gen` blocks groundwork, unsafe extern).
- **Today** — editions every ~3 years, releases every 6 weeks; the language is stable and focused on async ergonomics, compile speed, and formal-methods/embedded (Ferrocene) adoption.

## Feature overview

What Rust hands you, grouped. Each item is shown syntactically in the sections below.

**Ownership and memory**
- Move semantics by default; `Copy` for trivially copyable types
- `&T` shared reference, `&mut T` mutable reference; lifetimes `'a`
- `Box<T>` heap, `Rc<T>`/`Arc<T>` shared ownership, `RefCell<T>`/`Mutex<T>` interior mutability
- No GC, no null — absence is `Option<T>`

**Types and polymorphism**
- Structs (named, tuple, unit), enums (algebraic data types), traits (no inheritance), generics
- `impl Trait`, `dyn Trait` (trait objects), associated types, newtypes
- `match` with exhaustiveness checking; `if let`/`let else`; closures `|x| x + 1`
- `Result<T, E>` + `?` for error propagation; `panic!` for unrecoverable bugs

**Concurrency**
- `std::thread`, `Send`/`Sync` auto traits enforced by the compiler
- Channels (`std::sync::mpsc`), `Arc<Mutex<T>>`, `RwLock`, atomics
- `async`/`await` with external runtimes (Tokio, smol, async-std)

**Tooling**
- `cargo` (build, test, doc, bench, publish), `rustfmt`, `clippy`, `rust-analyzer`
- Cargo features for conditional compilation; `unsafe` blocks for raw pointers/FFI

**Deliberately missing**
- No GC, no runtime (except `std` init), no inheritance, no overloading (traits instead)
- No null, no exceptions, no stable ABI, no default struct fields (use `Default`/`..Default::default()`)

## Outline

- Cargo and modules
- Variables, types, ownership
- Structs, enums, methods
- Pattern matching
- Traits and generics
- Errors and `?`
- Iterators and closures
- Concurrency and async
- Unique-syntax cheat sheet
- Pitfalls

## Cargo and modules

```rust
// Cargo.toml: name, version, edition = "2024", dependencies = { serde = "1" }
// src/main.rs — crate root for a binary; src/lib.rs for a library
mod money;                       // module from src/money.rs or src/money/mod.rs
use std::collections::HashMap;

fn main() {
    let mut counts: HashMap<&str, i32> = HashMap::new(); // everything in std is in scope via prelude
    counts.insert("a", 1);
    println!("{:?}", counts);
}
```

## Variables, types, ownership

```rust
let x: i32 = 5;                  // type annotation; i32 is the default integer
let mut y = 10;                  // immutable by default — `mut` opts into mutation
let name = "Ada";                // &str: string slice (borrowed)
let owned = String::from(name);  // String: owned, heap-allocated, grows

let tuple: (i32, &str) = (1, "a");
let arr: [i32; 3] = [1, 2, 3];   // fixed-size array
let v: Vec<i32> = vec![1, 2, 3]; // growable vector
let opt: Option<i32> = Some(1);  // absence is explicit; None instead of null

// ownership: assigning moves unless the type is Copy (numbers, bool, chars)
let a = String::from("hi");
let b = a;                        // a is moved into b; using `a` now is a compile error
let c = b.clone();                // explicit deep copy

// borrowing: references don't take ownership
fn len(s: &str) -> usize { s.len() }
let s = String::from("hello");
let n = len(&s);                  // shared borrow; many &T can coexist
let r = &mut s;                   // mutable borrow: exclusive — no other borrows alive
r.push_str(" world");

// lifetimes: annotate when the compiler needs to know which borrow a reference refers to
fn longest<'a>(a: &'a str, b: &'a str) -> &'a str {
    if a.len() >= b.len() { a } else { b }
}
```

## Structs, enums, methods

```rust
#[derive(Debug, Clone, PartialEq)]   // derive common traits via macro
struct Point { x: f64, y: f64 }
struct Units(f64);                    // tuple struct: newtype pattern
struct Marker;                        // unit struct

impl Point {
    fn new(x: f64, y: f64) -> Self { Point { x, y } }
    fn norm(&self) -> f64 { (self.x * self.x + self.y * self.y).sqrt() } // &self = borrow
    fn scale(&mut self, k: f64) { self.x *= k; self.y *= k; }           // &mut self = mutate
}

// enum: algebraic data type — each variant can carry data
enum Shape {
    Circle { radius: f64 },
    Rect { w: f64, h: f64 },
    Empty,
}
```

## Pattern matching

```rust
fn area(s: &Shape) -> f64 {
    match s {
        Shape::Circle { radius } => std::f64::consts::PI * radius * radius,
        Shape::Rect { w, h } => w * h,
        Shape::Empty => 0.0,
    }                              // no `default`: the compiler requires all variants covered
}

let opt: Option<i32> = Some(3);
if let Some(v) = opt { println!("{v}"); }   // match one arm
let Some(v) = opt else { return; };         // let-else (1.65): bind or diverge
while let Some(top) = stack.pop() {}        // loop with pattern
let (a, b) = (1, 2);                        // destructuring
match &v[..] {
    [] => {},
    [first] => println!("{first}"),
    [first, .., last] => println!("{first}..{last}"), // slice patterns + rest
}
```

## Traits and generics

```rust
trait Area {                                 // like an interface, but no inheritance
    fn area(&self) -> f64;
    fn describe(&self) -> String { format!("{}", self.area()) } // default method
}

impl Area for Shape {                        // multiple traits per type; no class hierarchy
    fn area(&self) -> f64 { area(self) }
}

fn print_area<T: Area>(shape: &T) { println!("{}", shape.area()); } // generic: monomorphized
fn print_dyn(shape: &dyn Area) { println!("{}", shape.area()); }    // dynamic dispatch

fn largest<T>(items: &[T]) -> T where T: PartialOrd + Copy {        // where clause bounds
    let mut max = items[0];
    for &x in items { if x > max { max = x; } }
    max
}

// associated types & impl Trait
trait Iterator { type Item; fn next(&mut self) -> Option<Self::Item>; } // std trait sketch
fn evens() -> impl Iterator<Item = i32> { (0..10).filter(|n| n % 2 == 0) }
```

## Errors and `?`

```rust
use std::num::ParseIntError;
use std::fs;

#[derive(Debug)]
enum AppError { Io(std::io::Error), Parse(ParseIntError) }   // custom error enum
impl From<std::io::Error> for AppError {                      // enables `?` conversion
    fn from(e: std::io::Error) -> Self { AppError::Io(e) }
}

fn read_num(path: &str) -> Result<i32, AppError> {            // no exceptions: errors are values
    let text = fs::read_to_string(path)?;                      // `?` returns early on Err
    let n: i32 = text.trim().parse()?;
    Ok(n)
}

fn main() {
    match read_num("x.txt") {
        Ok(n) => println!("got {n}"),
        Err(e) => eprintln!("error: {e:?}"),
    }
    panic!("unrecoverable bug"); // abort/unwind; don't use for control flow
}
```

## Iterators and closures

```rust
let v = vec![1, 2, 3, 4];
let doubled: Vec<i32> = v.iter().map(|x| x * 2).collect();     // closures + lazy iterators
let total: i32 = v.iter().filter(|&&x| x > 2).sum();           // adapters chain without allocation
let found = v.iter().find(|&&x| x == 3);                       // Option<&i32>
let grouped: Vec<Vec<i32>> = v.chunks(2).map(|c| c.to_vec()).collect();

let add = |a: i32, b: i32| -> i32 { a + b };                   // closure capturing by reference
let mover = move || println!("{total}");                       // move closure takes ownership
```

## Concurrency and async

```rust
use std::thread;
use std::sync::{Arc, Mutex};

let counter = Arc::new(Mutex::new(0));               // shared ownership + lock
let mut handles = vec![];
for _ in 0..4 {
    let c = Arc::clone(&counter);
    handles.push(thread::spawn(move || {             // compiler rejects data races via Send/Sync
        *c.lock().unwrap() += 1;
    }));
}
for h in handles { h.join().unwrap(); }

let (tx, rx) = std::sync::mpsc::channel();           // multi-producer, single-consumer channel
tx.send(42).unwrap();
let v = rx.recv().unwrap();

// async/await needs an external runtime (Tokio is the default choice)
#[tokio::main]
async fn main() {
    let a = fetch("a");
    let b = fetch("b");
    let (ra, rb) = tokio::join!(a, b);               // run concurrently on the runtime
    println!("{ra} {rb}");
}
async fn fetch(url: &str) -> String { url.to_string() }
```

## Unique-syntax cheat sheet

| Feature | Syntax | Note |
|---|---|---|
| Ownership move | `let b = a;` | `a` unusable after move unless `Copy` |
| Borrow | `&x` / `&mut x` | many shared XOR one mutable borrow |
| Lifetime | `fn f<'a>(x: &'a str) -> &'a str` | ties output borrow to input |
| `match` | `match x { A => .., _ => .. }` | exhaustive, binds patterns |
| `if let` / `let else` | `if let Some(v) = o {}` | pattern test without full match |
| `impl Trait` | `fn f() -> impl Iterator<Item = T>` | opaque return type |
| `?` operator | `let x = f()?;` | early return on `Err`/`None` |
| Tuple struct | `struct Id(u64);` | newtype, zero-cost abstraction |
| `#[derive(...)]` | `#[derive(Debug, Clone)]` | macro-generated trait impls |
| `macro!` | `println!("{}", x)` | compile-time syntax extension |
| Atomics/locks | `Arc<Mutex<T>>` | compile-time checked shared mutation |
| `unsafe` block | `unsafe { *ptr }` | opt out of safety checks explicitly |
| `..` struct update | `Config { port: 80, ..base }` | fill remaining fields from another value |

## Things Rust does NOT have

- No GC and no runtime — memory via ownership/borrowing, not a collector.
- No `null`/`undefined` — `Option<T>` is explicit absence.
- No exceptions — `Result<T, E>` + `?`; `panic!` is for bugs.
- No inheritance, no method overloading (traits and generic impls instead).
- No stable ABI; no default struct fields or default function arguments (builder/`Default` patterns instead).
- No implicit numeric conversions; `as` casts are explicit (and can truncate).
- No `async` runtime in `std`; no `await` without an executor (Tokio, smol, etc.).
- No checked integer overflow in release builds by default (wraps; use `checked_*`/`wrapping_*`).

## Pitfalls worth internalizing

- **Borrow checker fights on graphs** — linked lists and parent pointers need `Rc<RefCell<T>>`, arenas, or index handles; don't fight it with `unsafe`.
- **One mutable borrow at a time** — holding a `&mut` across a call while another reference is alive is a compile error; restructure scopes or split data.
- **`clone()` to silence the borrow checker** — works but hides performance problems; understand why the borrow failed first.
- **Move closures capture by value** — `move ||` takes ownership; you may need `Arc::clone` for sharing across threads.
- **`unwrap()` in production** — panics on `None`/`Err`; use `?`, `expect("why")`, or explicit matching.
- **Integer overflow** — debug builds panic, release builds wrap by default; use `checked_add`/`saturating_add`.
- **String vs `&str`** — `String` owns, `&str` borrows; APIs should take `&str` unless they need ownership.
- **Async is not concurrent without `join!`/`spawn`** — sequential `.await`s run one after another; `Pin`/lifetimes on futures surprise newcomers.
- **Proc macros slow compilation** — heavy derive/attribute macros (Serde, SQLx) dominate build times; keep an eye on `cargo build --timings`.
- **No stable ABI across crates** — mixing compiler versions or dynamic plugins fails; FFI needs `extern "C"`/`#[repr(C)]`.
