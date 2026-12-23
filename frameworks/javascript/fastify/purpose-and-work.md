---
title: Fastify Purpose and Work
type: framework
status: draft
confidence: medium
sources:
  - https://fastify.dev/docs/latest/
  - https://fastify.dev/docs/latest/Reference/Lifecycle/
  - https://fastify.dev/docs/latest/Reference/Plugins/
tags: [frameworks, javascript, fastify, purpose, architecture]
created: 2026-12-23
updated: 2026-12-23
---

# Fastify — purpose and work

Fastify is the HTTP layer for Node.js services that care about throughput and API contracts. It is deliberately thin: routing, request validation (AJV), response serialization (`fast-json-stringify`), logging (pino), and a plugin system with real encapsulation. Everything else — ORM, auth policy, templating — is a plugin or your own decorator.

## What it is / purpose

- A Node.js web framework created in 2016 by Matteo Collina and Tomas Della Vedova (fastify org, nearForm backing), positioned as "fast and low overhead" from the start.
- Purpose: build JSON APIs where **validation and serialization are part of the route definition**, not middleware you remember to add. One JSON Schema per route drives runtime validation, fast output serialization, OpenAPI generation (`@fastify/swagger`), and TypeScript types.
- Design centre: a small core with a strict **encapsulation tree** (plugins), explicit **lifecycle hooks**, and **decorators** instead of a DI container. No full-stack opinions — no ORM, no templating, no CLI in the package (the separate `fastify-cli` fills that gap).
- Ships its own TypeScript types, so it is usable as a TS-first framework without `@types/*`.

## How it works

**Startup.** `fastify(opts)` builds an instance with a logger and an AJV compiler. `register(plugin, opts)` queues plugins; Avvio loads them in dependency order before the server starts listening. Each `register()` creates a child scope: decorations and hooks added inside are visible only to that plugin and its descendants. `fastify-plugin` (`fp`) is the explicit opt-out that makes a plugin's decorations visible to the parent scope.

**Per-request lifecycle.** Routing is a radix-tree lookup (`find-my-way`). Then, in order:

1. `onRequest` — earliest hook; good for auth headers, tracing, rate limits.
2. `preParsing` → body parsing via content-type parsers.
3. `preValidation` — after parsing, before AJV.
4. Validation against `schema.params/querystring/body/headers`; failures become `error.validation` and jump to `onError`.
5. `preHandler` — last hook before business logic.
6. Handler — async; returning a value produces the response.
7. `preSerialization` → `fast-json-stringify` uses `schema.response` to serialize.
8. `onSend` — mutate headers or payload; `onResponse` — after the response is flushed.
9. Any thrown/rejected error lands in `onError` hooks and then `setErrorHandler`; unmatched routes go to `setNotFoundHandler`.

**Why it is fast.** The radix router, compiled response serializers (often faster than `JSON.stringify`), and pino logging are chosen for low per-request overhead. The framework is still single-threaded Node: speed comes from avoiding work, not from parallelism.

**Composition.** Plugins receive `(instance, opts)`; everything they expose is a decorator on the instance (`app.db`), request (`request.user`) or reply. `@fastify/autoload` turns directories into plugin trees. There is no reflection-based DI: dependencies are passed through plugin options or read from decorators.

**TypeScript mechanism.** Types are declared in the package. Route generics (`app.get<{ Params, Reply }>()`), `withTypeProvider<...>()` (TypeBox/Zod infer request and reply types from the schema), `FastifyPluginAsync<Options>`, and declaration merging for decorators (`declare module "fastify" { interface FastifyInstance { db: Pool } }`).

## Key concepts

| Concept | What it means |
|---|---|
| Instance | `fastify(opts)` — server, registry and root plugin scope |
| Route | method + url + optional schema/hooks + handler; declared on an instance |
| Plugin | `async (instance, opts)` passed to `register()`; unit of composition and encapsulation |
| Encapsulation | Every `register()` creates a child scope; decorators/hooks stay inside unless wrapped with `fp` |
| Decorator | Property added to instance, request or reply (`app.decorate("db", db)`) |
| Hook | Lifecycle extension point (`onRequest` … `onResponse`, `onError`, `onClose`) |
| Schema | JSON Schema per route: validation with AJV, serialization with `fast-json-stringify` |
| Type provider | Adapter that makes a schema library (TypeBox, Zod) drive both validation and TS types |
| `inject()` | In-process HTTP simulation for tests; no socket, full lifecycle |
| Error handlers | `setErrorHandler` and `setNotFoundHandler` — one place for the error envelope |
| Encapsulated context | `request.server` / `request` decorations scoped to the plugin that added them |

## Typical stack & ecosystem

- **Runtime:** Node 20+ for Fastify 5 (v4 is the choice for older Node lines). ESM or CommonJS.
- **Validation/types:** AJV built in; TypeBox (`@fastify/type-provider-typebox`) or Zod (`fastify-type-provider-zod`) as the schema authoring layer; JSON Schema also feeds `@fastify/swagger` + `@fastify/swagger-ui` for OpenAPI docs.
- **Data:** `@fastify/postgres`, `@fastify/mongodb`, `@fastify/redis`; Prisma/Drizzle/Knex wired through a decorator plugin.
- **Web concerns:** `@fastify/cors`, `@fastify/helmet`, `@fastify/rate-limit`, `@fastify/jwt`, `@fastify/auth`, `@fastify/cookie`, `@fastify/session`, `@fastify/multipart`, `@fastify/static`, `@fastify/websocket`, `mercurius` (GraphQL).
- **Structure & tooling:** `fastify-cli` (`fastify generate`, `fastify start`) with `@fastify/autoload`; pino logging built in; `node:test`/Vitest/Jest with `app.inject()`; `@fastify/aws-lambda` for Lambda.

## Deployment/runtime model

- Long-running Node process started with `await app.listen({ port, host })`; set `host: "0.0.0.0"` in containers. `fastify-cli start` runs an autoloaded app.
- One process per container or CPU is typical; scaling is horizontal through the orchestrator (Kubernetes, ECS, Fly/Render) or Node `cluster`/PM2 for a single box.
- `app.close()` triggers `onClose` (DB pools, queues) and drains connections; wire it to `SIGTERM`.
- Serverless works through an adapter (`@fastify/aws-lambda`) that calls the instance with `inject()`-style requests; accept cold starts and per-invocation DB connections.
- Not a multi-runtime framework: it targets Node's `http` server and is not meant for edge isolates or non-Node runtimes.

## How it compares to siblings

Against **Express**, Fastify gives up the huge middleware ecosystem and `app.use()` familiarity in exchange for built-in validation/serialization, hooks, typed schemas and materially higher throughput — Express is the legacy default, Fastify the modern Node-only choice. Against **Koa**, both are middleware-adjacent and minimal at heart, but Koa keeps only async `ctx`/`next` and leaves routing, body parsing, validation and error handlers to you; Fastify ships all of those with a plugin encapsulation model and a built-in logger. Against **Hono**, Hono is web-standard (`Request`/`Response`), TypeScript-first and runs on Node, Bun, Deno and edge workers, while Fastify is Node-only but brings a richer Node plugin ecosystem and schema-driven serialization. Against **NestJS**, Nest is a full application framework with DI, modules and decorators that can use Fastify (or Express) as its HTTP adapter — pick Nest for large structured apps, Fastify when you want a lean HTTP layer without Nest's ceremony.

## Second language: TypeScript

Fastify ships first-class TypeScript declarations inside the `fastify` package (no `@types/fastify`). Typed routes use the route generic `fastify.get<{ Params: { id: string }; Reply: User }>()` or a type provider so the JSON Schema itself is the source of TS types (`withTypeProvider<TypeBoxTypeProvider>()`, `fastify-type-provider-zod`). Plugins are typed with `FastifyPluginAsync<Options>`, and decorators are typed via declaration merging on `FastifyInstance`/`FastifyRequest`/`FastifyReply`. Teams choose TS here mainly for schema-to-type inference: validation, serialization, OpenAPI and editor autocomplete all agree because they come from one schema, and handlers can't drift from the response contract without a compile error.

## Dependencies and machine requirements

- **Runtime / toolchain:** Node.js 20+ for Fastify 5; npm, pnpm, yarn, or bun. TypeScript 5.x is optional — Fastify ships its own type declarations, so no `@types/fastify` is needed.
- **Required packages:** `fastify` only. Its core dependencies are installed with it: `find-my-way` (router), `light-my-request` (for `inject()`), `ajv` + `ajv-formats` (JSON Schema validation), `fast-json-stringify` (serialization), `pino` (logger). `fastify-plugin` is separate and only needed when a plugin must escape encapsulation.
- **Typical additions:** `@fastify/autoload`, `@fastify/cors`, `@fastify/helmet`, `@fastify/cookie`, `@fastify/rate-limit`, `fastify-type-provider-zod` or `@fastify/type-provider-typebox` (+ `@sinclair/typebox`), `fastify-cli` for scaffolding/`fastify start`, a DB client/ORM, `tsx` for TypeScript dev.
- **External services:** none required by the framework itself; a DB/Redis is whatever you register as a plugin or decorate onto the instance.
- **Browsers:** not applicable — server-side HTTP only.
- **OS / architecture:** Windows, macOS, Linux, Docker; x64 and ARM64. No compiler for Fastify core; native add-ons only via optional dependencies (e.g. `bcrypt`/`better-sqlite3` may need Python 3 + C/C++ build tools when no prebuilt binary matches your Node version).
- **Dev machine (practical):** 4–8 GB RAM and 1–2 CPU cores; `fastify.inject()` means tests need no browser or listening socket; ~0.5–1 GB disk for a typical dependency tree. Dev server RSS is commonly 80–150 MB, less with `logger: false`.
- **Production:** 1 vCPU and 256–512 MB RAM per process covers many APIs (baseline RSS ~60–120 MB with pino enabled); throughput scales with schema-optimized serialization and worker processes/containers. Node 20+ only — no Deno/Workers/edge target.

## Related notes

- `frameworks/javascript/fastify/syntax.md` — code-level syntax, hooks, schemas, testing and the cheat sheet.
- `frameworks/javascript/fastify/strengths-and-weaknesses.md` — verdict table, strengths, weaknesses, fit.
- `frameworks/javascript/koa/purpose-and-work.md` — the minimal async-middleware alternative.
- `languages/javascript/syntax.md` — language syntax and async/Promise foundations.
- `languages/javascript/strengths-and-weaknesses.md` — runtime trade-offs Fastify inherits from Node.
- `languages/typescript/syntax.md` — generics and type operators behind the typed APIs.
- `languages/typescript/strengths-and-weaknesses.md` — why the TS layer is worth it.
