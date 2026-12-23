# JavaScript — frameworks

JavaScript's frameworks dominate both browser front ends and Node.js back ends. In practice nearly all of these are now written with TypeScript too, but their ecosystems started and remained JS-first; the notes here cover JS usage with TypeScript noted as the second language.

## What each framework is mostly for

| Framework | Mostly for | Notes |
|---|---|---|
| React | Browser UIs, SPAs, and (via Next.js/React Router) full-stack apps | Component model + hooks; the most used frontend library |
| Express | Node.js HTTP APIs and web servers | Minimal, unopinionated, middleware-based; the classic Node backend |
| Fastify | High-performance Node APIs and microservices | Schema-based validation/serialization, plugins/encapsulation, built-in types |
| Koa | Lightweight APIs/middleware pipelines | Async `ctx` + onions middleware; by the Express team, less popular now |
| Vue | Progressive browser UIs and SPAs | Template + reactivity; gentler learning curve than Angular |
| SvelteKit | Full-stack Svelte apps with SSR/SSG and file-based routing | Compiler-driven reactivity (Svelte 5 runes), adapters for any host |

## Popularity and employability

**Ranked (most → least):**

1. **React** — the dominant frontend library in job listings and npm downloads; by far the most employable JS skill.
2. **Express** — the most common Node backend framework in legacy and new projects; still the default Node interview topic.
3. **Vue** — strong global usage (especially Asia/Europe) and good job volume, second to React among JS frontends.
4. **SvelteKit** — smaller but growing; strong developer sentiment, fewer job ads.
5. **Fastify** — growing in modern Node backends; common in new microservices, less universal than Express.
6. **Koa** — legacy/niche; often only a keyword, replaced by Express or Fastify in new code.

## Learning curve (hardest → easiest)

1. **React** — hooks rules, effects/re-renders, state management, and the wider ecosystem (routing, data fetching, RSC) take real time to master.
2. **SvelteKit** — Svelte itself is easy, but SSR/SSG, `load` functions, adapters, and server/client boundaries add full-stack complexity.
3. **Fastify** — plugins, encapsulation, hooks, schema validation, and DI-like patterns have a learning curve beyond basic routing.
4. **Express** — easy to start; "mastery" means knowing middleware ordering, error handling, and when to add structure yourself.
5. **Koa** — small API, but the async onion middleware and manually assembling everything is non-obvious to newcomers.
6. **Vue** — templates + Composition API are approachable; the gentle onboarding of the group.

## Best overall

- **Best frontend overall: React.** Reasons it is chosen most: the largest ecosystem and component market, every hosting/framework integration targets it first (Next.js, React Router, Remix), enormous hiring pool, and React 19's Server Components/Actions keep it the default for new full-stack JS.
- **Best backend overall: Express.** Reasons: unmatched ubiquity, huge middleware/example base, every Node developer knows it, and it remains the baseline for job interviews; for new performance-sensitive APIs **Fastify** is the stronger technical choice (schema validation, speed, first-class TS types).

**Vue** is the best alternative for teams wanting simpler frontend ergonomics; **SvelteKit** for new full-stack apps prioritizing bundle size and developer experience; **Koa** is legacy-only for new work.
