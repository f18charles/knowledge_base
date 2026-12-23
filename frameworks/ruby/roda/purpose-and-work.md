---
title: Roda Purpose and Work
type: framework
status: draft
confidence: medium
sources:
  - https://roda.jeremyevans.net/
  - https://roda.jeremyevans.net/documentation.html
  - https://github.com/jeremyevans/roda
tags: [frameworks, ruby, roda, purpose]
created: 2026-12-23
updated: 2026-12-23
---

# Roda — purpose and work

## What it is / purpose

Roda is a lightweight, Rack-based web framework for Ruby whose distinguishing idea is the *routing tree*. It is designed to be fast, small, and explicit: only the code on the path to a matched request executes, features arrive as opt-in plugins, and the framework stays out of your way. Its purpose is to serve as the routing and request layer of a Ruby web app or API — typically paired with Sequel for persistence and Rodauth for authentication — without the footprint of Rails or the flat-route repetition of a regex router.

## How it works

A Roda application is a subclass of `Roda` whose `route do |r|` block is executed for each request. The `r` object is a `Roda::RodaRequest` that wraps the remaining path; calling `r.on` or `r.is` consumes matching path segments, and nested blocks only run when the prefix or exact path matches. `r.get`/`r.post` then dispatch on the HTTP verb. If a matched block returns a response body, Roda finishes; if it falls through, the next sibling branch is tried.

**Request lifecycle**

1. Rack server calls the Roda app instance (it is a Rack app with a small middleware stack built from plugins).
2. Plugin middleware (sessions, cookies, flash, CSRF, default headers) runs before dispatch.
3. `route do |r|` executes; `r.on`/`r.is`/`r.root` consume path segments and yield captures.
4. Matched code can authenticate, load records, and call `r.get`/`r.post`; `r.params` exposes GET + POST params.
5. The leaf block returns a string, a Hash/Array (JSON plugin), the result of `view(...)`, or calls `r.halt`/`r.redirect`.
6. Exceptions go to `error_handler`; unmatched paths go to `not_found`.
7. Plugins finish response post-processing (headers, ETags, caching, CSP) before the response returns.

**Core building blocks**

| Block | Role |
|---|---|
| `Roda` subclass + `route` block | The application and its request tree |
| `r.on` / `r.is` / `r.root` | Prefix, exact, and root path matching with captures |
| `r.get` / `r.post` / … | Verb dispatch at a matched branch |
| `r.halt` / `r.redirect` | Early termination and redirects |
| Plugins (`plugin :render`, `:json`, `:sessions`, …) | Opt-in features mixed into the class |
| `error_handler` / `not_found` plugins | Exception and 404 handling |
| Rack middleware (`use`) | External middleware before dispatch |
| Rack::Test | In-process test client |

## Key concepts

- **Routing tree** — matching is incremental; only the branches for the request path execute, with captures bound directly to block parameters.
- **Opt-in plugins** — the core is small; rendering, JSON, sessions, flash, CSRF, CSP, assets, and mail are plugins loaded in a deliberate order.
- **Explicit structure** — one class can be one app; larger apps use `hash_routes`/`hash_branch`, multiple classes, or `r.run` to mount sub-apps.
- **Rodauth + Sequel** — the author's companion libraries pair naturally: Rodauth for authentication (login, MFA, password reset, JWT) and Sequel for queries and migrations.
- **Per-request instance** — the block runs in an app instance per request; `@ivars` do not persist across requests.
- **Explicit params** — `r.params` is a plain Hash of strings; validation is yours (dry-schema or hand-written).
- **Environment configuration** — `configure :development/:production` blocks and `ENV` drive settings; no settings object is imposed.

## Typical stack and ecosystem

Ruby 3.x, Roda 3.x, Rack 3, Puma, Sequel for persistence and migrations, Rodauth for authentication, dry-schema or plain validation, `roda-render`/`erubi` (or Haml/Slim) for HTML, `plugin :json` for APIs, Rack::Attack and Rack::Cors for HTTP controls, Sidekiq/Que/Solid Queue for jobs, RSpec or Minitest with Rack::Test. For HTML apps, `plugin :render` plus `plugin :assets` covers views and assets; for APIs the JSON plugin plus Sequel is often the whole stack.

## Deployment/runtime model

Roda is just a Rack app: `run App` in `config.ru`, served by Puma (threads or workers) behind any proxy, containerized with a minimal `Dockerfile`. Boot time and memory are low, which makes it attractive for many small services and for serverless/container platforms with cold starts. There is no built-in job runner, asset pipeline in core, or admin panel; deployment follows whatever extra tools you add alongside it.

## How it compares to siblings

Roda occupies the same minimal space as Sinatra but with a different philosophy: the routing tree is faster and more composable than a flat regex list, and features are plugins rather than contrib extensions. It is far smaller than Rails or Hanami 2 (no ORM, views, or asset pipeline by default) and more general-purpose than Grape (no params DSL or versioning). Its natural pairings are Sequel and Rodauth rather than ActiveRecord and Devise.

## Dependencies and machine requirements

- **Runtime and toolchain:** the Roda gemspec allows Ruby `>= 2.0`, but modern Roda 3.x is used with Ruby 3.1+ (recommend 3.2+); Bundler, RubyGems, Git, and a Rack server (Puma recommended) to run `config.ru`.
- **Framework dependencies:** `roda` depends only on `rack`. Features are opt-in plugins/gems: `tilt` + `erubi` for `plugin :render`, `puma` to serve, `rack-test` + `minitest`/`rspec` for tests, `sequel` + `pg`/`sqlite3`/`mysql2` for persistence, `rodauth` for authentication (with `sequel` and a database), `rack-attack`/`rack-cors` for HTTP controls.
- **External services:** none required for core routing/JSON apps. A database (PostgreSQL typical, SQLite fine) is needed once Sequel or Sequel-backed Rodauth is added; Redis only if you choose it for sessions/cache/jobs.
- **Native build prerequisites:** C compiler + libpq headers for `pg` (or SQLite/MySQL dev libs); most common gems ship precompiled binaries for major platforms.
- **Machine requirements (practical, workload-dependent):** Roda's low overhead means a single process often uses ~50–150 MB RSS; 512 MB–1 GB is enough for a small API. An 8 GB / 4-core laptop is comfortable for development; production starts around 1–2 vCPU / 1–2 GB plus the database. Disk: tens to a few hundred MB.
- **Operating system and architecture:** macOS/Linux and Linux containers (amd64/arm64); Windows works with RubyInstaller for pure-Ruby apps, WSL2/Docker recommended for native gems. A single node needs no special runtime ports beyond the HTTP port.

## Related notes

- `frameworks/ruby/roda/syntax.md`
- `frameworks/ruby/roda/strengths-and-weaknesses.md`
- `frameworks/ruby/sinatra/purpose-and-work.md`
- `frameworks/ruby/rails/purpose-and-work.md`
- `languages/ruby/syntax.md`
- `languages/ruby/strengths-and-weaknesses.md`
