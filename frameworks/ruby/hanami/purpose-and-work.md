---
title: Hanami Purpose and Work
type: framework
status: draft
confidence: medium
sources:
  - https://guides.hanamirb.org/
  - https://hanamirb.org/
  - https://hanakai.org/blog/2024/11/05/hanami-220
tags: [frameworks, ruby, hanami, purpose]
created: 2026-12-23
updated: 2026-12-23
---

# Hanami — purpose and work

## What it is / purpose

Hanami is a full-stack, open-source Ruby web framework whose stated goal is to bring "clarity, stability, and a bright future" to Ruby web development. Its purpose is to offer a Rails-class feature set — HTTP actions, views and templates, assets, persistence, migrations, validation, business-logic operations — while keeping boundaries explicit: small classes, clear dependencies, no callbacks, and domain modules (slices) that can be developed and booted on their own. It is the main alternative for teams that like Ruby and full-stack productivity but want less magic and tighter architecture than Rails.

## How it works

Hanami 2 is assembled from composable libraries and wired by a dependency-injection container per slice. A request flows through Rack into an action class resolved from the container; the action validates with a dry-validation contract, calls business logic (an operation or repository), and renders a view object whose exposures populate an ERB template.

**Request lifecycle**

1. Puma passes the Rack env into the app middleware stack.
2. `Hanami::Router` matches `config/routes.rb` and resolves the action from the slice container (e.g. `books.index`).
3. The action instance is built with its injected dependencies (`include Deps[...]`); `before` hooks run.
4. `handle(request, response)` runs: it reads params, calls a contract, and invokes an operation or repository.
5. The operation/repository talks to ROM relations, returning structs; results wrap in `Success`/`Failure`.
6. `response.render(view, ...)` builds the view, evaluates the template with explicit exposures, and returns HTML (or JSON).
7. The Rack response bubbles back out; errors are mapped by `rescue_from` or the action's `handle_exception`.

**Core building blocks**

| Block | Role | Lives in |
|---|---|---|
| Slice | Domain module with its own container, routes, settings, components | `slices/<name>/` |
| Action | HTTP endpoint class with `handle(request, response)` | `app/actions`, `slices/*/actions` |
| View + template | Explicit exposures + ERB rendering | `app/views`, `app/templates` |
| Relation | ROM dataset mapping a table, composable queries | `app/relations` |
| Repository | Intent-named persistence methods over relations | `app/repos` |
| Contract | dry-validation schema + rules | `app/contracts` |
| Operation | dry-operation service object returning Success/Failure | `app/operations` |
| Provider | Boot-time registration of external clients | `config/providers` |
| Settings | Typed ENV access | `config/settings.rb` |

## Key concepts

- **Slices first** — every feature is a slice with the same structure as the app; slices can be booted independently and export/import components.
- **Container-based DI** — components are registered automatically by path and injected with `include Deps[...]`; tests can override any key.
- **Actions are plain objects** — one class per endpoint, no controller inheritance hierarchy, no `before_action` macro soup.
- **Explicit views** — a view class declares `expose :books`; templates receive only those values.
- **ROM over ActiveRecord** — relations are queryable datasets, repositories express intent, and persistence structs stay dumb.
- **Operations for business logic** — dry-operation composes steps with `Success`/`Failure` results; failures short-circuit.
- **Contracts at the boundary** — input is validated before it reaches persistence.
- **Settings and providers** — typed ENV configuration and explicit lifecycle hooks for external services.
- **No callbacks** — side effects are explicit calls in operations; the framework avoids model lifecycle magic.

## Typical stack and ecosystem

Ruby 3.x, Hanami 2.2.x, Puma, PostgreSQL or SQLite via ROM/Sequel, dry-validation, dry-operation, dry-system, Hanami views + ERB, esbuild (and Tailwind) for assets, RSpec or Minitest for tests. Supporting gems: rom-sql, Sequel, Rack::Attack, Rack::Cors, Sidekiq or Solid Queue for background jobs, Capybara for system tests. Many Hanami apps are API-only slices, where views and assets are omitted and JSON is rendered directly from actions.

## Deployment/runtime model

A Hanami app boots `config/app.rb` into `Hanami.app`, a dry-system container; with slices, each slice has its own container and lazy boot. Puma serves the Rack app, assets are compiled ahead of time by `hanami assets compile`, and the container can be precompiled (`hanami app assets`/bootsnap, depending on setup) to speed boot. There is no built-in deploy tool or job runner, so Docker + Kamal, Heroku, or any Rack host works; a separate worker process runs Sidekiq or Solid Queue.

## How it compares to siblings

Hanami is the "Rails-class but explicit" option: it is much closer to Rails in scope than Sinatra or Roda (views, assets, persistence, migrations) but trades generators and conventions for dry-rb/ROM architecture, slices, and DI. Compared with Rails it has more small files and fewer batteries (no built-in auth, admin, jobs, or realtime), and a smaller ecosystem. Compared with Sinatra/Roda it is a full-stack framework rather than a routing layer.

## Dependencies and machine requirements

- **Runtime and toolchain:** Ruby 3.1+ (Hanami 2.2 gemspec requires `>= 3.1`; recommend Ruby 3.2+), Bundler, RubyGems, Git, and Node.js + npm for the default esbuild asset pipeline.
- **Framework dependencies:** the `hanami` gem is a light core (`dry-configurable`, `dry-core`, `dry-inflector`, `dry-monitor`, `dry-system`, `dry-logger`, `zeitwerk`, `hanami-cli`, `hanami-utils`, `bundler`). A generated full-stack app adds `hanami-router`, `hanami-controller`, `hanami-view`, `hanami-assets`, `hanami-reloader`, `rack`, `puma`, `rom`, `rom-sql`, `sequel`, `dry-validation`, `dry-operation`, and a database driver (`pg` or `sqlite3`); tests use `rspec` + `rack-test`.
- **External services:** a database is required for persistence — PostgreSQL is typical, SQLite is fine for small apps and tests. No Redis, job queue, or broker is assumed; add Sidekiq/Solid Queue or a broker as separate gems.
- **Native build prerequisites:** C compiler + libpq headers for `pg` (or SQLite dev libs), and Node.js for esbuild; no Node is needed if you skip assets (API-only slices).
- **Machine requirements (practical, workload-dependent):** Puma workers cost ~150–300 MB RSS each. An 8 GB / 4-core laptop is comfortable for development; a small production app starts around 2 vCPU / 2 GB plus the database. Disk: ~1 GB for gems and assets, more for `node_modules` and logs.
- **Operating system and architecture:** macOS/Linux for development and Linux containers for deploys (amd64/arm64); on Windows use WSL2 (native gems, npm assets, signals). The DI container boots in-process, so no extra runtime daemon is needed.

## Related notes

- `frameworks/ruby/hanami/syntax.md`
- `frameworks/ruby/hanami/strengths-and-weaknesses.md`
- `frameworks/ruby/rails/purpose-and-work.md`
- `frameworks/ruby/roda/purpose-and-work.md`
- `languages/ruby/syntax.md`
- `languages/ruby/strengths-and-weaknesses.md`
