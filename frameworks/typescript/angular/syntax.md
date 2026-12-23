---
title: Angular Syntax
type: framework
status: draft
confidence: medium
sources:
  - https://angular.dev/guide/signals
  - https://angular.dev/guide/components
  - https://angular.dev/roadmap
tags: [frameworks, typescript, angular, syntax]
created: 2026-12-23
updated: 2026-12-23
---

# Angular syntax

Angular is an application framework for building large single-page apps, and since v2 it is written and consumed in TypeScript: decorators (`@Component`, `@Injectable`), constructor or `inject()` DI, RxJS where you want streams, and templates compiled by the framework's own compiler. Modern Angular (17–20) has moved to **standalone components** (no NgModules needed), **signals** for fine-grained reactivity, built-in control flow (`@if`, `@for`, `@defer`), and optional **zoneless change detection**. The examples below target Angular 20 (2025) with standalone components, signals, and functional DI; class-based decorators remain valid, so you will still meet them in existing code.

## Brief history / versions

- **2010–2013** — AngularJS (1.x): two-way binding, `$scope`, directives, dependency injection; hugely popular, later superseded.
- **2016** — Angular 2 rewrite: TypeScript, components, decorators, RxJS, Ahead-of-Time compilation; not backward compatible with 1.x.
- **2017–2021** — v4–v12: CLI, NgModules, `HttpClient`, router guards, Ivy renderer (v9), strict mode by default (v12).
- **2022–2023** — v14–v17: standalone components (v14 preview → v17 default), signals (v16), new control flow `@if`/`@for`/`@defer` and `inject()` as the preferred DI style (v17).
- **2024** — v18: zoneless change detection experimental, `httpResource`, function-based guards/interceptors, Material 3.
- **2025** — v20: signals stable as the primary reactivity model, `effect`/`linkedSignal`/`resource`, zoneless change detection stable, standalone is the only style for new code; NgModules are legacy-interop only.
- **Today** — Angular is the "batteries-included" TypeScript SPA framework; TypeScript is mandatory, not optional.

## Feature overview

**Components and templates**
- Standalone components (`@Component({ imports: [...] })`), `input()`/`output()`/`model()` signal-based I/O, `viewChild()` queries
- Templates with built-in control flow: `@if`, `@for (item of items; track item.id)`, `@switch`, `@defer`
- Content projection with `<ng-content>`, host bindings, `host: {}` metadata

**Reactivity**
- Signals: `signal()`, `computed()`, `effect()`, `linkedSignal()`, `resource()` for async loading
- RxJS `Observable`s for streams and events; `toSignal()` / `rxResource()` bridge the two worlds
- Change detection: zone.js (classic) or zoneless (`provideZonelessChangeDetection()`, stable in v20)

**DI, routing, forms**
- `inject(Service)` and constructor injection; `providedIn: 'root'` tree-shakable providers; `InjectionToken` for config
- Functional router: `provideRouter(routes)`, `withComponentInputBinding()`, `CanActivateFn` guards, `ResolveFn`
- Forms: `ReactiveFormsModule` (typed `FormGroup`/`FormControl`, strongly recommended) and template-driven `FormsModule`

**Tooling and delivery**
- CLI (`ng new`, `ng generate`, `ng build`), Vite-based dev server (v17+), esbuild builder
- `HttpClient` with typed `get<T>()` + interceptors (`HttpInterceptorFn`), SSR/prerender, i18n, animations
- Testing: Jasmine/Karma default in older versions, Vitest supported in v20+, Playwright/Jest options via `ng new` schematics; TestBed

**Deliberately missing**
- No official full-stack meta-framework: Angular is the client; routing, data loading, and SSR are part of Angular itself (`@angular/ssr`), there is no "AngularKit" by the core team.
- No untyped template freedom — templates are type-checked (`strictTemplates`), and TypeScript is required.

## Outline

- Bootstrap and standalone components
- Signals and template control flow
- Inputs, outputs, and DI
- Routing and guards
- Data: `HttpClient` and `resource()`
- Forms and validation
- Errors and async
- Testing
- Unique-syntax / API cheat sheet
- Pitfalls

## Bootstrap and standalone components

```ts
// main.ts — standalone bootstrap, no AppModule
import { bootstrapApplication } from "@angular/platform-browser";
import { provideRouter } from "@angular/router";
import { provideHttpClient, withInterceptors } from "@angular/common/http";
import { AppComponent } from "./app/app.component";
import { routes } from "./app/app.routes";
import { authInterceptor } from "./app/auth.interceptor";

bootstrapApplication(AppComponent, {
  providers: [
    provideRouter(routes),
    provideHttpClient(withInterceptors([authInterceptor])),
  ],
});
```

```ts
// app.component.ts — standalone component; imports are explicit per component
import { Component, signal } from "@angular/core";
import { RouterOutlet } from "@angular/router";
import { UserListComponent } from "./users/user-list.component";

@Component({
  selector: "app-root",
  imports: [RouterOutlet, UserListComponent],   // no NgModule; templates see these symbols
  template: `<h1>Users</h1><app-user-list /><router-outlet />`,
})
export class AppComponent {}
```

## Signals and template control flow

```ts
// users/user-list.component.ts
import { Component, computed, signal } from "@angular/core";
import { User } from "./user.model";

@Component({
  selector: "app-user-list",
  imports: [],
  template: `
    <input (input)="query.set($any($event.target).value)" placeholder="Search" />
    <p>{{ filtered().length }} of {{ users().length }}</p>
    @if (filtered().length === 0) {
      <p>No users match.</p>
    } @else {
      <ul>
        @for (user of filtered(); track user.id) {
          <li>{{ user.name }} — {{ user.email }}</li>
        } @empty {
          <li>Nothing yet</li>
        }
      </ul>
    }
  `,
})
export class UserListComponent {
  users = signal<User[]>([
    { id: 1, name: "Ada", email: "ada@example.com" },
    { id: 2, name: "Linus", email: "linus@example.com" },
  ]);
  query = signal("");

  // computed is lazy and memoized; reading users()/query() registers dependencies
  filtered = computed(() =>
    this.users().filter((u) => u.name.toLowerCase().includes(this.query().toLowerCase())),
  );
}
```

## Inputs, outputs, and DI

```ts
// user-card.component.ts — signal inputs/outputs replace @Input/@Output decorators
import { Component, input, output, inject } from "@angular/core";
import { UsersService } from "./users.service";

@Component({
  selector: "app-user-card",
  template: `<button (click)="select()">{{ user().name }}</button>`,
})
export class UserCardComponent {
  user = input.required<User>();          // required signal input
  selected = output<User>();              // emits to (selected)="onSelected($event)"
  private users = inject(UsersService);   // preferred over constructor injection

  select() {
    this.users.markSelected(this.user().id);
    this.selected.emit(this.user());
  }
}

// users/users.service.ts — providedIn root = singleton, tree-shakable, no module wiring
import { Injectable, inject } from "@angular/core";
import { HttpClient } from "@angular/common/http";
import { Observable } from "rxjs";

@Injectable({ providedIn: "root" })
export class UsersService {
  private http = inject(HttpClient);
  private readonly base = "/api/v1/users";

  list(): Observable<User[]> { return this.http.get<User[]>(this.base); }
  markSelected(id: number) { /* local state or PATCH */ }
}
```

## Routing and guards

```ts
// app.routes.ts — route config with lazy loading and a functional guard
import { Routes } from "@angular/router";
import { inject } from "@angular/core";
import { Router, CanActivateFn } from "@angular/router";
import { AuthService } from "./auth.service";

export const authGuard: CanActivateFn = () => {
  const auth = inject(AuthService);
  const router = inject(Router);
  return auth.isLoggedIn() ? true : router.createUrlTree(["/login"]);
};

export const routes: Routes = [
  { path: "", loadComponent: () => import("./home/home.component").then((m) => m.HomeComponent) },
  { path: "users/:id", loadComponent: () => import("./users/user-detail.component").then((m) => m.UserDetailComponent) },
  { path: "admin", canActivate: [authGuard], loadChildren: () => import("./admin/routes").then((m) => m.ADMIN_ROUTES) },
  { path: "**", redirectTo: "" },
];
// Component reads params via input binding when withComponentInputBinding() is enabled,
// or by injecting ActivatedRoute / using @angular/router's input() binding.
```

## Data: HttpClient and resource()

```ts
// Promise-free HTTP with RxJS …
list(): Observable<User[]> { return this.http.get<User[]>(this.base); }

// … or signal-native async loading with resource() (v19+)
import { Component, resource, signal } from "@angular/core";

@Component({ /* … */ })
export class UserDetailComponent {
  private users = inject(UsersService);
  userId = signal(1);
  userResource = resource({
    request: () => ({ id: this.userId() }),          // re-runs when userId changes
    loader: ({ request }) => this.users.get(request.id), // returns Promise<User> or Observable
  });
  // template: @if (userResource.isLoading()) { … } @else { {{ userResource.value()?.name }} }
  // userResource.error() exposes failures; reload() refetches
}
```

## Forms and validation

```ts
// Typed reactive form: FormGroup shape is checked against the interface
import { Component, inject } from "@angular/core";
import { FormBuilder, ReactiveFormsModule, Validators } from "@angular/forms";
import { JsonPipe } from "@angular/common";

@Component({
  selector: "app-user-form",
  imports: [ReactiveFormsModule, JsonPipe],
  template: `
    <form [formGroup]="form" (ngSubmit)="submit()">
      <input formControlName="name" />
      @if (form.controls.name.invalid && form.controls.name.touched) {
        <p>Name must be at least 2 characters.</p>
      }
      <input formControlName="email" />
      <button [disabled]="form.invalid">Save</button>
    </form>
  `,
})
export class UserFormComponent {
  private fb = inject(FormBuilder);
  form = this.fb.group({
    name: ["", [Validators.required, Validators.minLength(2)]],
    email: ["", [Validators.required, Validators.email]],
  });
  submit() {
    if (this.form.invalid) return this.form.markAllAsTouched();
    this.save(this.form.getRawValue()); // typed as { name: string | null; email: string | null }
  }
  save(v: { name: string | null; email: string | null }) { /* call service */ }
}
```

## Errors and async

```ts
// HTTP errors are thrown as HttpErrorResponse; catch them in the stream or interceptor
import { HttpErrorResponse, HttpInterceptorFn } from "@angular/common/http";
import { catchError, throwError } from "rxjs";

export const authInterceptor: HttpInterceptorFn = (req, next) => {
  const token = localStorage.getItem("token");
  const authed = token ? req.clone({ setHeaders: { Authorization: `Bearer ${token}` } }) : req;
  return next(authed).pipe(
    catchError((err: HttpErrorResponse) => {
      if (err.status === 401) console.warn("session expired");
      return throwError(() => err);
    }),
  );
};

// Errors inside resource() land in resource.error(); global ErrorHandler catches the rest
// RxJS: switchMap cancels stale requests when the query changes
search = (term$: Observable<string>) =>
  term$.pipe(debounceTime(300), switchMap((q) => this.http.get<User[]>(`${this.base}?q=${q}`)));
```

## Testing

```ts
// users.service.spec.ts — HttpClientTestingModule replaces the network
import { TestBed } from "@angular/core/testing";
import { provideHttpClient } from "@angular/common/http";
import { HttpTestingController, provideHttpClientTesting } from "@angular/common/http/testing";
import { UsersService } from "./users.service";

describe("UsersService", () => {
  let service: UsersService;
  let httpMock: HttpTestingController;

  beforeEach(() => {
    TestBed.configureTestingModule({
      providers: [provideHttpClient(), provideHttpClientTesting()],
    });
    service = TestBed.inject(UsersService);
    httpMock = TestBed.inject(HttpTestingController);
  });

  it("lists users", () => {
    service.list().subscribe((users) => expect(users).toHaveLength(0));
    const req = httpMock.expectOne("/api/v1/users");
    expect(req.request.method).toBe("GET");
    req.flush([]);
  });

  afterEach(() => httpMock.verify());
});

// Component tests: TestBed.createComponent(UserCardComponent); fixture.componentRef.setInput("user", u);
// Modern CLI scaffolds can choose Vitest; older projects use Jasmine/Karma.
```

## Unique-syntax / API cheat sheet

| Feature | Syntax | Note |
|---|---|---|
| Standalone component | `@Component({ imports: [...], template })` | no NgModule for new code |
| Signal | `const x = signal(0); x.set(1); x()` | read by calling; set/update to write |
| Derived state | `computed(() => x() * 2)` | memoized, lazy |
| Side effect | `effect(() => console.log(x()))` | runs in injection context |
| Signal input | `user = input.required<User>()` | replaces `@Input()` |
| Signal output | `selected = output<User>()` | replaces `@Output()` + EventEmitter |
| DI | `private svc = inject(Svc)` | field initializer; no constructor param |
| Provider | `@Injectable({ providedIn: "root" })` | tree-shakable singleton |
| Control flow | `@if`, `@for (...; track id)`, `@switch`, `@defer` | built into template compiler |
| Async resource | `resource({ request, loader })` | signal-based loading/error/refetch |
| Guard | `const g: CanActivateFn = () => inject(Auth).ok()` | functional, no class needed |
| Form | `this.fb.group({ name: ["", Validators.required] })` | typed reactive forms |

## Deliberately missing

- No NgModule requirement for new apps — modules are legacy/interop only (standalone is the default).
- No "just add a script tag" mode: Angular expects a build (CLI/Vite/esbuild) and TypeScript compilation.
- No built-in ORM or server runtime: SSR is handled by `@angular/ssr`, but the data layer and API are yours.
- No signals-based two-way binding primitive beyond `model()` — `[(value)]` is explicit.
- No untyped templates: `strictTemplates` is on by default in `ng new` projects.

## Pitfalls worth internalizing

- **Don't mix change-detection models blindly** — in zoneless apps, state that is not a signal, `async` pipe, or template event won't trigger re-render; use signals or `markForCheck` deliberately.
- **`effect()` is not for deriving state** — use `computed()`; effects are for side effects (logging, storage, imperative APIs). Writing signals inside effects invites loops.
- **`providedIn: 'root'` is a singleton per app** — request/user-specific state must not live there (SSR leaks between requests if you do).
- **Unsubscribe from long-lived Observables** — `HttpClient` completes, but form value changes and router events do not; use `takeUntilDestroyed()` or `toSignal()`.
- **Signal inputs are read-only** — derive or use `model()` for two-way; mutating an input object does not notify consumers.
- **`@for` needs `track`** — without a stable key, DOM nodes are reused incorrectly across list changes.
- **Zone.js interop still bites** — third-party libs that assume zone.js patches (e.g. some UI kits) need attention when moving zoneless.
- **TypeScript strictness is assumed** — the docs and CLI default to `strict`; template type errors (`strictTemplates`) surface at build time, so keep `ng build` in CI.
