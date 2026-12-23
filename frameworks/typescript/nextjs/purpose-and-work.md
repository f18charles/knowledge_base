---
title: Next.js Purpose and Work
type: framework
status: draft
confidence: medium
sources:
  - https://nextjs.org/docs/app
  - https://nextjs.org/docs/app/building-your-application/rendering
  - https://nextjs.org/docs/app/building-your-application/caching
tags: [frameworks, typescript, nextjs, purpose, architecture]
created: 2026-12-23
updated: 2026-12-23
---

# Next.js — purpose and work

## What it is / purpose

Next.js turns React from a client-side view library into a full-stack web framework. A plain React SPA ships an empty HTML shell and renders everything in the browser — bad for SEO, first paint, and data fetching (waterfalls of `useEffect` calls). Next.js renders React **on the server** per request or at build time, streams HTML progressively, hydrates on the client, and lets components fetch data directly on the server without a hand-written API for every page. It also adds the pieces React leaves out: file-based routing, layouts, image/font optimization, bundling, caching, and a server runtime for mutations (Server Actions).

The target audience is teams building content-plus-app web products: marketing pages and dashboards in one codebase, e-commerce, SaaS front ends, anything where SEO, fast first load, and React's component model all matter. It is the default React framework and Vercel's flagship; the trade is adopting a specific server/render/cache model (and its conventions) rather than plain React + a router.

Next.js supports both TypeScript and JavaScript: `create-next-app` defaults to TypeScript, the App Router's generated route types (`next-env.d.ts`, typed `PageProps`/`LayoutProps`) and `params: Promise<...>` ergonomics assume it, while `.jsx`/`.js` pages and route handlers work equally well. This note lives under TypeScript because TS is the blessed path; JavaScript projects lose typed params, route handler generics, and build-time checks on `searchParams` shapes.

## How it works

```
Request → middleware/proxy (optional) → route match
  → Server Component tree rendered on server (RSC payload = serialized React tree)
    ├─ static: cached at build / revalidated (ISR, Data Cache tags)
    └─ dynamic: per-request (cookies, headers, no-store fetch, dynamic segment)
  → streaming HTML via Suspense boundaries → browser paints early
  → RSC payload + client chunks hydrate "use client" components
  → User interaction → Server Action POST (RPC) → db mutate → revalidatePath → stream new RSC payload
```

1. **Routing.** Folders under `app/` map to URL segments. Special files give behavior: `page.tsx` is the leaf UI, `layout.tsx` wraps children and preserves state across navigation, `loading.tsx` is the Suspense fallback, `error.tsx` the error boundary, `not-found.tsx` the 404. Route groups `(name)` organize without adding a URL segment; `[param]`, `[...slug]`, `(.)` parallel/intercepting routes cover dynamic and modal patterns.
2. **Server vs Client Components.** Everything is a React Server Component (RSC) by default — it runs only on the server, can be `async`, can talk to the database, and contributes zero JS to the client bundle. `"use client"` marks the module boundary where the client bundle begins (hooks, state, events, browser APIs). Server Components can render Client Components and pass serializable props; Client Components cannot import Server Components, only receive them as `children`.
3. **Rendering strategies.** Static Rendering (prerender at build, default), Dynamic Rendering (per request, triggered by `cookies()`/`headers()`/`searchParams`/`no-store`/`force-dynamic`), and Streaming (Suspense splits the page into a fast static shell plus async holes). ISR revalidates static output on an interval (`export const revalidate`) or on demand (`revalidatePath`/`revalidateTag`).
4. **Caching.** Next 15 default is uncached `fetch`; opt into the Data Cache with `cache: "force-cache"` / `next: { revalidate }`, wrap functions with `unstable_cache` or (Next 16) `"use cache"`. The Router Cache keeps recent RSC payloads client-side; Server Actions/mutations invalidate via `revalidatePath`/`revalidateTag`.
5. **Server mutations.** Server Actions (`"use server"`) compile to RPC endpoints invoked by `<form action={...}>` or client code; they run on the server, can read cookies/auth, and trigger revalidation. Route Handlers (`route.ts`) are plain Web `Request`/`Response` endpoints for webhooks, public APIs, and non-React consumers.
6. **Middleware/proxy.** `middleware.ts` (15) / `proxy.ts` (16) runs before routing on every matched request: redirects, rewrites, headers, coarse auth cookie checks. It runs on the Edge runtime by default and should not do database calls.

## Key concepts

| Concept | Role |
|---|---|
| App Router | File-system routes under `app/` with nested layouts |
| Server Component | Default component; `async`, server-only data access, no client JS |
| Client Component | `"use client"` file; hooks/state/events; hydrated in browser |
| Streaming + Suspense | Send HTML early, fill slow holes as their promises resolve |
| Server Action | `"use server"` function for mutations, called from forms/buttons |
| Route Handler | `route.ts` exporting `GET`/`POST`/… with `NextRequest`/`NextResponse` |
| Data Cache / Router Cache | Persistent fetch cache + client-side RSC payload cache |
| `revalidatePath` / `revalidateTag` | On-demand cache invalidation after a mutation |
| Static vs Dynamic rendering | Build-time prerender vs per-request; controlled by APIs and segment config |
| `middleware.ts` / `proxy.ts` | Pre-routing request interception (redirects, rewrites, coarse auth) |

## Typical stack & ecosystem

- **UI:** React 19, Tailwind CSS, shadcn/ui, Radix, MUI/Ant Design; `next/image`, `next/font`, `next/link`.
- **Data:** Prisma, Drizzle, Kysely, or direct SQL in Server Components/Actions; TanStack Query/SWR for client-side data.
- **Auth:** Auth.js (NextAuth), Clerk, Better Auth, Auth0; session read via `auth()` in Server Components and enforced again in data access.
- **Validation:** Zod/valibot at every Server Action and route handler boundary.
- **API layer:** Server Actions for app mutations, Route Handlers for webhooks/public REST; tRPC or OpenAPI if you need a typed API contract.
- **Testing:** Vitest/Jest + React Testing Library for components and actions; Playwright for e2e (run against `next build && next start`), MSW for mocking.
- **Deploy:** Vercel (zero-config, ISR/edge functions), or self-hosted Node (`next start`) / Docker; static export (`output: "export"`) for purely static sites; Cloudflare/Netlify/AWS adapters via OpenNext.

## Deployment / runtime model

`next build` produces a server bundle plus static assets; `next start` serves SSR/ISR/route handlers from Node, while Vercel maps routes to serverless/edge functions and the CDN. Static pages and ISR output are cached at the CDN/edge. Because Server Components can query the database directly, the deployment needs a Node runtime near the database (or a data-access layer over HTTP); Edge runtime supports Web APIs only (no `fs`, no native DB drivers). Self-hosting requires handling image optimization, cache headers, and ISR writes (shared cache for multi-instance setups). Cold starts and per-request render cost matter for heavily dynamic pages — static generation or ISR is the escape hatch.

## How it compares to siblings

Next.js is the most complete React answer to "full-stack web framework": compare it to SvelteKit (same file-based routing + server load functions + adapters, but Svelte 5 runes and a smaller runtime), Nuxt (Vue's equivalent with `useFetch`/Nitro), and Remix/React Router 7 (loader/action data flow, web-standard forms, less caching magic). Against a plain Vite + React SPA it adds SEO, SSR/streaming, and a server runtime at the cost of framework-specific caching and RSC rules. Against an API-first stack (Express/Fastify/Hono + separate React), Next collapses the boundary: Server Actions replace many endpoints, but lock-in to Vercel's model and the RSC/`"use client"` split are the price.

## Second language: JavaScript

JavaScript works in Next.js: `.jsx`/`.js` files for pages, layouts, route handlers, and config (`next.config.mjs`), and `next dev`/`next build` do not require TypeScript. The catch is that the App Router's best tooling assumes TS: generated `.next/types` for `PageProps`/`LayoutProps`, `params: Promise<{...}>` annotations, typed `NextRequest`, and compile-time checking that a route's params/searchParams match usage. In JavaScript those contracts are unchecked, and Zod/`propTypes`-free handler code drifts easily. Teams choosing JS give up those checks, not functionality; TypeScript is the default scaffolded path for a reason.

## Dependencies and machine requirements

- **Runtime / toolchain:** Node.js 18.18+ for Next.js 15 (Next.js 16 raises the floor to Node 20.9+); Linux, macOS, or Windows for the toolchain. npm, pnpm, yarn, or bun (works, but not the default documented path). TypeScript 5.x when using TS; JavaScript projects skip it.
- **Required packages:** `next`, `react`, `react-dom` (React 19 for Next 15); in TS projects `typescript`, `@types/react`, `@types/react-dom`, `@types/node`. Next bundles its compiler (Turbopack/SWC shipped as platform-specific prebuilt binaries). There is no required web-server package: `next start` is the server.
- **Typical additions:** `zod`, an ORM/client (Prisma, Drizzle), auth (Auth.js, Clerk, Better Auth), `tailwindcss`, `sharp` (optional — only for image optimization under self-hosting; Vercel provides it).
- **External services:** none required by the framework itself; a database/API is implied by your pages or route handlers, and a shared cache (Redis) only if you self-host ISR across multiple instances.
- **Browsers:** evergreen Chrome/Edge/Firefox/Safari; the client bundle targets modern browsers (ES2017+ via SWC/polyfills); no IE11.
- **OS / architecture:** Windows, macOS, Linux, Docker; x64 and ARM64 (Apple Silicon, AWS Graviton). SWC/Turbopack binaries are prebuilt — no Rust toolchain needed for normal installs.
- **Dev machine (practical):** 8 GB RAM minimum, 16 GB recommended for medium apps — `next dev` with Turbopack commonly uses 1–2 GB RSS, and `.next/` adds 0.5–2 GB of disk; 2+ CPU cores.
- **Build / production:** `next build` is the memory peak — budget 2 GB for small sites and 4–8 GB for large App Router apps on CI. Production: ~150–400 MB per Node server (plus rendering headroom), or serverless/edge functions with ~100–500 ms cold starts; static assets on a CDN.

## Related notes

- `frameworks/typescript/nextjs/syntax.md` — App Router, Server Components, Actions, caching, tests.
- `frameworks/typescript/nextjs/strengths-and-weaknesses.md` — verdict and trade-offs.
- `frameworks/javascript/sveltekit/` — the closest Svelte-native analogue (load functions + adapters).
- `frameworks/javascript/vue/` — Nuxt is Vue's version of this model.
- `frameworks/javascript/react/` — the view library Next builds on; RSC and hooks semantics come from there.
- `languages/typescript/syntax.md` — types at boundaries, `Promise`-based APIs.
