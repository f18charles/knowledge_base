---
title: Vue Purpose and Work
type: framework
status: draft
confidence: medium
sources:
  - https://vuejs.org/guide/extras/rendering-mechanism.html
  - https://vuejs.org/guide/scaling-up/ssr.html
  - https://vuejs.org/guide/introduction.html
tags: [frameworks, javascript, vue, purpose, architecture]
created: 2026-12-23
updated: 2026-12-23
---

# Vue purpose and work

## What it is / purpose

Vue is a MIT-licensed, progressive JavaScript framework for building user interfaces, created by Evan You in 2014. "Progressive" is literal: Vue can be dropped into an existing server-rendered page as a script tag, used as the view layer of a single-page app built with Vite, or run as a full-stack SSR/SSG app through Nuxt. Core Vue owns the component model, the template compiler and the reactivity system; routing (Vue Router), app state (Pinia), SSR tooling (Nuxt, Vite SSR) and UI libraries are companions. Its design goal is to make state-driven UI the default without forcing a class/DI/RxJS architecture or an all-JavaScript JSX style on the team.

## How it works

**Compilation.** A `.vue` SFC is split by `@vitejs/plugin-vue` into three parts. `<template>` is parsed to an AST and compiled to a render function with static analysis: static subtrees are hoisted out of render, dynamic bindings carry `patchFlag` hints, and `v-if`/`v-for` create "blocks" so the runtime patches only dynamic nodes. `<script setup>` is compiled inline into the component's `setup()` function — `defineProps`/`defineEmits`/`defineModel` are macros erased at compile time. Scoped `<style>` gets a per-component attribute (`data-v-xxxx`) and matching selectors.

**Reactivity.** Vue 3 wraps objects in ES6 `Proxy` (and arrays/`Map`/`Set` collections through collection handlers); `ref()` uses a getter/setter pair around `.value`. Reading a reactive property inside a running effect records a dependency (`target → key → effect` in a `WeakMap`), and writing it triggers those effects. Component renders, `watch()` and `watchEffect()` are effects. Triggered jobs are queued and flushed in a microtask, so several synchronous mutations produce one re-render. `computed()` is lazy and cached until a dependency changes; nested objects become reactive lazily on access.

**Rendering.** `createApp(Root).mount("#app")` creates the app, runs root setup, renders the component tree to a virtual DOM (plain JS objects), and patches the real DOM against the previous tree on each re-render. Built-in components branch the runtime: `<Teleport>` renders into another DOM target, `<KeepAlive>` caches component instances, `<Transition>`/`<TransitionGroup>` coordinate CSS/JS enter-leave hooks, `<Suspense>` (experimental) renders a fallback while async children resolve.

**SSR / hydration.** On the server, `createSSRApp()` + `renderToString()` from `vue/server-renderer` produce HTML (and `renderToWebStream()` for streaming with Suspense). On the client the same app is created with `createSSRApp()` and `mount()` detects existing markup and hydrates it — attaching listeners and reactivity — instead of recreating DOM. Core Vue has no data serialization, routing or server runtime for this; Nuxt (Nitro) or a hand-written Vite SSR entry supplies them.

**SPA request lifecycle.** Server returns `index.html` with a script tag → the bundle boots and mounts `App` → Vue Router resolves the URL, runs guards, loads the lazy route chunk, renders the matched components → state changes schedule render effects → DOM patches. HMR replaces modules in dev without a page reload.

**Core building blocks**
- **Components/SFCs** — template + logic + scoped style; props down, events up, slots for composition.
- **Reactivity** — `ref`, `reactive`, `computed`, `watch`, `watchEffect`, `effectScope`.
- **Composables** — `useX()` functions holding reactive state and lifecycle hooks; the replacement for mixins and render props.
- **Directives and built-ins** — `v-*`, `Transition`, `Teleport`, `KeepAlive`, `Suspense`.
- **Plugins and injection** — `app.use()`, `app.provide()`/`inject()`.
- **Tooling** — Vite, `@vue/compiler-sfc`, Vue DevTools, `vue-tsc`.

## Key concepts

| Concept | Meaning |
|---|---|
| Single-File Component | `.vue` file with `<template>`, `<script setup>`, `<style scoped>`; compiled per component |
| `<script setup>` | Compile-time syntax for the Composition API; top-level bindings are exposed to the template |
| `ref` vs `reactive` | `ref` wraps any value in a `.value` box (templates unwrap it); `reactive` proxies an object |
| `computed` | Lazy, cached derived value tracked through reactivity |
| `watch` / `watchEffect` | Side effects on explicit sources (lazy) or auto-tracked synchronous reads (eager) |
| Composables | `use*()` functions returning reactive state and methods; logic reuse unit |
| `provide` / `inject` | Ancestor-to-descendant dependency injection, usually with one app-level instance |
| SFC compilation | Template → render function with hoisted static parts and `patchFlag` hints |
| Virtual DOM + Proxy reactivity | Render effects re-run on tracked writes; patching is batched per microtask |
| Hydration | Client `createSSRApp().mount()` adopts server-rendered HTML instead of replacing it |
| Vue Router | Official client-side router; guards, lazy routes, nested layouts, `props: true` |
| Pinia | Official state store: `defineStore`, setup or options stores, DevTools, TS inference |
| Nuxt | Meta-framework: file-based routing, auto-imports, `useFetch`, SSR/SSG/hybrid rendering on Nitro |

## Typical stack & ecosystem

- **Scaffolding/build**: `create-vue` → Vite + `@vitejs/plugin-vue`; optional Vue Router, Pinia, Vitest, Playwright, ESLint (`eslint-plugin-vue`) + Prettier.
- **Type checking/editor**: `vue-tsc` in CI; the "Vue - Official" VS Code extension (formerly Volar) for template/script type support; Vue DevTools.
- **Official companions**: Vue Router 4, Pinia (Vuex is legacy), Nuxt 3/4, `vue/server-renderer`, `@vueuse/core` (community but near-standard utility composables).
- **UI and styling**: Vuetify, PrimeVue, Element Plus, Naive UI, Quasar, Tailwind CSS, CSS modules/`<style scoped>`.
- **Meta-frameworks and hosts**: Nuxt (Vite + Nitro, modules, hybrid rendering, deploy presets for Node, Vercel, Netlify, Cloudflare, etc.); Astro with the Vue integration for islands; VitePress for docs sites.
- **Data/forms**: Nuxt `useFetch`/`useAsyncData`/`$fetch`; TanStack Query (Vue adapter); VeeValidate, Zod, `vue-i18n`.
- **Testing**: Vitest + `@vue/test-utils` (jsdom or happy-dom), `@pinia/testing` (`createTestingPinia`), Playwright or Cypress for e2e.

## Deployment/runtime model

**SPA (default for core Vue + Vite).** `vite build` emits static HTML/JS/CSS into `dist/`. Upload to any static host or CDN; configure history-mode fallback to `index.html`. The browser does the rendering: the first paint waits for JS and data is fetched client-side.

**SSR.** Core provides only rendering primitives (`createSSRApp`, `renderToString`/`renderToWebStream`); a working SSR app needs a bundler pipeline (Vite SSR with `ssrLoadModule`/client+server manifests) or, in practice, Nuxt. Nuxt compiles to a Nitro server output that runs as a Node server, a serverless function, or an edge worker depending on the preset, and supports hybrid rendering through route rules (prerender, ISR/SWR, cache headers). Streaming SSR uses `renderToWebStream` + `<Suspense>`, still experimental at the core level.

**SSG/SSR/SPA choices.** Nuxt: `ssr: true` (universal SSR), `ssr: false` (SPA), `nuxt generate` (static prerender), plus per-route rules. Without Nuxt: `vite-ssg` or Astro for static generation, or plain SPA.

**Runtime requirements.** Client: any modern browser with ES2015+ and `Proxy` (Vue 3 does not support IE11). Server (only for SSR): Node 18/20+ or an edge/serverless runtime for Nuxt/Nitro. No vendor-specific adapter interface exists in core Vue; the deployment contract belongs to Nuxt/Nitro or your own server.

## How it compares to siblings

Against **React**, Vue offers a template-first SFC model with built-in reactivity, scoped styles and official companion libraries, whereas React is JSX/JavaScript-centric with a much larger ecosystem and requires choosing a router, state and meta-framework separately (Next.js, React Router). Against **Angular**, Vue is lighter and less prescriptive: no mandatory DI container, RxJS or decorator-based modules, at the cost of Angular's enforced architecture and batteries-included enterprise tooling. Against **Svelte**, Vue keeps a virtual DOM plus runtime Proxy reactivity and is more mature in enterprise adoption and ecosystem size, while Svelte compiles components to direct DOM code and now uses rune-based signals with only its own official meta-framework (SvelteKit); Vue's equivalent full-stack story is the separately governed Nuxt.

## Second language: TypeScript

Vue 3 is written in TypeScript and ships first-class types. Type teams add `<script setup lang="ts">`, type-only macros `const props = defineProps<Props>()` and `defineEmits<{ change: [value: number] }>()`, typed `ref<T>()`, typed Pinia stores (`defineStore` with setup syntax infers state/getters/actions), and augment `RouteMeta`/`ComponentCustomProperties` via module augmentation. `vue-tsc` type-checks both script and template (replacing `tsc` in the build/CI check), and "Vue - Official" (formerly Volar) provides template intellisense. `create-vue` offers TS by default when selected. Template type-checking is weaker than pure TS code: slot props, generic components, dynamic `<component :is>` and third-party untyped globals can degrade to `any`, so boundary validation (Zod etc.) still matters at runtime.

## Dependencies and machine requirements

- **Runtime / toolchain:** none in the browser — Vue compiles to plain JS. Build tooling needs Node.js 18+ (Vite 5/6) or 20.19+/22.12+ (Vite 7); npm, pnpm, yarn, or bun. TypeScript 5.x is optional (`vue-tsc`, `@vue/tsconfig`, `<script setup lang="ts">`).
- **Required packages:** `vue` (3.5.x) only — the core includes the reactivity system, template compiler, and runtime. Routing is separate: `vue-router` 4; shared state beyond composables needs `pinia` (utilities: `@vueuse/core`).
- **Typical additions:** `vue-router`, `pinia`, `@vitejs/plugin-vue` and `vite` (devDependencies); Nuxt on top for SSR/file routing; UI kits (Vuetify, PrimeVue, Element Plus, shadcn-vue); `@vue/test-utils` + Vitest + Playwright; ESLint + Prettier.
- **External services:** none required by Vue itself; a browser app talks to an HTTP API, and Nuxt adds its own Node server requirement.
- **Browsers:** evergreen Chrome, Edge, Firefox, Safari and mobile browsers. Vue 3 requires **ES2015+ and `Proxy`** (IE11 is not supported — Vue 2.7 was the last IE-compatible line); legacy targets need `@vitejs/plugin-legacy`.
- **OS / architecture:** Windows, macOS, Linux for development; any OS with a modern browser at runtime. Vite/esbuild/Rollup binaries are prebuilt for x64/ARM64; no compiler needed.
- **Dev machine (practical):** 8 GB RAM minimum, 16 GB recommended with browser, IDE, and `vite dev` (typically 200–500 MB RSS); 2 CPU cores; ~1–2 GB disk for `node_modules` and Vite's cache. Production cost is the client bundle (Vue 3 runtime core is roughly 34 KB min+gzip before app code).
- **Production / CI:** `vite build` peaks around 1–2 GB RAM on large apps; output is static files for any CDN/static host (or a Node/edge server when you add SSR via Nuxt/Vite SSR).

## Related notes

- `frameworks/javascript/vue/syntax.md` — SFCs, Composition API, routing, errors, testing and the API cheat sheet.
- `frameworks/javascript/vue/strengths-and-weaknesses.md` — verdict, strengths, weaknesses, when to use it.
- `languages/javascript/syntax.md` — the language underneath.
- `languages/javascript/strengths-and-weaknesses.md` — runtime trade-offs of the JS platform.
- `languages/typescript/syntax.md` — the typing language Vue is built with.
