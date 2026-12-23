---
title: Vue Syntax
type: framework
status: draft
confidence: medium
sources:
  - https://vuejs.org/guide/introduction.html
  - https://vuejs.org/api/
  - https://router.vuejs.org/guide/advanced/navigation-guards.html
tags: [frameworks, javascript, vue, syntax]
created: 2026-12-23
updated: 2026-12-23
---

# Vue syntax

Vue is a progressive JavaScript framework for building user interfaces: a component is a Single-File Component (SFC) with `<template>`, `<script setup>` and scoped `<style>`, and state is plain JavaScript made reactive with `ref()` / `reactive()` / `computed()`. Modern Vue (3.5.x) means the **Composition API with `<script setup>`** — compiler macros like `defineProps` and `defineEmits` instead of the Options API's `props`/`methods` objects. This note uses plain JS; the second-language note covers `<script setup lang="ts">`.

## Brief history / versions

- **2014** — Evan You releases Vue after working on Angular; the pitch is a view layer with declarative templates and automatic reactivity.
- **2016** — Vue 2.0: virtual DOM, render functions, SFCs with scoped CSS; the Options API is the dominant style.
- **2020** — Vue 3.0: rewritten in TypeScript, Composition API, Proxy-based reactivity, Fragments, Teleport, experimental Suspense.
- **2021–2022** — Vue 3.2 makes `<script setup>` stable (August 2021); Vue 2.7 backports the Composition API and `<script setup>` to Vue 2. Vue 2 reaches EOL on 31 December 2023.
- **2024** — Vue 3.4 (`defineModel` stable, same-name `v-bind` shorthand); Vue 3.5 (September 2024) adds reactive props destructure, `useTemplateRef`, `useId`, deferred Teleport, `onWatcherCleanup` and memory wins.
- **2025** — Vue 3.5.x is current; Vapor mode (a compile-time alternative to the virtual DOM) is experimental and in progress on the 3.5+/next line. Vue Router 4, Pinia and Nuxt 3/4 are the companion packages.

## Feature overview

**Components and templates**
- SFC blocks: `<script setup>`, `<template>`, `<style scoped>` (or `<style module>`); slots, dynamic `<component :is>`, attribute fallthrough
- Template syntax: `{{ expr }}`, `v-bind` (`:prop`), `v-on` (`@event`), `v-model`; directives `v-if`/`v-else-if`/`v-else`, `v-show`, `v-for`, `v-html`, custom `v-focus`
- Macros: `defineProps`, `defineEmits`, `defineModel`, `defineExpose`, `defineOptions`; `useSlots`/`useAttrs`

**Reactivity and state**
- `ref()`, `reactive()`, `computed()`, `watch()`, `watchEffect()`, `readonly()`, `shallowRef()`, `markRaw()`; template refs via `useTemplateRef()` (3.5+), `nextTick()`
- Lifecycle hooks `onMounted`/`onUnmounted`/`onUpdated`; `provide()`/`inject()`; composables (`use*`); Pinia for app-wide state

**Routing, errors, async and tooling**
- Vue Router 4: nested routes, lazy `() => import()`, `useRoute()`/`useRouter()`, navigation guards, `props: true`
- `defineAsyncComponent()` with loading/error/timeout options, `<Suspense>` (experimental), top-level `await` in `<script setup>`; `app.config.errorHandler`, `onErrorCaptured()`, `router.onError()`
- Vite + `@vitejs/plugin-vue`; `create-vue`; `vue-tsc`; Vitest + `@vue/test-utils`; Playwright; ESLint (`eslint-plugin-vue`); Vue DevTools

## Outline

- Components and templates (`<script setup>`)
- State and dependency injection
- Routing and navigation guards
- Data fetching and persistence
- Validation and errors
- Async and concurrency
- Testing
- Unique-syntax cheat sheet, deliberately missing, pitfalls

## Components and templates (`<script setup>`)

```vue
<!-- src/components/Counter.vue — a Single-File Component -->
<script setup>
import { ref, computed, watch } from "vue";

const props = defineProps({                    // compiler macros: no import needed
  label: { type: String, default: "Count" },   // runtime prop declaration
  step: { type: Number, default: 1 },
});
const emit = defineEmits(["change"]);          // declare emitted events
const model = defineModel({ type: String, default: "" }); // 3.4+: v-model prop + emit

const count = ref(0);                          // .value in script; auto-unwrapped in template
const doubled = computed(() => count.value * 2); // cached; recomputes only when count changes
watch(count, (next, prev) => emit("change", next)); // explicit source; lazy unless immediate: true
function increment() { count.value += props.step; } // refs mutate through .value
</script>

<template>
  <button type="button" @click="increment">{{ label }}: {{ count }}</button>
  <p>Double: {{ doubled }}</p>
  <input v-model="model" />                   <!-- parent binds <Counter v-model="name" /> -->
  <button v-if="count !== 0" @click="count = 0">Reset</button>
</template>
```

Props go down, events go up: `<Counter label="Clicks" :step="2" @change="total = $event" />`. Props are read-only; mutate local copies or emit.

## State and dependency injection

```js
// provide/inject: ancestor → any descendant, no prop drilling
import { provide, inject, ref, readonly } from "vue";

const THEME = Symbol("theme");                 // symbol key avoids collisions

// ancestor setup()
const theme = ref("dark");
provide(THEME, {                               // app-level alternative: app.provide(THEME, value)
  theme: readonly(theme),                      // consumers cannot mutate the source directly
  toggle: () => (theme.value = theme.value === "dark" ? "light" : "dark"),
});

// any descendant setup()
const { theme, toggle } = inject(THEME);       // optional 2nd arg: fallback value
```

Module-scope state in a composable (`const items = ref([])` at module top level, returned with `computed` totals and `readonly()` views) is the lightweight shared-state alternative before reaching for Pinia.

## Routing and navigation guards

```js
// src/router/index.js — Vue Router 4
import { createRouter, createWebHistory } from "vue-router";
import { useAuth } from "@/stores/auth";

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    { path: "/", component: () => import("@/views/HomeView.vue") },      // lazy chunk per route
    { path: "/users/:id(\\d+)", name: "user", component: () => import("@/views/UserView.vue"),
      props: true, meta: { requiresAuth: true, title: "User" } },        // props: params -> props
    { path: "/:pathMatch(.*)*", component: () => import("@/views/NotFoundView.vue") },
  ],
  scrollBehavior: (to, from, saved) => saved ?? { top: 0 },
});

router.beforeEach(async (to) => {              // before every navigation, including the first load
  if (!to.meta.requiresAuth) return true;      // true/undefined = continue
  // returning a location redirects; returning false cancels the navigation
  return useAuth().isLoggedIn() ? true : { name: "login", query: { redirect: to.fullPath } };
});
router.afterEach((to) => { document.title = to.meta.title ?? "App"; });
router.onError((err, to) => console.error("navigation failed", to.fullPath, err));
export default router;

// In-component guards and route access (inside setup)
const route = useRoute();        // reactive: route.params, route.query, route.meta
const router = useRouter();      // router.push(), router.replace(), router.back()
onBeforeRouteLeave(() => confirm("Discard unsaved changes?") || false); // false = stay
onBeforeRouteUpdate(async (to) => { await loadUser(to.params.id); });   // reused component
```

Guard order: `beforeEach` → in-component `beforeRouteUpdate`/`beforeRouteLeave` → `beforeEnter` → `beforeResolve` → `afterEach`. There is no route `errorComponent` in core Vue Router (Nuxt adds `error.vue` and `createError`).

## Data fetching and persistence

```js
// Core Vue has no data loader: wrap fetch in a composable with loading/error state
import { ref, watchEffect, onWatcherCleanup } from "vue";  // onWatcherCleanup: 3.5+

export function useUser(id) {                 // id: a ref, e.g. computed(() => route.params.id)
  const data = ref(null), error = ref(null), loading = ref(true);
  watchEffect(async () => {
    loading.value = true; error.value = null;
    const controller = new AbortController();
    onWatcherCleanup(() => controller.abort()); // cancel the stale request when id changes
    try {
      const res = await fetch(`/api/users/${id.value}`, { signal: controller.signal });
      if (!res.ok) throw new Error(`HTTP ${res.status}`);
      data.value = await res.json();
    } catch (e) { if (e.name !== "AbortError") error.value = e; }
    finally { loading.value = false; }
  });
  return { data, error, loading };
}
// Client-side persistence is manual: watch state and write to localStorage / an API yourself
```

Nuxt replaces this with SSR-aware, keyed `useFetch()` / `useAsyncData()`; core Vue has no loader and no persistence layer.

## Validation and errors

```js
// Form validation is not built in: v-model + explicit rules, or a library (VeeValidate, Zod)
import { reactive } from "vue";
const form = reactive({ email: "", password: "" }), errors = reactive({});
function validate() {
  errors.email = /^[^@\s]+@[^@\s]+\.\S+$/.test(form.email) ? "" : "Invalid email";
  errors.password = form.password.length >= 8 ? "" : "At least 8 characters";
  return !errors.email && !errors.password;
}
// src/main.js — app-wide error handler (setup, render, watchers, lifecycle hooks)
const app = createApp(App);
app.config.errorHandler = (err, instance, info) => reportToMonitoring(err, info);
// ErrorBoundary.vue — component boundary: return false stops bubbling to the app handler
// const failed = ref(false);
// onErrorCaptured((err, instance, info) => { failed.value = true; return false; }); // <slot v-else />
```

## Async and concurrency

```js
// Async component: code-split with loading/error UI
import { defineAsyncComponent } from "vue";
const Chart = defineAsyncComponent({
  loader: () => import("@/components/Chart.vue"),
  loadingComponent: Spinner, errorComponent: LoadFailed, delay: 200, timeout: 10_000,
});
```

```vue
<!-- Parent.vue — Suspense (experimental) waits for async children in the tree -->
<script setup>
import { defineAsyncComponent } from "vue";
const AsyncReport = defineAsyncComponent(() => import("./Report.vue"));
</script>
<template>
  <Suspense :timeout="200"><AsyncReport /><template #fallback><p>Loading report…</p></template></Suspense>
</template>
<!-- Report.vue — top-level await makes the component async; an ancestor needs <Suspense>:
     const report = await (await fetch("/api/report")).json(); await Promise.all([getUsers(), getStats()]); -->
```

## Testing

```js
// Counter.test.js — Vitest + @vue/test-utils (offered by create-vue)
import { mount, flushPromises } from "@vue/test-utils";
import { describe, it, expect, vi } from "vitest";
import Counter from "@/components/Counter.vue";
it("renders the step and emits the new value", async () => {
  const wrapper = mount(Counter, { props: { step: 2, label: "Clicks" } });
  await wrapper.get("button").trigger("click");     // DOM updates are async: always await
  expect(wrapper.text()).toContain("Clicks: 2");
  expect(wrapper.emitted("change")).toEqual([[2]]);
});
// Async setup: vi.stubGlobal("fetch", ...); await flushPromises(); // settle pending Promises
```

With a router or Pinia pass `global: { plugins: [router] }` to `mount()`, or use `createTestingPinia()`; Playwright covers e2e.

## Unique-syntax / API cheat sheet

| Feature | Syntax | Note |
|---|---|---|
| SFC | `<script setup>` + `<template>` + `<style scoped>` | compiled by Vite |
| Props | `defineProps({ msg: String })` / `defineProps<{ msg: string }>()` | macro; no import; generic form needs `lang="ts"` |
| Emits | `defineEmits(["change"])` | returns `emit(event, ...args)` |
| Two-way model | `const model = defineModel()` | 3.4+; parent binds `v-model` |
| Ref state | `const n = ref(0); n.value++` | auto-unwrapped in template only |
| Computed | `const d = computed(() => n.value * 2)` | lazy + cached |
| Watchers | `watch(src, (v, old, onCleanup) => {})` | lazy; `{ immediate, deep }`; `watchEffect` auto-tracks sync reads |
| Inject/provide | `provide(KEY, v)` / `inject(KEY, fallback)` | symbol keys; `readonly()` on provides |
| Bind / on / model | `:prop="expr"`, `@click="fn"`, `v-model="name"` | shorthands for `v-bind` / `v-on`; model uses `modelValue` |
| Conditionals / lists | `v-if`, `v-show`, `v-for="item in items" :key="item.id"` | always key; `v-show` toggles CSS |
| Template ref / id | `useTemplateRef("input")`, `useId()` | 3.5+; refs are null before mount |
| Async component / Suspense | `defineAsyncComponent(() => import(...))`; `<Suspense>#default / #fallback` | loading/error/timeout options; Suspense is experimental |
| Lifecycle | `onMounted`, `onUnmounted`, `onUpdated` | `nextTick()` after state changes |
| Router hooks | `useRoute()`, `useRouter()`, `onBeforeRouteLeave` | guards return `true`, `false`, or a location |
| Error capture | `onErrorCaptured((err) => { return false })` | `false` stops propagation; `app.config.errorHandler` is global |
| Custom directive | `const vFocus = { mounted: (el) => el.focus() }` | `v-focus`, `v-focus:arg.mod` |

## Deliberately missing

- No router, state library or data loader in core — Vue Router, Pinia, Nuxt and Nuxt's `useFetch` are separate packages.
- No built-in form validation, schema handling, error page or file-based routing (Nuxt adds conventions) and no i18n, auth or test runner.
- No signals/runes API; `ref`/`reactive` are the reactivity primitives (Vapor mode is a compiler change, not new user syntax).
- No official SSR server runtime or deployment adapters: core ships `renderToString`/`renderToWebStream` only; Nuxt/Nitro, Vite SSR or Astro do the rest.
- No JSX/TSX by default (templates are compiled; JSX via `@vitejs/plugin-vue-jsx` if wanted) and no styling opinion.
- `<Suspense>` and async `setup()` are still experimental; `v-html` does no sanitization.

## Pitfalls worth internalizing

- **`.value` is required in script** — `count++` does nothing on a ref; refs auto-unwrap only in templates and reactive objects.
- **Destructuring `reactive()` loses reactivity** — `const { n } = reactive({ n: 0 })` freezes `n`; use `toRefs()` or separate refs. Destructured `defineProps` is reactive in 3.5, but passing a prop value into a plain function still snapshots it.
- **Props are one-way** — mutating a prop or an object passed as a prop affects the parent; use `emit` or `defineModel` for changes.
- **`v-if` and `v-for` on the same element** — in Vue 3 `v-if` has higher priority, so it cannot see the `v-for` variable; put `v-if` on a wrapper or use a computed filter. Always key `v-for` by item id, never by index.
- **`watch` is shallow on refs/getters** — nested mutations need `{ deep: true }`; watching a `reactive()` object is implicitly deep. `watchEffect` only tracks reads that happen synchronously before the first `await`.
- **Stale async results** — guard `fetch` with `AbortController` and clean up via `onWatcherCleanup`/`onCleanup`; otherwise a slow earlier response overwrites a newer one.
- **Macros live only at the top level of `<script setup>`** — `defineProps`, `defineEmits`, `defineModel`, `defineExpose` cannot be called inside functions or conditionals and need no import. Template refs are null before mount: read `useTemplateRef()` inside `onMounted`. `v-html` is an XSS sink: never pass user input.
- **Multiple root nodes stop attribute fallthrough** — set `inheritAttrs: false` and bind `$attrs` explicitly. **`<Suspense>` is experimental** — prefer loading flags in composables. **Async guards can loop** if a guard redirects to a route it also guards.
- **Templates type-check less strictly than TS code** — `vue-tsc` catches many template errors, but slot, dynamic component and generic typing gaps are not compile-time guarantees; validate at boundaries.
