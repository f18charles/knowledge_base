---
title: Hono Syntax
type: framework
status: draft
confidence: medium
sources:
  - https://hono.dev/docs/
  - https://hono.dev/docs/api/hono
  - https://github.com/honojs/hono/releases
tags: [frameworks, typescript, hono, syntax]
created: 2026-12-23
updated: 2026-12-23
---

# Hono syntax

Hono is a small, ultrafast web framework built on Web Standards: a handler receives a standard `Request`-like `Context` and returns a standard `Response`. The same app runs on Cloudflare Workers, Deno, Bun, Node.js, AWS Lambda, and Vercel Edge because it depends only on `Request`/`Response`/`URL`/`crypto` rather than a Node runtime. TypeScript is its first language: routing, middleware, `c.json()`, typed env `bindings`, and the `hono/client` RPC client are all designed so handler types flow to callers. JavaScript works (it is plain JS at runtime, no build required for Workers/Bun/Deno), but you lose the type inference that is the framework's main ergonomic selling point. The examples below are Hono 4 (current 4.x in 2025) on the default `fetch` handler model.

## Brief history / versions

- **2021–2022** — Yusuke Wada creates Hono ("flame" in Japanese) for Cloudflare Workers; RegExpRouter makes it one of the fastest JS routers. v1/v2 add middleware and first adapters.
- **2023** — v3: SmartRouter (picks the fastest router), Node.js/Bun/Deno adapters, `hono/jsx` SSR, Zod validator, JWT/basic auth/CORS middleware, RPC client prototype.
- **2024** — v4: new `Context` types, StaticRouter, faster router, `hono/client` RPC, `hono/validator`, streaming helpers (SSE), JSX/SSG preview, broad runtime support (Lambda, Vercel, Netlify, Supabase Functions).
- **2025** — 4.x line: Node 18+ adapter, `hono/zod-openapi` ecosystem, `hono/jsx` + `hono/ssg` for lightweight SSR/static sites, `hc` client with typed `InferRequestType`/`InferResponseType`, OpenTelemetry middleware.
- **Today** — the default choice for edge-first TypeScript APIs and a strong option for any Web-Standard runtime.

## Feature overview

**Core**
- `new Hono<Env>()` app with `app.get/post/put/patch/delete/options/all`, `app.route()` for sub-apps, `app.on()` for custom methods
- Path params `:id`, wildcards `*`, regex params `:id{[0-9]+}`, optional params `:id?`
- `Context` (`c`): `c.req` (query/param/json/text/formData/header), `c.json()`, `c.text()`, `c.html()`, `c.redirect()`, `c.body()`, `c.env` bindings, `c.set/get` variables
- `Hono<{ Bindings: Env; Variables: { user: User } }>` generic types both runtime env and per-request variables

**Middleware (built-in `hono/*`)**
- `logger`, `cors`, `csrf`, `secureHeaders`, `compress`, `etag`, `cache`, `timeout`, `prettyJSON`, `bodyLimit`
- Auth: `bearerAuth`, `basicAuth`, `jwt`, `cookie` helpers
- Validation: `@hono/zod-validator`, `hono/validator` (Valibot, TypeBox, ArkType, Standard Schema); `c.req.valid("json" | "param" | "query")`
- Composition: `createMiddleware`, `createFactory` (typed middleware), `app.use("*", mw)` order matters

**Clients, docs, testing**
- RPC: `export type AppType = typeof app` + `hc<AppType>()` client with typed paths, params, bodies, and responses; works with TanStack Query
- OpenAPI: `@hono/zod-openapi` (`OpenAPIHono`, `createRoute`) + `@hono/swagger-ui`
- Testing: `app.request("/path", init)` runs in-process (no server needed); `testClient` from `hono/testing`
- Runtime helpers: `streamText`, `streamSSE`, `hono/jsx` renderer, `hono/ssg`, Node server adapter (`@hono/node-server`)

**Deliberately missing**
- No ORM, auth provider, or queue: bindings/integrations are yours (D1, Postgres via Hyperdrive, KV, R2, Drizzle, Prisma).
- No built-in DI container or module system: organize with `app.route()` sub-apps, factories, and middleware variables.
- No Node-specific APIs in core: `fs`, `Buffer`, raw sockets belong to the runtime adapter; Workers/Deno use Web APIs.

## Outline

- App and routing
- Context, typed bindings, and variables
- Middleware and composition
- Validation and error handling
- Persistence bindings
- Auth
- Streaming and async
- RPC client and testing
- Unique-syntax / API cheat sheet
- Pitfalls

## App and routing

```ts
// src/index.ts — a Hono app is a fetch handler: (Request) => Response | Promise<Response>
import { Hono } from "hono";

type Env = { Bindings: { DATABASE_URL: string; API_KEY: string }; Variables: { requestId: string } };
const app = new Hono<Env>();

app.get("/", (c) => c.text("Hello Hono!"));                 // 200 text/plain
app.get("/health", (c) => c.json({ ok: true }));            // 200 application/json

app.get("/users/:id{[0-9]+}", (c) => {                      // regex-constrained param
  const id = Number(c.req.param("id"));                     // "/users/abc" -> 404
  return c.json({ id });
});

app.get("/files/*", (c) => c.text(`path: ${c.req.path}`));  // wildcard

// Sub-apps: compose features via app.route() and export the type for RPC
import { users } from "./users";
app.route("/api/v1/users", users);                           // users.ts: new Hono() with "/:id" handlers

export default app;                                          // Workers/Bun/Deno entry
// Node: import { serve } from "@hono/node-server"; serve({ fetch: app.fetch, port: 3000 });
```

## Context, typed bindings, and variables

```ts
// c.req: parsed inputs, with type-safe helpers
app.post("/echo", async (c) => {
  const body = await c.req.json<{ name: string }>();         // cast: no runtime validation
  const page = c.req.query("page");                          // string | undefined
  const all = c.req.queries("tag");                          // string[] | undefined
  const auth = c.req.header("Authorization");                // string | undefined
  const raw = await c.req.text();                            // or arrayBuffer(), formData(), parseBody()
  return c.json({ name: body.name, page: page ?? "1" });
});

// c.env: Cloudflare bindings / secrets, typed through the Env generic
app.get("/config", (c) => c.json({ hasDb: Boolean(c.env.DATABASE_URL) }));

// c.set / c.get: per-request variables set by middleware, typed via Variables
app.use(async (c, next) => {
  c.set("requestId", crypto.randomUUID());                    // standard Web Crypto, available on all runtimes
  await next();
  c.header("X-Request-Id", c.get("requestId"));             // runs after the handler
});
app.get("/me", (c) => c.json({ requestId: c.get("requestId") }));

// Responses: return a Response or use helpers
app.get("/old", (c) => c.redirect("/new", 301));
app.get("/xml", (c) => c.body("<ok/>", 200, { "Content-Type": "application/xml" }));
app.get("/cookie", (c) => { setCookie(c, "theme", "dark", { httpOnly: true, sameSite: "Lax" }); return c.text("set"); });
```

## Middleware and composition

```ts
import { Hono } from "hono";
import { logger } from "hono/logger";
import { cors } from "hono/cors";
import { secureHeaders } from "hono/secure-headers";
import { bearerAuth } from "hono/bearer-auth";
import { createMiddleware } from "hono/factory";

const app = new Hono<Env>();
app.use("*", logger());                                     // order = registration order
app.use("/api/*", cors({ origin: "https://app.example.com", allowMethods: ["GET", "POST"] }));
app.use("*", secureHeaders());

// Custom middleware: createMiddleware infers Env/Variables for c.set/c.get
const requestId = createMiddleware<Env>(async (c, next) => {
  c.set("requestId", c.req.header("X-Request-Id") ?? crypto.randomUUID());
  await next();
});
app.use("*", requestId);

// Auth middleware applied to a group
const api = new Hono<Env>().use(
  "*",
  bearerAuth({ verifyToken: async (token, c) => token === c.env.API_KEY }),  // compare against the secret binding
);
api.get("/secret", (c) => c.json({ ok: true }));
app.route("/api", api);                                     // /api/secret requires Bearer API_KEY

// Typed factory: share typed middleware + handlers across files
import { createFactory } from "hono/factory";
const factory = createFactory<Env>();
const withUser = factory.createMiddleware(async (c, next) => {
  const token = c.req.header("Authorization")?.replace("Bearer ", "");
  if (!token) return c.json({ error: "Unauthorized" }, 401);
  c.set("requestId", "set-by-auth");                         // Variables must exist on Env
  await next();
});
const handler = factory.createHandlers(withUser, (c) => c.json({ requestId: c.get("requestId") }));
// app.get("/me", ...handler);
```

## Validation and error handling

```ts
// Zod validator middleware: parses + types c.req.valid()
import { zValidator } from "@hono/zod-validator";
import { z } from "zod";

const CreateUser = z.object({ name: z.string().min(2), email: z.email() });

const users = new Hono<Env>()
  .post("/", zValidator("json", CreateUser), (c) => {
    const data = c.req.valid("json");                       // typed as { name: string; email: string }
    return c.json({ id: 1, ...data }, 201);
  })
  .get("/:id", zValidator("param", z.object({ id: z.coerce.number().int() })), (c) => {
    const { id } = c.req.valid("param");                    // number, validated
    return c.json({ id });
  });

// Custom validation failure shape (second argument to zValidator)
zValidator("json", CreateUser, (result, c) => {
  if (!result.success) return c.json({ error: "Invalid body", issues: result.error.issues }, 400);
});

// Global error handler: HTTPException from hono/http-exception, or any thrown error
import { HTTPException } from "hono/http-exception";
app.onError((err, c) => {
  if (err instanceof HTTPException) return err.getResponse();  // carries status + message
  console.error(err);
  return c.json({ error: "Internal Server Error" }, 500);
});
app.notFound((c) => c.json({ error: "Not found", path: c.req.path }, 404));

// Throw inside handlers/middleware: throw new HTTPException(403, { message: "Forbidden" });
```

## Persistence bindings

```ts
// Workers: D1, Hyperdrive/Postgres, KV, R2 are reached through c.env with types
type Env = {
  Bindings: {
    DB: D1Database;                       // Cloudflare D1
    KV: KVNamespace;                      // edge key-value
    DATABASE_URL: string;                 // Hyperdrive / Neon / Supabase connection string
  };
};

app.get("/users", async (c) => {
  const { results } = await c.env.DB.prepare("SELECT id, name FROM users LIMIT 20").all<UserRow>();
  const cached = await c.env.KV.get("users", "json");        // edge cache as a fallback
  return c.json(results ?? cached ?? []);
});

// Node/Bun/Deno: build a client once outside the handler; Postgres drivers work there
import postgres from "postgres";
const sql = postgres(process.env.DATABASE_URL!, { prepare: false });
app.get("/pg/users", async (c) => c.json(await sql`SELECT id, name FROM users LIMIT 20`));
// On Workers use HTTP drivers (Neon serverless, PlanetScale) or Hyperdrive; no raw TCP sockets.
// Drizzle/Prisma integrate the same way: instantiate per request (or in c.env) and query in handlers.
```

## Auth

```ts
// Built-in JWT middleware (WebCrypto-based, works on every runtime)
import { jwt } from "hono/jwt";
app.use("/api/*", jwt({ secret: (c) => c.env.JWT_SECRET, alg: ["HS256"] }));
app.get("/api/profile", (c) => {
  const payload = c.get("jwtPayload") as { sub: string; role: string };  // set by jwt middleware
  return c.json({ userId: payload.sub, role: payload.role });
});

// Or verify yourself with hono/jwt helpers (sign/verify) and set a typed variable in your own middleware
import { sign, verify } from "hono/jwt";
const token = await sign({ sub: "u_1", exp: Math.floor(Date.now() / 1000) + 3600 }, "secret");
const payload = await verify(token, "secret", "HS256");
```

## Streaming and async

```ts
// Async handlers are just functions returning a Response or a Promise<Response>
import { streamText, streamSSE } from "hono/streaming";

app.get("/stream", (c) =>
  streamText(c, async (stream) => {
    for (const chunk of ["Hello", " ", "Hono"]) {
      await stream.write(chunk);
      await stream.sleep(200);
    }
  }));

app.get("/sse", (c) =>
  streamSSE(c, async (stream) => {
    let id = 0;
    while (!stream.closed) {
      await stream.writeSSE({ data: `tick ${id++}`, event: "tick", id: String(id) });
      await stream.sleep(1000);
    }
  }));

// Errors: throw HTTPException or any Error; app.onError converts them.
// Concurrency: Promise.all for independent I/O; c.executionCtx.waitUntil(task) on Workers.
// CPU work: keep it small — the isolate's event loop is single-threaded like any JS runtime.
```

## RPC client and testing

```ts
// server: export the app's type (not the app) — handlers stay server-side
// users.ts
export const users = new Hono<Env>()
  .get("/:id", zValidator("param", z.object({ id: z.coerce.number() })), (c) => c.json({ id: c.req.valid("param").id }))
  .post("/", zValidator("json", CreateUser), (c) => c.json({ id: 2, ...c.req.valid("json") }, 201));
// index.ts
const app = new Hono<Env>().route("/api/v1/users", users);
export type AppType = typeof app;                            // inferred once, imported with `import type`
export default app;

// client (browser, another Worker via service bindings, or a Node script): fully typed paths/params/body/reply
import { hc } from "hono/client";
import type { AppType } from "../server";
const client = hc<AppType>("http://localhost:3000");
const res = await client.api.v1.users[":id"].$get({ param: { id: "42" } });  // typed param
const user = await res.json();                               // typed response body
const created = await client.api.v1.users.$post({ json: { name: "Ada", email: "a@example.com" } });

// In-process tests: no port, no network — pass a standard Request to app.fetch
import { describe, it, expect } from "vitest";
describe("users API", () => {
  it("creates a user", async () => {
    const res = await app.request("/api/v1/users", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ name: "Ada", email: "a@example.com" }),
    });
    expect(res.status).toBe(201);
    expect(await res.json()).toMatchObject({ name: "Ada" });
  });
  it("rejects invalid input", async () => {
    const res = await app.request("/api/v1/users", { method: "POST", body: "{}" });  // schema fails
    expect(res.status).toBe(400);
  });
});
// Test bindings: app.request("/x", init, { DB: mockD1, API_KEY: "k" }) passes c.env.
```

## Unique-syntax / API cheat sheet

| Feature | Syntax | Note |
|---|---|---|
| Create app | `const app = new Hono<Env>()` | `Env` types `Bindings` (env) and `Variables` |
| Route | `app.get("/users/:id", handler)` | `:id`, `:id?`, `:id{[0-9]+}`, `*` |
| Sub-app | `app.route("/api/users", users)` | composition + RPC type export |
| Read input | `c.req.param()`, `c.req.query()`, `c.req.header()`, `await c.req.json()` | raw values are untyped/string |
| Response | `c.json(data, 201)`, `c.text()`, `c.html()`, `c.redirect()` | returns a standard `Response` |
| Env binding | `c.env.DATABASE_URL` | typed via `Bindings` |
| Request variable | `c.set("user", u)` / `c.get("user")` | typed via `Variables` |
| Middleware | `app.use("*", logger())` or `createMiddleware` | registration order |
| Validation | `zValidator("json", Schema)` then `c.req.valid("json")` | typed + parsed |
| Auth | `jwt({ secret })`, `bearerAuth({ token })` | `c.get("jwtPayload")` |
| Errors | `throw new HTTPException(403, { message })` + `app.onError` | one error envelope |
| RPC client | `hc<AppType>()` + `client.api.users.$get({ param })` | path/body/response typed |
| Test | `app.request("/path", init)` | in-process `fetch` |
| Streaming | `streamText(c, fn)` / `streamSSE(c, fn)` | Web Streams |

## Deliberately missing

- No ORM or database abstraction: D1/Postgres/KV clients are used directly through `c.env` or module-level clients.
- No DI container, module scanner, or decorators in core — composition is `app.route()`, middleware, and `createFactory`; NestJS-style DI is a separate community layer.
- No built-in runtime for Node APIs in core: no `fs`, `Buffer`, or TCP sockets; those come from the runtime you adapt to.
- No automatic validation from TS types: `c.req.json<T>()` is a cast, not a check — plug in Zod/Valibot/TypeBox via `zValidator`/`validator`.
- No bundled job queue, cron, or pub-sub — use Cloudflare Queues/Cron Triggers, BullMQ on Node, or platform primitives.

## Pitfalls worth internalizing

- **Middleware order is everything** — `app.use("*", mw)` only affects routes registered after it (and sub-apps mounted after it); auth registered after a handler does not protect that handler.
- **`c.req.json<T>()` does not validate** — `T` is a lie until a validator confirms the shape; validate first, then read `c.req.valid(...)`.
- **`await next()` matters** — forgetting `await` returns before downstream handlers finish, breaks `c.header()` after-hooks, and leaves errors uncaught.
- **Runtime differences bite at boundaries** — Node APIs (`fs`, `Buffer`, `process` beyond `nodejs_compat`), TCP database drivers, and Node middleware do not run on Workers; keep handlers on Web APIs.
- **Don't instantiate DB clients per request on Node** — module-level pools are fine there; on Workers use bindings (`c.env.DB`) and per-request HTTP drivers, and always pass `waitUntil` work through `c.executionCtx.waitUntil`.
- **Sub-app env/variables typing** — a mounted `Hono<Env>` with a different `Env` loses `c.env`/`c.var` inference; keep one `Env` shared via `types/env.ts`.
- **RPC requires `export type` + `"strict"`** — importing the server app value pulls server code into the client bundle; `hc` types degrade to `any` without `strict: true` and `as const` route literals.
- **Response helper return types** — returning `c.json()` with a literal status gives typed status codes for RPC; `c.json(x, 201 as const)`-style literal inference matters for clients.
- **`app.request()` needs the right content type** — JSON bodies without `Content-Type: application/json` hit the wrong parser branch and fail validation with a confusing 400.
