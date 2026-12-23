# TypeScript — frameworks

TypeScript is the default language for new JavaScript codebases, so these frameworks are TS-first (or TS-mandatory). JavaScript is also supported by most of them, but this folder holds the ones whose documentation and ecosystem center on TypeScript.

## What each framework is mostly for

| Framework | Mostly for | Notes |
|---|---|---|
| NestJS | Enterprise/structured Node backends, microservices, GraphQL/REST | Angular-inspired modules, DI, decorators; runs on Express or Fastify |
| Angular | Large, long-lived single-page enterprise front ends | Standalone components + signals (v20), TS mandatory, built-in router/forms/HTTP |
| Next.js | Full-stack React apps with SSR/SSG/ISR/RSC | App Router, Server Components/Actions, route handlers; front end + BFF |
| Hono | Edge/serverless APIs and small web services | Tiny, standards-based `Request`/`Response`, multi-runtime (Node, Bun, Deno, Workers) |
| tRPC | End-to-end type-safe APIs between a TS server and TS client | No codegen/schemas; procedures + TanStack Query integration |
| AdonisJS | Full-stack MVC/Laravel-style Node apps | Built-in auth, ORM (Lucid), validation (VineJS), migrations, CLI |

## Popularity and employability

**Ranked (most → least):**

1. **Next.js** — the most used framework in this folder by raw adoption and job postings (React full-stack default).
2. **Angular** — huge enterprise installed base; consistently high job volume, especially in large organizations.
3. **NestJS** — the most in-demand structured Node/TS backend framework; common in backend job ads.
4. **tRPC** — widely used in modern TS monorepos; appears as a plus skill rather than a standalone job title.
5. **Hono** — fast-growing for edge/serverless, but still early in job listings.
6. **AdonisJS** — smaller community; niche full-stack Node roles.

## Learning curve (hardest → easiest)

1. **Angular** — largest platform surface: modules/standalone components, DI, RxJS, signals, forms, router, build tooling; steep for beginners.
2. **NestJS** — decorators, DI, modules, providers, interceptors/guards, RxJS; requires solid TS and architecture understanding.
3. **Next.js** — React plus the server/client boundary rules, caching, App Router conventions, and deployment model; easy to misuse.
4. **AdonisJS** — Laravel-style full-stack conventions; many concepts (ORM, auth, validation, ace CLI) but well guided.
5. **tRPC** — small API, but requires strong TS generics/type-inference understanding to debug types.
6. **Hono** — tiny, fetch-based API; quick to learn if you know the Web Platform.

## Best overall

No single winner — split by layer:

- **Best full-stack/web product: Next.js.** Reasons chosen most: it is the default React production framework, solves SSR/SEO/routing/API routes in one tool, has the largest ecosystem and hosting support (Vercel and every cloud), and dominates TS job ads.
- **Best backend-only: NestJS.** Reasons: structured, testable architecture with DI and modules that scales to large teams; most recognized "enterprise Node" skill in job listings; supports GraphQL/microservices and either Express or Fastify under the hood.

**Angular** remains the best choice for large enterprise SPAs with long maintenance horizons; **Hono** for edge/serverless and small APIs; **tRPC** when client and server are both TS in one repo; **AdonisJS** for Laravel-style batteries-included Node apps.
