---
title: TypeScript Syntax
type: language
status: draft
confidence: medium
sources:
  - https://www.typescriptlang.org/docs/handbook/2/everyday-types.html
  - https://www.typescriptlang.org/docs/handbook/2/types-from-types.html
  - https://www.typescriptlang.org/tsconfig/
tags: [languages, typescript, syntax]
created: 2026-12-23
updated: 2026-12-23
---

# TypeScript syntax

TypeScript is JavaScript plus a static, structural type system that is completely erased at compile time. Every valid JS file is (almost) valid TypeScript, and every type annotation vanishes in the emitted JavaScript. What makes TS distinctive is not new runtime syntax but the type-level language layered on top: unions, literal types, generics, type guards, and type operators.

## Brief history

- **2012** — Microsoft opens TypeScript 0.8, designed by Anders Hejlsberg (also C# and Delphi), to make large JavaScript apps manageable. Ships with Visual Studio.
- **2014–16** — TypeScript 1.x/2.0: type definitions via `@types`, union types, type guards, `strictNullChecks` (2.0), control-flow analysis.
- **2017–18** — TypeScript 2.x/3.0: `--strict` mode, conditional types, `unknown`, project references, `import` types.
- **2019–21** — 3.x/4.x: optional chaining/nullish (matching JS), variadic tuple types, template literal types, `satisfies` is still ahead.
- **2022–23** — TypeScript 4.9 `satisfies`; 5.0 decorators + `const` type parameters; 5.x performance work; Node/Deno/Bun begin running `.ts` directly via type stripping.
- **2024–25** — TypeScript 5.7/5.8/5.9; a native Go-based compiler port (`tsgo`) is developed for ~10x faster type-checking. `erasableSyntaxOnly` flags discourage non-strippable features (enums, namespaces, parameter properties).
- **Today** — TypeScript is the default for new web and Node projects; the type system is frozen-ish, the investment is per-performance and tooling.

## Feature overview

What TypeScript hands you over JavaScript, grouped. Each item is shown syntactically in the sections below.

**Type annotations and inference**
- Primitive types: `string`, `number`, `boolean`, `bigint`, `symbol`, `null`, `undefined`
- Type inference on `const`/`let`, function returns, arrays, objects
- `unknown` (safe top type) vs `any` (opt out); `never` (bottom type)
- `strict` mode: `strictNullChecks`, `noImplicitAny`, etc.

**Composite and structural types**
- Interfaces and type aliases — both structural
- Literal types, unions (`A | B`), intersections (`A & B`)
- Object types, tuples, arrays (`T[]` / `Array<T>`), `readonly`
- Optional (`x?: T`) and index signatures

**Generics and type-level programming**
- Generic functions, classes, interfaces, constraints (`extends`)
- `keyof`, `typeof`, indexed access `T[K]`
- Mapped types (`{ [K in keyof T]: ... }`), conditional types (`T extends U ? X : Y`), `infer`
- Template literal types

**Narrowing**
- `typeof`, `instanceof`, `in`, equality, truthiness, discriminant properties
- Type predicates (`x is Foo`) and assertion functions
- Exhaustiveness checking via `never`

**Modules and tooling**
- ES modules (`import`/`export`), `tsconfig.json`, `tsc --noEmit`
- Declaration files `.d.ts` for untyped JS; `@types/*`
- Runtime schemas (Zod/valibot) for data at trust boundaries — types are erased

**Deliberately missing**
- No runtime type reflection, no nominal classes as the only option, no checked exceptions
- No method overloading by implementation (only overload signatures); no `friend`, no operator overloading

## Outline

- Package/module model
- Types and inference
- Interfaces and type aliases
- Unions, literals, narrowing
- Generics and type operators
- Classes and enums
- Async and modules
- Unique-syntax cheat sheet
- Pitfalls

## Package model

```ts
// ES modules, one file = one module
import type { User } from "./user.ts";   // type-only import: erased, no runtime edge
import { loadUser } from "./user.ts";    // value import

export interface Product { id: number; name: string }
export function price(p: Product): number { return p.id * 10 }

// tsconfig.json controls the compiler:
// { "compilerOptions": { "strict": true, "target": "ES2022", "module": "NodeNext" } }
```

## Types and inference

```ts
const name: string = "Ada";           // annotation
const age = 36;                        // inferred number; literal type 36 if const + as const
let tags: string[] = [];               // Array<string>
const pair: [number, string] = [1, "a"]; // tuple: fixed length, fixed element types

let maybe: string | null = null;       // explicit nullable
let anything: any = 1;                 // opt out of checking
let safe: unknown = JSON.parse("{}");  // top type: must narrow before use
function fail(): never { throw new Error("x"); } // bottom type: never returns

function greet(name: string, greeting = "Hi"): string {  // default param inferred
  return `${greeting}, ${name}`;
}

const obj = { id: 1, title: "t" } as const; // readonly literal types
type ID = typeof obj.id;                    // 1
```

## Interfaces and type aliases

```ts
interface User {                       // structural: any matching shape is a User
  readonly id: number;                 // readonly field
  name: string;
  email?: string;                      // optional property
  [key: string]: unknown;              // index signature
}

interface Admin extends User {         // interface extension
  permissions: string[];
}

type Point = { x: number; y: number }; // type alias: same structural idea, can alias anything
type Handler = (e: Event) => void;     // function type alias

// interface vs type: interfaces can merge declarations and extend; types can be unions/tuples/conditionals
```

## Unions, literals, narrowing

```ts
type Status = "idle" | "loading" | "done";   // string literal union
type Result<T> = { ok: true; value: T } | { ok: false; error: string }; // discriminated union

function handle(r: Result<number>) {
  if (r.ok) {
    r.value;              // narrowed: TS knows ok=true branch has value
  } else {
    r.error;              // narrowed: error exists here
  }
}

function isString(x: unknown): x is string {  // type predicate
  return typeof x === "string";
}

function area(s: Shape) {
  switch (s.kind) {       // discriminant narrowing
    case "circle": return Math.PI * s.radius ** 2;
    case "rect":   return s.w * s.h;
    default: {
      const _exhaustive: never = s; // compiler proves all cases handled
      return _exhaustive;
    }
  }
}
```

## Generics and type operators

```ts
function first<T>(xs: T[]): T | undefined { return xs[0]; }   // generic function

function pick<T, K extends keyof T>(obj: T, keys: K[]): Pick<T, K> {
  return {} as Pick<T, K>;     // K constrained to keys of T
}

type ReadonlyUser = Readonly<User>;        // built-in mapped type
type Keys = keyof User;                    // "id" | "name" | "email"

// conditional type + infer
type Unwrap<T> = T extends Promise<infer U> ? U : T;
type Nested = { a: { b: number } };
type A = Nested["a"]["b"];                 // indexed access -> number

// template literal type
type EventName<T extends string> = `on${Capitalize<T>}`;
type ClickEvent = EventName<"click">;      // "onClick"
```

## Classes, enums, decorators

```ts
class Account {
  private balance = 0;              // TS access modifier (compile-time only; #balance is runtime private)
  constructor(public readonly id: string) {} // parameter property shorthand

  deposit(n: number): this {
    this.balance += n;
    return this;
  }
  get amount(): number { return this.balance; }
}

enum Color { Red, Green, Blue }     // enum emits runtime object (non-erasable; prefer union types)

// decorators (5.0 standard, stage 3) — used by Angular/Nest/TypeORM
@sealed
class Service {}
```

## Async, modules, runtime validation

```ts
async function load(id: number): Promise<User> {
  const res = await fetch(`/api/users/${id}`);  // strictNullChecks: res checked
  if (!res.ok) throw new Error("failed");
  return res.json() as Promise<User>;            // cast: no runtime validation!
}

// Validate at trust boundaries — types vanish at runtime
import { z } from "zod";
const UserSchema = z.object({ id: z.number(), name: z.string() });
type ParsedUser = z.infer<typeof UserSchema>;   // type derived from schema
const user = UserSchema.parse(await res.json()); // throws on bad shape
```

## Unique-syntax cheat sheet

| Feature | Syntax | Note |
|---|---|---|
| Type annotation | `const x: number = 1` | erased at runtime |
| Type alias | `type Id = string \| number` | can alias anything |
| Interface | `interface User { name: string }` | structural, extendable |
| Union / intersection | `A \| B`, `A & B` | union needs narrowing |
| Literal type | `type S = "a" \| "b"` | values as types |
| Generic constraint | `<T extends keyof U>` | `keyof` gives key union |
| Type guard | `x is Foo` | narrows in `if` |
| `satisfies` | `const c = {...} satisfies Config` | checks without widening (4.9+) |
| `as const` | `{ kind: "a" } as const` | literal/readonly inference |
| `unknown` / `never` | top / bottom type | `unknown` needs narrowing |
| `keyof` / `typeof` | `keyof User`, `typeof obj` | type-level operators |
| `import type` | `import type { X } from "./x"` | erased, no runtime dependency |
| Optional chaining + nullish | `a?.b ?? c` | also in JS |

## Things TypeScript does NOT have

- No runtime types — `typeof`, `instanceof`, interfaces vanish; no reflection over interfaces.
- No nominal typing by default for objects (structural), though `unique symbol` brands emulate it.
- No method overloading by implementation; only overload signatures over one body.
- No operator overloading; no custom `==`/`+` semantics.
- No checked exceptions; errors are values/exceptions at runtime only.
- No `friend` or true `private` at runtime (`private` is erased; `#x` is the JS runtime-private alternative).
- No multiple inheritance; `implements` only checks shape.
- No built-in runtime validation from type annotations.

## Pitfalls worth internalizing

- **Types lie at the boundary** — `res.json() as User` is a cast, not a check. Validate external data with Zod/valibot.
- **`any` defeats the checker** — prefer `unknown` + narrowing; `as` assertions can hide real bugs.
- **`strictNullChecks` is the whole point** — turning it off removes most of the safety TypeScript sells.
- **`this` is still JavaScript** — methods passed as callbacks lose `this`; arrow functions or `bind`.
- **`enum` is non-erasable** — it emits a runtime object; with type-stripping runtimes or `erasableSyntaxOnly`, prefer union types.
- **Structural typing can surprise** — two unrelated interfaces with the same shape are interchangeable; an extra property can fail excess-property checks on object literals.
- **Array/object `const` isn't immutable** — `const` binds the name; use `readonly` / `as const` for immutability.
- **Compiler flags change behavior** — `exactOptionalPropertyTypes`, `noUncheckedIndexedAccess`, `verbatimModuleSyntax` are off unless enabled; check `tsconfig`.
