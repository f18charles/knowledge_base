---
title: tRPC Syntax
type: framework
status: draft
confidence: medium
sources:
  - https://trpc.io/docs/
  - https://trpc.io/docs/client/tanstack-react-query/setup
  - https://github.com/trpc/trpc/releases
tags: [frameworks, typescript, trpc, syntax]
created: 2026-12-23
updated: 2026-12-23
---

# tRPC syntax

tRPC is not an HTTP framework — it is a typed RPC layer for TypeScript. You define procedures on a server router, export the router's *type*, and the client imports that type and calls procedures as if they were local async functions. Nothing is generated: the contract is the TypeScript type of the router, shared through `import type`. Transport is plain HTTP (batch or single-call), so it works inside Next.js App Router route handlers, Express, Fastify, or a standalone Node server. Because the whole value is end-to-end type inference, tRPC is TypeScript-first; JavaScript runs but reduces it to untyped JSON-RPC over HTTP. The examples target tRPC v11 (2025) with Zod v4/Standard Schema and the TanStack React Query integration (`@trpc/tanstack-react-query`), which is the current recommended client style.

## Brief history / versions

- **2018–2020** — KATT (Alex Johansson) builds tRPC to remove REST/GraphQL codegen between a TypeScript monorepo's client and server; v7/v8 popularise `createReactQueryHooks`.
- **2022** — v9/v10: v10 is a ground-up rewrite with routers, `publicProcedure`/`protectedProcedure`, middleware, `superjson` transformers, `httpBatchLink`, React Query v4 integration, and `createCaller`.
- **2023–24** — 10.x: Next.js App Router helpers (`createTRPCContext`, RSC caller), `@trpc/next` pages-router package, `unstable_httpSubscriptionLink` (experimental subscriptions), 10.45 LTS line.
- **2025** — v11: TanStack React Query v5 integration (`@trpc/tanstack-react-query` — no more tRPC-wrapped hooks; use `trpc.users.list.queryOptions()` with `useQuery`), `httpLink` (single/batch-less) alongside `httpBatchLink`/`httpBatchStreamLink`, Standard Schema validators (Zod v4, Valibot, ArkType), content-type negotiation for GET/JSON, better server-side helpers (`createTRPCOptionsProxy`), React Server Components support.
- **Today** — v11 is current; tRPC is the default typed-API layer for full-stack TypeScript monorepos (often paired with Next.js), not a general public-API tool.

## Feature overview

**Server**
- `initTRPC.context<Context>().create()` → `router`, `publicProcedure`, `middleware`, `mergeRouters`
- Procedures with `.input(schema)`, `.output(schema)`, `.query(...)`, `.mutation(...)`, `.subscription(...)`
- Middleware `.use(async ({ ctx, input, next }) => next({ ctx: { ... } }))` for auth/logging
- Context factory per request (session, db, headers) — `createTRPCContext`; `createCaller(ctx)` for server-side calls
- Adapters: Fetch (Next.js route handler, Bun, Workers), Express, Fastify, standalone Node, AWS Lambda

**Client**
- `createTRPCClient<AppRouter>({ links: [...] })` for vanilla JS
- `@trpc/tanstack-react-query`: `trpc.createClient`, `trpc.Provider`, `trpc.users.list.queryOptions()`, `useQuery`, `useMutation`, `useSuspenseQuery`, `useInfiniteQuery`
- Links compose: `httpBatchLink`, `httpLink`, `httpBatchStreamLink`, `splitLink`; `transformer: superjson` for `Date`/`Map`/`Set`/`BigInt`
- `skipToken` for dependent queries; optimistic updates via TanStack `onMutate`/`setQueryData`
- Subscriptions over SSE/WebSocket via `httpSubscriptionLink` (experimental in v11)

**Validation and errors**
- Any Standard Schema validator: Zod, Valibot, ArkType; inferred input/output types in the procedure
- `TRPCError` with codes (`UNAUTHORIZED`, `BAD_REQUEST`, `NOT_FOUND`, `INTERNAL_SERVER_ERROR`, …); `errorFormatter` shapes the wire error
- `isTRPCClientError` + `error.data.code` on the client; `onError` hook for logging

**Deliberately missing**
- No types for non-TypeScript consumers: no public schema, no OpenAPI by default (trpc-openapi community package or HTTP adaptation needed).
- No opinion on rendering, routing, database, or auth: tRPC is the API layer only.
- No HTTP semantics by default: no cache headers, status-code design, resource URLs, or HATEOAS — queries are POST/GET RPC calls to `/api/trpc/<router>.<procedure>`.
- No codegen, no IDL, no runtime schema sharing outside TS Standard Schema.

## Outline

- Initialize tRPC and define a router
- Context and middleware
- Input/output validation and errors
- Server adapters (Next.js App Router / Fetch)
- Client setup with TanStack Query
- Queries, mutations, and cache updates
- Server-side callers and RSC
- Testing
- Unique-syntax / API cheat sheet
- Pitfalls

## Initialize tRPC and define a router

```ts
// server/trpc.ts — one initTRPC instance per app; context type drives everything after
import { initTRPC, TRPCError } from "@trpc/server";
import superjson from "superjson";
import type { Context } from "./context";

const t = initTRPC.context<Context>().create({
  transformer: superjson,                 // dates/Maps survive the wire; must match on the client
  errorFormatter({ shape, error }) {      // optional: normalize the error envelope
    return { ...shape, data: { ...shape.data, code: error.code } };
  },
});

export const router = t.router;
export const publicProcedure = t.procedure;
export const createCallerFactory = t.createCallerFactory;  // server-side calls

// protectedProcedure requires a session in ctx and narrows the context type
export const protectedProcedure = t.procedure.use(async ({ ctx, next }) => {
  if (!ctx.session) throw new TRPCError({ code: "UNAUTHORIZED" });
  return next({ ctx: { ...ctx, session: ctx.session } });  // narrowed ctx for downstream resolvers
});
```

```ts
// server/routers/users.ts — input schemas infer both handler input and client arguments
import { z } from "zod";
import { router, publicProcedure, protectedProcedure } from "../trpc";

export const usersRouter = router({
  list: publicProcedure
    .input(z.object({ page: z.number().int().min(1).default(1) }))
    .query(({ ctx, input }) =>
      ctx.db.user.findMany({ skip: (input.page - 1) * 20, take: 20 }),
    ),

  byId: publicProcedure
    .input(z.object({ id: z.string().min(1) }))
    .query(async ({ ctx, input }) => {
      const user = await ctx.db.user.findUnique({ where: { id: input.id } });
      if (!user) throw new TRPCError({ code: "NOT_FOUND", message: "User not found" });
      return user;
    }),

  create: protectedProcedure
    .input(z.object({ name: z.string().min(2), email: z.email() }))
    .mutation(({ ctx, input }) =>
      ctx.db.user.create({ data: { ...input, ownerId: ctx.session.user.id } }),
    ),
});

// server/routers/_app.ts — merge feature routers under namespaces
import { router } from "../trpc";
import { usersRouter } from "./users";
export const appRouter = router({ users: usersRouter });
export type AppRouter = typeof appRouter;      // the ONLY thing the client imports
```

## Context and middleware

```ts
// server/context.ts — built per request/operation; carries session, db, headers
import { auth } from "@/auth";
import { db } from "@/db";

export type Context = { db: typeof db; session: Awaited<ReturnType<typeof auth>> };

export async function createTRPCContext(_opts: { headers: Headers }): Promise<Context> {
  const session = await auth();                 // reads cookies/headers server-side
  return { db, session };
}
```

```ts
// Middleware: logging / timing wrapped around any procedure
const timing = t.middleware(async ({ path, type, next }) => {
  const start = Date.now();
  const result = await next();                  // { ok: true, data } | { ok: false, error }
  console.log(`${type} ${path} took ${Date.now() - start}ms`);
  return result;
});

// Attach to a router's procedures via t.procedure.use(timing), or build a custom procedure
export const loggedProcedure = t.procedure.use(timing);
```

## Input/output validation and errors

```ts
// Zod v4 (or Valibot/ArkType — anything implementing Standard Schema)
const UpdateUser = z.object({ id: z.string(), name: z.string().min(2).optional() });

const update = protectedProcedure
  .input(UpdateUser)
  .output(z.object({ id: z.string(), name: z.string() }))   // strips extra fields from the response
  .mutation(async ({ ctx, input }) => {
    const { id, ...data } = input;
    return ctx.db.user.update({ where: { id }, data, select: { id: true, name: true } });
  });

// Errors: TRPCError carries a code + optional cause; the client sees error.data.code
throw new TRPCError({ code: "BAD_REQUEST", message: "Name is taken", cause: { field: "name" } });

// Server-side error logging hook (standalone adapters) — keep secrets out of the client shape
const adapter = createHTTPServer({ router: appRouter, createContext: createTRPCContext, onError });
```

## Server adapters

```ts
// Next.js App Router (v11): fetchRequestHandler in a catch-all route
// app/api/trpc/[trpc]/route.ts
import { fetchRequestHandler } from "@trpc/server/adapters/fetch";
import { appRouter } from "@/server/routers/_app";
import { createTRPCContext } from "@/server/context";

const handler = (req: Request) =>
  fetchRequestHandler({
    endpoint: "/api/trpc",
    req,
    router: appRouter,
    createContext: () => createTRPCContext({ headers: req.headers }),
  });

export { handler as GET, handler as POST };      // GET for queries, POST for batches/mutations
```

```ts
// Standalone Node server (no framework): one HTTP server for all procedures
import { createHTTPServer } from "@trpc/server/adapters/standalone";
const server = createHTTPServer({ router: appRouter, createContext: () => createTRPCContext({ headers: new Headers() }) });
server.listen(3001);                             // POST http://localhost:3001/users.list

// Express / Fastify: const middleware = createExpressMiddleware({ router, createContext }); app.use("/trpc", middleware);
```

## Client setup with TanStack Query

```ts
// utils/trpc.ts — the client reuses the server router type; no schema file, no codegen
import { createTRPCContext } from "@trpc/tanstack-react-query";
import { createTRPCClient as createClient, httpBatchLink } from "@trpc/client";
import superjson from "superjson";
import type { AppRouter } from "@/server/routers/_app";

export const { TRPCProvider, useTRPC, useTRPCClient } = createTRPCContext<AppRouter>();
export const createTRPCClient = () =>
  createClient<AppRouter>({ links: [httpBatchLink({ url: "/api/trpc", transformer: superjson })] });
```

```tsx
// app/providers.tsx — v11 style: tRPC is a thin proxy over TanStack React Query
"use client";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { TRPCProvider, createTRPCClient } from "@/utils/trpc";
import { useState } from "react";

export function Providers({ children }: { children: React.ReactNode }) {
  const [queryClient] = useState(() => new QueryClient());
  const [trpcClient] = useState(() => createTRPCClient());   // httpBatchLink + superjson
  return (
    <TRPCProvider trpcClient={trpcClient} queryClient={queryClient}>
      <QueryClientProvider client={queryClient}>{children}</QueryClientProvider>
    </TRPCProvider>
  );
}
```

## Queries, mutations, and cache updates

```tsx
// app/users/page.tsx — v11: useTRPC() gives the typed proxy; standard TanStack hooks do the rest
"use client";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useTRPC } from "@/utils/trpc";

export function UsersPage() {
  const trpc = useTRPC();                                   // typed proxy for this client
  const { data, isPending, error } = useQuery(trpc.users.list.queryOptions({ page: 1 }));
  // data is typed from the procedure's return type; input { page } is checked

  const queryClient = useQueryClient();
  const createUser = useMutation(
    trpc.users.create.mutationOptions({
      onSuccess: () => queryClient.invalidateQueries(trpc.users.list.pathFilter()), // typed prefix key
      onError: (err) => {
        if (err.data?.code === "UNAUTHORIZED") window.location.href = "/login";
      },
    }),
  );

  if (isPending) return <p>Loading…</p>;
  if (error) return <p>{error.message}</p>;
  return (
    <ul>
      {data.map((u) => <li key={u.id}>{u.name}</li>)}
      <li><button onClick={() => createUser.mutate({ name: "Ada", email: "ada@example.com" })}>Add Ada</button></li>
    </ul>
  );
}
```

```tsx
// Suspense variant + dependent query (inside a component with const trpc = useTRPC())
import { useSuspenseQuery } from "@tanstack/react-query";
const { data } = useSuspenseQuery(trpc.users.list.queryOptions({ page: 1 }));

const user = useQuery(trpc.users.byId.queryOptions({ id: selectedId }, { enabled: selectedId !== null }));
```

## Server-side callers, RSC, and testing

```ts
// Server Components / other server code: no HTTP round trip, same router, same types
import { createCallerFactory } from "@/server/trpc";
import { appRouter } from "@/server/routers/_app";
const createCaller = createCallerFactory(appRouter);
const caller = createCaller(await createTRPCContext({ headers: await headers() }));
const users = await caller.users.list({ page: 1 });

// RSC + client hydration: prefetch with TanStack Query, dehydrate, then hydrate on the client
// const qc = new QueryClient(); await qc.prefetchQuery(trpc.users.list.queryOptions({ page: 1 }));
// <HydrationBoundary state={dehydrate(qc)}>…</HydrationBoundary>
```

```ts
// tests: call the router directly with a throwaway caller — no HTTP, no server
import { describe, it, expect, vi } from "vitest";
import { appRouter } from "./routers/_app";

it("rejects unauthenticated create", async () => {
  const caller = appRouter.createCaller({ db: fakeDb, session: null });
  await expect(caller.users.create({ name: "Ada", email: "a@example.com" }))
    .rejects.toMatchObject({ code: "UNAUTHORIZED" });
});

it("validates input before hitting the db", async () => {
  const caller = appRouter.createCaller({ db: fakeDb, session: { user: { id: "u1" } } });
  await expect(caller.users.create({ name: "A", email: "nope" })).rejects.toMatchObject({ code: "BAD_REQUEST" });
});

// Client-side tests: msr/msw intercepting /api/trpc, or unit-test components with a mocked trpc proxy.
```

## Unique-syntax / API cheat sheet

| Feature | Syntax | Note |
|---|---|---|
| Init | `initTRPC.context<Context>().create({ transformer })` | transformer must match client |
| Procedure | `publicProcedure.input(schema).query(fn)` | `.mutation`, `.subscription` |
| Router | `router({ users: usersRouter })` | nested namespaces |
| Context | `createTRPCContext({ headers })` per request | session/db/headers |
| Middleware | `t.middleware(({ ctx, next }) => next({ ctx }))` + `.use()` | narrows context |
| Protected | `t.procedure.use(authMd)` | throws `TRPCError("UNAUTHORIZED")` |
| Input schema | `.input(z.object({ id: z.string() }))` | Standard Schema (Zod/Valibot/ArkType) |
| Type export | `export type AppRouter = typeof appRouter` | `import type` only on the client |
| Client (v11) | `trpc.users.list.queryOptions(input)` | pass to TanStack `useQuery` |
| Mutation | `trpc.users.create.mutationOptions({ onSuccess })` | TanStack `useMutation` |
| Batch link | `httpBatchLink({ url, transformer })` | `httpLink` for single calls |
| Server adapter | `fetchRequestHandler({ req, endpoint, router, createContext })` | export `GET`/`POST` |
| Server caller | `appRouter.createCaller(ctx)` | no HTTP in tests/RSC |
| Error | `TRPCError({ code: "NOT_FOUND" })` | `error.data.code` on client |
| Cache key filter | `trpc.users.list.pathFilter()` | typed invalidation; `queryKey()` for one entry |

## Deliberately missing

- No runtime validation without a schema library — `.input()` accepts Standard Schema validators; you bring Zod/Valibot/ArkType.
- No REST semantics: procedures are not resources; status codes, `Location`, `ETag`, and HTTP caching are not modeled — use a route handler/REST for public APIs.
- No OpenAPI/GraphQL schema out of the box; non-TypeScript consumers (mobile, partners) need `trpc-openapi`/`trpc-to-openapi` or a separate REST layer.
- No built-in auth, database, or session handling — those live in context and middleware.
- No codegen or IDL: sharing the router type requires the client to be in the same TypeScript program (monorepo/workspace or path alias).
- No transport for non-standard runtimes beyond HTTP WebSocket/SSE links; subscriptions are still experimental in v11.

## Pitfalls worth internalizing

- **`import type` on the client, never the router value** — importing `appRouter` into a client bundle pulls `@trpc/server`, Zod, and your DB client into the browser.
- **Transformer must match on both ends** — `superjson` on the server but not the client (or vice versa) silently corrupts `Date`/`Map`/`BigInt`.
- **Don't call `createCaller` inside a client component** — it imports server code and bypasses auth headers; use `useQuery` with `queryOptions`.
- **Auth belongs in middleware, not the client** — `protectedProcedure` enforces on the server; client-side checks are UX only.
- **Context is per operation, not per request necessarily** — with batching, several procedures share one context/transaction; don't assume a single procedure owns the DB session.
- **Query input changing identity refetches** — inline object literals in `queryOptions({ page })` are structurally stable via TanStack hashing, but include every dependency in the input, not closures.
- **v11 migration trap** — `trpc.useQuery(trpc.x.y.useQuery())` and `createReactQueryHooks` are v10 patterns; v11 uses TanStack hooks with `queryOptions`/`mutationOptions`. Mixed docs/examples are common online.
- **Errors are typed as `TRPCClientError`** — check `err.data?.code`, not `instanceof` classes from the server; server internals are hidden behind `INTERNAL_SERVER_ERROR`.
- **Output schemas strip/validate** — returning a full Prisma row with an `.output()` schema that lacks `passwordHash` is a feature; without one, everything leaks to the client.
