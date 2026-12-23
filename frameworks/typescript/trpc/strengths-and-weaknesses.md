---
title: tRPC Strengths and Weaknesses
type: framework
status: draft
confidence: medium
sources:
  - https://trpc.io/docs/
  - https://trpc.io/docs/concepts
  - https://github.com/trpc/trpc/releases
tags: [frameworks, typescript, trpc, strengths, weaknesses]
created: 2026-12-23
updated: 2026-12-23
---

# tRPC — strengths and weaknesses

One file, both sides. TL;DR: pick tRPC for a TypeScript-only full-stack app (especially Next.js + React) where the same repo owns client and server and you want end-to-end type safety with no codegen, OpenAPI spec, or duplicated DTOs. Avoid it if you need a public API for non-TypeScript clients, a REST/GraphQL contract, polyglot services, or you are not using TanStack Query-style caching.

## Quick verdict table

| | Good fit | Poor fit |
|---|---|---|
| Domain | Full-stack TS monorepos (Next.js + React), internal dashboards/BFFs, typed forms and mutations | Public/partner APIs, mobile/native clients, polyglot or microservice fleets |
| Team | Small-to-mid TypeScript teams owning client and server together | Teams with separate front-end/back-end orgs, non-TS clients, or API-governance requirements |
| Runtime | Node/edge host that renders the app (same origin, no CORS) | Any consumer that can't `import type` the server router |
| Safety | Compile-time contract, schema-validated input, TanStack Query cache | Language-neutral contract, HTTP caching semantics, GraphQL field selection |

## One overall reason to choose tRPC

If you can only remember one thing: **tRPC makes the server's router its own API contract — change a procedure's input or return type and the client stops compiling, with no codegen or spec to update.** You trade REST/GraphQL's universal contract for zero-drift, zero-codegen type safety across a TypeScript monorepo, and you inherit TanStack Query's caching and mutation model instead of building one.

## Reasons to use tRPC (the why, not the where)

1. **No codegen, no drift.** Inputs and outputs are inferred from Zod/Valibot/Standard Schema and resolver return types; renaming a field breaks the build at the right call sites.
2. **One definition of a procedure.** Server resolver, input schema, output shape, middleware, client call, and cache key all derive from the same `initTRPC` + router object.
3. **Input validation and types are the same schema.** `.input(z.object(...))` validates at runtime and types both the server `input` and the client argument; no duplicate DTO + form type.
4. **Auth in middleware, typed context narrows.** `protectedProcedure` rejects early and hands resolvers a non-null `session`; you can't accidentally ship a handler that assumes auth without it.
5. **TanStack Query for free (v11).** `queryOptions`/`mutationOptions` plug into `useQuery`/`useMutation`/`useSuspenseQuery` — caching, dedupe, retries, optimistic updates, prefetch/hydrate come from a mature library.
6. **Batching and streaming links.** `httpBatchLink` collapses parallel calls into one request; `httpBatchStreamLink` streams results over HTTP; batching is a big win on serverless/edge latency.
7. **Same procedures on the server.** `createCaller(ctx)` lets RSC, Server Actions, cron jobs, and unit tests call resolvers in-process with full types.
8. **Small API surface to learn.** `initTRPC`, `router`, `procedure`, `middleware`, `TRPCError`, a link, and a TanStack integration — days, not weeks.

## Weaknesses

1. **TypeScript-only contract.** Non-TS clients (mobile, partners, scripts) cannot consume the router type; you need a separate REST/OpenAPI layer or a community adapter, which reintroduces the duplicate contract you avoided.
2. **Monorepo coupling.** The client compiles against the server router; it needs the server package in the same TS program (workspace, path alias, or published types). Separate repos, different build pipelines, or version skew break the magic and can leak server types/imports into the client.
3. **No HTTP semantics.** Procedures are RPC calls, not resources — no meaningful URLs, `GET` caching/CDN behavior by default, `ETag`, `Location`, or status-code design. Fine for an app's internal API, wrong for a public one.
4. **Bundle and build cost.** Importing types from a large router and heavy Standard Schema types can slow `tsc` and IDE responsiveness; `import type` discipline is mandatory or the client bundle pulls in server code.
5. **RPC-shaped lock-in.** Moving to REST/GraphQL/Server Actions later means rewriting the client data layer; queries are POSTs to `/api/trpc/*` by default, which complicates generic observability, rate limiting, and caching at the HTTP layer.
6. **Query/transport configuration is easy to misconfigure.** Matching `superjson` transformer, base URL, batch vs single link, and auth headers across server/client is fiddly; mismatches fail at runtime, not compile time.
7. **v10 → v11 migration churn.** The move from tRPC-wrapped React Query hooks to `useTRPC()` + `queryOptions`/`mutationOptions` rewrites every component; old blog posts and StackOverflow answers mix v10 and v11 APIs.
8. **Not batteries-included.** No auth, DB, sessions, rate limiting, or OpenAPI; those are context/middleware plus ecosystem packages you wire yourself.
9. **Operational visibility by default is plain HTTP.** One POST body can carry many batched operations; per-procedure metrics, rate limits, and tracing need custom instrumentation in links/middleware.

## When to use tRPC

- A Next.js (App Router) or React SPA + Node back end in one monorepo, TypeScript everywhere.
- Internal products, dashboards, and BFFs where the only client is your own front end.
- Forms/CRUD apps that benefit from TanStack Query caching, optimistic updates, and shared Zod schemas.
- Teams that want input validation, auth middleware, and typed errors without designing a REST contract.
- RSC apps that want both server-side prefetch/hydration and client-side live queries over the same procedures.

## When NOT to use tRPC

- Any API consumed by mobile apps, third parties, partners, or non-TypeScript services — use REST/OpenAPI or GraphQL.
- Separate front-end/back-end repositories with independent release cycles.
- Systems where HTTP caching, CDN, status codes, webhooks, or resource-oriented design are contractual requirements.
- Microservice-to-microservice communication across languages or organizations.
- Teams already happy with Server Actions only (queries stay awkward) or with an OpenAPI codegen pipeline that works.

## Second language: JavaScript

tRPC's contract is the TypeScript type of the router, so JavaScript is not a first-class target. A JS client can still call `/api/trpc/<router>.<procedure>` over HTTP, but with no `AppRouter` type it gets no input/output inference — it is just untyped JSON-RPC. For JS consumers, expose a REST/OpenAPI surface or use a framework with runtime schemas; tRPC is best treated as TypeScript-only.

## Related notes

- `frameworks/typescript/trpc/syntax.md` — routers, context, middleware, TanStack client, tests.
- `frameworks/typescript/trpc/purpose-and-work.md` — architecture, links, deployment.
- `frameworks/typescript/nextjs/` — the typical host; compare Server Actions and route handlers.
- `frameworks/typescript/hono/` — HTTP framework with a lighter `hc` RPC client and OpenAPI options.
- `languages/typescript/strengths-and-weaknesses.md` — erased types, `import type`, runtime schemas at boundaries.
- `languages/typescript/syntax.md` — inference and generics behind the client proxy.

## Open questions

- Does v11's TanStack Query integration make tRPC the default over Server Actions for queries, or will Next.js fold tanstack-style caching into the framework and reduce tRPC's scope?
- Will community OpenAPI adapters (`trpc-to-openapi`) become a stable official answer for non-TS consumers, or will teams need to maintain a parallel REST layer forever?
- With TanStack Start/React Router and Hono RPC offering end-to-end types, how much of tRPC's niche survives as "the RPC layer" vs "just the router"?
- Do Standard Schema inputs and v11's output validation reduce the "Zod duplication" complaints enough, or do teams still hand-maintain shared contracts in practice?
