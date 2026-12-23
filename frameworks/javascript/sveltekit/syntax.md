---
title: SvelteKit Syntax
type: framework
status: draft
confidence: medium
sources:
  - https://svelte.dev/docs/kit/routing
  - https://svelte.dev/docs/kit/load
  - https://svelte.dev/docs/svelte/what-are-runes
tags: [frameworks, javascript, sveltekit, syntax]
created: 2026-12-23
updated: 2026-12-23
---

# SvelteKit syntax

SvelteKit is the official full-stack framework built on Svelte: routes are files under `src/routes/`, components are `.svelte` files, and the server side is `+page.server.js` load functions, form actions, `+server.js` endpoints and a `hooks.server.js` middleware file. Modern SvelteKit means **SvelteKit 2 + Svelte 5 runes** — `$state`, `$derived`, `$effect`, `$props` — and event attributes such as `onclick={...}` instead of `on:click`. This note uses plain JS; the second-language notes cover `lang="ts"` and the generated `$types`. Examples follow SvelteKit 2 idioms; SvelteKit 3 (2026) keeps the route/load/action model and mostly renames configuration and helper APIs (see the version note below).

## Brief history / versions

- **2016** — Rich Harris releases Svelte 1: a compiler that turns components into direct DOM code, no virtual DOM; reactivity works by compiling assignments into invalidation calls.
- **2019** — Svelte 3 rewrites the API around `$:` reactive declarations, stores and `on:click` events; developer experience becomes Svelte's selling point.
- **2020–2022** — SvelteKit (successor to Sapper) ships 1.0 on 14 December 2022: Vite-powered file-based routing, `+page.server.js`, `load`, form actions, adapters, SSR/CSR/prerender.
- **2023–2024** — Svelte 4 (June 2023); SvelteKit 2.0 (December 2023, requires Svelte 4+ and Vite 5, works with Svelte 5); Svelte 5 (October 2024) introduces runes, signals, snippets, `$bindable` and event attributes, with legacy syntax still supported.
- **2025** — `$app/state` replaces the deprecated `$app/stores` (SvelteKit 2.12+), the `sv create`/`sv add` CLI replaces `create-svelte`, and experimental remote functions (`query`, `form`, `command`, `prerender` in `*.remote.js` modules) arrive in SvelteKit 2.27.
- **2026** — SvelteKit 3 ships (requires Svelte 5.57+, Vite 8+, Node 22.17+, TypeScript 6+): configuration moves from `svelte.config.js` into the `sveltekit()` Vite plugin, `$lib` becomes the `#lib` package import, `$app/environment` becomes `$app/env`, `$env/*` moves to `$app/env/private|public`, `$app/stores` is removed, and `json()`/`text()` give way to `Response.json()` / `new Response()`. `npx sv migrate sveltekit-3` automates most of it.

**Version note.** In SvelteKit 3 the former `kit.*` options become top-level `sveltekit()` plugin options in `vite.config.js` (`sveltekit({ adapter: adapter() })`), `$lib` becomes `#lib` (declared under `imports` in `package.json`, extensions required in import specifiers), `$app/environment` becomes `$app/env`, `$env/static|dynamic/*` become `$app/env/private|public`, `json(data, init)` becomes `Response.json(data, init)`, `invalidateAll()` becomes `refreshAll()`, and extra `error()` fields go in a third argument.

## Feature overview

**Routes and files**
- Directory tree under `src/routes/` is the URL map: `users/[id]`, `[...rest]`, `[[optional]]`, groups `(group)`; `+page.svelte`, `+layout.svelte` (nests and persists), `+error.svelte`; `+page@.svelte` resets layout
- `+page.js` (universal `load`), `+page.server.js` (server `load` + form actions), `+layout.server.js`, `+server.js` (HTTP endpoints); per-route `prerender`, `ssr`, `csr`, `entries`

**Components and runes**
- `.svelte` file: `<script>`, markup, `<style>` (scoped by default); runes `$state`, `$state.raw`, `$state.snapshot`, `$derived`, `$derived.by`, `$effect`, `$effect.pre`, `$props`, `$bindable`, `$inspect`
- Template logic: `{#if}`, `{#each ... (key)}`, `{#await}`, `{#key}`, `{#snippet}` / `{@render}`, `{@html}`, `{@const}`; events as attributes `onclick={fn}`, `bind:value`, `class:active`; `onMount`, `tick`
- Context: `setContext(key, value)` / `getContext(key)`; shared state in `.svelte.js` modules

**Server, build and tooling**
- `load({ params, url, fetch, parent, locals, cookies, request, depends, setHeaders })`; form actions with `fail()`, `redirect()`, `error()` and `use:enhance`; `hooks.server.js` (`handle`, `handleFetch`, `handleError`, `init`, composed with `sequence`)
- `$app/navigation` (`goto`, `invalidate`, `invalidateAll`, `preloadData`), `$app/state` (`page`, `navigating`, `updated`), `$app/forms` (`enhance`), `$env/static|dynamic/*`, `$lib` (v3: `#lib`, `$app/env/*`)
- Vite + `@sveltejs/vite-plugin-svelte` + `@sveltejs/kit/vite`; `svelte.config.js` with `kit.adapter` (v3: `sveltekit({ adapter })` in `vite.config.js`); `sv create`; `svelte-check`; adapters `auto`, `node`, `static`, `vercel`, `cloudflare`, `netlify`, `bun`

## Outline

- Routes, layouts and pages
- Components and runes
- Context and shared state
- Loading data (`load`)
- Form actions and mutations
- API routes and hooks
- Validation and errors
- Async and streaming
- Testing
- Unique-syntax cheat sheet, deliberately missing, pitfalls

## Routes, layouts and pages

```svelte
<!-- src/routes/+layout.svelte — wraps every route; persists across client-side navigation -->
<script>
  import { page } from "$app/state";        // reactive route state (SvelteKit 2.12+)
  let { children } = $props();             // children is a snippet rendered below
</script>
<nav><a href="/" aria-current={page.url.pathname === "/" ? "page" : undefined}>Home</a></nav>
<main>{@render children()}</main>
```

```js
// src/routes/users/[id]/+page.server.js — runs only on the server for /users/:id
import { error } from "@sveltejs/kit";
import { db } from "$lib/server/db";        // $lib/server/* cannot be imported into client code
export async function load({ params }) {
  const user = await db.user.findUnique({ where: { id: Number(params.id) } });
  if (!user) error(404, "User not found");  // throws; the nearest +error.svelte renders it
  return { user };                          // becomes the `data` prop of +page.svelte
}
// src/routes/users/[id]/+page.svelte:  <script>let { data } = $props();</script>  <h1>{data.user.name}</h1>
```

## Components and runes

```svelte
<!-- src/lib/Counter.svelte — runes are compiler keywords, no imports needed -->
<script>
  let { label = $bindable("Count"), step = 1, onchange } = $props(); // $bindable allows bind:label
  let count = $state(0);                    // reactive local state (deep proxy for objects/arrays)
  let doubled = $derived(count * 2);        // recomputed lazily when count changes
  const summary = $derived.by(() => `${label}: ${doubled}`); // derived.by for multi-statement logic
  let items = $state([{ id: 1, text: "a" }]); // nested mutations (items[0].text = ...) are reactive
  let raw = $state.raw({ huge: true });       // opt out of deep proxying; reassign to update
  $effect(() => {                            // after DOM update; tracks the count read here
    document.title = `${label} ${count}`;   // returning a function would run as teardown
  });
  function bump() { count += step; onchange?.(count); } // plain assignment updates the signal
</script>

<button onclick={bump}>{summary}</button>
<!-- parent: <Counter label={name} step={2} onchange={(v) => (total = v)} /> -->
```

## Context and shared state

```svelte
<!-- src/routes/+layout.svelte — one instance per layout; safe for SSR request isolation -->
<script>
  import { setContext } from "svelte";
  let items = $state([]);                   // created per request, not at module scope
  setContext("toasts", { get items() { return items; }, push(m) { items.push({ id: crypto.randomUUID(), message: m }); } });
  let { children } = $props();              // must run during component init, not in handlers
</script>
{@render children()}
<!-- Any descendant: const toasts = getContext("toasts"); // nearest ancestor's value -->
```

Shared state can also live in a `.svelte.js` module (runes work there too), but never put user-specific `$state` at module top level: on the server the module is shared across requests. Create it per request in a layout or server `load` and hand it down via context.

## Loading data (`load`)

```js
// src/routes/users/[id]/+page.js — universal load: server during SSR, browser on navigation
export async function load({ params, fetch, parent, data, depends, setHeaders }) {
  const { session } = await parent();        // parent data is NOT awaited implicitly in SvelteKit 2
  depends("app:posts");                      // invalidate("app:posts") re-runs this load
  const res = await fetch(`/api/posts?author=${params.id}`); // forwards cookies on the server
  if (!res.ok) return { session, posts: [] };  // graceful fallback; throw error() to fail the route
  setHeaders({ "cache-control": "public, max-age=60" });
  return { session, posts: await res.json() }; // merged with layout data -> props on +page.svelte
}
```

- `+page.server.js` and `+page.js` may coexist: the server `load` runs first; its return value is the `data` argument of the universal `load`, and the universal result is what the page receives. `+layout.server.js`/`+layout.js` work the same way for layouts.
- Server-only secrets belong in `+page.server.js` / `$lib/server`; universal load code is shipped to the browser.

## Form actions and mutations

```js
// src/routes/register/+page.server.js — mutations live next to the page they serve
import { fail, redirect } from "@sveltejs/kit";
export const actions = {
  default: async ({ request, cookies }) => {   // POST /register
    const form = await request.formData();
    const email = String(form.get("email") ?? "");
    if (!email || !form.get("agree")) return fail(400, { email, missing: true }); // 400 + data, not a throw
    const session = await login(email, String(form.get("password") ?? ""));
    cookies.set("session", session, { path: "/", httpOnly: true, sameSite: "lax", secure: true });
    redirect(303, "/dashboard");                  // throw-like: never catch or wrap it
  },
  logout: async ({ cookies }) => {                // named action: POST /register?/logout
    cookies.delete("session", { path: "/" }); redirect(303, "/");
  },
};
```

```svelte
<!-- src/routes/register/+page.svelte — works without JS; use:enhance upgrades it -->
<script>
  import { enhance } from "$app/forms";
  let { form } = $props();                  // action result: { email, missing } / { success: true }
</script>
<form method="POST" use:enhance={() => async ({ update }) => update({ reset: false })}>
  <input name="email" value={form?.email ?? ""} required />
  <input name="password" type="password" required />
  <label><input type="checkbox" name="agree" /> I agree</label>
  {#if form?.missing}<p role="alert">Please complete all fields.</p>{/if}
  <button>Create account</button>
</form>
```

## API routes and hooks

```js
// src/routes/api/posts/+server.js — handles GET /api/posts?limit=10
export async function GET({ url, fetch, setHeaders }) {
  const limit = Number(url.searchParams.get("limit") ?? 10);
  const res = await fetch(`https://cms.example.com/posts?limit=${limit}`);
  if (!res.ok) return Response.json({ error: "upstream failed" }, { status: 502 });
  setHeaders({ "cache-control": "public, max-age=60" });
  return Response.json(await res.json());  // `new Response(...)` for non-JSON; `json()` is the v2 helper (deprecated in v3)
}

// src/hooks.server.js — runs on every server request: SSR, load, actions and +server.js
import { sequence } from "@sveltejs/kit/hooks";
async function session({ event, resolve }) {
  const token = event.cookies.get("session");
  event.locals.user = token ? await verify(token) : null;   // per-request; type in app.d.ts
  return resolve(event, { transformPageChunk: ({ html }) => html.replace("%lang%", "en") });
}
export const handle = sequence(session, async ({ event, resolve }) => resolve(event));
export async function handleError({ error, event }) {
  console.error(error, event.url.pathname);  // log unexpected errors; message is hidden in prod
  return { message: "Something went wrong" };
}
// src/routes/(app)/+layout.server.js — auth guard for a route group before any page load runs
export async function load({ locals, url }) { // import redirect from "@sveltejs/kit"
  if (!locals.user) redirect(303, `/login?next=${encodeURIComponent(url.pathname)}`);
  return { user: locals.user };              // read via `await parent()` or as data.user in children
}
```

## Validation and errors

```js
// Expected errors: fail() returns data to the page; error() throws an HTTP error page
import { error, fail, redirect } from "@sveltejs/kit";
export async function load({ params }) {
  const post = await db.post.find(params.slug);
  if (!post) error(404, "Post not found");   // shows the nearest +error.svelte
  return { post };
}
export const actions = {
  default: async ({ request }) => {
    const title = String((await request.formData()).get("title") ?? "").trim();
    if (title.length < 3) return fail(422, { title, error: "Too short" });
    await db.post.create({ title });
    redirect(303, "/posts");                  // 303 turns the POST into a GET to /posts
  },
};
// +error.svelte: <script>import { page } from "$app/state";</script>
// <h1>{page.status}</h1> <p>{page.error?.message}</p>  — generic message in prod for unexpected errors;
// not used for errors thrown inside handle or +server.js handlers (those reach handleError)
```

## Async and streaming

```js
// src/routes/dashboard/+page.server.js — un-awaited top-level Promises are streamed
export function load({ locals }) {
  return {
    user: locals.user,                         // serialized into the initial HTML response
    activity: loadActivity(locals.user.id),    // Promise: SvelteKit streams it after the shell
  };
}
```

```svelte
<!-- src/routes/dashboard/+page.svelte — {#await} renders fallback, then result or error -->
<script>let { data } = $props();</script>
<h1>Welcome {data.user.name}</h1>
{#await data.activity}
  <p>Loading activity…</p>
{:then items}
  <ul>{#each items as item (item.id)}<li>{item.title}</li>{/each}</ul>
{:catch err}<p role="alert">Could not load activity.</p>{/await}
```

Streaming applies to promises returned at the top level of `load` data, requires SSR (not prerendered), and cannot be awaited by other `load` functions or layouts.

## Testing

```js
// src/routes/users/[id]/page.server.test.js — Vitest unit test of a server load (`npm run test:unit`)
import { describe, it, expect, vi } from "vitest";
import { load } from "./+page.server.js";
vi.mock("$lib/server/db", () => ({ db: { user: { findUnique: vi.fn(async () => null) } } }));
it("throws a 404 for an unknown user", async () => {
  await expect(load({ params: { id: "999" } })).rejects.toMatchObject({ status: 404 });
});
// e2e/register.test.js — Playwright end-to-end test scaffolded by `sv create` (`npm run test:e2e`)
import { test, expect } from "@playwright/test";
test("registers and lands on the dashboard", async ({ page }) => {
  await page.goto("/register");
  await page.getByLabel("Email").fill("ada@example.com");
  await page.getByLabel("I agree").check();
  await page.getByRole("button", { name: "Create account" }).click();
  await expect(page).toHaveURL("/dashboard");
});
```

`sv create` can add Vitest (component tests in browser mode or with a DOM library such as `@testing-library/svelte`) and Playwright. Test `load` functions directly, components via a testing library, and the full request/action/redirect flow with Playwright.

## Unique-syntax / API cheat sheet

| Feature | Syntax | Note |
|---|---|---|
| Page / layout | `+page.svelte`, `+layout.svelte` | page props `data`, `form`; layout gets `children` snippet |
| Reset layout | `+page@.svelte` / `+layout@.svelte` | `@` resets to a root/higher-level layout |
| Server load | `+page.server.js` → `export function load()` | server only; can read DB, cookies, secrets |
| Universal load | `+page.js` → `export function load()` | runs on server during SSR and in browser on navigation |
| Parent data | `await parent()` | explicit in SvelteKit 2; no implicit awaiting |
| Form action | `+page.server.js` → `export const actions = { default }` | POST to same URL; named action at `?/name` |
| Fail / error / redirect | `fail(400, data)`, `error(404, msg)`, `redirect(303, url)` | `fail` returns; `error`/`redirect` throw |
| Endpoint | `+server.js` → `export function GET({ url, request })` | return `Response.json()` or `Response`; also POST/PUT/PATCH/DELETE |
| Hooks | `hooks.server.js` → `export const handle`, `handleError` | compose with `sequence()` from `@sveltejs/kit/hooks` |
| Params / segments | `users/[id]`, `files/[...path]`, `[[optional]]`, `(group)` | dynamic, rest, optional, URL-less layout group |
| Error page | `+error.svelte` | `page.status`, `page.error`; not used for hook/`+server.js` errors |
| State | `let n = $state(0)`; `let o = $state({...})` | deep proxy; `$state.raw` opts out; `$state.snapshot` unwraps |
| Derived / effect | `$derived(n * 2)`; `$derived.by(() => ...)`; `$effect(() => { ...; return cleanup })` | derived is cached, effect runs after DOM update (client only); `$effect.pre` before |
| Props / snippet / event | `let { a, b = 1 } = $props()`; `{#snippet row(item)}` / `{@render row(x)}`; `onclick={fn}` | `$bindable()` enables `bind:`; snippets replace slots; `on:click` is legacy |
| Binding / logic | `bind:value={name}`, `{#each items as item (item.id)}`, `{#await p}` | two-way binding, keyed each, promise states |
| Context / navigation | `setContext(key, v)` / `getContext(key)`; `goto()`, `invalidate()`, `page`, `navigating` | context called during init; navigation/state from `$app/navigation`, `$app/state` |
| Enhance / env / alias | `use:enhance`; `$env/static|dynamic`; `$lib` | progressive forms; v3: `$app/env/*`, `#lib` |
| Render options | `export const prerender`, `ssr`, `csr` | in `+page.js`/`+layout.js` or the config |

## Deliberately missing

- No built-in state library or DI container: runes in `.svelte.js` modules plus `setContext`/`getContext` are the model (no Pinia/NgRx equivalent).
- No built-in auth/session, ORM, validation schema, i18n routing or image optimisation in the core (optional `@sveltejs/enhanced-img` exists); remote functions (`query`, `form`, `command`) are experimental and opt-in.
- No server components / RSC-style partial server rendering: server-only code is confined to `+*.server.js`, hooks, `+server.js` and `server` directories; data crosses as serialized `load` results.
- No Express-style middleware chain (one `handle` hook composable via `sequence`, plus layout guards), no GraphQL/RPC layer or websocket abstraction, no mobile/native target, and no official test runner (Vitest + Playwright are scaffolded).

## Pitfalls worth internalizing

- **`redirect()` and `error()` throw** — wrapping them in `try/catch` swallows the redirect or turns it into an unexpected error; catch only the specific failure you expect and rethrow everything else. Action redirects need a 3xx status (`redirect(303, ...)`) to turn the POST into a GET.
- **Universal `load` runs in two places** — no secrets, no `window`/`localStorage` at top level; use `+page.server.js` or guard with `browser` from `$app/environment` (v3: `$app/env`). Server `load` data is serialized to the page, so never return secrets either.
- **Parent loads are not implicit in SvelteKit 2** — call `await parent()` when a child needs layout data; forgetting it yields stale or missing data, not an error.
- **Module-level `$state` is shared on the server** — a `.svelte.js` module with top-level `$state` lives across requests in the SSR process; user data there leaks between users. Create per-request state in a layout/load and pass via context.
- **`$effect` is not for derived state** — if a value can be computed, use `$derived`; effects run on the client only, after DOM updates, and are for synchronising with external systems.
- **Destructuring `$state` objects snapshots them** — `let { id } = $state(item)` breaks reactivity for `id`; keep the proxy and read properties, or derive values. Runes only work in `.svelte` and `.svelte.js`/`.svelte.ts`.
- **Legacy syntax still exists** — `export let`, `$:`, `on:click`, `<slot>` and stores work in legacy mode; mixing them with runes in one component is not allowed. Follow Svelte 5 idioms in new code.
- **`use:enhance` is an enhancement** — forms must still work as a plain `method="POST"`; actions must return values that repopulate the form, because `form` is the only state that survives a `fail()`.
- **Keyed each blocks and hydration matter** — `{#each}` without `(item.id)` reuses DOM nodes by index; no `Date.now()`, `Math.random()` or locale-dependent output during SSR without passing values from `load`.
- **Prerendering disables server features** — a route with server `load`, actions or `+server.js` cannot be prerendered; `adapter-static` requires all pages prerendered or an explicit SPA fallback.
- **`$app/stores` is deprecated and `+page.server.js` shares routes with `+server.js`** — use `$app/state`; PUT/PATCH/DELETE/OPTIONS/QUERY always go to `+server.js`, while GET/POST/HEAD are page requests (load + actions) when `Accept` prefers `text/html`, otherwise they hit `+server.js`.
- **SvelteKit 3 renames** — `svelte.config.js` is gone (configure `sveltekit()` in `vite.config.js`); `$lib` becomes `#lib`; `$app/environment` becomes `$app/env`; `$env/static|dynamic/*` become `$app/env/private|public`; `$app/stores` is removed; `json()`/`text()` are deprecated in favour of `Response.json()` / `new Response()`; `invalidateAll()` becomes `refreshAll()`.
