---
title: AdonisJS Syntax
type: framework
status: draft
confidence: medium
sources:
  - https://docs.adonisjs.com/guides/overview
  - https://docs.adonisjs.com/guides/basics/routing
  - https://github.com/adonisjs/core/releases
tags: [frameworks, typescript, adonisjs, syntax]
created: 2026-12-23
updated: 2026-12-23
---

# AdonisJS syntax

AdonisJS is a Laravel-inspired, batteries-included TypeScript back-end framework for Node.js. It ships the whole server toolkit — router, controllers, dependency injection, authentication, sessions, an ORM (Lucid), validators (VineJS), authorization (Bouncer), mail, queues, rate limiting, and a CLI (`node ace`) — in one coherent project. Since v6 (2024) it is **ESM-only and TypeScript-first**: there is no CommonJS build, no IoC container, and shared code is imported through Node's `imports` subpath aliases (`#start/*`, `#controllers/*`, `#models/*`). The examples below target AdonisJS 6, the stable line through 2025. JavaScript is supported by the runtime but is a second-class path: the starter kit, Lucid models with decorators, Ace commands, and config files are all TypeScript, and the docs assume it.

## Brief history / versions

- **2015–2017** — AdonisJS 1–3 by Harminder Virk: Express-like routing in the v2 era, then a full Laravel-style MVC with IoC container, Edge templates, and Lucid ORM.
- **2018** — v4: rewritten in TypeScript, IoC container, `@adonisjs/auth`, `@adonisjs/lucid` with migrations, seeders, and factories.
- **2020** — v5: TypeScript-first, new `Application`/`HttpContext` architecture, hooks, Bouncer, `node ace repl`, first-class test runner Japa.
- **2022–2023** — v5.x refinements; VineJS replaces the old validator; AdonisJS 6 announced with ESM-only design and no IoC container.
- **2024** — v6: ESM-only, Node subpath imports replace the container, `AdonisJS` create command with web/large starter kits (Inertia + React/Vue, Edge, API), Lucid v21 with decorator-based models, `@adonisjs/auth` access-token and session guards, `node ace` codegen, Vite integration.
- **2025** — v6.x: continued releases (Lucid, VineJS, Bouncer integration with Inertia), performance and DX polish; AdonisJS 7 work is public.
- **Today** — the closest thing Node has to a full-stack Laravel/Rails; its identity is "complete opinionated MVC + typed tooling", not minimal micro-framework.

## Feature overview

**HTTP layer**
- File-based router in `start/routes.ts`: `router.get("/users", [UsersController, "index"])`, resource routes (`router.resource("users", UsersController)`), route groups, prefixes, middleware chains, named routes
- Controllers as classes instantiated per request; `HttpContext` carries `request`, `response`, `auth`, `bouncer`, `logger`, and route params
- Middleware: global (server middleware), named (`auth`, `guest`, `silentAuth`), router-level, and inline class middleware; `middleware.auth()` in controllers
- Request validation with VineJS validators (`vine.compile(vine.object({...}))`), `request.validateUsing(schema)`, error thrower with i18n messages
- Error handling: `HttpException` (`errors.E.NOT_FOUND`), global `exceptionHandler` in `start/exceptions.ts`, status pages for HTTP errors

**Back end ecosystem**
- Lucid ORM: models with decorators (`@column`, `@hasMany`, `@belongsTo`), query builder, migrations, seeders, factories; SQLite, PostgreSQL, MySQL/MariaDB, MSSQL
- Auth: session guard (web), access-token guard (`OpaqueToken` or JWT) for APIs, `AuthFinder` mixin for login by email/password; Bouncer abilities for authorization
- Sessions + cookies (`@adonisjs/session`), CSRF + CSP + security headers (`@adonisjs/shield`), CORS, static files, rate limiting, mailer, Redis, BullMQ queues, locks
- Edge template engine for server-rendered pages; starter kits for Inertia + React/Vue with Vite
- Ace CLI: `node ace make:controller`, `make:model`, `make:migration`, `migration:run`, `db:seed`, `generate:key`, `repl`, `test`, `build`
- Testing: Japa (`@japa/runner`) with `@adonisjs/assembler`/`@japa/plugin-adonisjs`, browser testing via `@japa/browser-client` (Playwright), factories for DB fixtures

**Deliberately missing**
- No IoC container in v6: wiring is explicit imports/constructor args, not decorator-scanned providers (differs from NestJS).
- No Web-Standards/edge runtime target: a long-lived Node process with Node APIs (not Cloudflare Workers/Deno Deploy).
- No decorator-driven module system, no microservices/Gateway transports, no GraphQL core; you add `@adonisjs/graphql` or REST.

## Outline

- Project layout and subpath imports
- Routing and controllers
- Validation with VineJS
- Models and migrations (Lucid)
- Middleware, auth, and authorization
- Errors and exception handling
- Async, queues, and Ace commands
- Testing
- Unique-syntax / API cheat sheet
- Pitfalls

## Project layout and subpath imports

```txt
start/
  routes.ts        # route definitions
  kernel.ts        # server middleware stack, exception handler, named middleware
  exceptions.ts    # error → HTTP response mapping
  env.ts           # env validation (Env.create with VineJS)
config/            # app, auth, database, session, bodyparser, logger, ...
app/
  controllers/     # HTTP controllers
  models/          # Lucid models
  middleware/      # auth, guest, custom
  validators/      # VineJS schemas
  policies/        # Bouncer abilities
  services/        # business logic (plain classes/functions)
database/
  migrations/, seeders/, factories/
tests/             # Japa functional + browser tests
```

```jsonc
// package.json — Node subpath imports replace the old IoC namespace imports
{
  "type": "module",
  "imports": {
    "#controllers/*": "./app/controllers/*.js",
    "#models/*": "./app/models/*.js",
    "#validators/*": "./app/validators/*.js",
    "#middleware/*": "./app/middleware/*.js",
    "#services/*": "./app/services/*.js",
    "#start/*": "./start/*.js",
    "#config/*": "./config/*.js"
  }
}
```

## Routing and controllers

```ts
// start/routes.ts — explicit route table; import controller classes from "#controllers/*"
import router from "@adonisjs/core/services/router";
import { middleware } from "#start/kernel";
const UsersController = () => import("#controllers/users_controller"); // lazy import
const PostsController = () => import("#controllers/posts_controller");

router.get("/", async ({ response }) => response.ok({ hello: "world" }));  // handlers must send a response

router
  .group(() => {
    router.get("/users", [UsersController, "index"]).as("users.index");
    router.post("/users", [UsersController, "store"]);
    router.get("/users/:id", [UsersController, "show"]).where("id", { match: /^[0-9]+$/ });
    router.resource("posts", PostsController).apiOnly();    // index/store/show/update/destroy
  })
  .prefix("/api/v1")
  .middleware("auth");                                      // named middleware from start/kernel.ts
```

```ts
// app/controllers/users_controller.ts — class controller with HttpContext
import type { HttpContext } from "@adonisjs/core/http";
import User from "#models/user";
import { createUserValidator } from "#validators/user";

export default class UsersController {
  async index({ request, response }: HttpContext) {
    const page = request.input("page", 1);
    const users = await User.query().paginate(page, 20);
    return response.ok(users.toJSON());                    // explicit status + body
  }

  async store({ request, response, auth }: HttpContext) {
    const payload = await request.validateUsing(createUserValidator);
    const user = await User.create({ ...payload, password: payload.password });
    return response.created({ id: user.id, email: user.email });
  }

  async show({ params, response }: HttpContext) {
    const user = await User.findOrFail(params.id);         // throws E_ROW_NOT_FOUND → 404
    return response.ok(user);
  }
}
```

## Validation with VineJS

```ts
// app/validators/user.ts — compile once at module load; input and output are typed
import vine from "@vinejs/vine";

export const createUserValidator = vine.compile(
  vine.object({
    name: vine.string().trim().minLength(2).maxLength(80),
    email: vine.string().email().unique(async (db, value) => {   // DB-backed uniqueness check
      const exists = await db.from("users").where("email", value).first();
      return !exists;
    }),
    password: vine.string().minLength(8).confirmed(),            // expects password_confirmation
    role: vine.enum(["member", "admin"]).optional(),
  }),
);

// request.validateUsing(createUserValidator) returns the typed payload and throws
// E_VALIDATION_ERROR with per-field messages when invalid — the exception handler
// renders 422 (JSON) or redirects back with errors + flash input (Edge/Inertia).
```

## Models and migrations (Lucid)

```ts
// app/models/user.ts — decorator-based model on top of the Lucid query builder
import { DateTime } from "luxon";
import hash from "@adonisjs/core/services/hash";
import { BaseModel, column, hasMany, beforeSave } from "@adonisjs/lucid/orm";
import type { HasMany } from "@adonisjs/lucid/types/relations";
import Post from "#models/post";

export default class User extends BaseModel {
  @column({ isPrimary: true }) declare id: number;
  @column() declare name: string;
  @column({ columnName: "email" }) declare email: string;       // unique index lives in the migration
  @column({ serializeAs: null }) declare password: string;      // never leaves the API by default
  @column.dateTime({ autoCreate: true }) declare createdAt: DateTime;
  @column.dateTime({ autoCreate: true, autoUpdate: true }) declare updatedAt: DateTime | null;

  @hasMany(() => Post) declare posts: HasMany<typeof Post>;

  @beforeSave()
  static async hashPassword(user: User) {                       // hook: hash password on create/update
    if (user.$dirty.password) user.password = await hash.make(user.password);
  }
}
```

```ts
// database/migrations/1700000000000_create_users_table.ts — schema is code, run with `node ace migration:run`
import { BaseSchema } from "@adonisjs/lucid/schema";

export default class extends BaseSchema {
  protected tableName = "users";

  async up() {
    this.schema.createTable(this.tableName, (table) => {
      table.increments("id");
      table.string("name").notNullable();
      table.string("email").notNullable().unique();
      table.string("password").notNullable();
      table.timestamp("created_at");
      table.timestamp("updated_at");
    });
  }

  async down() {
    this.schema.dropTable(this.tableName);
  }
}
```

## Middleware, auth, and authorization

```ts
// start/kernel.ts — register named middleware and the server middleware stack
import router from "@adonisjs/core/services/router";
import server from "@adonisjs/core/services/server";

server.use([
  () => import("#middleware/container_bindings_middleware"),
  () => import("@adonisjs/static/static_middleware"),
]);
router.use([() => import("@adonisjs/core/bodyparser_middleware")]);   // global router middleware

router.named({
  auth: () => import("#middleware/auth_middleware"),
  guest: () => import("#middleware/guest_middleware"),
});
```

```ts
// app/middleware/auth_middleware.ts — session or token guard, set by config/auth.ts
import type { HttpContext } from "@adonisjs/core/http";
import type { NextFn } from "@adonisjs/core/types/http";

export default class AuthMiddleware {
  async handle(ctx: HttpContext, next: NextFn) {
    await ctx.auth.check();                                  // throws 401 if unauthenticated
    return next();
  }
}

// Route: router.get("/profile", [ProfileController, "show"]).middleware("auth");
// Controller: const user = auth.getUserOrFail(); auth.user is typed via the AuthFinder mixin.
// API tokens: await User.accessTokens.create(user) → response with token value; guard checks bearer token.
```

```ts
// app/policies/post_policy.ts — Bouncer abilities read `user` and the resource
import { BasePolicy } from "@adonisjs/bouncer";
import type User from "#models/user";
import type Post from "#models/post";

export default class PostPolicy extends BasePolicy {
  edit(user: User, post: Post) { return user.id === post.userId; }
}

// In a controller: await bouncer.with(PostPolicy).authorize("edit", post); // throws 403
// Or in a route: .middleware([middleware.bouncer("edit", Post)]) / bouncer.authorize in controller
```

## Errors and exception handling

```ts
// start/exceptions.ts — central exception handler; all thrown errors land here
import { ExceptionHandler } from "@adonisjs/core/http";
import { errors } from "@adonisjs/core";
import type { HttpContext } from "@adonisjs/core/http";

export default class HttpExceptionHandler extends ExceptionHandler {
  protected debug = !this.app.inProduction;

  async handle(error: unknown, ctx: HttpContext) {
    if (error instanceof errors.E_VALIDATION_ERROR) {
      return ctx.response.unprocessableEntity({ errors: error.messages });   // 422 envelope
    }
    return super.handle(error, ctx);                             // status pages / default JSON
  }

  async report(error: unknown, ctx: HttpContext) {
    if (error instanceof errors.E_ROW_NOT_FOUND) return;         // expected: use 404 page, don't log
    return super.report(error, ctx);                             // logs unexpected failures
  }
}

// Throw from anywhere: import { errors } from "@adonisjs/core";
// throw errors.E_ROW_NOT_FOUND;   or new errors.E_UNAUTHORIZED("Login required");
```

## Async, queues, and Ace commands

```ts
// Background jobs: @adonisjs/queue (Redis/BullMQ-backed) — a job is a class with handle()
// Pattern: payload is typed, dispatch from a controller/service, process in a worker process.
import { BaseJob } from "@adonisjs/queue";
import type { JobContext } from "@adonisjs/queue/types";

export default class SendWelcomeEmail extends BaseJob {
  async handle({ payload, logger }: JobContext<{ userId: number; email: string }>) {
    logger.info("sending welcome email to %s", payload.email);
    // await mail.send((m) => m.to(payload.email).subject("Welcome").html("<h1>Hi</h1>"));
  }
}
// Dispatch: await SendWelcomeEmail.dispatch({ userId: user.id, email: user.email });
// Worker: node ace queue:work   (exact API per the @adonisjs/queue docs)

// One-off emails in-request: import mail from "@adonisjs/mail/services/main";
// await mail.send((m) => m.to(email).subject("Welcome").html("<h1>Hi</h1>"));
```

```ts
// Ace command — custom CLI command in commands/
import { BaseCommand, flags } from "@adonisjs/core/ace";
import { CommandOptions } from "@adonisjs/core/types/ace";

export default class UsersCount extends BaseCommand {
  static commandName = "users:count";
  static description = "Count users";
  static options: CommandOptions = { startApp: true };

  @flags.boolean({ description: "Include soft-deleted users" })
  declare withTrashed: boolean;

  async run() {
    const count = await User.query().count("* as total");
    this.logger.info(`Users: ${count[0].total}`);
  }
}
// node ace users:count --with-trashed
```

## Testing

```ts
// tests/functional/users.spec.ts — Japa + the AdonisJS test client (no network)
import { test } from "@japa/runner";
import User from "#models/user";

test.group("users API", (group) => {
  group.each.setup(() => testUtils.db().withGlobalTransaction());   // roll back each test

  test("creates a user", async ({ client, assert }) => {
    const response = await client
      .post("/api/v1/users")
      .json({ name: "Ada", email: "ada@example.com", password: "secret123", password_confirmation: "secret123" });

    response.assertStatus(201);
    response.assertBodyContains({ email: "ada@example.com" });
    assert.exists(await User.findBy("email", "ada@example.com"));
  });

  test("rejects invalid input with 422", async ({ client }) => {
    const response = await client.post("/api/v1/users").json({ name: "A" });
    response.assertStatus(422);
  });
});

// Browser tests (Inertia/Edge): @japa/browser-client with Playwright — visit("/login").fill(...).submit()
// Factories: await UserFactory.create() / UserFactory.merge({ email }).createMany(5)
```

## Unique-syntax / API cheat sheet

| Feature | Syntax | Note |
|---|---|---|
| Route | `router.get("/users/:id", [UsersController, "show"])` | class controller + method |
| Resource route | `router.resource("posts", PostsController).apiOnly()` | CRUD in five lines |
| Named route | `.as("users.index")` | `router.urlFor` / `urlFor` in views |
| Constraints | `.where("id", { match: /^[0-9]+$/ })` | regex param guard |
| Group | `router.group(() => {...}).prefix("/api/v1").middleware("auth")` | shared prefix/middleware |
| Subpath import | `import User from "#models/user"` | Node `imports` in package.json |
| Validate | `await request.validateUsing(schema)` | throws `E_VALIDATION_ERROR` → 422 |
| Schema | `vine.compile(vine.object({ email: vine.string().email() }))` | typed input/output |
| Model | `class User extends BaseModel { @column() declare id: number }` | Lucid; `serializeAs: null` hides fields |
| Query | `await User.query().where(...).paginate(1, 20)` | model query builder |
| Fail or 404 | `await User.findOrFail(id)` | throws `E_ROW_NOT_FOUND` |
| Auth | `await auth.check()` / `auth.getUserOrFail()` | guard chosen in `config/auth.ts` |
| Authorize | `bouncer.with(PostPolicy).authorize("edit", post)` | Bouncer abilities |
| Error | `throw new errors.E_UNAUTHORIZED(...)` | handled in `start/exceptions.ts` |
| CLI | `node ace make:controller users` / `migration:run` / `test` | generators, DB, repl |
| Test | `const res = await client.post("/users").json({...}); res.assertStatus(201)` | Japa + `testUtils.db()` |

## Deliberately missing

- No IoC container or decorator-scanned modules (NestJS-style): services are imported and passed explicitly; `@inject()`/`container` from older versions are gone in v6.
- No Web-Standards/edge runtime target: Node-only; no Cloudflare Workers/Deno Deploy; serverless needs a custom adapter/container.
- No core GraphQL or microservices transport layers; REST/JSON is the default.
- No CommonJS: ESM only, so legacy CJS-only packages need dynamic `import()` or a replacement.
- No `app.get` closures as the primary style — controllers and named routes are the convention (closures work for quick endpoints).

## Pitfalls worth internalizing

- **Subpath imports are Node-native** — `#models/user` works only because `package.json` `imports` maps it; tooling (tsx, Vitest, editors) must resolve the same map; relative `../models/user.js` imports need the `.js` extension in ESM.
- **`serializeAs: null` does not unset `$dirty`** — hiding a column from JSON output does not stop it being saved; hash in a `beforeSave` hook and never accept a raw `password` column directly.
- **Auth is a guard configuration, not just middleware** — `config/auth.ts` selects session vs access token; `auth.use("api")` switches inside a request; API tokens need the tokens migration (`access_tokens` table).
- **Validation is explicit per endpoint** — unlike Nest's global `ValidationPipe`, a controller that doesn't call `request.validateUsing` gets unvalidated `request.body()`; make validators mandatory by convention.
- **Exceptions are control flow** — `findOrFail` and `validateUsing` throw; catch only when you can handle, otherwise let `start/exceptions.ts` map them. Don't return `response.status(500)` manually for expected 404s.
- **Transactions and hooks** — Lucid hooks run inside `Model.create/save`; wrap multi-model writes in `db.transaction`; dispatch jobs and send mail after the transaction commits (or use an outbox), never inside it, or a rollback still sends the email.
- **ESM-only ecosystem friction** — some older npm packages are CJS; dynamic `import()` them or use maintained ESM alternatives; Ace commands and config files must be ESM + TS-buildable.
- **Migration/decorator build step** — `node ace build` compiles to `build/`; production runs `node build/bin/server.js`; running `node ace serve` in production is a mistake.
