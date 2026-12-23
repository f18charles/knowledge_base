---
title: Next.js Syntax
type: framework
status: draft
confidence: medium
sources:
  - https://nextjs.org/docs/app
  - https://nextjs.org/docs/app/getting-started
  - https://nextjs.org/blog
tags: [frameworks, typescript, nextjs, syntax]
created: 2026-12-23
updated: 2026-12-23
---

# Next.js syntax

Next.js is a full-stack React framework: file-system routing, server-rendered and static React components, server-only data fetching, API route handlers, and mutations via Server Actions. The App Router (default since v13, fully async-params since v15) is built around **React Server Components** (RSC) by default: every `page.tsx`/`layout.tsx` is a Server Component unless it opts into `"use client"`. Next.js officially supports both TypeScript and JavaScript (`next.config.ts`/`.js`, `page.tsx` or `page.jsx`); this note uses TypeScript because `create-next-app` defaults to it, Next 15's generated route types and `PageProps` helpers assume it, and typed params/searchParams catch route mismatches. The examples below target Next.js 15 (2024–25) with React 19; Next 16 (late 2025) keeps this model but makes Turbopack the default and renames `middleware.ts` to `proxy.ts`.

## Brief history / versions

- **2016** — Vercel (then ZEIT) releases Next.js: server-rendered React, file-based `pages/` routing, zero-config bundling.
- **2019–2020** — v9/v10: API routes, static site generation, `getStaticProps`/`getServerSideProps`.
- **2021–2022** — v12/v13: SWC compiler, Edge runtime; v13 introduces the App Router with Server Components, layouts, `loading.js`, and Server Actions (alpha).
- **2023** — v14: Server Actions stable, Partial Prerendering (experimental), Turbopack dev (beta), `next/font`.
- **2024–2025** — v15: `params`/`searchParams`/`cookies()`/`headers()` become async (`await params`), `fetch` not cached by default, incremental static regeneration via `revalidatePath`/`revalidateTag`, React 19, Turbopack stable for dev, explicit `cache: "force-cache"` to opt into caching, `next lint` deprecation in favor of ESLint directly.
- **Late 2025** — v16: Turbopack default for build, `middleware.ts` → `proxy.ts`, Cache Components (`use cache`, `cacheLife`, `cacheTag`) opt-in; 15.x remains widely deployed.
- **Today** — the default React meta-framework for full-stack web apps; hosts Vercel first, self-hostable on Node/Docker.

## Feature overview

**Routing and rendering**
- App Router folders: `layout.tsx`, `page.tsx`, `loading.tsx`, `error.tsx`, `not-found.tsx`, `template.tsx`, route groups `(marketing)`, dynamic `[id]`, catch-all `[...slug]`
- Server Components by default; `"use client"` boundary for hooks, browser APIs, event handlers
- Streaming SSR + React `Suspense`, selective hydration, static shell + dynamic holes
- `generateStaticParams`, `export const dynamic = "force-static" | "force-dynamic"`, `revalidate` segment config

**Data and mutations**
- Server-side `async` components fetching data directly (`await db.query(...)`), request dedupe via React `cache`
- Server Actions (`"use server"`) called from forms/`<button formAction>`; `useActionState`, `useFormStatus`, `revalidatePath`
- Route Handlers (`app/api/**/route.ts`) exporting `GET`/`POST`/`PATCH`/`DELETE`; `NextRequest`/`NextResponse`
- Caching layers: `fetch` options, `unstable_cache`/`use cache`, tag-based invalidation
- `middleware.ts` (Next 15; `proxy.ts` in 16): `matcher` config, `NextResponse.redirect`/`rewrite`, auth/cookies/headers

**Project and tooling**
- `next.config.ts`: images, redirects/rewrites, headers, `serverExternalPackages`, `experimental`
- `next/link` (`<Link href>`), `next/image` (`<Image>`), `next/font`, `next/script`, `next/navigation` hooks (`useRouter`, `usePathname`, `useSearchParams`)
- Built-in optimizations: code splitting, image resizing, font subsetting; Turbopack dev; Vercel/self-host deploy

**Deliberately missing**
- No opinionated back end: DB/ORM/auth are yours (Prisma, Drizzle, Auth.js, Clerk).
- No single-file component format: React components only; no `.vue`/`.svelte`-style extras.
- No built-in background job/queue system; long work belongs outside request handlers.

## Outline

- App Router files and routes
- Server Components and `"use client"`
- Data fetching, caching, and streaming
- Server Actions and mutations
- Route handlers and middleware
- Validation and errors
- Persistence and auth shape
- Testing
- Unique-syntax / API cheat sheet
- Pitfalls

## App Router files and routes

```txt
app/
  layout.tsx                 # root layout (required): <html><body>, providers
  page.tsx                   # "/" home (Server Component)
  loading.tsx                # Suspense fallback for this segment
  error.tsx                  # "use client" error boundary for this segment
  not-found.tsx              # 404 UI
  (marketing)/about/page.tsx # route group: no URL segment
  users/[id]/page.tsx        # dynamic segment -> params.id
  users/[id]/edit/page.tsx
  api/users/route.ts         # route handler at /api/users
```

```tsx
// app/users/[id]/page.tsx — Next 15: params is a Promise; await it
export default async function UserPage({ params }: { params: Promise<{ id: string }> }) {
  const { id } = await params;                    // Next 14 had synchronous params
  const user = await getUser(id);                 // direct DB/API call in a Server Component
  if (!user) notFound();                          // imports from "next/navigation" -> nearest not-found.tsx
  return (
    <main>
      <h1>{user.name}</h1>
      <Suspense fallback={<p>Loading posts…</p>}>
        <UserPosts userId={id} />                 {/* async child streams in */}
      </Suspense>
    </main>
  );
}
```

## Server Components and `"use client"`

```tsx
// app/users/[id]/user-posts.tsx — a Server Component can be async and fetch directly
export async function UserPosts({ userId }: { userId: string }) {
  const posts = await db.post.findMany({ where: { userId } });  // never ships to the browser
  return <PostList posts={posts} />;
}

// app/users/[id]/follow-button.tsx — client boundary: hooks, events, browser APIs
"use client";
import { useActionState } from "react";
import { followUser } from "./actions";

export function FollowButton({ userId }: { userId: string }) {
  const [state, formAction, pending] = useActionState(followUser, { ok: false });
  return (
    <form action={formAction}>
      <input type="hidden" name="userId" value={userId} />
      <button disabled={pending}>{pending ? "Following…" : "Follow"}</button>
      {state.ok && <span>Following</span>}
    </form>
  );
}
```

## Data fetching, caching, and streaming

```tsx
// Server Components: fetch with Next's extended fetch. In Next 15 fetch is uncached by default.
async function getUsers() {
  const res = await fetch("https://api.example.com/users", {
    cache: "force-cache",              // opt in to Data Cache
    next: { revalidate: 60 },          // revalidate at most every 60s
  });
  if (!res.ok) throw new Error("Failed to load users");
  return res.json() as Promise<User[]>;
}

// Deduplicate the same request across components with React cache()
import { cache } from "react";
export const getUser = cache(async (id: string) => db.user.findUnique({ where: { id } }));

// Per-segment behavior: static by default when no dynamic APIs are used
export const dynamic = "force-dynamic";          // always render at request time
export const revalidate = 3600;                   // ISR: revalidate this page hourly

// Static params for dynamic routes (build-time prerender)
export async function generateStaticParams() {
  const users = await db.user.findMany({ select: { id: true } });
  return users.map((u) => ({ id: String(u.id) }));
}

// Client-side fetching still belongs in client components: SWR or TanStack Query
"use client";
import useSWR from "swr";
export function LiveCount() {
  const { data } = useSWR("/api/count", (u) => fetch(u).then((r) => r.json()), { refreshInterval: 5000 });
  return <span>{data?.count ?? "…"}</span>;
}
```

## Server Actions and mutations

```ts
// app/users/[id]/actions.ts — "use server" marks the module's exports as server functions
"use server";
import { revalidatePath } from "next/cache";
import { z } from "zod";
import { auth } from "@/auth";

const FollowSchema = z.object({ userId: z.string().min(1) });

export async function followUser(_prev: { ok: boolean; error?: string }, formData: FormData) {
  const session = await auth();
  if (!session?.user) return { ok: false, error: "Unauthorized" };

  const parsed = FollowSchema.safeParse({ userId: formData.get("userId") });
  if (!parsed.success) return { ok: false, error: "Invalid input" };

  await db.follow.upsert({
    where: { followerId_followingId: { followerId: session.user.id, followingId: parsed.data.userId } },
    create: { followerId: session.user.id, followingId: parsed.data.userId },
    update: {},
  });
  revalidatePath(`/users/${parsed.data.userId}`);  // refresh the cached page
  return { ok: true };
}
```

## Route handlers and middleware

```ts
// app/api/users/route.ts — REST endpoint via Web Request/Response handlers
import { NextRequest, NextResponse } from "next/server";
import { z } from "zod";

export async function GET(req: NextRequest) {
  const q = req.nextUrl.searchParams.get("q") ?? "";
  const users = await db.user.findMany({ where: { name: { contains: q } } });
  return NextResponse.json(users, { headers: { "Cache-Control": "no-store" } });
}

export async function POST(req: NextRequest) {
  const body = await req.json();                    // no framework validation: parse it yourself
  const parsed = z.object({ name: z.string().min(2) }).safeParse(body);
  if (!parsed.success) return NextResponse.json({ error: "Invalid body" }, { status: 400 });
  const user = await db.user.create({ data: parsed.data });
  return NextResponse.json(user, { status: 201 });
}
```

```ts
// middleware.ts (Next 15; proxy.ts in Next 16) — runs before matching requests on the Edge/Node runtime
import { NextResponse, type NextRequest } from "next/server";

export function middleware(req: NextRequest) {
  if (!req.cookies.get("session") && req.nextUrl.pathname.startsWith("/dashboard")) {
    return NextResponse.redirect(new URL("/login", req.url));
  }
  return NextResponse.next();                       // or NextResponse.rewrite(...)
}

export const config = { matcher: ["/dashboard/:path*"] };
```

## Validation and errors

```tsx
// app/users/[id]/error.tsx — error boundaries must be client components
"use client";
export default function Error({ error, reset }: { error: Error & { digest?: string }; reset: () => void }) {
  return (
    <div role="alert">
      <p>Could not load this user.</p>
      <button onClick={reset}>Try again</button>     {/* re-renders the segment */}
    </div>
  );
}
// Server-side: throw notFound() / redirect() from "next/navigation"; never catch them.
// Validation: Zod at every boundary (Server Actions, route handlers, searchParams); types do not validate.
```

## Persistence and auth shape

```ts
// lib/db.ts — single Prisma client; guard against dev hot-reload connection leaks
import { PrismaClient } from "@prisma/client";
const globalForPrisma = globalThis as unknown as { prisma?: PrismaClient };
export const db = globalForPrisma.prisma ?? new PrismaClient();
if (process.env.NODE_ENV !== "production") globalForPrisma.prisma = db;

// Auth.js / Clerk: session read in Server Components/Actions via auth(); protect in
// middleware/proxy for coarse redirects and again at data access for real enforcement.
```

## Testing

```ts
// Vitest + React Testing Library for client components and actions; Playwright for e2e/SSR flows.
import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { FollowButton } from "./follow-button";

it("calls the action through the form", async () => {
  render(<FollowButton userId="1" />);
  await userEvent.click(screen.getByRole("button", { name: /follow/i }));
  expect(screen.getByRole("button")).toBeDisabled();   // pending state from useActionState
});

// Server Actions are plain async functions: unit-test them with mocked db/auth modules.
// E2E (Playwright): next build && next start, then exercise streaming and revalidation in a real browser.
```

## Unique-syntax / API cheat sheet

| Feature | Syntax | Note |
|---|---|---|
| Server Component | `export default async function Page()` | default in App Router |
| Client boundary | `"use client"` at top of file | hooks/events/browser APIs |
| Server Action | `"use server"` + `async function action(formData)` | callable from forms and client code |
| Dynamic route params | `{ params }: { params: Promise<{ id: string }> }` then `await params` | Next 15 async request APIs |
| Search params | `props.searchParams` (Promise) | also `await searchParams` |
| Layout | `app/**/layout.tsx` with `children` | nested, preserves state |
| Loading UI | `loading.tsx` / `<Suspense>` around async child | streaming SSR |
| Error boundary | `error.tsx` (`"use client"`) with `reset()` | catches segment render errors |
| Route handler | `export async function GET(req: NextRequest)` in `route.ts` | Web Request/Response |
| Cache opt-in | `fetch(url, { cache: "force-cache", next: { revalidate: 60 } })` | uncached by default in 15 |
| Invalidate | `revalidatePath()` / `revalidateTag()` | from Server Actions/handlers |
| Redirect/404 | `redirect()` / `notFound()` | throw from Server Components |
| Middleware | `middleware(req: NextRequest)` + `export const config = { matcher }` | `proxy.ts` in Next 16 |

## Deliberately missing

- No ORM, auth provider, or queue built in — Prisma/Drizzle, Auth.js/Clerk, and a separate worker are expected.
- No runtime input validation from TypeScript types: route handlers and Server Actions parse with Zod/valibot manually.
- No `getServerSideProps`/`getStaticProps`/`pages/` requirement for new code — those are the legacy Pages Router (`pages/` still supported for incremental migration).
- No full Node API in Edge runtime (and middleware/proxy is not the place for database calls); choose `runtime = "nodejs"` where needed.
- No synchronous `params`, `cookies()`, `headers()`, or `draftMode()` in Next 15 — all request APIs are async.

## Pitfalls worth internalizing

- **`"use client"` is viral at the boundary, not the subtree's sibling** — importing a Server Component into a client file turns it into a client component; pass server-rendered `children` instead of importing across the boundary.
- **Secret leakage via props.** Server Components can pass serializable data to client components; never pass API keys, sessions, or whole DB rows you don't need.
- **`params`/`searchParams`/`cookies()` are async in 15** — `params.id` without `await` silently gives `undefined` or a build/type error in migrated code.
- **Caching changed in 15.** `fetch` is no longer cached by default; `cookies()`/`headers()` make a route dynamic; route handlers are uncached by default. "Why is my page not static / stale?" is usually a cache/`dynamic` setting, not a bug.
- **Don't wrap `redirect()`/`notFound()` in try/catch** — they work by throwing a control-flow error, and catching them turns a redirect into a 500.
- **Route handlers are not Server Actions.** Use `route.ts` for external/webhook/public REST, Server Actions for the app's own mutations; both need their own auth checks — middleware is not authorization.
- **Dev vs prod caching differs** — `revalidate`/Data Cache behavior and `generateStaticParams` are most visible in `next build && next start`; test production builds.
- **Server Actions accept only serializable args/FormData** — closures, class instances, and functions cannot cross the RPC boundary.
- **Next 16 renames middleware to proxy** — on upgrade, move `middleware.ts` → `proxy.ts` and expect Turbopack build defaults to change.
