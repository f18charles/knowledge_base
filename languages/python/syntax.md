---
title: Python Syntax
type: language
status: draft
confidence: medium
sources:
  - https://docs.python.org/3/reference/
  - https://peps.python.org/pep-0695/
  - https://docs.python.org/3/whatsnew/3.12.html
tags: [languages, python, syntax]
created: 2026-12-23
updated: 2026-12-23
---

# Python syntax

Python is a dynamically typed, interpreted language designed around readability: indentation instead of braces, dynamic types with optional type hints, and everything-is-an-object. Modern Python (3.12/3.13+) looks very different from 2.x or even 3.6 — structural pattern matching, PEP 695 generic syntax, and typed `match`/`case` are everyday tools now.

## Brief history

- **1989–91** — Guido van Rossum starts Python at CWI as a successor to ABC: readable syntax, exceptions, modules. Python 0.9.0 ships in 1991.
- **1994** — Python 1.0; `lambda`, `map`, `filter`, `reduce` arrive with functional features.
- **2000** — Python 2.0: list comprehensions, garbage collection, Unicode strings.
- **2008** — Python 3.0 breaks backwards compatibility (print as a function, `str`/`bytes` split, integer division). The 2→3 migration takes a decade.
- **2016–18** — Type hints land (PEP 484), followed by variable annotations (3.6), dataclasses (3.7), walrus operator (3.8).
- **2020** — Python 2 is officially retired; 3.9 adds `dict` merge operators and built-in generics (`list[int]`).
- **2021–22** — 3.10 adds structural pattern matching (`match`/`case`) and `X | Y` unions; 3.11 brings much faster CPython and `ExceptionGroup`.
- **2023–24** — 3.12 adds PEP 695 type parameter syntax (`def f[T](x: T)`) and `type` statements; 3.13 introduces experimental free-threaded builds (no GIL) and a JIT compiler project.
- **Today** — annual October releases; the language is stable and focuses on performance and typing rather than new syntax.

## Feature overview

What Python hands you, grouped. Each item is shown syntactically in the sections below.

**Types and data**
- Dynamic typing, optional gradual type hints checked by mypy/pyright
- Built-in collections: `list`, `dict`, `set`, `tuple`, comprehensions
- Classes with multiple inheritance and duck typing; `dataclass` for value types
- `Protocol` — structural typing for static checkers
- PEP 695 generic syntax (3.12+): `class Box[T]:`

**Functions and control**
- First-class functions, closures, decorators, generators
- Default arguments, keyword arguments, `*args`/`**kwargs`
- `match`/`case` — structural pattern matching (3.10+)
- Exceptions via `try`/`except`/`else`/`finally`; `with` for context managers

**Concurrency**
- `threading` (I/O, limited by the GIL), `multiprocessing` (CPU)
- `asyncio` — `async`/`await` coroutines
- Free-threaded CPython (3.13+ experimental) for threads without the GIL

**Tooling**
- `pip` + `venv` (or `uv`), `pytest`, `ruff`/`flake8`, `mypy`/`pyright`, `black`
- REPL and Jupyter notebooks built around the language

**Deliberately missing**
- No braces/semicolons, no compile step, no true access modifiers (`_private` is convention)
- No method overloading (defaults/`*args` instead), no tail-call optimization
- No static type enforcement at runtime (hints are metadata)

## Outline

- Package model
- Declarations and types
- Control flow
- Functions, decorators, generators
- Classes, dataclasses, protocols
- Pattern matching
- Concurrency
- Unique-syntax cheat sheet
- Pitfalls

## Package model

```python
# module.py — every file is a module; packages are directories with __init__.py
import os
from pathlib import Path

def main() -> None:
    print(Path.cwd())

if __name__ == "__main__":   # only run when executed directly, not when imported
    main()
```

## Declarations and types

```python
x: int = 5
y = x + 1.5                    # dynamic: y is a float, no declaration needed
name = "Ada"
items = [1, 2, 3]              # list (mutable, ordered)
mapping = {"a": 1, "b": 2}     # dict (insertion-ordered)
unique = {1, 2, 2}             # set -> {1, 2}
point = (3, 4)                 # tuple (immutable)

# type hints (PEP 484/585): checked by mypy/pyright, ignored at runtime
def greet(name: str) -> str:
    return f"Hello, {name}"     # f-string (3.6+)

optional: str | None = None     # X | None union (3.10+)

# PEP 695 type parameters (3.12+)
def first[T](items: list[T]) -> T:
    return items[0]

class Box[T]:
    def __init__(self, value: T) -> None:
        self.value = value

type Point = tuple[float, float]   # type alias statement (3.12+)
```

## Control flow

```python
if ok:                         # no parentheses required; indentation defines the block
    pass
elif x > 1:
    ...
else:
    ...

for i in range(3):             # range is lazy
    print(i)

for k, v in mapping.items():   # unpack in the loop head
    ...

while condition:
    break                      # no labeled break; use a flag, function, or exception

# comprehension: list/dict/set/generator in one expression
squares = [n * n for n in range(10) if n % 2 == 0]
lookup = {k: v for k, v in mapping.items() if v > 1}
gen = (n * n for n in range(10))   # lazy generator expression

# walrus: assign inside an expression (3.8+)
if (n := len(items)) > 5:
    print(n)
```

## Functions, decorators, generators

```python
def sum_all(*args: int, **kwargs: str) -> int:
    return sum(args)           # *args -> tuple, **kwargs -> dict

def retry(fn, attempts=3):     # default arguments are evaluated once at def time!
    def wrapper(*args, **kwargs):
        for _ in range(attempts):
            try:
                return fn(*args, **kwargs)
            except Exception:
                pass
        raise RuntimeError("gave up")
    return wrapper

@retry                       # decorator: shorthand for fn = retry(fn)
def fetch() -> str:
    return "ok"

def countdown(n):              # generator: yield suspends and resumes
    while n > 0:
        yield n
        n -= 1

for x in countdown(3):
    print(x)
```

## Classes, dataclasses, protocols

```python
class Product:
    def __init__(self, name: str, price: float) -> None:
        self.name = name        # public by convention; _private / __mangled exist
        self.price = price

    def __repr__(self) -> str:  # dunder methods = operator protocol
        return f"Product({self.name!r}, {self.price!r})"

    @property                   # getter as attribute
    def tax(self) -> float:
        return self.price * 0.2

    @staticmethod
    def describe() -> str:
        return "product"

from dataclasses import dataclass

@dataclass                      # generates __init__, __repr__, __eq__
class Point:
    x: float
    y: float
    z: float = 0.0              # default field

from typing import Protocol

class Closeable(Protocol):      # structural typing: any object with close() fits
    def close(self) -> None: ...

class FileHandle:
    def close(self) -> None: ...
```

## Pattern matching (3.10+)

```python
def area(shape):
    match shape:               # structural pattern matching
        case {"type": "circle", "radius": r}:
            return 3.14 * r * r            # mapping pattern with capture
        case [x, y]:                       # sequence pattern
            return x * y
        case Point(x=0, y=0):              # class pattern
            return 0
        case str() as s if s.startswith("no"):
            return -1
        case _:
            return None                     # wildcard
```

## Concurrency

```python
# threading: good for I/O, limited by the GIL for CPU work
import threading

t = threading.Thread(target=work, args=(1,))
t.start()
t.join()

# asyncio: single-threaded cooperative concurrency for I/O
import asyncio

async def fetch(url: str) -> str:
    await asyncio.sleep(0.1)
    return url

async def main() -> None:
    results = await asyncio.gather(fetch("a"), fetch("b"))

asyncio.run(main())

# context managers: auto-close on exit, even on exceptions
with open("data.txt") as f:
    data = f.read()

# multiprocessing: real parallelism for CPU-bound work
from multiprocessing import Pool

with Pool(4) as pool:
    squares = pool.map(square, [1, 2, 3, 4])
```

## Unique-syntax cheat sheet

| Feature | Syntax | Note |
|---|---|---|
| Keyword args | `f(x=1, y=2)` | call by name; defaults at def time |
| `*args` / `**kwargs` | `def f(*a, **k)` | pack positional/keyword args |
| Comprehension | `[x for x in xs if x]` | list/dict/set/generator |
| Walrus | `if (n := f()):` | assign in an expression (3.8+) |
| Decorator | `@cache` | wraps the function object |
| Generator | `yield x` | lazy, resumable function |
| Context manager | `with open(...) as f:` | `__enter__`/`__exit__` protocol |
| `match`/`case` | `case {"k": v}:` | structural patterns (3.10+) |
| PEP 695 generics | `def f[T](x: T):` | type params without `TypeVar` (3.12+) |
| Union type | `str \| None` | `X \| Y` spelling (3.10+) |
| f-string | `f"{x=:.2f}"` | formatting + debug `=` (3.8+) |

## Things Python does NOT have

- No compile step, no `const`, no static type enforcement at runtime.
- No true private members — `_name`/`__name` are conventions/mangling only.
- No method overloading by signature (defaults and `*args` instead); no `out` params (return a tuple).
- No tail-call optimization; deep recursion hits `RecursionError`.
- No braces or semicolons; indentation is syntax.
- No built-in switch fall-through or labeled loops; use `match` or helpers.
- No GIL-free default runtime yet (free-threaded builds are experimental in 3.13+).

## Pitfalls worth internalizing

- **Mutable default arguments** — `def f(xs=[])` shares one list across calls; use `None` and create inside.
- **Late-binding closures** — lambdas in a loop capture the variable, not its value; bind with `f(i=i)` or a factory.
- **Default args evaluate once** — `def f(t=time.time())` uses the import-time value.
- **`is` vs `==`** — `is` compares identity (use only for `None`, `True`, `False`); `==` compares value.
- **Shallow copies** — `list2 = list1.copy()` copies the list, not the nested objects; use `copy.deepcopy`.
- **The GIL surprises CPU threads** — `ThreadPoolExecutor` won't speed up pure-Python number crunching; use processes, vectorized libs, or native extensions.
- **Import cycles and heavy imports** — modules execute top to bottom; big packages at import time slow startup and can deadlock with multiprocessing's spawn mode.
