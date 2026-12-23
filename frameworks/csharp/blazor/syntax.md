---
title: Blazor Syntax
type: framework
status: draft
confidence: medium
sources:
  - https://learn.microsoft.com/en-us/aspnet/core/blazor/
  - https://learn.microsoft.com/en-us/aspnet/core/blazor/components/render-modes
  - https://learn.microsoft.com/en-us/aspnet/core/blazor/javascript-interoperability/
tags: [frameworks, csharp, blazor, syntax]
created: 2026-12-23
updated: 2026-12-23
---

# Blazor syntax

Blazor is ASP.NET Core's component framework for interactive web UIs written in C#/.NET instead of a JavaScript SPA. Components are `.razor` files compiled to .NET classes; a render mode chooses whether they run statically, on the server over a SignalR circuit, or in the browser via WebAssembly. Blazor itself is C#/.NET — JavaScript appears only at the interop boundary.

## Brief history

- **2018–2019** — Razor Components experiments; Blazor Server ships in ASP.NET Core 3.0, running components on the server over SignalR.
- **2020–2022** — Blazor WebAssembly 3.2 runs .NET in the browser; Blazor Hybrid arrives via MAUI; .NET 6/7 add WASM AOT, `ErrorBoundary`, and closer Server/WASM parity.
- **2023 (.NET 8)** — the unified **Blazor Web App** template with render modes (Static SSR, Interactive Server, Interactive WebAssembly, Interactive Auto), streaming rendering, enhanced navigation/forms, `QuickGrid`; .NET 10 LTS continues refinement of the same model.

## Feature overview

- **Components** — `.razor` files with HTML + `@code`, parameters, cascading values, templated components (`RenderFragment`), lifecycle hooks, `@key`/`@ref`, layouts and sections.
- **Render modes** — `Static` (SSR only), `InteractiveServer` (SignalR circuit), `InteractiveWebAssembly` (browser), `InteractiveAuto` (Server first, then WASM once downloaded); per component, page, or globally.
- **UI plumbing and hosting** — routing (`@page`, `Router`), `EditForm` + validation, `AuthorizeView`/`[Authorize]`, `NavigationManager`, `IJSRuntime`; Blazor Web App, standalone WASM/PWA, Blazor Hybrid (MAUI, WPF, Windows Forms); bUnit and Playwright for tests.

## Outline

Components → render modes/hosting → DI/config → routing/layouts → events/binding/forms → data/errors → lifecycle/async/state → JS interop → testing → cheat sheet → deliberately missing → pitfalls.

## Component and page

```razor
@page "/orders/{Id:guid}"                    @* route template with a guid constraint *@
@inject IOrderService Orders
@rendermode InteractiveServer
<h1>Order @order?.Customer</h1>
<button class="btn" @onclick="() => shipped = !shipped" disabled="@shipped">Toggle shipped</button>
@code {
    [Parameter] public Guid Id { get; set; }                // passed by the router
    private Order? order;
    private bool shipped;
    protected override async Task OnInitializedAsync()
        => order = await Orders.FindAsync(Id);              // runs during prerender and again once interactive
}
```

## Render modes and app wiring

```csharp
// Program.cs (server project)
builder.Services.AddRazorComponents()
    .AddInteractiveServerComponents()                // SignalR circuit
    .AddInteractiveWebAssemblyComponents();          // downloads the WASM client
app.MapStaticAssets();
app.MapRazorComponents<App>().AddInteractiveServerRenderMode().AddInteractiveWebAssemblyRenderMode();
```
```razor
@* App.razor — default render mode at the Routes level; override per page or component *@
<HeadOutlet @rendermode="InteractiveServer" />
<Routes @rendermode="InteractiveAuto" />   @* Server first; WASM after the runtime downloads *@
<script src="_framework/blazor.web.js"></script>
```

## DI and configuration

```razor
@inject IOptions<PaymentOptions> Options
@inject PersistentComponentState State   @* carry prerendered data into the interactive render *@
@code {
    [Inject] private ILogger<Orders> Log { get; set; } = default!;   // property injection in code-behind
    protected override void OnInitialized() => Log.LogInformation("Retries: {R}", Options.Value.Retries);
}
```

Lifetimes differ by host: in Interactive Server a **scoped** service lives for the circuit (one user session, not one request); in WebAssembly registered services behave as app-wide singletons. Register shared contracts in both `Program.cs` files and use `IDbContextFactory<T>` instead of a long-lived scoped `DbContext`.

## Routing and layouts

```razor
@page "/orders"
@layout MainLayout
@attribute [Authorize(Policy = "orders:read")]
@* App.razor / Routes.razor *@
<Router AppAssembly="typeof(Program).Assembly">
    <Found Context="routeData"><AuthorizeRouteView RouteData="routeData" DefaultLayout="typeof(MainLayout)" /></Found>
    <NotFound><p>No such page.</p></NotFound>
</Router>
```

Programmatic navigation uses `NavigationManager.NavigateTo("/orders?page=2")`; `Router.OnNavigateAsync` acts as a navigation guard (redirect to login when unauthorized).

## Events, binding, forms, and validation

```razor
<EditForm Model="model" OnValidSubmit="Save" FormName="create-order">
    <DataAnnotationsValidator /> <ValidationSummary />
    <InputText @bind-Value="model.Customer" @bind:after="OnCustomerChanged" />
    <ValidationMessage For="() => model.Customer" />
    <button type="submit">Create</button>
</EditForm>
@code {
    [SupplyParameterFromForm] private CreateOrderRequest model { get; set; } = new();
    private async Task Save() => await Orders.CreateAsync(model);
    private Task OnCustomerChanged() => Task.CompletedTask;
}
```

`@bind` defaults to `onchange`; use `@bind:event="oninput"` for keystroke updates and `@bind:after` for async follow-up work. `[SupplyParameterFromForm]` binds posted form fields during static SSR and interactive forms.

## Data access and error handling

```razor
<ErrorBoundary @ref="boundary">
    <ChildContent><OrderEditor OrderId="Id" /></ChildContent>
    <ErrorContent Context="ex">Something went wrong: @ex.Message</ErrorContent>
</ErrorBoundary>
@code {
    private ErrorBoundary? boundary; private async Task LoadAsync()
    {
        try { order = await Http.GetFromJsonAsync<Order>($"/api/orders/{Id}"); }
        catch (HttpRequestException ex) { loadError = ex.StatusCode == HttpStatusCode.NotFound ? "Not found" : "Unavailable"; }
    }
}
```

Map API `ValidationProblemDetails` into an `EditContext` via `ValidationMessageStore` and call `NotifyValidationStateChanged()`; error boundaries catch render/lifecycle exceptions, not failures thrown inside event handlers.

## Lifecycle, async, and state

- `OnInitializedAsync`/`OnParametersSetAsync` run before first render and when parameters change; `OnAfterRenderAsync(firstRender)` runs after the DOM exists — the only safe place for JS interop.
- Circuit events are serialized on the UI thread: use `await InvokeAsync(StateHasChanged)` for updates from timers/background tasks, and `IDisposable`/`IAsyncDisposable` to cancel timers and unsubscribe (leaked subscriptions keep circuits alive).
- Static SSR pages with async data can add `[StreamRendering]`; `@key` on list items preserves component instances across re-renders; `PersistentComponentState` avoids fetching prerendered data twice.

## JavaScript interop (second language)

```razor
@inject IJSRuntime JS
@code {
    private IJSObjectReference? map;
    protected override async Task OnAfterRenderAsync(bool firstRender)
    {
        if (firstRender) map = await JS.InvokeAsync<IJSObjectReference>("import", "./Components/Map.razor.js");
    }
    private async Task ShowMap() => await map!.InvokeVoidAsync("init", "map", 51.5, -0.1);
    public async ValueTask DisposeAsync() { if (map is not null) await map.DisposeAsync(); }
    [JSInvokable] public Task OnMapClick(double lat, double lng) => InvokeAsync(() => { Lat = lat; Lng = lng; StateHasChanged(); });
}
```
```js
// Map.razor.js — colocated ES module; browser APIs and existing JS libraries stay in JavaScript
export function init(id, lat, lng) { const map = L.map(id).setView([lat, lng], 12); /* Leaflet, etc. */ }
```

## Testing

```csharp
[Fact]   // E2E with Microsoft.Playwright against a running or WebApplicationFactory-hosted app
public async Task Create_order_round_trip()
{
    await Page.GotoAsync("http://localhost:5000/orders/new");
    await Page.GetByLabel("Customer").FillAsync("Ada");
    await Page.GetByRole(AriaRole.Button, Name = "Create").ClickAsync();
    await Expect(Page.GetByRole(AriaRole.Heading, Name = "Order Ada")).ToBeVisibleAsync();
}
```

For component-level tests use **bUnit** (`RenderComponent<Orders>(p => p.Add(c => c.Id, id))`, `WaitForAssertion`, `JSInterop.Mode = JSRuntimeMode.Loose`); mock browser interop rather than asserting on a real SignalR circuit.

## Unique-syntax / API cheat sheet

| Feature | Syntax | Note |
|---|---|---|
| Route | `@page "/orders/{Id:guid}"` | constraints; `{Slug?}`, `{*Path}` catch-all |
| Render mode | `@rendermode InteractiveServer` | or `InteractiveWebAssembly`, `InteractiveAuto`; set once |
| Event / binding | `@onclick="OnClick"`; `@bind-Value="model.Customer"` / `@bind:after` | onchange by default; `@bind:event="oninput"` |
| Key / prerender | `@key="order.Id"`; `PersistentComponentState` | preserve instances; `PersistAsJson`/`TryTakeFromJson` |
| Form | `<EditForm Model="...">` + `<DataAnnotationsValidator />` | `OnValidSubmit`/`OnInvalidSubmit`; `[SupplyParameterFromForm]` |
| JS interop | `JS.InvokeVoidAsync` / `[JSInvokable]` | call in `OnAfterRenderAsync`, not during prerender |

## Deliberately missing

- No direct DOM access from C#; DOM/browser APIs require JavaScript interop.
- No request-scoped server services in Server mode (scope = circuit) and no per-request scope in WebAssembly.
- No built-in Flux/Redux-style state library; state is component state, cascading values, or your own store service.
- No real threads in WebAssembly (use Web Workers via interop); no interactive UI for Static SSR pages.

## Pitfalls worth internalizing

- **Prerendering runs code twice** — `OnInitializedAsync` executes on the server prerender and again once interactive; guard side effects and use `PersistentComponentState`.
- **Scoped services in Server live for the circuit** — a scoped `DbContext` can be hours old; use `IDbContextFactory<T>` per operation.
- **Circuit scale** — every interactive Server user holds state in memory; plan a SignalR backplane/Azure SignalR and sticky sessions, and handle reconnection.
- **JS interop before the DOM** — calls during prerender fail or do nothing; wait for `OnAfterRenderAsync(firstRender)` and dispose module references.
- **Missing disposal** — leaked timers/event subscriptions keep circuits alive and burn memory.
- **`@bind` granularity** — default `onchange` only fires on blur/enter; use `@bind:event="oninput"` for live updates.
- **Render mode is fixed per component and error boundaries are not catch-alls** — moving between Server and WASM loses local state; event-handler exceptions need try/catch, and heavy sync work blocks the circuit/UI thread.
