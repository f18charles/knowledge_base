---
title: Koa Purpose and Work
type: framework
status: draft
confidence: medium
sources:
  - https://koajs.com/
  - https://github.com/koajs/koa
  - https://github.com/koajs/router
tags: [frameworks, javascript, koa, purpose, architecture]
created: 2026-12-23
updated: 2026-12-23
---

# Koa — purpose and work

Koa is a deliberately small HTTP middleware framework for Node.js. It is not a complete application framework: it provides an application object, a single async middleware contract, and a context (`ctx`) that unifies request and response. Everything a typical API needs — routing, body parsing, validation, security headers — is composed from separate packages, which is exactly the point.

## What it is / purpose

- Created in 2013 by TJ Holowaychuk (also the creator of Express) and maintained by the `koajs` organisation; Koa 2.0 (2017) moved to native `async`/`await`.
- Purpose: give Node developers a **small, modern middleware core** that fixes Express's callback-era ergonomics — one `ctx` instead of `req`/`res`, real `try/catch` error handling, and downstream middleware that can wrap upstream work via `await next()`.
- Philosophy: unopinionated and minimal. Koa has no router, no body parser, no validator, no templating and no schema layer; you choose each piece.
- What it is good for: JSON APIs, BFFs and small services where middleware composition is the main need, teams that want a thin HTTP layer they fully understand and control.

## How it works

**Boot.** `new Koa()` creates an application with a middleware array, an `app.context` object and an event emitter. `app.use(fn)` pushes middleware. `app.callback()` returns the `(req, res)` handler for `http.createServer`; `app.listen(port)` is a thin convenience around that.

**Per request.** Koa creates a fresh `ctx` that inherits from `app.context`, with `ctx.request` and `ctx.response` objects wrapped around Node's `IncomingMessage`/`ServerResponse`. Middleware runs in registration order, each invoked as `(ctx, next)`:

1. The middleware runs its "before" code until it calls `await next()`.
2. `next()` invokes the next middleware and returns a Promise that resolves when that downstream chain finishes.
3. Control comes back up the stack ("the onion"): timing, headers, logging and response transforms happen here.
4. When all middleware have finished, Koa writes the response from `ctx.status` and `ctx.body` (piping streams). If nothing set a body, the response is 404.

**Errors.** A thrown or rejected error travels up to the nearest middleware that wraps `await next()` in `try/catch`. If none handles it, Koa emits `app.on("error", (err, ctx) => {})`, answers 500, and hides the message unless `err.expose` is true. `ctx.throw(status, msg, props)` creates an `http-errors` object with `status`, `expose` and any extra properties, which is the idiomatic way to signal 4xx responses.

**Context.** `ctx` delegates request getters (`ctx.query`, `ctx.headers`, `ctx.path`, `ctx.method`) and response setters (`ctx.status`, `ctx.body`, `ctx.type`, `ctx.set`) to its request/response objects. `ctx.state` is a plain object for request-scoped data shared across middleware; `app.context` holds app-wide values such as DB pools. `ctx.cookies` is built in.

**TypeScript.** Koa is untyped JavaScript. Types come from DefinitelyTyped (`@types/koa`, `@types/koa__router`), with `Context`, `Next`, `Middleware` and the generic `ParameterizedContext<State, Context>`; extending `ctx` relies on declaration merging into `DefaultState`/`DefaultContext`.

## Key concepts

| Concept | What it means |
|---|---|
| Application | `new Koa()` — middleware list, shared `context`, error events, `callback()`/`listen()` |
| Middleware | `async (ctx, next) => {}` — the only extension mechanism; `app.use()` order is execution order |
| Context (`ctx`) | Per-request object combining request and response helpers and delegating to both |
| Onion model | Code around `await next()` runs before downstream on the way in and after it on the way out |
| `ctx.state` | Per-request namespace shared by all middleware |
| `app.context` | Prototype for every `ctx`; where shared services (DB pool, config) are attached |
| `ctx.throw` | Creates an HTTP error with `status`/`expose`; 4xx messages are sent, 5xx hidden |
| `app.on("error")` | Last-resort error observer when no middleware caught the failure |
| `app.callback()` | Returns the raw Node `(req, res)` handler for servers, adapters and tests |
| `@koa/router` | Separate package providing routes, params and `allowedMethods()` (405s) |
| `app.silent` / `app.proxy` | Suppress error logging; trust `X-Forwarded-*` headers behind a proxy |

## Typical stack & ecosystem

- **Runtime:** Node LTS (Koa 2.x); ESM or CommonJS. Koa 3 is the ESM-only line on a newer Node baseline.
- **Routing:** `@koa/router` (same API family as Express's router; `@koa/router` was split from `koa-router`).
- **Body & files:** `koa-bodyparser` for JSON/form bodies; `@koa/multer` for multipart uploads.
- **Validation:** choose your own — Zod, Joi or valibot inside a validation middleware; no schema layer in the framework.
- **Web concerns:** `@koa/cors`, `koa-helmet`, `koa-compress`, `koa-logger` (or a pino wrapper), `koa-static`, `koa-session`, `koa-ratelimit`; built-in `ctx.cookies`.
- **Data:** any Node client or ORM (pg, mysql2, mongoose, Prisma, Drizzle) attached to `app.context`; Koa itself has no data plugins to speak of.
- **Testing:** `supertest` against `app.callback()`, with `node:test`, Vitest or Jest; `app.silent = true` keeps test output clean.
- **Serverless:** `serverless-http` wraps `app.callback()`.

## Deployment/runtime model

- A plain Node process: `app.listen(port)` returns an `http.Server`; `app.callback()` can be mounted on any `http.createServer`.
- Scaling is horizontal: container replicas behind a load balancer, or Node `cluster` / PM2 on a single host. Koa has no built-in clustering.
- Shutdown is manual: `server.close()` stops accepting connections; close DB pools and other resources in the same `SIGTERM` handler. There are no lifecycle hooks like Fastify's `onClose`.
- Serverless works through `serverless-http` and similar adapters that drive `app.callback()`; cold starts and per-instance DB pools apply.
- Node-only by design: it depends on Node's `http` request/response objects and is not aimed at edge or web-standard runtimes.

## How it compares to siblings

Against **Express**, Koa is the modernised, smaller sibling: async/await middleware, a single `ctx`, and errors handled with plain `try/catch`, but no bundled router, `res.send`, view engine or huge middleware ecosystem — Express 5 adds Promise support but keeps the `req`/`res` model. Against **Fastify**, Koa trades built-ins for freedom: Fastify ships schema validation and serialization, plugin encapsulation, a logger and higher throughput, while Koa leaves routing, parsing, validation and error formatting to you. Against **Hono**, Hono is TypeScript-first, web-standard (`Request`/`Response`), includes a router and runs on Node, Bun, Deno and edge workers; Koa is Node-only, untyped in the package, and minimalist to the point of having no router at all. In short: Koa is the smallest and least opinionated of the four, best when you want to own the stack.

## Second language: TypeScript

Koa itself is untyped JavaScript; types come from `@types/koa` and `@types/koa__router` on DefinitelyTyped. The core types are `Context`, `Next`, `Middleware` and the generic `ParameterizedContext<State, Context>` (state first). Extensions are typed by declaration merging — `declare module "koa" { interface DefaultState { user?: User } interface DefaultContext { db: Repo } }` — so `ctx.state` and `ctx.db` are checked everywhere. Teams choose TS with Koa for typed middleware signatures and request state, but know that most wiring is manual: no schema-to-type inference, validation results must be typed by hand (e.g. `z.infer`), router params need `RouterParamContext` generics, and the quality of `@types` for `koa-*` packages varies.

## Dependencies and machine requirements

- **Runtime / toolchain:** Node.js 18+ (LTS recommended; Koa 2 itself supports older Node, but modern middleware and test tooling assume 18+); npm, pnpm, yarn, or bun. Optional TypeScript 5.x with `@types/koa` and `@types/koa__router` — Koa ships no types of its own.
- **Required packages:** `koa` only; everything else is opt-in. Unlike Express, Koa has no router, body parser, or static middleware in core.
- **Typical additions (almost always required):** `@koa/router`, `koa-bodyparser` (JSON/urlencoded; `@koa/multer` or `formidable` for multipart), `@koa/cors`, `koa-helmet`, `koa-logger`/`pino`, `koa-static`, `@koa/ratelimit`, `zod`, a DB client/ORM, and `supertest` (`app.callback()`) + Vitest/Jest for tests.
- **External services:** none required by the framework itself; a DB/cache is whatever your middleware connects to.
- **Browsers:** not applicable — server-side HTTP only (JSON/HTML/streams).
- **OS / architecture:** Windows, macOS, Linux, Docker; x64 and ARM64. Koa core is pure JS with no native modules; Python 3 + C/C++ build tools only if an added dependency lacks a prebuilt binary (`bcrypt`, `sqlite3`, …).
- **Dev machine (practical):** 4–8 GB RAM and 1–2 CPU cores; a bare Koa process is tiny (~50–100 MB RSS) with a small dependency tree — one of the leanest Node stacks; ~0.3–1 GB disk including a typical middleware set.
- **Production:** 1 vCPU and 256–512 MB RAM per process; memory grows with payloads, uploads, and the body parser's `jsonLimit`/`formLimit` settings. Node 18+ only — no edge/Workers target.

## Related notes

- `frameworks/javascript/koa/syntax.md` — middleware, router, validation, testing syntax and cheat sheet.
- `frameworks/javascript/koa/strengths-and-weaknesses.md` — verdict table, strengths, weaknesses, fit.
- `frameworks/javascript/fastify/purpose-and-work.md` — the schema-first, batteries-included Node alternative.
- `languages/javascript/syntax.md` — async/await and Promise foundations for the onion model.
- `languages/javascript/strengths-and-weaknesses.md` — Node runtime trade-offs Koa inherits.
- `languages/typescript/syntax.md` — generics used by `ParameterizedContext`.
- `languages/typescript/strengths-and-weaknesses.md` — the cost/benefit of typing a JS-first framework.
