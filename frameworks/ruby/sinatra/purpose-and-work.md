---
title: Sinatra Purpose and Work
type: framework
status: draft
confidence: medium
sources:
  - https://sinatrarb.com/intro.html
  - https://github.com/sinatra/sinatra
  - https://sinatrarb.com/
tags: [frameworks, ruby, sinatra, purpose]
created: 2026-12-23
updated: 2026-12-23
---

# Sinatra — purpose and work

## What it is / purpose

Sinatra is a lightweight, Rack-based DSL for writing Ruby web applications and HTTP APIs with the minimum amount of ceremony. It is the Ruby answer to Flask or Express: a single gem that routes requests to blocks of Ruby code, with no imposed folder structure, ORM, or model layer. It exists for small services, prototypes, webhooks, dashboards, and internal tools where Rails would be more framework than the job needs — and for embedding a small HTTP surface inside a larger Ruby application or gem.

## How it works

A Sinatra app is a Rack application. Routes are compiled into a list of regular-expression matchers; on each request the app walks the list in definition order, runs the first matching block in an instance context that exposes `request`, `response`, `params`, `session`, `halt`, and helpers, and turns the block's return value into the response body.

**Request flow**

1. Puma (or any Rack server) passes `env` to the middleware stack built by `use` plus Sinatra's default stack.
2. The route dispatcher scans routes in registration order; route conditions (`params`, `provides`, `accept`, custom `condition`) filter matches.
3. A matching route runs in a fresh instance of the app class, so `@ivars` are per-request and helpers behave like methods.
4. `before` filters run; the block executes; `after` filters run on completion.
5. The return value becomes the body unless `halt`, `redirect`, `send_file`, `stream`, or `status`/`content_type`/`headers` changed the response.
6. Exceptions bubble to `error` handlers or the default error page, depending on `show_exceptions`/`raise_errors`.

**Core building blocks**

| Block | Role |
|---|---|
| `Sinatra::Base` subclass | The application; defines routes, settings, filters, helpers |
| Route definition (`get`, `post`, …) | Maps verb + pattern to a block; first match wins |
| `helpers` | Methods mixed into the per-request app instance |
| `set` / `configure` / `enable` | Application settings, read via `settings.<name>` |
| `before` / `after` filters | Cross-cutting logic, optionally path-scoped |
| `error` / `not_found` | Exception and 404 handlers |
| Rack middleware (`use`) | Sessions, protection, CORS, auth, logging |
| `sinatra-contrib` | Optional extensions: reloader, json, namespace, streaming |

## Key concepts

- **Rack first** — Sinatra is a thin layer over Rack; any Rack middleware works and the app can be mounted inside a larger `config.ru`.
- **Modular vs classic** — `class App < Sinatra::Base` is the recommended style; top-level `get` blocks (classic style) are convenient for scripts only.
- **Route order matters** — the first route whose verb and pattern match wins; define specific routes before generic ones.
- **Per-request instance** — each request gets a new app instance; instance variables do not persist across requests.
- **Explicit choices** — no ORM, validation, or job queue is included; Sequel, dry-validation, and Sidekiq/Que are common add-ons.
- **Environments** — `Sinatra::Base` understands `development?`, `test?`, `production?` and `configure :env`.
- **`sinatra-contrib`** — a bundle of optional standard extensions shipped alongside the core gem.

## Typical stack and ecosystem

Ruby 3.x, Sinatra 4.x, Puma as the server, Rack::Test + Minitest/RSpec for tests, Sequel (or ActiveRecord) for persistence, `sinatra-contrib` for JSON/namespaces/reloading, Rack::Protection (default) and Rack::Cors for HTTP hardening, dry-schema/dry-validation when validation grows, Sidekiq or Que for background jobs, RuboCop and Rack::Attack at the edges. Template engines are plugins: ERB ships in Ruby, Haml/Slim/Liquid are gems.

## Deployment/runtime model

A single Puma process (or a few workers) serving `config.ru` via `rackup`, containerized like any Rack app. Memory per process is small because there is no framework boot beyond the app itself; state lives in the database, Redis, or the job queue. There is no asset pipeline, so static files are served from `public/` directly or by a reverse proxy/CDN; Kamal, Fly.io, Heroku, and plain Docker all work with a one-line `rackup`.

## How it compares to siblings

Sinatra sits at the minimal end of the Ruby framework spectrum, below Roda (similar minimalism with a routing-tree/plugin architecture and better raw routing performance) and far below Hanami 2 (modular, dry-rb based) and Rails (full-stack). Grape is API-only and DSL-centric with built-in versioning and parameter coercion; Sinatra is general-purpose and gives you less, on purpose.

## Dependencies and machine requirements

- **Runtime and toolchain:** Ruby 2.7.8+ for Sinatra 4.1 (gemspec `>= 2.7.8`; recommend Ruby 3.2+), Bundler, RubyGems, Git, and a Rack server (Puma is the usual choice) to run `config.ru`.
- **Framework dependencies:** the `sinatra` gem pulls only `rack` 3.x, `mustermann`, `rack-protection`, `rack-session`, `tilt`, and `logger`. Everything else is an explicit choice: `sinatra-contrib` (json, reloader, namespace, streaming), `rack-test` for tests, Sequel or ActiveRecord + `pg`/`sqlite3`/`mysql2` for persistence, `dry-schema`/`dry-validation` for validation, `puma` for serving.
- **External services:** none required. No database, Redis, or broker unless your app adds them (a PostgreSQL/MySQL database is typical; Sidekiq adds Redis).
- **Native build prerequisites:** a C compiler and libpq headers for `pg` (or SQLite/MySQL dev libs), needed only if you add native-backed persistence gems.
- **Machine requirements (practical, workload-dependent):** one Puma process with a handful of threads typically uses ~50–150 MB RSS, so a 512 MB–1 GB container or small VM is often enough; a 4-core / 8 GB laptop is comfortable for development. Disk: tens of MB for gems, plus whatever the database uses.
- **Operating system and architecture:** macOS, Linux, and Windows (RubyInstaller works well for pure-Ruby Sinatra apps). Native gems like `pg` are smoother under WSL2/Docker on Windows. Deploys are standard Linux containers or Rack hosts on amd64/arm64.

## Related notes

- `frameworks/ruby/sinatra/syntax.md`
- `frameworks/ruby/sinatra/strengths-and-weaknesses.md`
- `frameworks/ruby/roda/purpose-and-work.md`
- `frameworks/ruby/grape/purpose-and-work.md`
- `languages/ruby/syntax.md`
- `languages/ruby/strengths-and-weaknesses.md`
