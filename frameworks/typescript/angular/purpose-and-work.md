---
title: Angular Purpose and Work
type: framework
status: draft
confidence: medium
sources:
  - https://angular.dev/guide/architecture
  - https://angular.dev/guide/signals
  - https://angular.dev/guide/zoneless
tags: [frameworks, typescript, angular, purpose, architecture]
created: 2026-12-23
updated: 2026-12-23
---

# Angular — purpose and work

## What it is / purpose

Angular is a complete client-side application framework, not a view library: components, templates, routing, forms, HTTP, dependency injection, internationalization, SSR, and a CLI all come from one team. It targets large, long-lived single-page applications built by teams — dashboards, admin consoles, enterprise portals, internal tools — where consistency, testability, and a single supported way to do things matter more than minimal bundle size.

Its defining bet is **TypeScript everywhere**: components are decorated TS classes (or, lately, signal-driven classes), templates are type-checked against them, DI is type-token based, and forms are typed. Combined with Angular's opinionated CLI, this makes the codebase uniform across a large team and catches template/component mismatches at build time, which is exactly where React/Vue projects without extra tooling tend to drift.

Since v17–20 the framework has absorbed much of the churn of earlier years: standalone components replaced NgModules for new code, signals replaced a lot of RxJS plumbing and enable zoneless change detection, and built-in control flow (`@if`/`@for`/`@defer`) removed most structural-directive boilerplate.

Angular's primary and required language is TypeScript. Historically AngularJS (1.x) was plain JavaScript, and some very old projects or pre-v2 tutorials still show that; the v2 rewrite chose TypeScript deliberately (for tooling, type-checked templates, and DI token typing), and the CLI has generated TypeScript since 2016. There is no maintained JavaScript-only path for modern Angular — decorators, DI metadata, and template type-checking assume the TS compiler.

## How it works

```
bootstrapApplication(AppComponent, { providers })
  → DI injector built from providedIn:"root" providers + route providers
  → Router matches URL → activates standalone components (lazy loadComponent/loadChildren)
  → Component render: template + signals → change detection (zone.js or zoneless scheduler)
  → DOM updates
  → User event / signal write / Observable emission → schedules change detection
```

1. **Components + templates.** A component is a TS class decorated with `@Component`, with an inline or external template and styles. Inputs (`input()`), outputs (`output()`), and signal state define its contract. The Angular compiler (Ivy) compiles templates to JS ahead of time; there is no runtime template compiler in production builds.
2. **Signal graph.** `signal()` holds state, `computed()` derives values lazily, `effect()` runs side effects, and `resource()` wraps async loading. Components re-render when signals they read change. In zoneless mode the scheduler is driven by signal notifications and template events; classic mode relies on zone.js patching async APIs to know when to check.
3. **Dependency injection.** A hierarchical injector: `providedIn: "root"` gives app-wide singletons, route `providers` give scoped instances, and component `providers` create per-instance services. `inject()` reads from the active injection context. `InjectionToken<T>` covers non-class values (config, functions).
4. **Router.** `provideRouter(routes)` with path matching, lazy `loadComponent`/`loadChildren`, functional guards (`CanActivateFn`), resolvers, `withComponentInputBinding()` to bind route params to signal/`@Input` inputs, and router events for loading states.
5. **HTTP and forms.** `HttpClient` returns Observables with interceptors (`HttpInterceptorFn`); typed reactive forms model values, validation, and status in one object. `resource()`/`rxResource()` bridge async fetch into the signal world.
6. **Rendering modes.** CSR by default; `@angular/ssr` (now in the CLI, replacing the separate Angular Universal setup) adds server-side rendering, hydration, and prerendering routes.

## Key concepts

| Concept | Role |
|---|---|
| Standalone component | Self-contained UI unit; `imports` lists what its template uses |
| Signal / computed / effect | Reactive state and derived values; basis of zoneless change detection |
| `input()` / `output()` / `model()` | Signal-based component I/O (replace `@Input`/`@Output`) |
| `inject()` / `InjectionToken` | Dependency lookup in an injection context; typed config tokens |
| `providedIn: "root"` | App-wide tree-shakable provider |
| Functional guard/interceptor | `CanActivateFn`, `HttpInterceptorFn` — plain functions using `inject()` |
| `resource()` | Signal-based async loader with loading/error/value/reload |
| Typed reactive forms | `FormGroup`/`FormControl` with compile-time checked shape |
| `@if` / `@for` / `@defer` | Built-in control flow and lazy-defer blocks in templates |
| CLI schematic | `ng generate component/service/guard`, `ng new --ssr` |

## Typical stack & ecosystem

- **Build/dev:** Angular CLI (`ng serve` on Vite + esbuild since v17), `ng build`, `ng test`; Nx or Turborepo for monorepos.
- **UI:** Angular Material (M3), PrimeNG, NG Bootstrap, Taiga UI; Tailwind works with a PostCSS setup.
- **State:** signals + services for most apps; NgRx (Store/Signals) or TanStack Query/`resource()` for complex or server-state heavy apps.
- **Backend:** any HTTP API; SSR with `@angular/ssr` and Express or a serverless adapter; Firebase/Supabase integrations are common.
- **Testing:** Jasmine/Karma or Vitest (v20 schematics), TestBed + `HttpTestingController`, Playwright/Cypress for e2e; Angular CLI e2e schematic supports Playwright.
- **Tooling:** Angular Language Service + `ng build` for template type-checking; `ng update` migrations between majors; ESLint via `angular-eslint`.

## Deployment / runtime model

Angular compiles to static HTML/JS/CSS served by any static host or CDN (CSR), or to a Node/edge server with `@angular/ssr` for per-request rendering and hydration. Builds produce hashed bundles with an `index.csr.html`/`index.html`; the CLI budgets bundle size and fails or warns past thresholds. Because Angular apps are fully static after build, deployment is simpler than Next.js/SvelteKit: no server needed unless you opt into SSR or API routes (Angular has no built-in API route layer; you provide the server).

## How it compares to siblings

Against React and Vue, Angular is the largest and most prescribed: more built in (router, forms, HTTP, DI, SSR, CLI), more TypeScript-centric, and less reliant on community choices. React gives you a view library and a huge ecosystem; Vue sits between the two in template familiarity and incremental adoption; Svelte compiles away the runtime for smaller bundles. Angular's trade is bundle size and learning curve for uniformity — it is the safest default when a large enterprise team needs one documented way to build the front end, and the least appealing when you want fine-grained control over your stack or the smallest possible JavaScript payload.

## Second language: JavaScript

Modern Angular requires TypeScript. AngularJS (1.x, 2010–2022) was JavaScript and is end-of-life; the v2 rewrite (2016) adopted TypeScript for decorator metadata, type-checked templates, and typed DI tokens, and the CLI has scaffolded TS ever since. JavaScript is not a supported authoring language for current Angular: decorators and DI rely on TS compilation, and template type-checking (`strictTemplates`) is a core selling point. If you need JavaScript, choose React/Vue/SvelteKit under `frameworks/javascript/`.

## Dependencies and machine requirements

- **Runtime / toolchain:** Node.js 20.19+ or 22.12+ for Angular 20 (each Angular major pins a Node range per its support policy); npm (default), pnpm, yarn, or bun. No Node.js at runtime for a CSR build. TypeScript in the range Angular pins (Angular 20: ~5.8).
- **Required packages:** `@angular/core`, `@angular/common`, `@angular/platform-browser`, `@angular/router` (routing is first-party, no separate router package), `rxjs`, `tslib`. Dev: `@angular/cli` + `@angular/build` (Vite/esbuild builder), `typescript`, and `zone.js`