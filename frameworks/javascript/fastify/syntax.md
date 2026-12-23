---
title: Fastify Syntax
type: framework
status: draft
confidence: medium
sources:
  - https://fastify.dev/docs/latest/
  - https://fastify.dev/docs/latest/Reference/
  - https://github.com/fastify/fastify/releases
tags: [frameworks, javascript, fastify, syntax]
created: 2026-12-23
updated: 2026-12-23
---

# Fastify syntax

Fastify is a schema-first, plugin-based web framework for Node.js. Its syntax is small: an instance, routes, hooks and `register()` calls. The distinctive part is that every route can carry JSON Schema, which Fastify validates with AJV and compiles into a serializer with `fast-json-stringify`. Examples use Fastify 5 (Node 20+, ESM). Fastify ships its own TypeScript declarations, so the same APIs are typed without `@types/fastify`; a short TypeScript section follows the JavaScript ones.

## Brief history / versions

- **2016** — Matteo Collina and Tomas Della Vedova release Fastify 1.x as an Express-inspired, schema-first, low-overhead Node HTTP framework, backed by nearForm.
- **2017–2022** — v2/v3/v4 grow the core: plugin encapsulation, decorators, lifecycle hooks, the `@fastify/*` plugin organisation, typed route generics, type providers (TypeBox, Zod) and `@fastify/autoload`.
- **2024** — v5: requires Node 20+, drops deprecated APIs (`request.connection`, `reply.getResponseTime()`), and settles on `return payload` as the default async-handler idiom (`reply.send` is only for streams/raw replies).
- **Today** — v5.x is the stable line: JSON Schema + AJV validation, `fast-json-stringify` serialization, `fastify-type-provider-zod` / `@fastify/type-provider-typebox` for typed schemas.

## Feature overview

**Routing and plugins**
- `fastify.get/post/put/patch/delete(url, [opts], handler)` and `fastify.route({ method, url, handler, schema, preHandler })`; `:param`, wildcard `*`, `request.params/query/body/headers`, `request.server`
- `fastify.register(plugin, opts)` creates an encapsulated scope; `fastify-plugin` (`fp`) lifts decorators to the parent; `decorate`/`decorateRequest`/`decorateReply`; `@fastify/autoload` loads folders by convention

**Lifecycle hooks**
- `onRequest`, `preParsing`, `preValidation`, `preHandler`, `preSerialization`, `onSend`, `onResponse`, `onError`, `onTimeout`, `onRequestAbort`, `onClose`

**Validation, serialization, errors, runtime**
- `schema: { body, querystring, params, headers, response }` — AJV for input, `fast-json-stringify` for output; type providers (TypeBox, `fastify-type-provider-zod`) infer TypeScript types
- `setErrorHandler`, `setNotFoundHandler`; validation failures arrive as `error.validation`; built-in pino logger, `fastify.inject()` tests, `await fastify.listen({ port, host })`

## Outline

- Application setup · Routing and controllers · Plugins, decorators, and config · Lifecycle hooks (middleware)
- Persistence and data access · Validation and errors · Async and concurrency · Testing · TypeScript · Cheat sheet · Missing · Pitfalls

## Application setup

```js
// app.js — Fastify 5, ESM, Node 20+
import Fastify from "fastify";
const app = Fastify({ logger: { level: "info" } });    // pino logger built in; opts also take ajv, bodyLimit...
app.get("/health", async () => ({ status: "ok" }));    // returned value becomes the JSON body
await app.listen({ port: 3000, host: "0.0.0.0" });     // v5 object signature; set host in containers
```

## Routing and controllers

```js
app.get("/users/:id", async (request, reply) => {
  const { id } = request.params;                // "/users/42" -> id = "42"
  const { include } = request.query;            // "?include=posts"
  if (!/^\d+$/.test(id)) return reply.code(400).send({ error: "invalid id" }); // send ends chain
  return { id: Number(id), include };           // async return -> 200 application/json
});
app.post("/users", async (request, reply) => {
  const user = await request.server.users.create(request.body); // request.server is the instance
  return reply.code(201).send(user);
});
app.route({ method: "PUT", url: "/users/:id", preHandler: [app.authenticate], // long form, per-route hook
  handler: async (request) => ({ updated: request.params.id }) });
```

## Plugins, decorators, and config

```js
// plugins/db.js — a plugin is an async function; its options come from register()
import fp from "fastify-plugin";                // fp opts out of encapsulation
export default fp(async function dbPlugin(app, opts) {
  const db = await connect(opts.url);
  app.decorate("db", db);                       // app.db in this scope and everything below it
  app.addHook("onClose", async () => db.close());
}, { name: "db-plugin" });                      // name helps fastify-plugin avoid double registration
// app.js — plugins + options are the DI mechanism (there is no container)
await app.register(import("./plugins/db.js"), { url: process.env.DATABASE_URL });
await app.register(import("@fastify/autoload"), { dir: "plugins" }); // one plugin per file, no manual list
```

## Lifecycle hooks (middleware)

```js
// onRequest -> preParsing -> preValidation -> preHandler -> handler
//           -> preSerialization -> onSend -> onResponse   (onError on any failure)
app.addHook("onRequest", async (request) => { request.start = performance.now(); }); // first: auth, tracing
app.addHook("preHandler", async (request, reply) => {       // after validation, before the handler
  if (!request.headers.authorization) return reply.code(401).send({ error: "unauthorized" }); });
app.addHook("onSend", async (request, reply, payload) => {  // observe or replace the outgoing body
  reply.header("x-response-time", `${performance.now() - request.start}ms`);
  return payload;                                            // must return the payload
}); // inside a plugin, app.addHook only affects that plugin's encapsulated scope
```

## Persistence and data access

```js
// Persistence is not built in: create a client once, decorate the instance, close it on shutdown.
const pool = new pg.Pool({ connectionString: process.env.DATABASE_URL });
app.decorate("pg", pool);
app.addHook("onClose", () => pool.end());
app.get("/users", async () => (await app.pg.query("select id, email from users")).rows);
// Official helpers: @fastify/postgres, @fastify/mongodb, @fastify/redis. ORMs (Prisma, Drizzle) are wired the same way.
```

## Validation and errors

```js
// JSON Schema on the route: Fastify validates params/query/body before the handler runs
import { Type } from "@fastify/type-provider-typebox";   // TypeBox gives TS types for free
const UserBody = Type.Object({ email: Type.String({ format: "email" }), age: Type.Optional(Type.Integer({ minimum: 0 })) });
app.post("/users", {
  schema: { body: UserBody, response: { 201: Type.Object({ id: Type.String(), email: Type.String() }) } },
}, async (request) => createUser(request.body));          // request.body is validated

app.setErrorHandler((error, request, reply) => {          // one handler for thrown / sent errors
  request.log.error(error);
  if (error.validation) return reply.code(400).send({ code: "VALIDATION", issues: error.validation }); // AJV -> 400
  return reply.code(error.statusCode ?? 500).send({ code: error.code ?? "INTERNAL", message: error.message });
});
app.setNotFoundHandler((request, reply) => reply.code(404).send({ code: "NOT_FOUND" })); // hook order: see above
```

## Async and concurrency

```js
// Handlers are async; run independent I/O in parallel and never block the event loop with sync CPU work
app.get("/dashboard", async () => {
  const [user, orders, stats] = await Promise.all([app.repo.user(1), app.repo.orders(1), app.repo.stats(1)]);
  return { user, orders, stats };
});
app.get("/export", async (request, reply) => { reply.type("text/csv"); // streams bypass JSON serialization
  return reply.send(createReadStream("export.csv")); });
process.once("SIGTERM", () => app.close());               // runs onClose hooks, drains connections
```

## Testing

```js
// node:test + fastify.inject(): no port, no network, full lifecycle (hooks, schemas, serializers)
import { test } from "node:test";
import assert from "node:assert/strict";
import { buildApp } from "../app.js";
test("GET /users/:id", async (t) => {
  const app = await buildApp({ logger: false });
  t.after(() => app.close());
  const res = await app.inject({ method: "GET", url: "/users/42" });
  assert.equal(res.statusCode, 200);          // also res.headers, res.body (string), res.json()
  assert.deepEqual(res.json(), { id: 42 });
});

## TypeScript

```ts
import Fastify, { type FastifyPluginAsync } from "fastify";
import { TypeBoxTypeProvider } from "@fastify/type-provider-typebox"; // or ZodTypeProvider
const app = Fastify().withTypeProvider<TypeBoxTypeProvider>(); // infer route types from schema
app.get<{ Params: { id: string }; Reply: { id: number } }>("/users/:id", async (req) => ({ id: Number(req.params.id) })); // or generics
export const usersPlugin: FastifyPluginAsync<{ prefix: string }> = async (app) => { app.decorate("users", new UserRepo()); };
declare module "fastify" { interface FastifyInstance { users: UserRepo } } // declaration merging types app.users
```

Zod variant: `import { serializerCompiler, validatorCompiler, ZodTypeProvider } from "fastify-type-provider-zod"`, call `app.setValidatorCompiler(validatorCompiler)` and `app.setSerializerCompiler(serializerCompiler)`, then `app.withTypeProvider<ZodTypeProvider>()`.

## Unique-syntax / API cheat sheet

| Feature | Syntax | Note |
|---|---|---|
| Create instance | `const app = Fastify({ logger: true })` | options: logger, ajv, bodyLimit, trustProxy |
| Async reply | `return { ok: true }` | no `reply.send` needed; don't do both |
| Explicit reply | `reply.code(201).type("application/json").send(body)` | chainable; ends the request |
| Register plugin | `await app.register(plugin, opts)` | child encapsulation scope; await before routes |
| Escape encapsulation | `fp(plugin, { name })` | decorators become visible to the parent |
| Decorate instance | `app.decorate("db", db)` | the DI mechanism; type it via declaration merging |
| Add hook | `app.addHook("preHandler", async (req, reply) => {})` | scoped to the current plugin |
| Route schema | `{ schema: { body, querystring, params, response } }` | AJV in, fast-json-stringify out |
| Error handlers | `app.setErrorHandler(fn)` / `app.setNotFoundHandler(fn)` | global or per-prefix; `error.validation` for 400s |
| Typed provider | `app.withTypeProvider<TypeBoxTypeProvider>()` | schema becomes the type; `request.server` is the instance |
| Test HTTP | `await app.inject({ method, url, payload })` | no socket; returns statusCode/body/json() |
| Listen | `await app.listen({ port, host })` | v5 object form |

## Deliberately missing

- No ORM, query builder, auth, templating or session layer, and no DI container — plugins, decorators and plugin options fill both roles; no built-in validation DSL (JSON Schema with TypeBox or Zod).
- No Express-style `app.use()` middleware stack (use hooks, or `@fastify/middie` to mount legacy middleware); no built-in test runner, HTTP client or CLI (the separate `fastify-cli` handles scaffolding and `fastify start`).
- No router file conventions in core (`@fastify/autoload` adds them), no clustering or process manager (use Node's `cluster`, PM2, or container replicas), and no edge/web-standard runtime target (built on Node's `http` module).

## Pitfalls worth internalizing

- **Encapsulation is the default** — a decorator added in a plain plugin is invisible to sibling and parent scopes; reach for `fp` only when you mean to share.
- **Return or send, not both** — doing both throws "Reply was already sent"; **hook payloads must be returned** (`onSend`/`preSerialization` replace the body with their return value).
- **Response schemas strip fields silently** — `fast-json-stringify` emits only declared properties; a field missing from `response[200]` just disappears from the JSON.
- **Validation errors are not your error envelope** — map `error.validation` in `setErrorHandler` or clients will see Fastify's default shape.
- **`await app.register()`** — un-awaited registration races route declaration against plugin availability; **`host` defaults to localhost**, so containers need `host: "0.0.0.0"`.
- **`error.statusCode` must be 400–599** — anything else (or a plain `Error`) becomes a 500; **sync CPU work blocks every request** — offload it to worker threads.
- **Version coupling** — plugins must match the Fastify major (v5 plugins for v5); check peer ranges on upgrades and always await registration.
