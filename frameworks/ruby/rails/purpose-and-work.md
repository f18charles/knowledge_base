---
title: Rails Purpose and Work
type: framework
status: draft
confidence: medium
sources:
  - https://guides.rubyonrails.org/
  - https://rubyonrails.org/
  - https://api.rubyonrails.org/
tags: [frameworks, ruby, rails, purpose]
created: 2026-12-23
updated: 2026-12-23
---

# Rails — purpose and work

## What it is / purpose

Rails is a full-stack web application framework for Ruby, built for convention over configuration. Its purpose is to make the 80% of a web product that is the same everywhere — routing, MVC, ORM, migrations, sessions, mailers, background jobs, realtime, and auth — come for free, so a small team can ship and maintain a database-backed product quickly. Rails 8's stated goal is "the one-person framework": a single developer can run the whole stack without chasing a pile of external services.

## How it works

Rails is a set of libraries (gems) assembled by a boot sequence. A request flows through Rack middleware into the router, to a controller action, which reads and writes ActiveRecord models, then renders a view (ERB or JSON) or redirects.

**Request lifecycle**

1. Puma receives the HTTP request and hands a Rack env to the middleware stack.
2. Middleware (host authorization, SSL, cookies, session, flash, executor) prepares the request and wraps execution.
3. `ActionDispatch::Routing` matches `config/routes.rb` and dispatches to `OrdersController#show`.
4. `before_action` filters run; the action loads scoped records and assigns instance variables.
5. `ActiveRecord` builds SQL through Arel, runs it on the connection pool, and instantiates models.
6. The action renders an ERB template (often inside a layout) or redirects; Turbo Drive swaps the response into the page.
7. ActiveRecord hooks may enqueue Active Job jobs (Solid Queue) or broadcast Turbo Streams (Solid Cable) before the response returns.

**Core building blocks**

| Block | Role | Lives in |
|---|---|---|
| Action Pack (router + controllers + views) | HTTP request/response, rendering, filters | `app/controllers`, `app/views`, `config/routes.rb` |
| ActiveRecord | ORM, migrations, validations, associations, encryption | `app/models`, `db/migrate` |
| Active Job + Solid Queue | Background jobs stored in the primary database | `app/jobs`, `config/queue.yml` |
| Action Cable + Solid Cable | WebSockets for Turbo Streams and channels | `app/channels` |
| Solid Cache | Database-backed fragment/page cache | `config/environments/*` |
| Hotwire (Turbo + Stimulus) | Server-rendered interactivity without an SPA | `app/views`, `app/javascript` |
| Zeitwerk | Autoloading by path/constant convention | `app/`, `lib/`, `config/initializers` |
| Kamal + Thruster | Container deploy tool and HTTP proxy | `config/deploy.yml`, `Dockerfile` |

## Key concepts

- **Convention over configuration** — `Order` maps to `orders`, `orders_controller.rb` maps to `OrdersController`, `show` maps to `show.html.erb`.
- **MVC with a thin controller** — controllers translate HTTP; models own rules and persistence; views render.
- **RESTful resources** — routes are built around resources and standard actions, not ad-hoc URLs.
- **Strong parameters** — request input is explicitly permitted in the controller before it reaches a model.
- **Migrations as schema history** — schema changes are Ruby files committed with the code and run via `bin/rails db:migrate`.
- **Callbacks** — model and controller lifecycle hooks; powerful, easy to overuse.
- **Concerns** — modules for shared model/controller behavior, included via `ActiveSupport::Concern`.
- **`Current` attributes** — per-request state (current user, account) instead of stale globals.
- **Credentials** — encrypted secrets committed to the repo and decrypted with a key held by the environment.
- **Solid trifecta** — Queue, Cache, and Cable default to database tables, so Rails 8 needs no Redis for a standard app.

## Typical stack and ecosystem

Ruby 3.x with YJIT, Puma, Rails 8.x, PostgreSQL (or SQLite for smaller apps), Solid Queue/Cache/Cable, Hotwire + import maps, Kamal 2 + Thruster on a single VPS or any container host. Ecosystem: RSpec, FactoryBot, Capybara, Sidekiq (if Redis is already present), Devise (pre-8 apps), Pundit/CanCanCan for authorization, ViewComponent, Phlex, Action Mailer, Active Storage, Action Text, Kamal, RuboCop, Brakeman. API-only services often use Rails with `--api` alongside Jbuilder or Blueprinter; Grape or Hanami fit when a lighter or more modular framework is wanted.

## Deployment/runtime model

A Rails app runs as processes: Puma web workers plus `bin/jobs` Solid Queue workers; with `SOLID_QUEUE_IN_PUMA=true` the job supervisor runs inside the web process for small deployments, and Solid Cache/Cable use the same database. Assets are precompiled with Propshaft, the app is containerized with a generated `Dockerfile`, and Kamal 2 pushes the image to the host and restarts containers behind Thruster. The database is the only required backing service. Scaling is vertical plus more Puma workers/containers; Puma's process model is how Rails sidesteps MRI's GVL.

## How it compares to siblings

Rails is the heavy, batteries-included end of the Ruby spectrum: Sinatra is a minimal routing DSL, Roda focuses on routing performance and a plugin tree, Hanami 2 offers a cleaner, more modular architecture with dry-rb, and Grape is a DSL for API-only endpoints. Rails trades architectural freedom for defaults and ecosystem; choose it when those defaults match a typical CRUD/SaaS product.

## Dependencies and machine requirements

- **Runtime and toolchain:** Ruby 3.2+ (Rails 8.0/8.1 gemspecs require `>= 3.2.0`), Bundler, RubyGems, Git. Rails is a metagem over ~12 framework gems — `railties`, `actionpack`, `activerecord`, `activesupport`, `actionview`, `actionmailer`, `activejob`, `actioncable`, `activestorage`, `actionmailbox`, `actiontext` — plus `propshaft`, `puma`, `bootsnap`, `importmap-rails`/`turbo-rails`/`stimulus-rails`, `solid_queue`/`solid_cache`/`solid_cable`, and `kamal`/`thruster` for deploys.
- **Database and services:** PostgreSQL (or MySQL/SQLite) is the only required backing service for a Rails 8 default app; Solid Queue/Cache/Cable store jobs, cache, and WebSocket messages in the database, so Redis is not required. Redis is needed only if you swap in Sidekiq/Redis Action Cable adapters or a Redis cache store.
- **Native build prerequisites:** C toolchain and libpq headers for `pg` (PostgreSQL client libs); libxml2/libxslt if `nokogiri` builds from source; SQLite dev libs if precompiled gems are unavailable; `libvips` for `image_processing`/Active Storage variants. Node.js is only needed when you opt into JS bundling (`jsbundling-rails`/esbuild); import maps and Propshaft need no Node.
- **Machine requirements (practical, workload-dependent):** each Puma worker is a full Ruby process, typically ~150–400 MB RSS for a mid-sized app. A 16 GB / 4+ core laptop is comfortable (8 GB minimum); a small production deployment starts around 2 vCPU / 2 GB for the app plus the database, scaling by adding Puma workers or containers. Disk: ~1 GB for app + gems, plus database and log growth.
- **Operating system and architecture:** macOS and Linux are the first-class dev/deploy platforms. On Windows use WSL2 (the Rails installer and `pg` native gems assume a Unix-like toolchain) or Docker. Deploys target Linux containers on amd64 or arm64 (Kamal, Docker).

## Related notes

- `frameworks/ruby/rails/syntax.md`
- `frameworks/ruby/rails/strengths-and-weaknesses.md`
- `languages/ruby/syntax.md`
- `languages/ruby/strengths-and-weaknesses.md`
- `frameworks/ruby/sinatra/purpose-and-work.md`, `frameworks/ruby/hanami/purpose-and-work.md`, `frameworks/ruby/grape/purpose-and-work.md`, `frameworks/ruby/roda/purpose-and-work.md`
