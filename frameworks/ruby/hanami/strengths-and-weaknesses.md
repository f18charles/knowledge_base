---
title: Hanami Strengths and Weaknesses
type: framework
status: draft
confidence: medium
sources:
  - https://guides.hanamirb.org/
  - https://hanamirb.org/
  - https://github.com/hanami/hanami
tags: [frameworks, ruby, hanami, strengths, weaknesses]
created: 2026-12-23
updated: 2026-12-23
---

# Hanami — strengths and weaknesses

One file, both sides. TL;DR: choose Hanami when you want a full-stack Ruby framework with explicit dependencies, domain slices, no callbacks, and modern dry-rb/ROM building blocks — and you accept a smaller ecosystem and more files per feature. Avoid it for teams that need maximum gem drop-in compatibility, built-in auth/admin/jobs, or the largest hiring pool.

## Quick verdict table

| | Good fit | Poor fit |
|---|---|---|
| Domain | Modular monoliths, domain-driven apps, API + HTML hybrid products, long-lived codebases | Apps that need dozens of Rails-specific gems, admin frameworks, or batteries-included auth/realtime |
| Team | Teams that value explicit boundaries, DI, and testability; experienced Ruby developers | Teams new to Ruby, teams on tight deadlines, Rails shops |
| Runtime | Puma + ROM/Sequel + Postgres/SQLite; containerized via `hanami dev`-style setup | Anything needing framework-provided jobs, websockets, or admin |
| Syntax | Plain Ruby classes, `include Deps[...]`, dry-validation contracts, views with `expose` | Teams that prefer Rails' compact conventions and generators |

## One overall reason to choose Hanami

If you can only remember one thing: **Hanami 2 gives you a full-stack Ruby framework where architecture is enforced by the container instead of by convention — slices, injected dependencies, explicit views, and no callbacks — so large codebases stay understandable without fighting the framework.** It is Rails' productivity reorganized around explicit boundaries.

## Reasons to use Hanami (the why, not the where)

1. **Slices make modular monoliths practical.** Each domain has its own container, routes, views, relations, and settings, and can be booted or extracted independently.
2. **Dependency injection is first-class.** `include Deps[...]` replaces hidden constants; tests swap components by overriding container keys.
3. **Explicit views.** Views declare exposures and compute values; templates cannot reach into controller state.
4. **ROM + repositories instead of active records.** Persistence, queries, and business logic are separate objects, avoiding 600-line models.
5. **dry-validation contracts at the edge.** Input validation is a typed schema with rules, testable in isolation.
6. **No callbacks or model magic.** Side effects happen in operations or explicit calls, which makes behavior easy to trace.
7. **Full-stack in 2.2.** Actions, views, assets, persistence, migrations, and operations are now all part of the framework.
8. **Modern, well-tested foundations.** dry-rb and ROM are mature, actively maintained libraries with clear semantics.

## Strengths

1. **Clear architecture.** Boundaries between HTTP, domain, and persistence are enforced by structure, not just discipline.
2. **Testability.** Actions, views, operations, and contracts are plain classes; container overrides make unit tests fast.
3. **Maintainability at scale.** Slices limit coupling and make ownership and extraction natural.
4. **Explicit code.** No `before_action`, `after_save`, or implicit ivars; debugging is mostly reading straight-line Ruby.
5. **Full-stack coverage.** Views, assets, and migrations in 2.1/2.2 remove the main reasons to pair Hanami with a second framework.
6. **Small, documented surface.** Guides are focused; the underlying libraries are independently documented.
7. **API-friendly.** Slices can drop views and render JSON directly, giving a clean API structure without a separate framework.
8. **Performance is reasonable.** ROM/Sequel and explicit code avoid ActiveRecord overhead; boot is optimized via the container and slices.

## Weaknesses

1. **Small ecosystem and community.** Far fewer gems, tutorials, Stack Overflow answers, and consultants than Rails; some gems only document Rails integration.
2. **More files and boilerplate.** An action, view, template, view class, contract, repo, and relation for simple CRUD is a real step up from Rails generators.
3. **No batteries.** No built-in authentication, admin, job queue, websockets, mailers, or storage; each is a gem and an integration decision.
4. **Smaller hiring pool.** Ruby developers mostly know Rails; Hanami 2 concepts (containers, ROM, dry-validation) need onboarding.
5. **Young 2.x line.** Views and persistence only landed in 2.1/2.2; APIs are still stabilizing and upgrade notes require attention.
6. **ROM has a learning curve.** Relations, repos, structs, commands, and changesets are a different mental model from ActiveRecord.
7. **Container misconfiguration fails at boot.** Dependency keys, slice exports/imports, and provider lifecycles add failure modes that Rails avoids by convention.
8. **Ecosystem momentum risk.** Rails captures most Ruby web mindshare; Hanami's long-term support depends on a relatively small core team and community.

## When to use Hanami

- Long-lived Ruby products where architecture and maintainability matter more than initial velocity.
- Modular monoliths with clear domain boundaries (billing, catalog, admin).
- Teams that already know or want to learn dry-rb and ROM.
- API-first or hybrid JSON + HTML applications built by experienced Ruby developers.
- Organizations that want explicit DI and dislike callbacks and monkey patching.

## When NOT to use Hanami

- Projects where time-to-market and gem compatibility with Rails decide (Rails).
- Small services where Sinatra or Roda is simpler (Sinatra, Roda).
- Teams without Ruby experience or with tight deadlines.
- Apps that need admin panels, auth, jobs, and realtime without extra integration work.
- Organizations that require a large pool of contractors familiar with the framework.

## Related notes

- `frameworks/ruby/hanami/syntax.md` — slices, actions, contracts, repositories.
- `frameworks/ruby/hanami/purpose-and-work.md` — container and request lifecycle.
- `frameworks/ruby/rails/strengths-and-weaknesses.md` — the convention-driven alternative.
- `frameworks/ruby/sinatra/strengths-and-weaknesses.md` — the minimal alternative.
- `languages/ruby/strengths-and-weaknesses.md`

## Open questions

- Will Hanami 2.x stabilize APIs fast enough for a wave of production adoption?
- Do Hanami slices deliver enough value to compete with Rails engines for large-team modularity?
- Should a new Hanami app use ROM repositories directly or add a service/operation layer by default?
- How does Hanami's ecosystem grow without the network effects Rails already has?
