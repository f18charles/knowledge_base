---
title: Express Syntax
type: framework
status: draft
confidence: medium
sources:
  - https://expressjs.com/en/5x/api.html
  - https://expressjs.com/en/guide/routing.html
  - https://expressjs.com/en/guide/migrating-5.html
tags: [frameworks, javascript, express, syntax]
created: 2026-12-23
updated: 2026-12-23
---

# Express syntax

Express is a minimal, unopinionated web framework for Node.js: a router plus a middleware pipeline on top of Node's `http` module. Modern Express (5.x) is async-first — a rejected promise from an `async` handler or middleware is forwarded to the error middleware automatically — and routes with the path-to-regexp v8 syntax. Express itself ships no types; it is plain JavaScript, and TypeScript teams add `@types/express` from DefinitelyTyped.

## Brief history / versions

- **2010** — TJ Holowaychuk releases Express, modelled on Ruby's Sinatra and built on Node's `http` module; middleware ideas come from Connect.
- **2011–2014** — Express 3, then Express 4 (2014): `express.Router()`, removal of Connect-era bundling, a huge middleware ecosystem (body-parser, cookie-parser, cors, helmet, morgan, passport).
- **2014–2024** — 4.x stays the default for a decade (4.17–4.19 line); async handlers have no automatic error forwarding, so teams use try/catch, `next(err)`, or wrapper helpers.
- **2019–2023** — Express 5 sits in alpha/beta; Fastify, Koa, Hono, and NestJS take mindshare while the 4.x line is maintained by the Express/OpenJS community.
- **2024–2025** — Express 5.0 ships; **5.1.0 becomes npm's `latest` tag in March 2025** (Node 18+). Rejected promises now reach error middleware; `path-to-regexp` v8 changes wildcard/optional syntax; `req.query` is a getter and legacy APIs are removed.
- **Today** — Express 5 is the current line; 4.x is maintenance-only. The core remains tiny and middleware-driven, with template engines (Pug, EJS, Handlebars) as optional view renderers.

## Feature overview

**Routing** — `app.get/post/put/patch/delete/options/head/all`, `app.route(path)` chains, `express.Router()` mini-apps mounted with `app.use(prefix, router)`, route params `:id`, wildcards `*splat`, optional segments `{/:year}` (Express 5), `router.param("id", fn)`.

**Middleware** — functions `(req, res, next)` run in registration order; app-level, router-level, route-level, and error middleware `(err, req, res, next)`; third-party packages drop straight in; `next("route")` skips the route, `next("router")` exits the router.

**Request / response** — `req.params`, `req.query`, `req.body`, `req.get(header)`, `req.ip`; `res.status()`, `res.json()`, `res.send()`, `res.sendStatus()`, `res.location()`, `res.redirect()`, `res.cookie()`, `res.set()`, `res.locals`.

**Built-in middleware** — `express.json()`, `express.urlencoded({ extended: true })`, `express.text()`, `express.raw()`, `express.static(root)`, `express.Router()`.

**Views and misc** — `app.set("view engine", "pug")` + `res.render()`, `app.locals`, `app.disable("x-powered-by")`, `app.set("trust proxy", 1)`.

**Deliberately missing** — no built-in validation, ORM/database, DI container, auth, rate limiting, structured logging, config loader, or test runner; no type definitions in the package; no conventions for project layout.

## Outline

- Application setup and routing
- Middleware
- Data and persistence
- Validation and errors
- Async and concurrency
- Testing
- Unique-syntax / API cheat sheet
- Pitfalls worth internalizing

## Application setup and routing

```js
// app.js — Express 5, ESM, Node 18+
import express from "express";
import { createUsersRouter } from "./users/router.js";

export function createApp(users) {
  const app = express();
  app.disable("x-powered-by");
  app.use(express.json({ limit: "100kb" }));         // parse JSON bodies (Content-Type: application/json)
  app.use("/static", express.static("public"));      // serve files from ./public
  app.get("/health", (req, res) => res.json({ ok: true }));
  app.use("/api/v1/users", createUsersRouter(users)); // mount a Router under a prefix
  return app;
}
// server.js: createApp(repo).listen(3000, () => console.log("http://localhost:3000"));
```

```js
// users/router.js — express.Router() is a mini-app: paths are relative to its mount point
import { Router } from "express";
export function createUsersRouter(users) {
  const router = Router();
  router.get("/", listUsers);                       // GET  /api/v1/users
  router.get("/:id", getUser);                      // GET  /api/v1/users/42 -> req.params.id === "42"
  router.post("/", createUser);                     // POST /api/v1/users
  router.route("/:id").patch(updateUser).delete(deleteUser); // chain methods on one path
  router.get("/files/*splat", getFile);             // Express 5: wildcard must be named (`/*` throws)
  router.get("/archive{/:year}", archive);          // optional segment: /archive or /archive/2025
  return router;
}
```

## Middleware

```js
// Middleware: (req, res, next) — run in registration order; call next() or end the response
function requestId(req, res, next) {
  req.id = crypto.randomUUID();                     // decorate req for downstream handlers
  res.setHeader("X-Request-Id", req.id);
  next();                                           // hand off to the next matching layer
}
function requireAuth(req, res, next) {
  const token = req.get("authorization")?.replace(/^Bearer /i, "");
  if (!token) return res.status(401).json({ error: "unauthorized" }); // stop: no next()
  next();                                           // token verification omitted for brevity
}
app.use(requestId);                                 // app-level: every request
app.use("/api/v1/users", requireAuth);              // path-scoped: only this prefix and below
// Built-ins compose the same way:
app.use(express.urlencoded({ extended: true }));    // HTML form posts: application/x-www-form-urlencoded
app.use("/uploads", express.static("uploads", { maxAge: "1d", fallthrough: true }));
```

## Data and persistence

```js
// Repository injected into the router factory — keeps handlers testable and the DB swappable
export function createUsersRouter(users) {
  const router = Router();
  router.get("/", async (req, res) => {
    const limit = Math.min(Number(req.query.limit) || 20, 100); // query params are strings
    const page = await users.list({ limit, cursor: req.query.cursor }); // e.g. Prisma/Knex/Drizzle call
    res.json({ data: page.items, nextCursor: page.nextCursor });
  });
  router.post("/", async (req, res) => {
    const input = parseCreateUser(req.body);        // validation in the next section
    const user = await users.create(input);         // req.body was filled by express.json()
    res.status(201).location(`/api/v1/users/${user.id}`).json(user);
  });
  return router;
}
// No request parsing middleware on the path => req.body is undefined in Express 5 (it was {} in 4.x)
```

## Validation and errors

```js
export class HttpError extends Error {
  constructor(status, message, details) { super(message); this.status = status; this.details = details; }
}
export function parseCreateUser(body) {             // validate at the boundary — never trust req.body
  const name = typeof body?.name === "string" ? body.name.trim() : "";
  const email = typeof body?.email === "string" ? body.email.trim() : "";
  if (name.length < 2) throw new HttpError(422, "Validation failed", { name: "min 2 chars" });
  if (!/^[^@\s]+@[^@\s]+\.\w+$/.test(email))
    throw new HttpError(422, "Validation failed", { email: "invalid email" });
  return { name, email };
}
// An async handler that throws returns a rejected promise; Express 5 forwards it to error middleware
router.post("/", async (req, res) => {
  const user = await users.create(parseCreateUser(req.body));
  res.status(201).json(user);
});
// 404 fallback: register AFTER all routes and routers
app.use((req, res) => res.status(404).json({ error: "not_found", path: req.originalUrl }));
// Central error middleware: exactly 4 parameters and LAST. `next` must stay in the signature.
app.use((err, req, res, next) => {
  if (res.headersSent) return next(err);            // response already streaming — let Node handle it
  const status = err.status ?? 500;
  if (status >= 500) console.error(err);            // log server errors; don't leak internals
  res.status(status).json({ error: status >= 500 ? "internal_error" : err.message, details: err.details });
});
```

## Async and concurrency

```js
// Express 5 forwards rejected promises from async handlers/middleware — no try/catch wrapper needed
router.get("/:id/dashboard", async (req, res) => {
  const { id } = req.params;
  const [user, orders, prefs] = await Promise.all([ // independent I/O runs concurrently
    users.get(id), orders.forUser(id), prefs.forUser(id),
  ]);
  if (!user) throw new HttpError(404, "user not found"); // reaches the error middleware as a 404
  res.json({ user, orders, prefs });
});
// Callback-style code still reports errors via next(err); async middleware behaves the same
app.use(async (req, res, next) => {
  try { req.settings = await loadSettings(req.get("x-tenant")); next(); }
  catch (err) { next(err); }
});
// Never block the event loop: CPU-heavy work belongs in worker_threads or a job queue, not a handler
```

## Testing

```js
// users.test.js — node:test + supertest: no port needed, the app is just a request handler
import test from "node:test";
import assert from "node:assert/strict";
import request from "supertest";
import { createApp } from "../app.js";
import { fakeUsersRepo } from "./fakes.js";

test("POST /api/v1/users validates and creates a user", async () => {
  const app = createApp(fakeUsersRepo());            // inject a fake repository — no database
  const bad = await request(app).post("/api/v1/users").send({ name: "A", email: "nope" });
  assert.equal(bad.status, 422);
  assert.match(bad.body.error, /Validation failed/);
  const ok = await request(app).post("/api/v1/users").send({ name: "Ada", email: "ada@example.com" });
  assert.equal(ok.status, 201);
  assert.equal(ok.body.name, "Ada");
});
// Jest/Vitest work the same way; add a real HTTP integration test for auth/proxy behavior if needed
```

## Unique-syntax / API cheat sheet

| Feature | Syntax | Note |
|---|---|---|
| App | `const app = express()` | `app.listen(port, cb)` returns an `http.Server` |
| Route | `app.get("/users/:id", handler)` | handlers are `(req, res, next)` |
| Chained route | `app.route("/users/:id").get(h).patch(h2)` | one path, several methods |
| Router | `const r = Router(); app.use("/api", r)` | paths inside are relative to the mount |
| Param | `req.params.id` | always a string |
| Query | `req.query.page` | Express 5 getter, parsed by `query parser` ("simple" default) |
| Body | `req.body` | needs `express.json()` / `express.urlencoded()`; `undefined` otherwise |
| Header | `req.get("authorization")` | case-insensitive; `req.ip` needs `trust proxy` behind a proxy |
| Response | `res.status(201).json(obj)` | also `send`, `sendStatus`, `redirect`, `location`, `set`, `cookie` |
| Wildcard | `"/files/*splat"` | Express 5 / path-to-regexp 8; `*splat` is `req.params.splat` (array) |
| Optional segment | `"/archive{/:year}"` | Express 5 brace syntax; `?`, `+`, `*` suffixes removed |
| Next | `next()`, `next(err)`, `next("route")`, `next("router")` | continue, jump to error, skip route, exit router |
| Error handler | `(err, req, res, next) => {}` | exactly 4 args, registered after routes |
| Built-in parser | `express.json({ limit: "100kb" })` | only for `application/json` |
| Static files | `express.static("public")` | set `maxAge`, `fallthrough: false` as needed |
| View render | `app.set("view engine", "pug")`, `res.render("index", data)` | optional template engine |
| Async errors | `async (req, res) => { throw ... }` | Express 5 forwards rejections automatically |

## Deliberately missing

- No request validation, DTO mapping, or error-envelope conventions — you pick Zod/Joi/express-validator/TypeBox and your own envelope.
- No database, ORM, migrations, or repository layer; persistence is whatever you import.
- No dependency injection, configuration, logging, auth, or rate-limiting built in — middleware packages fill the gaps.
- No type definitions in the package; TypeScript users depend on `@types/express` and declaration merging.
- No conventions for folder structure, versioning, or testing; no built-in test runner.

## Pitfalls worth internalizing

- **Error middleware must take 4 parameters.** `(err, req, res)` is registered as a normal middleware and silently never catches errors.
- **Return after responding.** `res.json()` does not stop the handler; without `return` (or `else`) code keeps running and may send twice → `ERR_HTTP_HEADERS_SENT`.
- **Order is the pipeline.** Parsers before routes that read `req.body`; 404 catch-all after routes; the error handler last.
- **Express 5 route syntax.** `/*` is invalid — use `/*splat`; optional parts are `{/:id}`; inline regex and `?`/`+`/`*` suffixes are gone. Test every wildcard after upgrading.
- **Express 4 async handlers.** In 4.x a rejected promise is not forwarded; add try/catch + `next(err)` or wrapper helpers (or upgrade to 5).
- **`req.body` may be `undefined`.** Express 5 no longer defaults it to `{}` when no parser matched the `Content-Type`; check content type and size limits.
- **Everything in `req.params`/`req.query` is a string** (or an array/object for repeated keys); validate and coerce numbers explicitly.
- **Trust proxy.** Without `app.set("trust proxy", 1)`, `req.ip`, `req.protocol`, and `req.secure` are wrong behind a load balancer — and `secure` cookies may not be set.
- **`next()` in async middleware after the response is sent** causes double handling; only call `next()` when you are not ending the response.
- **Errors after headers are sent** must be delegated with `next(err)`; the error middleware cannot rewrite a response already streaming.
