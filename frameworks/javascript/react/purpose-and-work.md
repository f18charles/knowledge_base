---
title: React Purpose and Work
type: framework
status: draft
confidence: medium
sources:
  - https://react.dev/learn
  - https://react.dev/learn/render-and-commit
  - https://react.dev/reference/rsc/server-components
tags: [frameworks, javascript, react, purpose, architecture]
created: 2026-12-23
updated: 2026-12-23
---

# React — purpose and work

## What it is / purpose

React is a **JavaScript library for building user interfaces**, not a full framework. Its job is narrow and ambitious: describe what the UI should look like for a given state, and let React figure out the minimal DOM work to get there. You stop writing "find this element and mutate it" and start writing pure functions from state and props to UI.

- **Declarative UI** — the view is a function of state; React owns the DOM.
- **Component composition** — small reusable pieces with private state, combined into trees.
- **One mental model, many targets** — `react-dom` (web), `react-native` (iOS/Android), server rendering, and React Server Components share the component/hook model.
- **A library, not a platform** — routing, data fetching, SSR, and styling are chosen or supplied by a meta-framework (Next.js, React Router, TanStack Start).

It targets interactive, long-lived UIs where state changes frequently: forms, dashboards, feeds, editors, and anything that previously needed jQuery-style manual syncing.

## How it works

**1. Components produce elements.** A function component runs with its props and returns a lightweight tree of elements (JSX compiles to `jsx(type, props, ...children)`). Elements are plain objects, not DOM nodes — cheap to create and compare.

**2. Render is pure and restartable.** When state or context changes, React schedules a re-render of that component and its children. With React 18+ the renderer can interrupt a render, pause it, or throw it away and restart it with newer state. That is why rendering must be pure: no mutations, no side effects, same input → same output. Strict Mode double-invokes render and effects in development to expose impurity.

**3. Reconciliation and the virtual DOM.** React compares the new element tree with the previous one. Children are matched by position and `key` (identity, not index); different types replace the subtree. The Fiber architecture models each component instance as a unit of work so React can prioritise urgent updates (typing) over non-urgent ones (filtering a list), pause, and resume.

**4. Commit applies changes.** After a successful render, React mutates the DOM once, runs layout effects (`useLayoutEffect`) before paint, then passive effects (`useEffect`) after paint. Cleanups run before an effect re-runs and on unmount. Effects synchronise with external systems (network, subscriptions, timers, DOM APIs) — not with derived data.

**5. State lives per component instance.** Hooks are stored in order on the component's Fiber. `setState` schedules an update; state updates inside events are batched (automatic since React 18). Components bail out only if the new state is identical by `Object.is`, so immutable updates are mandatory.

**6. Cross-cutting tools.** `Context` broadcasts a value to descendants without prop drilling (every consumer re-renders when it changes). `Suspense` boundaries show fallbacks while a subtree waits on a promise read with `use()` or a lazy chunk. **Error boundaries** catch render errors. **Portals** render outside the parent DOM. In React 19, **Actions** (<form action={fn}>) integrate pending state, optimistic updates, and form reset into the data flow.

**7. Server Components (RSC, React 19).** Server Components run only on the server, fetch data directly, and ship serialized JSX rather than JavaScript, so their dependencies stay out of the client bundle. Client Components (`"use client"`) are the interactive islands that hydrate. RSC requires bundler/framework support (Next.js App Router, React Router, TanStack Start); the `react` package itself is just the renderer/runtime half.

## Key concepts

| Concept | Meaning |
|---|---|
| Component | Function from props → UI; capitalised and composable |
| Props | Read-only inputs; children is a prop |
| State | Per-instance data owned by the component; updated immutably |
| Hook | Function (`useX`) giving function components state, effects, refs, context |
| Derived state | Computed in render from props/state; never duplicated into state |
| Reconciliation / key | Diff algorithm; `key` establishes identity for list items |
| Render vs commit | Pure calculation vs DOM mutation + effect execution |
| Effect | Synchronisation with external systems after commit |
| Context | Dependency injection for values across the tree |
| Ref | Mutable box or DOM handle that survives renders without re-rendering |
| Boundary | `Suspense` (loading/streaming) or error boundary (render failures) |
| Server vs Client Component | Server: data + bundle-free markup; Client: interactivity and hooks |
| Meta-framework | Supplies routing, data loading, SSR/RSC, build, and deployment |

## Typical stack & ecosystem

- **Starters:** Vite (`react-ts` template) for SPAs; Next.js App Router; React Router v7 framework mode; TanStack Start; Expo + Expo Router for React Native.
- **Routing:** Next.js file routes, React Router, TanStack Router.
- **Data fetching:** TanStack Query, SWR, framework loaders/RSC, Apollo/urql for GraphQL.
- **Client state:** Zustand, Redux Toolkit, Jotai, XState; Context for low-frequency values (theme, user, locale).
- **Forms & validation:** React Hook Form, TanStack Form, React 19 Actions; Zod/Valibot shared with the server.
- **Styling & UI:** Tailwind CSS, CSS Modules, vanilla-extract/shadcn/ui, MUI, Chakra, Radix, React Aria.
- **Tooling & tests:** Vite/SWC or Babel, TypeScript, React DevTools, React Compiler; Vitest or Jest + Testing Library, Playwright/Cypress, Storybook.

## Deployment/runtime model

- **SPA:** one HTML file plus hashed JS/CSS assets on a CDN; the browser downloads, parses, and renders. Simplest to host (S3, any static host); blank page until JS loads unless pre-rendered.
- **SSR:** a Node-like server renders HTML per request and hydrates it in the browser. Needs a server runtime — Node, a serverless function, or an edge runtime — plus a deployment target that supports the framework's adapter (e.g. Next.js on Vercel or self-hosted `next start`).
- **SSG / ISR:** pages pre-rendered at build time, optionally revalidated in the background; CDN-friendly.
- **RSC:** server components execute on the server per request/build; only client components and the RSC payload cross the wire. Needs framework-owned bundling and a compatible host.
- **React Native:** JavaScript bundle runs on Hermes/JSC; native builds ship through Xcode/Gradle or EAS.
- React itself has no server and no CLI; the framework defines the runtime contract.

## How it compares to siblings

React is the most widely used and least opinionated of the big four. **Angular** is a batteries-included framework (DI, RxJS, decorators, opinions on routing, forms, HTTP); **Vue** sits in the middle with single-file components, template syntax, and built-in reactivity; **Svelte** compiles components away into imperative DOM code with fine-grained reactivity and small bundles; **React** stays a library with JSX-as-JavaScript, a large ecosystem, the biggest hiring pool, and the most flexibility — Next.js and RSC being its de-facto full-stack story. React asks more architectural choices from a team and historically requires more manual memoization (the React Compiler is reducing that); Svelte and Vue often win on learning curve and out-of-the-box performance for smaller apps.

## Second language: TypeScript

TypeScript is the default way React is written in serious codebases. Types come from `@types/react` and `@types/react-dom` (DefinitelyTyped) and live in `.tsx` files; Vite's `react-ts` template and Next.js/React Router starters are TypeScript-first, and Create React App is no longer a reason to start a project at all. React's types give real value: typed props (`children: ReactNode`), generic components and hooks (`useState<User | null>(null)`), event types (`ChangeEvent<HTMLInputElement>`), refs (`useRef<HTMLInputElement>(null)`), and exhaustive discriminated unions for state machines. React 19's types also drop the need for `forwardRef` around `ref`-accepting components. JSX type-checks like any other expression, so refactors surface at compile time.

## Related notes

- `frameworks/javascript/react/syntax.md` — current React 19 syntax, hooks, Actions, routing, testing, cheat sheet.
- `frameworks/javascript/react/strengths-and-weaknesses.md` — when to choose React and what it costs.
- `frameworks/javascript/express/syntax.md` — the server-side JavaScript counterpart for APIs.
- `languages/javascript/syntax.md` — JSX compiles to plain JavaScript; this is the language underneath.
- `languages/typescript/syntax.md` — generics, unions, and narrowing used by typed React code.
