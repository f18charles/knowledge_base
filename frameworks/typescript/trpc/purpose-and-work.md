---
title: tRPC Purpose and Work
type: framework
status: draft
confidence: medium
sources:
  - https://trpc.io/docs/
  - https://trpc.io/docs/concepts
  - https://trpc.io/docs/client/tanstack-react-query/setup
tags: [frameworks, typescript, trpc, purpose, architecture]
created: 2026-12-23
updated: 2026-12-23
---

# tRPC — purpose and work

## What it is / purpose

tRPC exists to delete a whole category of work from full-stack TypeScript: keeping the client's idea of the API in sync with the server. In a typical React + REST setup you write request/response types twice (server DTOs and client calls), then maintain OpenAPI specs, generated clients, or hand-written `fetch` wrappers, and the build only notices drift when runtime breaks. tRPC makes the server router itself the contract: you export `type AppRouter = typeof appRouter`, import it in the client with `import type`, and call procedures through a typed proxy (`trpc.users.create.mutationOptions()`) with inputs and outputs checked by the TypeScript compiler. No codegen step, no schema file to maintain, no stringly-typed URLs.

It is deliberately an RPC layer, not a REST or GraphQL replacement for public APIs. It assumes the client is TypeScript in the same compilation universe as the server (a monorepo or a shared workspace package), which is the common shape of Next.js/React full-stack apps. For third-party consumers, mobile apps, or anything non-TypeScript, you expose a REST/OpenAPI layer alongside or instead.

The primary language is TypeScript, and by construction: remove types and tRPC is just JSON over HTTP with no contract. JavaScript is technically usable (the server runs, the client sends requests), but the client loses all inference and the framework's reason to exist; a plain `fetch` wrapper is then simpler.

## How it works

```
SERVER                                         CLIENT (TS)
─────────────────────────────────────────     ──────────────────────────────────────
initTRPC.context<Context>().create()           import type { AppRouter } from server  // types only
  router({ users: usersRouter })               createTRPCClient<AppRouter>({ links })
    procedure.input(zodSchema).query(fn)          trpc.users.list.queryOptions(input)
        │                                              │  (TanStack Query caches/dedupes)
        │  HTTP  POST/GET /api/trpc/users.list ────────┘
        ▼
  adapter: fetchRequestHandler / express / fastify / standalone
  createContext({ headers })  →  ctx (db, session)
  middleware chain (.use)     →  auth, logging, narrowing ctx
  input schema parse (Standard Schema) → typed input or BAD_REQUEST
  resolver fn(ctx, input)     →  data (optionally validated by .output)
  error → TRPCError code → errorFormatter → JSON error envelope
```

1. **Router as type.** The server defines `appRouter = router({ users: usersRouter })`. Procedures are built from `t.procedure` with `.input()`, optional `.output()`, and a resolver via `.query()`/`.mutation()`/`.subscription()`. Nesting routers creates the dotted path (`users.byId`) used on the wire and the nested object on the client proxy.
2. **Context per operation.** The adapter calls `createContext({ headers })` to build `ctx`: database handle, session/user from cookies/tokens, request ID. Middleware (`.use`) runs around resolvers, can reject with `TRPCError`, and can return `next({ ctx: narrowedCtx })` so downstream procedures see a context type where, say, `session` is non-null. This is how `protectedProcedure` gives typed auth without repeating checks.
3. **Validation with Standard Schema.** `.input()` accepts anything implementing Standard Schema — Zod, Valibot, ArkType — and parses before the resolver runs. The parsed type is the resolver's `input` and the client's argument type. `.output()` validates/serializes the response and strips fields not declared, which also protects against over-fetching sensitive columns.
4. **Transport and links.** The client is a chain of links. `httpBatchLink` collects calls made in the same tick into one HTTP request (JSON array of operations); `httpLink` sends one per call (better for streaming/caching); `httpBatchStreamLink` streams batched responses; `splitLink` routes by condition (e.g. subscriptions to WebSocket/SSE). A `transformer` (`superjson`) serializes `Date`, `Map`, `Set`, `BigInt`, `undefined` — it must be configured identically on both sides.
5. **Client integration.** In v11, `@trpc/tanstack-react-query` exposes `createTRPCContext<AppRouter>()` → `{ TRPCProvider, useTRPC }`. `useTRPC()` returns the typed proxy; `trpc.users.list.queryOptions(input)` produces standard TanStack Query options for `useQuery`/`useSuspenseQuery`/`prefetchQuery`. Mutations use `trpc.users.create.mutationOptions()` with `useMutation`; invalidation uses typed keys (`pathFilter()`, `queryKey()`). TanStack Query owns caching, retries, dedupe, optimistic updates, and hydration.
6. **Server-side callers.** `appRouter.createCaller(ctx)` returns the same procedures as direct async functions. Server Components, Server Actions, cron jobs, and tests call procedures without HTTP or serialization (no superjson round trip). In RSC setups you prefetch with TanStack Query, `dehydrate`, and hydrate on the client.
7. **Errors.** `TRPCError` carries a code (`UNAUTHORIZED`, `FORBIDDEN`, `NOT_FOUND`, `BAD_REQUEST`, `CONFLICT`, `TOO_MANY_REQUESTS`, `INTERNAL_SERVER_ERROR`, …). `errorFormatter` can add fields to the wire shape; unknown server errors are masked as `INTERNAL_SERVER_ERROR` unless configured otherwise. Clients narrow with `isTRPCClientError(err)` and read `err.data.code`.

## Key concepts

| Concept | Role |
|---|---|
| `initTRPC.context<Context>()` | Root factory: router/procedure builders, transformer, error formatter |
| Procedure | A typed endpoint: `.input().output().query()/.mutation()` |
| Router | Namespaced map of procedures; the server's API surface |
| `AppRouter` type | The contract the client imports (`import type` only) |
| Context | Per-operation request state (db, session, headers) |
| Middleware | `.use()` around resolvers: auth, logging, context narrowing |
| Standard Schema input | Zod/Valibot/ArkType schema → validated, typed input |
| Link | Client transport step: batch, single, stream, split, WebSocket |
| Transformer | Wire serializer (`superjson`) shared by client and server |
| Caller | `appRouter.createCaller(ctx)` — in-process typed invocation |
| `TRPCError` code | Stable error taxonomy across the wire |

## Typical stack & ecosystem

- **Hosts:** Next.js App Router (most common; `fetchRequestHandler` in `app/api/trpc/[trpc]/route.ts`), standalone Node, Express, Fastify, Bun, Cloudflare Workers via Fetch; TanStack Start/React Router/Remix adapters and community integrations.
- **Client:** React + TanStack Query v5 via `@trpc/tanstack-react-query` (v11); vanilla `@trpc/client` for other frameworks; Solid/Svelte/React Native wrappers exist in community packages.
- **Validation:** Zod (dominant), Valibot, ArkType; shared schemas in a `packages/contracts` or colocated with routers.
- **Data:** Prisma, Drizzle, Kysely in `ctx.db`; `superjson` for rich types.
- **Auth:** session built in `createTRPCContext` (Auth.js, Clerk, Lucia, custom JWT) + `protectedProcedure` middleware; client calls never decide authorization.
- **Testing:** direct caller (`createCaller`) for routers; Vitest/Jest; React Testing Library with a mocked client for components.
- **Extras:** `@trpc/next` for the legacy Pages Router, SSE/WebSocket subscription links (experimental), community OpenAPI adapters (`trpc-to-openapi`, `trpc-openapi`), TanStack Query devtools.

## Deployment / runtime model

tRPC has no server of its own — it mounts into whatever HTTP host you already deploy. A Next.js deployment runs procedures inside the same route handler as the app (one deploy, `/api/trpc/*` on the same origin, no CORS). A standalone `@trpc/server/adapters/standalone` or Express/Fastify mount runs as a normal Node process; the client points its link at that base URL. Because the contract is compile-time only, there is no schema registry or runtime introspection service to deploy: production serves JSON RPC over HTTP. Batching trades fewer requests for larger payloads; serverless hosts benefit, but per-procedure rate limiting and logging must account for batched calls sharing one HTTP request.

## How it compares to siblings

Against REST/OpenAPI + generated clients, tRPC removes codegen and spec drift but gives up language-neutral contracts, HTTP caching semantics, and resource modeling — OpenAPI still wins for public or multi-language APIs. Against GraphQL, tRPC is simpler (no schema SDL, no resolvers map, no query language) and has better default type inference for TypeScript-only apps, but lacks GraphQL's field selection, federation, and cross-language clients. Against Next.js Server Actions, tRPC adds a structured router, shared input/output schemas, a client-side cache (TanStack Query), batching, and callers outside React; Server Actions are simpler for form-first mutations but have no GET/query story and no client cache. Against Hono's `hono/client` RPC, tRPC is a client/server pattern layered inside an HTTP framework with a richer procedure/middleware API and TanStack integration, while Hono RPC is lighter and tied to an HTTP app you can deploy anywhere.

## Second language: JavaScript

tRPC assumes TypeScript end to end. The server routers can be written in JavaScript and the HTTP transport works fine, but the client cannot import a meaningful `AppRouter` type from JS (everything becomes `any`) and input/output shapes are not inferred — which removes the only reason to choose tRPC over a thin fetch wrapper. JavaScript consumers (mobile, scripts, partners) are better served by exposing REST/OpenAPI alongside tRPC. JavaScript is therefore a technical possibility, not a supported design center.

## Dependencies and machine requirements

- **Runtime / toolchain:** Node.js 18+ for the server adapters (20+ recommended; Bun/Deno/Workers work through the Fetch adapter); React 18+ on the client with `@trpc/tanstack-react-query`. TypeScript 5.x with `strict: true` is effectively mandatory (v11 relies on strict inference and Standard Schema types). npm, pnpm, yarn, or bun.
- **Required packages:** `@trpc/server` (server), `@trpc/client` (links, vanilla client); for React + TanStack Query: `@trpc/tanstack-react-query` plus `@tanstack/react-query` v5. No validator is bundled: add `zod` (v3/v4), `valibot`, or `arktype` for `.input()` schemas.
- **Typical additions:** `superjson` (only when the transformer is enabled — it must be installed and configured on both ends), `@trpc/next` for the legacy Pages Router, `trpc-to-openapi` if non-TS consumers need REST/OpenAPI, your DB driver/ORM inside context.
- **External services:** none required by tRPC itself — it mounts inside your existing HTTP host. A database/session store is needed only for what your procedures do; Redis is not implied (only for multi-instance fan-out of subscriptions).
- **Browsers:** any browser that runs React 18+ and TanStack Query 5 (evergreen). The client bundle gains the tRPC client plus any shared validator code imported into client modules — keep schemas in a shared package and watch bundle size.
- **OS / architecture:** Windows, macOS, Linux, Docker; x64 and ARM64; nothing native in tRPC itself. Serverless/edge works through the Fetch adapter, where cold start is the host's cost.
- **Dev machine (practical):** 8 GB RAM minimum, 16 GB recommended for a full-stack monorepo — `tsserver` is the main memory consumer on large routers and can reach 1–3 GB on big projects; 2+ CPU cores.
- **Build / production:** no codegen step to run; type-checking the shared router is the expensive part (budget the memory of a normal `tsc` build, 2–4 GB on large monorepos). Production memory is whatever the host framework uses (typically 100–300 MB Node RSS).

## Related notes

- `frameworks/typescript/trpc/syntax.md` — routers, context, middleware, client, tests.
- `frameworks/typescript/trpc/strengths-and-weaknesses.md` — verdict and trade-offs.
- `frameworks/typescript/nextjs/` — the most common host for tRPC; Server Actions are the native alternative.
- `frameworks/typescript/hono/` — HTTP framework with its own `hc` RPC client.
- `languages/typescript/syntax.md` — `import type`, generics, inference, Zod at boundaries.
- `languages/typescript/strengths-and-weaknesses.md` — why shared types are the payoff.
