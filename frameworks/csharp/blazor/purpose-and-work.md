---
title: Blazor Purpose and Work
type: framework
status: draft
confidence: medium
sources:
  - https://learn.microsoft.com/en-us/aspnet/core/blazor/
  - https://learn.microsoft.com/en-us/aspnet/core/blazor/components/render-modes
  - https://learn.microsoft.com/en-us/aspnet/core/blazor/hosting-models
tags: [frameworks, csharp, blazor, purpose]
created: 2026-12-23
updated: 2026-12-23
---

# Blazor — purpose and work

## What it is / purpose

Blazor is the component-based UI framework for ASP.NET Core. It lets teams write interactive web interfaces in C# and HTML/Razor instead of TypeScript + React/Angular/Vue, with components compiled to normal .NET classes.

Its purpose is to keep the whole application — domain logic, services, validation, and UI — in one language and one build/test toolchain, while letting the deployment model follow the page: static server-rendered HTML where interactivity is unnecessary, a SignalR-connected server session where the full .NET server runtime is useful, or a WebAssembly client where the UI must run in the browser without a circuit.

## How it works

### Architecture

- **Components** — `.razor` files contain markup, directives, and a `@code` block. The Razor compiler emits a C# class that builds a render tree (component instances, elements, attributes, text). Components compose through parameters, `ChildContent`, cascading values, and layouts.
- **Renderer** — the same component model runs under different renderers: the **Static SSR** renderer (server produces HTML per request), the **Interactive Server** renderer (server holds a component graph and sends diffs over a SignalR circuit), and the **WebAssembly** renderer (browser holds the graph and runs .NET on WASM). The renderer owns rendering, diffing, and dispatching events back into component methods.
- **Render modes** — .NET 8+ Blazor Web App decides per page, component, or globally: `InteractiveServer`, `InteractiveWebAssembly`, `InteractiveAuto` (Server first, switch to WASM once downloaded), or Static SSR. Prerendering renders the component once on the server before interactivity starts.
- **Hosting** — Blazor Web App (ASP.NET Core server + optional `.Client` WASM project), standalone Blazor WebAssembly (static files + optional PWA), and Blazor Hybrid (components embedded in a MAUI/WPF/Windows Forms shell, rendered natively).
- **DI and config** — the same ASP.NET Core container/config/options system; `@inject` or `[Inject]` resolves services. Scopes are renderer-specific, not HTTP-request-specific.

### Request / render lifecycle

1. The browser requests a URL; ASP.NET Core routing selects a page component by `@page` template.
2. Static SSR renders the component tree to HTML and the server returns a complete page (good for SEO and first paint). If prerendering is on, interactive modes do this step too.
3. The browser loads `blazor.web.js`; for Server mode it opens a WebSocket (SignalR) circuit; for WASM it downloads the runtime and app DLLs (or pulls them from a CDN/cache).
4. The renderer instantiates the component graph, runs `OnInitialized`/`OnInitializedAsync`, then `OnParametersSet`, and renders again.
5. User events (`@onclick`, input changes, form submits) are dispatched to the renderer; the component's handler runs, state changes, and the renderer diffs the tree and patches the DOM.
6. `OnAfterRender`/`OnAfterRenderAsync` runs after DOM updates; this is where JS interop and focus/scroll work happen.
7. Navigation via `NavigationManager` re-runs routing in place; on dispose, `IDisposable`/`IAsyncDisposable` clean up subscriptions and timers, and a Server circuit is released or kept until timeout.

### Core building blocks

| Block | Role |
|---|---|
| `.razor` component | Markup + directives + `@code` class; the unit of composition |
| `@page` + `Router` | URL-to-component mapping, route constraints, `AuthorizeRouteView` |
| Parameters / cascading values | Parent-to-child data flow and tree-wide ambient values |
| Renderer + render modes | Static SSR, Interactive Server (circuit), Interactive WebAssembly, Auto |
| `EditForm` + `EditContext` | Form model, field components, validation messages |
| `NavigationManager` | Programmatic navigation and base URL handling |
| `IJSRuntime` | JS interop boundary for browser APIs and existing JS libraries |
| `ErrorBoundary` | Component subtree error UI |
| `PersistentComponentState` | Carry prerendered state into the interactive render |
| `AuthenticationStateProvider` | Auth state for `AuthorizeView`, `[Authorize]`, and policies |

## Key concepts

- **Render mode is the architecture decision.** Static SSR is cheapest and works without JS; Interactive Server keeps state on the server with a persistent connection; WebAssembly pushes runtime and data work to the client; Auto starts on Server and migrates to WASM.
- **Component scope != request scope.** Server scoped services live as long as the circuit; WASM services are effectively singletons.
- **Same component, different host.** A component can render statically, interactively, in Hybrid, or in tests; avoid host-specific assumptions in shared component libraries.
- **Prerendering is double execution.** Lifecycle code runs once for prerender and again when interactive; state handoff uses `PersistentComponentState`.
- **JS interop is an edge, not the core.** Use it for DOM/browser APIs and existing JS libraries; keep business logic and state in C#.

## Second language: JavaScript interop

Blazor itself is C#/.NET — components, routing, validation, DI, and state are all .NET. JavaScript is available through interop (`IJSRuntime`, colocated `.razor.js` ES modules, `[JSInvokable]`) for two specific reasons: **browser APIs that have no .NET equivalent** (geolocation, canvas, IndexedDB, IntersectionObserver, clipboard, drag/drop) and **existing JavaScript libraries** (Leaflet, Chart.js, Stripe Elements, editors) that a team does not want to rewrite. Interop calls cross a serialization boundary and must wait until the DOM exists, so it is used at the edges, not as the application's primary language.

## Typical stack & ecosystem

- **Templates** — Blazor Web App (SSR + Server + WASM client), Blazor WebAssembly Standalone/PWA, Blazor Hybrid with .NET MAUI, WPF, or Windows Forms.
- **UI libraries** — MudBlazor, Fluent UI Blazor, Radzen, Telerik/DevExpress/Syncfusion (commercial), `QuickGrid` for tabular data.
- **State/forms** — component state, cascading values, `Fluxor` (Redux-style), `EditForm` + DataAnnotations or FluentValidation.
- **Backend integration** — `HttpClient` for APIs; in-process services for Server; gRPC-Web; SignalR; EF Core via `IDbContextFactory`.
- **Testing** — bUnit for components, xUnit/NUnit + Playwright for E2E, `WebApplicationFactory` for hosting.
- **Hosting** — Azure App Service/Container Apps/Static Web Apps, any reverse proxy that supports WebSockets for Server mode.

## Deployment / runtime model

- **Blazor Web App** deploys as one ASP.NET Core app; the WASM client assets are published alongside it and served as static files (`MapStaticAssets`, fingerprinting, compression).
- **Standalone WASM/PWA** is static files on a CDN or Static Web Apps; no server runtime, offline caching via service worker, API calls are cross-origin unless proxied.
- **Blazor Server / Interactive Server** requires WebSockets (or fallback long polling), sticky sessions when scaled without a backplane, and a SignalR backplane (Azure SignalR Service, Redis) for multi-instance deployments. Circuits time out after disconnection and in-memory state is lost.
- **Blazor Hybrid** ships as a native app (MAUI/WPF/Windows Forms) with a WebView; components run in the app process with full .NET access.
- LTS releases (.NET 8, .NET 10) are the supported baselines; WASM AOT/trimming reduces download-execution cost at the price of publish time and size.

## How it compares to siblings

Against **ASP.NET Core MVC/Razor Pages**, Blazor replaces per-page controllers/views with reusable stateful components, but costs a renderer, a SignalR circuit (Server), or a WASM download. Against **React/Angular/Vue + an ASP.NET Core API**, Blazor removes the second language and the client API contract duplication, at the price of a smaller component ecosystem and a browser runtime that is heavier than a tuned JS bundle. Against **ServiceStack**, Blazor is a pure UI layer; ServiceStack can expose its typed API and AutoQuery/Blazor components beneath a Blazor front end, but nothing in Blazor depends on it.

## Dependencies and machine requirements

- **Runtime/toolchain** — .NET SDK 8.0+ (LTS 8/10 recommended; Blazor is part of ASP.NET Core, so there is no separate runtime install); target `net8.0`/`net9.0`/`net10.0`. The `.Client` WASM project uses `Microsoft.NET.Sdk.BlazorWebAssembly`; Blazor Hybrid needs a MAUI workload (`dotnet workload install maui`) or WPF/WinForms on Windows. Visual Studio, Rider, or VS Code are optional editors.
- **Framework packages** — `Microsoft.AspNetCore.Components.Web`, `...WebAssembly`, and `...WebAssembly.Authentication` come from the shared framework/NuGet; `blazor.web.js` is served by the host. WASM AOT/trimming requires `RunAOTCompilation` plus the `wasm-tools` workload (`dotnet workload install wasm-tools`). Optional/test packages: bUnit, `Microsoft.Playwright`, and a SignalR backplane package (e.g., Azure SignalR) for scaled Server mode.
- **Server/browser** — Static SSR needs only the ASP.NET Core host. Interactive Server requires WebSockets (long-polling/SSE fallback) and a modern browser; WebAssembly requires WebAssembly support in an evergreen browser plus static hosting/CDN; Hybrid needs the platform WebView (WebView2 on Windows, MAUI WebView on mobile/macOS).
- **External services** — none for Static SSR. Interactive apps typically call an API or, in Server mode, use EF Core against SQL Server/PostgreSQL/SQLite directly; Redis/Azure SignalR plus sticky sessions is needed for multi-instance Server circuits; no queue is required.
- **Dev machine (guidance, workload-dependent)** — 8 GB RAM minimum, 16 GB recommended (IDE + browser + WASM builds); WASM AOT publish is CPU- and memory-heavy (8+ GB RAM, several minutes); 4+ GB free disk for SDK/workloads and build output.
- **Production sizing (guidance)** — Web App baseline 256–512 MB RAM; Server mode must budget memory per active circuit (tens of KB at idle, hundreds of KB to MBs with component state) and per-user CPU, so sizing depends on concurrent users. WASM is static hosting with a ~1–3 MB compressed download (larger with AOT); enable gzip/brotli.
- **OS/architecture/servers** — server side: Windows/macOS/Linux (x64/ARM64), Kestrel or Kestrel-in-container, IIS, or Nginx/Caddy with WebSockets and proxy timeouts configured. Hybrid: MAUI targets Android/iOS/macOS/Windows; WPF/WinForms are Windows-only. Linux hosts still need ICU (`libicu`) unless invariant globalization is set.
- **Caveats** — NativeAOT does not apply to Blazor Web App/Server/WASM hosts (WASM uses its own AOT/trimming); Server circuits depend on a stable WebSocket path (proxies, load balancers, idle timeouts); IIS/Nginx must forward WebSockets and long timeouts.

## Related notes

- `frameworks/csharp/blazor/syntax.md` — components, render modes, forms, interop, and testing.
- `frameworks/csharp/blazor/strengths-and-weaknesses.md` — where Blazor fits and where it bites.
- `frameworks/csharp/aspnet-core/purpose-and-work.md` — the host, middleware, and DI plumbing Blazor runs on.
- `languages/csharp/syntax.md` — language syntax used in components.
