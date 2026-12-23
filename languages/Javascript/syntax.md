---
title: JavaScript Syntax
type: language
status: draft
confidence: medium
sources:
  - https://developer.mozilla.org/en-US/docs/Web/JavaScript/Guide
  - https://tc39.es/ecma262/
  - https://nodejs.org/api/
tags: [languages, javascript, syntax]
created: 2026-12-23
updated: 2026-12-23
---

# JavaScript syntax

JavaScript is a dynamically typed, multi-paradigm language with a C-like syntax: braces, semicolons (optional via automatic insertion), and functions as first-class values. Modern JavaScript (ES2015 and later) is a different language from the pre-2015 scripting era — `let`/`const`, arrow functions, classes, modules, Promises, `async`/`await`, optional chaining, and top-level await are now baseline.

## Brief history

- **1995** — Brendan Eich writes JavaScript in 10 days at Netscape (named "Mocha", then "LiveScript", then "JavaScript" for marketing). Standardized as ECMAScript in 1997.
- **1999–2009** — ES3 (1999) is the baseline for years; ES5 (2009) adds `strict mode`, `JSON`, `Array` methods (`map`/`filter`/`reduce`), getters/setters. AJAX and jQuery dominate.
- **2015** — ES6/ES2015 is the biggest change ever: `let`/`const`, arrow functions, classes, template literals, destructuring, modules, Promises, `Map`/`Set`, generators. The language splits into "old JS" and "modern JS".
- **2016–2020** — annual releases: `async`/`await` (ES2017), object spread (ES2018), `BigInt` and optional catch binding (ES2019), optional chaining + nullish coalescing (ES2020), `Promise.allSettled`.
- **2021–2025** — class fields and private `#x` (ES2022), top-level `await` (ES2022), `Array`/`Object` copy-by-change helpers (ES2023), `Object.groupBy`/`Promise.withResolvers` (ES2024), iterator helpers and `Set` methods (ES2025).
- **Today** — TC39 ships yearly; runtimes are V8 (Chrome/Node/Deno), SpiderMonkey (Firefox), JavaScriptCore (Safari/Bun). Node.js (2009) made JS a server language; TypeScript layers types on top.

## Feature overview

What JavaScript hands you, grouped. Each item is shown syntactically in the sections below.

**Values and types**
- Primitives: `string`, `number` (all IEEE-754 doubles), `boolean`, `bigint`, `symbol`, `null`, `undefined`
- Objects and arrays; `Map`, `Set`, `WeakMap`, `Date`, `RegExp`
- `let`/`const` block scoping, destructuring defaults and rest/spread

**Functions and objects**
- Functions, arrow functions, closures, IIFEs
- Prototypes + `class` syntax (sugar over prototypes)
- Getters/setters, computed properties, private fields `#x`
- `this` bound by call site (arrow functions keep lexical `this`)

**Control and async**
- `if`/`else`, `switch`, `for`/`for..of`/`for..in`, `try`/`catch`/`finally`
- Promises, `async`/`await`, `Promise.all`/`allSettled`/`race`/`any`
- Generators (`function*`, `yield`), async generators, iterators
- Optional chaining `?.`, nullish coalescing `??`, logical assignment `&&=`/`??=`

**Modules and tooling**
- ES modules (`import`/`export`); CommonJS in Node (`require`/`module.exports`)
- Node/Bun/Deno runtime; Vite/esbuild/Rollup bundlers; npm registry
- JSDoc types optionally checked via `// @ts-check`

**Deliberately missing**
- No static types (add TypeScript/JSDoc), no integer type besides `BigInt`, no thread primitives in-browser, no operator overloading, no tail-call optimization (except Safari), no standard library beyond built-ins

## Outline

- Modules
- Variables and types
- Functions and closures
- Objects, classes, and `this`
- Control flow and iteration
- Async and Promises
- Unique-syntax cheat sheet
- Pitfalls

## Modules

```js
// ES modules (standard, browser + Node with "type": "module")
import { readFile } from "node:fs/promises";
import defaultThing, { helper as h } from "./lib.js";

export const PI = 3.14;
export default function main() { console.log(PI); }

// CommonJS (legacy Node default)
// const fs = require("node:fs");
// module.exports = { main };
```

## Variables and types

```js
const name = "Ada";               // block-scoped, cannot be reassigned
let count = 0;                    // block-scoped, reassignable
// var is function-scoped and hoisted — avoid in new code

let anything = 42;
anything = "now a string";        // dynamically typed

const big = 9007199254740993n;    // BigInt literal
const sym = Symbol("id");         // unique symbol

const [a, b = 2, ...rest] = [1, undefined, 3, 4];  // destructuring + default + rest
const { x, y: yy = 0, ...others } = { x: 1, z: 2 }; // object destructuring + rename

const merged = { ...others, z: 3 };                 // object spread
const copy = [...rest, 5];                          // array spread

const maybe = undefined;
const value = maybe?.nested?.prop ?? "default";     // optional chaining + nullish (2020)
```

## Functions and closures

```js
function add(a, b = 0) { return a + b; }            // default param
const inc = (n) => n + 1;                           // arrow: no own `this`/`arguments`
const sum = (...nums) => nums.reduce((s, n) => s + n, 0); // rest params
const double = n => n * 2;                          // single param, no parens needed

function counter() {
  let n = 0;                                        // captured by closure
  return () => ++n;
}
const next = counter();
next(); // 1
next(); // 2
```

## Objects, classes, and `this`

```js
const user = {
  id: 1,
  name: "Ada",
  [key]: "computed key",                 // computed property
  greet() { return `Hi ${this.name}`; }, // method shorthand, `this` = user when called as user.greet()
  get label() { return `#${this.id}`; },
};

const { greet } = user;
// greet()  -> TypeError/undefined: `this` is lost when detached
const bound = user.greet.bind(user);     // fix with bind, or call user.greet()

class Account {
  #balance = 0;                          // private field (ES2022)
  static count = 0;                      // static field
  constructor(owner) { this.owner = owner; Account.count++; }
  deposit(n) { this.#balance += n; return this; } // method chaining
  get balance() { return this.#balance; }
}
```

## Control flow and iteration

```js
if (ok) { ... } else if (x > 1) { ... } else { ... }

switch (status) {
  case "ok": break;
  default: break;
}

for (let i = 0; i < 3; i++) {}
for (const item of items) {}            // values of iterable (arrays, strings, Map, Set)
for (const key in obj) {}               // enumerable keys as strings (objects; avoid on arrays)

items.forEach((it, i) => {});           // no break; use for..of if you need early exit

try {
  risky();
} catch (err) {                         // optional catch binding: catch {}
  console.error(err);
} finally {
  cleanup();
}

if (true) throw new Error("boom");      // throw anything; Error gives a stack
```

## Async and Promises

```js
async function loadUser(id) {            // async fn always returns a Promise
  const res = await fetch(`/api/users/${id}`);
  if (!res.ok) throw new Error("failed");
  return res.json();
}

loadUser(1).then(u => console.log(u)).catch(err => console.error(err)); // Promise chain

const [a, b] = await Promise.all([loadUser(1), loadUser(2)]); // run concurrently, fail fast
const settled = await Promise.allSettled([loadUser(1), loadUser(2)]); // never rejects

// generators: lazy sequences; async generators combine yield + await
function* range(n) { for (let i = 0; i < n; i++) yield i; }
async function* pages(url) { while (url) { const r = await fetch(url); yield r.json(); } }
```

## Unique-syntax cheat sheet

| Feature | Syntax | Note |
|---|---|---|
| Arrow function | `(a, b) => a + b` | lexical `this`, no `arguments` |
| Nullish coalescing | `a ?? b` | only for `null`/`undefined` (vs `\|\|`) |
| Optional chaining | `a?.b` | short-circuits to `undefined` |
| Spread / rest | `{...o}`, `(...a)` | shallow copies and variadics |
| Destructuring | `const {x, y: y2} = o` | rename + default + rest |
| Template literal | `` `hi ${name}` `` | interpolation + tagged templates |
| Private field | `this.#x` | runtime-enforced private (ES2022) |
| Top-level await | `await f()` in a module | ES2022 modules only |
| `for..of` vs `for..in` | values vs keys | `in` walks the prototype chain |
| Strict equality | `===` / `!==` | always prefer over `==` |
| Tagged template | `` tag`...` `` | function receiving strings + values |
| Generator | `function* f() { yield 1 }` | resumable iterator |

## Things JavaScript does NOT have

- No static type system (use TypeScript or JSDoc `@ts-check`).
- No integer type; all numbers are doubles (`BigInt` is separate).
- No operator overloading, no method overloading, no named arguments.
- No true private fields before ES2022 (`#x` now provides them; `_x` is convention).
- No threads in the browser (Web Workers are separate contexts); Node has `worker_threads`.
- No tail-call optimization in most engines; deep recursion can overflow the stack.
- No standard `sleep` or blocking I/O; everything async is Promise-based.
- No built-in binary output; Node/Deno/Bun are needed to run outside a browser.

## Pitfalls worth internalizing

- **`==` coerces** — `"1" == 1`, `null == undefined`, `[] == false` are all true; use `===` unless you explicitly want `nullish`.
- **Falsy values** — `0`, `""`, `null`, `undefined`, `NaN`, `false` are falsy; defaulting with `||` breaks on `0`/`""` — use `??`.
- **`this` is dynamic** — detaching a method (`const f = obj.m; f()`) loses `this`; arrow functions inherit it lexically.
- **Floating point** — `0.1 + 0.2 !== 0.3`; use integer cents or a decimal library for money.
- **`await` in loops** — sequential awaits are slower; collect Promises and `Promise.all`, but mind concurrency limits.
- **Missing `await`** — an unawaited Promise rejection can be unhandled; `no-floating-promises` lint rule catches it.
- **`typeof null === "object"`** — check `x === null` explicitly; `Array.isArray` for arrays.
- **Array sort mutates and compares as strings** — `[10, 9].sort()` gives `[10, 9]`; pass `(a, b) => a - b`.
- **Hoisting** — `var` and function declarations hoist; `let`/`const` are in a temporal dead zone until initialized.
- **`for..in` walks the prototype chain** — use `Object.keys`/`for..of` for own data.
