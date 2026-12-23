---
title: React Syntax
type: framework
status: draft
confidence: medium
sources:
  - https://react.dev/learn
  - https://react.dev/reference/react
  - https://react.dev/blog/2024/12/05/react-19
tags: [frameworks, javascript, react, syntax]
created: 2026-12-23
updated: 2026-12-23
---

# React syntax

React is a JavaScript library for building user interfaces from composable components. Modern React (19.x) means function components and hooks plus JSX — a syntax extension that compiles to function calls (`jsx`/`createElement`). Class components with lifecycle methods are legacy; everything below is current function-component idiom. React is untyped JavaScript by itself; TypeScript (`@types/react`, `@types/react-dom`, `.tsx` files) is a drop-in layer most teams add.

## Brief history / versions

- **2013** — Facebook open-sources React (Jordan Walke, internal since 2011) with JSX and the virtual DOM; the pitch is declarative UI that re-renders on state change.
- **2015–2017** — React 0.14/15: stateless function components, ES6 classes, first `react-router`; React 16 "Fiber" (2017) adds error boundaries, fragments, portals, and a rewritten renderer.
- **2019** — React 16.8 ships **hooks** (`useState`, `useEffect`, …), making function components stateful and class components legacy.
- **2020–2022** — React 17: new JSX transform, no new features; React 18 (2022): concurrent renderer, `createRoot`, automatic batching, `useTransition`, `useDeferredValue`, streaming SSR.
- **2023–2024** — React Server Components (RSC) mature through Next.js App Router; **React 19 stabilizes Dec 5, 2024** with Actions (`useActionState`, `useFormStatus`, `useOptimistic`), `use()`, `ref` as a prop, document metadata.
- **2025** — React Compiler 1.0 (automatic memoization build plugin) reaches production use; routing, data fetching, and SSR live mostly in meta-frameworks (Next.js, React Router, TanStack Start, Expo).

## Feature overview

**Components and rendering** — function components, props (read-only), `children`, fragments `<>…</>`; JSX with `{expr}` interpolation, `className`, `style={{}}`, spread props, `key` for lists; portals (`createPortal`), `lazy()` + `Suspense` for code splitting.

**State and data** — `useState`, `useReducer`, `useContext`, `useRef`, `useMemo`, `useCallback`; effects `useEffect`, `useLayoutEffect`, `useSyncExternalStore`; React 19 `use(promise)` readable in conditionals; custom hooks (`useX`) as the reuse unit.

**Forms, async, errors** — controlled inputs (`value` + `onChange`) vs uncontrolled (`defaultValue`, `FormData`); Actions (`<form action={fn}>`, `useActionState`, `useFormStatus`, `useOptimistic`), transitions, `useDeferredValue`; error and `Suspense` boundaries.

**Tooling and tests** — Vite (SPA) or Next.js/React Router starters (no official CRA anymore); React DevTools, Strict Mode; Vitest + `@testing-library/react` + `user-event`, Playwright for e2e. The package itself has no router, data cache, form library, HTTP client, CSS system, or state manager.

## Outline

- Components and JSX
- Routing
- State and hooks
- Data fetching and persistence
- Forms, validation, and errors
- Async and concurrency
- Testing
- Unique-syntax / API cheat sheet and pitfalls

## Components and JSX

```jsx
// App.jsx — function components; props are read-only inputs
function Greeting({ name, excited = false }) {         // destructured props + default
  return <h1>Hello, {name}{excited ? "!" : ""}</h1>;
}
function Badge({ label }) { return <span className="badge">{label}</span>; }
export default function App({ isAdmin }) {
  return (<>
    <Greeting name="Ada" excited />                    {/* fragment; boolean prop shorthand */}
    {["a", "b"].map((x) => <p key={x}>{x}</p>)}        {/* key is stable identity */}
    {isAdmin ? <Badge label="admin" /> : <p>Member</p>} {/* ternary, not 0 && <Badge /> */}
  </>);
}
// main.jsx (React 19): createRoot(document.getElementById("root")).render(<App />);
```

## Routing

React ships no router. A framework (Next.js, React Router framework mode) gives file-based routes, loaders, and SSR; a plain SPA adds React Router v7 (import from `react-router`).

```jsx
import { BrowserRouter, Routes, Route, Link, useParams } from "react-router";
function UserPage() { const { id } = useParams(); return <h2>User {id}</h2>; } // params are strings
function Router() {
  return (<BrowserRouter>
    <nav><Link to="/users/1">User 1</Link></nav>
    <Routes>
      <Route path="/users/:id" element={<UserPage />} />
      <Route path="*" element={<NotFound />} />        {/* catch-all */}
    </Routes>
  </BrowserRouter>);
}
// Next.js App Router maps folders to URLs instead: app/users/[id]/page.jsx
```

## State and hooks

```jsx
import { useState, useReducer, useEffect, useRef, createContext, useContext } from "react";
function Counter() {
  const [count, setCount] = useState(0);              // state is per component instance
  const total = count * 2;                            // derived in render — no effect, no state
  return <button onClick={() => setCount((c) => c + 1)}>{count} / {total}</button>;
}
const ThemeContext = createContext("light");          // context: avoids prop drilling
function Toolbar() { return <button>{useContext(ThemeContext)}</button>; }
function useWindowWidth() {                           // custom hook: name starts with "use"
  const [width, setWidth] = useState(() => window.innerWidth); // lazy initializer
  useEffect(() => {
    const onResize = () => setWidth(window.innerWidth);
    window.addEventListener("resize", onResize);
    return () => window.removeEventListener("resize", onResize); // cleanup, [] = subscribe once
  }, []);
  return width;
}
// useReducer for state machines: const [items, dispatch] = useReducer(reducer, []); dispatch({ type: "add", text: "x" })
// useRef for DOM/mutable boxes: const ref = useRef(null); <input ref={ref} />; .current changes without a re-render
```

## Data fetching and persistence

```jsx
import { use, useEffect, useState } from "react";
function UserProfile({ userPromise }) {               // React 19 use(): unwraps a promise
  const user = use(userPromise);                      // suspends; rejection hits an error boundary
  return <h2>{user.name}</h2>;
}
// <Suspense fallback={<p>Loading…</p>}><UserProfile userPromise={getUser(1)} /></Suspense>
function UserCard({ id }) {                           // without Suspense: effect + abort + cleanup
  const [user, setUser] = useState(null);
  useEffect(() => {
    const controller = new AbortController();
    fetch(`/api/users/${id}`, { signal: controller.signal })
      .then((r) => (r.ok ? r.json() : Promise.reject(new Error(`HTTP ${r.status}`))))
      .then(setUser).catch((err) => { if (err.name !== "AbortError") console.error(err); });
    return () => controller.abort();                  // cancels stale request on id change/unmount
  }, [id]);
  return <p>{user ? user.name : "Loading…"}</p>;
}
// Persisted state: useState(() => localStorage.getItem("theme") ?? "light") + effect to write back
```

## Forms, validation, and errors

```jsx
import { useActionState } from "react";
async function createUser(prevState, formData) {       // React 19 Action: (prevState, FormData)
  const name = String(formData.get("name") ?? "").trim();
  if (!name) return { error: "Name is required" };
  const res = await fetch("/api/users", { method: "POST", headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ name }) });
  if (!res.ok) return { error: `Server rejected the request (${res.status})` };
  return { user: await res.json(), error: null };      // returned value becomes the new state
}
export function UserForm() {
  const [state, formAction, isPending] = useActionState(createUser, { error: null });
  return (
    <form action={formAction}>                         {/* React handles pending + reset */}
      <input name="name" aria-label="Name" />
      <button disabled={isPending}>{isPending ? "Saving…" : "Save"}</button>
      {state.error && <p role="alert">{state.error}</p>}
    </form>
  );
}
```

- **Controlled input:** `<input value={email} onChange={(e) => setEmail(e.target.value)} />`, with validation computed in render. **Server-side validation is still mandatory** — client checks are UX, not security.
- **Error boundaries** catch render/lifecycle errors and are the one remaining class-component API; use `react-error-boundary` (`<ErrorBoundary fallback={…}>`) or a framework error route. Event-handler and async errors are not caught — keep them in state.

## Async and concurrency

```jsx
import { useOptimistic, useTransition, useState } from "react";
function Tabs({ tabs }) {                              // non-urgent update keeps typing responsive
  const [tab, setTab] = useState(tabs[0]);
  const [isPending, startTransition] = useTransition();
  return <TabsView tab={tab} pending={isPending} onSelect={(t) => startTransition(() => setTab(t))} />;
}
function MessageList({ messages, send }) {             // optimistic UI before server confirms
  const [optimistic, addOptimistic] = useOptimistic(messages, (s, text) => [...s, { text }]);
  async function onSubmit(formData) {
    addOptimistic(formData.get("text"));
    await send(formData.get("text"));                  // real state via props; reverts on error
  }
  return (<form action={onSubmit}><input name="text" />
    {optimistic.map((m, i) => <p key={i}>{m.text}</p>)}</form>);
}
// useDeferredValue(query): keep input instant, render a stale list while new results compute
```

- Concurrent rendering can interrupt and restart a render; **renders must be pure** (no mutation or side effects in render bodies). Use `Promise.all` for independent requests; avoid waterfalls.

## Testing

```jsx
// UserForm.test.jsx — Vitest + Testing Library: assert on what the user sees
import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";
import { UserForm } from "./UserForm.jsx";
test("shows a server error after submit", async () => {
  vi.stubGlobal("fetch", vi.fn().mockResolvedValue({ ok: false, status: 500 })); // mock at network
  render(<UserForm />);
  await userEvent.type(screen.getByRole("textbox", { name: /name/i }), "Ada");
  await userEvent.click(screen.getByRole("button", { name: /save/i }));
  expect(await screen.findByRole("alert")).toHaveTextContent(/server rejected/i);
});
```

- Query by role/label (`getByRole`, `findByRole`), not by class or test id; `@testing-library/jest-dom` adds `toHaveTextContent`; `findBy*`/`waitFor` handle async UI, MSW or `vi.stubGlobal` mocks the network, Playwright covers e2e.

## Unique-syntax / API cheat sheet

| Feature | Syntax | Note |
|---|---|---|
| Component | `function Card({ title }) { return <h2>{title}</h2> }` | capitalized name; returns JSX |
| Fragment / interpolation | `<>…</>`, `<p>{user.name}</p>` | expressions only inside braces |
| Conditional render | `{ok ? <A /> : <B />}`, `{ok && <A />}` | `{0 && <A />}` renders `0` — guard with `> 0` |
| List + key | `items.map(i => <Li key={i.id} />)` | key is identity, not an array index |
| State | `const [x, setX] = useState(init)` | setter re-renders; never mutate; `setX(prev => …)` for dependent updates |
| Reducer | `const [s, dispatch] = useReducer(r, init)` | events as actions |
| Effect | `useEffect(() => { …; return cleanup }, [deps])` | for external systems, not derived state |
| Ref / context | `useRef(null)`, `createContext` + `useContext` | mutable box / avoids prop drilling |
| `use(promise)` | `const data = use(promise)` | React 19; allowed in conditionals; needs Suspense |
| Action form | `<form action={fn}>` + `useActionState(fn, init)` | React 19; `[state, action, pending]`, resets uncontrolled fields |
| Optimistic UI | `useOptimistic(state, update)` | React 19; reverts when the action settles |
| Transition / deferred | `useTransition()`, `useDeferredValue(v)` | non-urgent updates and stale renders |
| Error boundary / memo | `<ErrorBoundary fallback={…}>`, `memo`, `useMemo` | library-defined / profiling tools (Compiler reduces the need) |

## Deliberately missing

- No router, data cache, SSR runtime, HTTP client, form library, validation schema, or CSS approach — all live in frameworks or libraries.
- No signals or fine-grained reactivity: a state update re-renders that component and its subtree; no official two-way binding.
- No template language or directives: JSX is JavaScript expressions, so conditions and loops are plain JS.
- No built-in error-boundary function component; no built-in test runner or browser automation.

## Pitfalls worth internalizing

- **Don't mutate state.** `user.name = "x"` or `items.push(x)` keeps the same reference; create new objects/arrays (`{...user, name}`).
- **Keys are identity.** Array index as `key` on reorderable lists attaches state to the wrong row; use an id.
- **Rules of Hooks.** Call hooks only at the top level of components/custom hooks — never in loops, conditions, or after early returns.
- **Effects are not for everything.** Derive values in render, respond to events in handlers; use effects only to sync with external systems. Missing deps cause stale closures (`exhaustive-deps`), and Strict Mode runs effects twice in dev so cleanup must undo setup.
- **Context re-renders every consumer.** Split contexts by update frequency; use a store when values change often. Sequential `await`s in effects create request waterfalls — use `Promise.all`.
- **`use` caches nothing and async errors escape boundaries.** The promise cache must be app-level (TanStack Query, framework loaders, React's cache APIs); event-handler and effect errors are not caught by error boundaries — keep them in state or use framework error UI.
- **RSC vs client components.** In Next.js App Router, client components need `"use client"`; server components cannot use hooks or state.
