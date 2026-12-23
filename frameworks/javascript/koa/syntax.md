---
title: Koa Syntax
type: framework
status: draft
confidence: medium
sources:
  - https://koajs.com/
  - https://github.com/koajs/koa
  - https://github.com/koajs/router
tags: [frameworks, javascript, koa, syntax]
created: 2026-12-23
updated: 2026-12-23
---

# Koa syntax

Koa is a minimal HTTP middleware framework for Node.js written by the team behind Express. Its whole API is an application object, one middleware signature `async (ctx, next) => {}`, and a context object `ctx` that carries both request and response. Routing, body parsing and validation are not in the core — you add `@koa/router`, `koa-bodyparser` and a validator yourself. The examples use Koa 2.x (the stable line) in ESM. Koa is plain JavaScript and ships no types: TypeScript users install `@types/koa` (plus `@types/koa__router`), and the TypeScript section below shows the resulting `ParameterizedContext` style.

## Brief history / versions

- **2013** — TJ Holowaychuk (also the creator of Express) releases Koa as a smaller, more expressive successor built on generators, with `ctx` combining request and response.
- **2017** — Koa 2.0 drops generators for native `async`/`await` (Node 7.6+); the `async (ctx, next) => {}` middleware and onion model become the stable API.
- **2019–2024** — 2.x maintenance releases: Node baseline rises, security fixes land; ecosystem stays community-maintained under the `koajs` org (`@koa/router`, `koa-bodyparser`).
- **2025–today** — Koa 3 is prepared as an ESM-only release on a newer Node baseline, but most production apps still run 2.x; the core remains intentionally tiny (no bundled middleware, no router, no CLI).

## Feature overview

**Core building blocks**
- `new Koa()` creates the app; `app.use(async (ctx, next) => {})` registers middleware; `ctx` pairs `ctx.request` and `ctx.response`; `ctx.state` is the per-request namespace
- Onion model: code before `await next()` runs downstream, code after runs upstream; response helpers `ctx.body`, `ctx.status`, `ctx.set()`, `ctx.type`

**Errors**
- `ctx.throw(status, message, props)` sets `err.status`, `err.expose`, `err.code` and throws; `app.on("error", (err, ctx) => {})` observes errors that reach the top; Koa responds 404 when nothing sets a body, and 500 with the message hidden unless `err.expose`

**Everything else is middleware**
- Routing `@koa/router` (`ctx.params`, `router.routes()`, `router.allowedMethods()`); body parsing `koa-bodyparser` → `ctx.request.body`; validation is yours (Zod/Joi)
- CORS, helmet, logging, compression, static files, sessions: `koa-*` / `@koa/*`; runtime: Node `http`, `app.callback()`, `app.listen(port)` → `http.Server`, `ctx.cookies` built in

## Outline

- Application setup · Routing and controllers · Middleware and the onion model · Error handling and validation · Persistence and data access
- Async and concurrency · Testing · TypeScript · Unique-syntax / API cheat sheet · Deliberately missing · Pitfalls worth internalizing

## Application setup

```js
import Koa from "koa";                        // app.js — Koa 2.x, ESM
const app = new Koa();
app.silent = false; app.proxy = true;        // true suppresses error logs (tests); trust X-Forwarded-* behind a proxy
app.use(async (ctx) => { ctx.body = { status: "ok" }; }); // terminal middleware sets the response
const server = app.listen(3000, () => console.log("listening on :3000")); // wraps app.callback()
```

## Routing and controllers

```js
import Router from "@koa/router";             // routing lives in @koa/router, not in Koa core
const router = new Router({ prefix: "/api/v1" });
router.get("/users/:id", async (ctx) => {
  const { id } = ctx.params;                  // "/users/42" -> id = "42"; ctx.query.include for "?include=posts"
  if (!/^\d+$/.test(id)) ctx.throw(400, "invalid id"); // throws an http-error with status 400
  ctx.body = { id: Number(id), include: ctx.query.include }; // 200 application/json by default
});
router.post("/users", async (ctx) => {
  ctx.status = 201;
  ctx.body = await ctx.db.users.create(ctx.request.body); // body only exists with koa-bodyparser
});
app.use(router.routes());                     // all matched routes as one middleware
app.use(router.allowedMethods());             // 405 + Allow header for known paths, wrong method
```

## Middleware and the onion model

```js
// Request flows down through await next(), then back up: the "onion"; registration order = execution order.
app.use(async (ctx, next) => {                // layer 1: error boundary + timing (outermost layer first)
  const start = performance.now();
  try {
    await next();                             // hand over to the next middleware
  } catch (err) {
    ctx.status = err.status ?? 500;           // ctx.throw() errors carry .status and .expose
    ctx.body = { code: err.code ?? "INTERNAL", message: err.expose ? err.message : "internal error" };
    ctx.app.emit("error", err, ctx);          // still visible to app.on("error") listeners
  } finally { ctx.set("x-response-time", `${Math.round(performance.now() - start)}ms`); } // runs on the way out
});
app.use(async (ctx, next) => {                // layer 2: request-scoped state
  ctx.state.requestId = crypto.randomUUID();  // shared by all middleware for this request
  await next();
});
app.use(async (ctx, next) => {                // layer 3: post-processing after downstream finishes
  await next(); if (ctx.status === 404 && ctx.body == null) ctx.body = { code: "NOT_FOUND" };
});
```

## Error handling and validation

```js
// Koa has no validation layer: validate in middleware, usually with Zod or Joi
import { z } from "zod";
const CreateUser = z.object({ email: z.string().email(), age: z.number().int().min(0).optional() });
app.use(async (ctx, next) => {
  if (ctx.method === "POST" && ctx.path === "/api/v1/users") {
    const parsed = CreateUser.safeParse(ctx.request.body); // body parsed by koa-bodyparser
    if (!parsed.success) { ctx.status = 400; ctx.body = { code: "VALIDATION", issues: parsed.error.issues }; return; } // no next()
    ctx.request.body = parsed.data;           // replace raw input with validated data
  }
  await next();
});
ctx.throw(401, "unauthorized", { code: "UNAUTHENTICATED" }); // built-in helper: 4xx exposes the message
// Errors thrown without .expose reach app.on("error") and are answered with a bare 500
app.on("error", (err, ctx) => console.error("request failed", ctx.state.requestId, err));
```

## Persistence and data access

```js
// Nothing is built in: attach shared clients to app.context (visible as ctx.<name>)
import pg from "pg";
const pool = new pg.Pool({ connectionString: process.env.DATABASE_URL });
app.context.pg = pool;                        // available as ctx.pg in every middleware
router.get("/users", async (ctx) => { ctx.body = (await ctx.pg.query("select id, email from users")).rows; });
const server = app.listen(3000);              // shutdown is manual: close server + pool yourself
process.once("SIGTERM", async () => { server.close(); await pool.end(); });
```

## Async and concurrency

```js
router.get("/dashboard", async (ctx) => {     // every middleware/handler is async; parallel I/O with Promise.all
  const id = ctx.state.userId;
  const [user, orders, stats] = await Promise.all([ctx.db.user(id), ctx.db.orders(id), ctx.db.stats()]);
  ctx.body = { user, orders, stats };
});
import { createReadStream } from "node:fs";   // streams: assign to ctx.body and Koa pipes it
router.get("/export", (ctx) => { ctx.type = "text/csv"; ctx.body = createReadStream("export.csv"); });
```

## Testing

```js
// supertest against app.callback(): no port needed, the full middleware stack runs
import request from "supertest";
import { test } from "node:test";
import assert from "node:assert/strict";
import { createApp } from "../app.js";
test("GET /api/v1/users/42", async () => {   // createApp() returns a configured Koa instance
  const app = createApp(); app.silent = true; // test DB, quiet logger
  const res = await request(app.callback()).get("/api/v1/users/42").expect(200);
  assert.deepEqual(res.body, { id: 42, include: undefined });
});
```

## TypeScript

```ts
import Koa, { type ParameterizedContext } from "koa";  // types come from @types/koa
import Router from "@koa/router";                      // types from @types/koa__router
declare module "koa" {                                 // extend ctx for the whole app
  interface DefaultState { user?: { id: string } }     // ctx.state.user
  interface DefaultContext { db: Repo }                 // ctx.db (enabled by app.context.db)
}
const app = new Koa();
app.use(async (ctx, next) => { ctx.state.user = await verify(ctx.headers.authorization); await next(); });
type AppContext = ParameterizedContext<{ user?: { id: string } }>; // explicitly typed ctx
const me = async (ctx: AppContext) => { ctx.body = ctx.state.user; };
new Router().get("/me", me);
```

## Unique-syntax / API cheat sheet

| Feature | Syntax | Note |
|---|---|---|
| Create app | `const app = new Koa()` | middleware registry + `context` prototype |
| Add middleware | `app.use(async (ctx, next) => {})` | registration order = onion order |
| Call downstream | `await next()` | without `await` your layer becomes terminal |
| Throw HTTP error | `ctx.throw(404, "not found")` | sets `err.status`, `err.expose`; 4xx exposes the message |
| Set body | `ctx.body = data` | objects → JSON, strings → text/html, streams → piped |
| Set status | `ctx.status = 201` | set explicitly for anything but 200 |
| Response header | `ctx.set("x-id", "1")`; `ctx.type = "json"` | response shortcuts on `ctx` |
| Read request | `ctx.params`, `ctx.query`, `ctx.request.body`, `ctx.headers` | `body` needs `koa-bodyparser` |
| State | `ctx.state.x = 1`; `app.context.db = db` | per-request state shared along the onion; app-wide values visible as `ctx.db` |
| Error event | `app.on("error", (err, ctx) => {})` | top-level errors that escaped try/catch |
| Router | `router.get("/u/:id", h)` + `router.routes()` | from `@koa/router`; add `allowedMethods()` |
| Raw handler | `app.callback()` | for `http.createServer`, supertest, adapters |

## Deliberately missing

- No router, body parser, static-file server, CORS, helmet, rate limiter or logger, and no validation, schema, serialization or OpenAPI support — bring packages and hand-write the middleware (Zod/Joi).
- No error-handler registry or `setNotFoundHandler`: only `try/catch` around `await next()` and `app.on("error")`; a 404 is the default when no middleware sets a body.
- No plugin/encapsulation system — composition is `app.use()` order, `ctx.state`, and `app.context`; no process/shutdown lifecycle hooks — `server.close()` and pool cleanup are yours.
- No TypeScript types in the package — they live in `@types/koa` and `@types/koa__router`; no test utilities beyond `app.callback()`; no CLI, config loader, clustering or logger.

## Pitfalls worth internalizing

- **Forgetting `await next()`** silently drops every downstream route (and the 404 fallback); forgetting `await` on I/O inside middleware is just as bad.
- **Order is the architecture** — the error/timing layer must be registered first; `koa-bodyparser` must run before any middleware reading `ctx.request.body`; **`ctx.throw` is the only status-aware error** — a plain `Error` becomes a 500 with the message hidden.
- **No validation means trusting the client** — `ctx.request.body` is whatever the parser produced; validate with `.strict()` schemas and strip unknown keys.
- **Body type drives response headers** — objects become JSON, strings become text (or HTML if they start with `<`), numbers are treated as text; set `ctx.type` when it matters.
- **`ctx.body = null` produces an empty response** — Koa may reset the status to 204 unless you set `ctx.status` explicitly; **`router.allowedMethods()` is separate**, without it wrong methods get 404, not 405.
- **Stream errors are your problem** — listen for `error` on streams assigned to `ctx.body` and handle aborts, or clients hang.
- **TypeScript wiring is manual** — install `@types/koa` and `@types/koa__router`, merge `DefaultState`/`DefaultContext`, and type validation results yourself; **Koa 3 is ESM-only**, so check `koa-*` peer ranges before upgrading.
