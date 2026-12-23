---
title: Phoenix Purpose and Work
type: framework
status: draft
confidence: medium
sources:
  - https://hexdocs.pm/phoenix/overview.html
  - https://www.phoenixframework.org/
  - https://hexdocs.pm/phoenix_live_view/
tags: [frameworks, elixir, phoenix, purpose]
created: 2026-12-23
updated: 2026-12-23
---

# Phoenix — purpose and work

## What it is / purpose

Phoenix is a web framework for Elixir built on the BEAM, Plug, and Cowboy (or Bandit). Its purpose is to bring Rails-like productivity — routing, controllers, templates, contexts, generators, migrations via Ecto — to functional Elixir, while exploiting the BEAM's concurrency and fault tolerance for realtime features. Phoenix is best known for **LiveView**, a server-rendered realtime UI model where stateful processes push HTML diffs over WebSockets, and for **Channels/PubSub**, which make chat, presence, notifications, and live dashboards natural. Phoenix 1.8's pitch is a productive full-stack framework with generated authentication (magic links by default), scopes for authorization, and a streamlined deployment story via OTP releases.

## How it works

Phoenix compiles an endpoint, a router, controllers, and LiveViews into one OTP application supervised by the application's supervision tree. HTTP requests enter `MyAppWeb.Endpoint`, pass through a Plug pipeline, are routed by `MyAppWeb.Router` into a controller or LiveView, call context functions that use Ecto and the database, and return HTML, JSON, or a LiveView-rendered page. LiveView mounts run inside per-connection processes supervised by the LiveView supervisor, so crashes are isolated and state is per user.

**Request lifecycle (HTTP)**

1. Bandit/Cowboy accepts the request; `MyAppWeb.Endpoint` plugs run: request ID, telemetry, parsers, method override, head, session, static files.
2. `MyAppWeb.Router` matches the route; the pipeline for that scope runs (accepts, session, flash, CSRF, secure headers, current scope).
3. The controller action runs, calls a context function (e.g. `Sales.list_orders/0`), and renders HTML or JSON via `render/3` or `json/2`.
4. The context runs Ecto queries/changesets through `Repo`, returning `{:ok, value}` / `{:error, changeset}` tuples.
5. The response is sent; telemetry events are emitted for observability.

**LiveView lifecycle**

1. Initial HTTP request renders the static HTML of the LiveView (`mount/3` runs once with `connected?(socket) == false`).
2. The browser connects over WebSocket; the LiveView process mounts again (`connected? == true`) and subscribes to PubSub topics.
3. Events (`phx-click`, forms) call `handle_event/3`; PubSub messages call `handle_info/2`; `assign/2` updates state.
4. The template (`~H"""..."""`) is diffed server-side and the minimal patch is pushed to the client; streams handle large lists.

**Core building blocks**

| Block | Role |
|---|---|
| Endpoint + Plugs | HTTP entry point, parsing, session, security headers |
| Router + pipelines + scopes | Route matching and per-area plug stacks |
| Controllers | HTML/JSON request handlers |
| Contexts | Domain API over schemas; the boundary between web and data |
| Ecto schemas + Repo | Persistence, queries, changesets, migrations |
| LiveView | Stateful server-rendered UI over WebSockets |
| Channels + PubSub | Realtime messaging for non-LiveView clients |
| Generators (`mix phx.gen.*`) | Code generation for auth, contexts, LiveViews, JSON |
| Application supervision tree | Starts Repo, PubSub, Endpoint, Oban, and other workers |

## Key concepts

- **Plug pipelines** — every HTTP step is a function `(conn, opts) -> conn`; pipelines are named lists of plugs applied per scope.
- **Contexts** — modules like `Accounts` and `Sales` expose the domain; controllers and LiveViews call contexts, not `Repo` directly.
- **Schemas and changesets** — Ecto schemas map tables; changesets cast and validate data and carry errors as data.
- **Scopes (Phoenix 1.8)** — a struct carrying the current user/tenant is passed to generated context functions, making authorization the default shape.
- **LiveView is part of Phoenix** — it ships in the same project and router (`live "/orders", OrderLive.Index`); it can be used as much or as little as needed and is not a separate framework, though it is versioned as its own package (`phoenix_live_view`).
- **Per-connection processes** — LiveViews and Channels are lightweight BEAM processes; millions of connections scale by adding nodes or connections, not threads.
- **PubSub** — `Phoenix.PubSub` broadcasts messages to subscribed processes; Channels and LiveViews use topics.
- **Verified routes** — `~p"/orders/#{id}"` is checked at compile time.
- **OTP releases** — production builds are self-contained releases configured at runtime by `config/runtime.exs`.

## Typical stack and ecosystem

Elixir 1.17+/OTP 27+, Phoenix 1.8.x, LiveView 1.1.x, Ecto 3.13 + PostgreSQL (or SQLite/MySQL), Bandit (default HTTP server in 1.8), esbuild + Tailwind v4 + daisyUI, Swoosh (email), Oban (background jobs), Phoenix LiveDashboard, Telemetry, ExUnit + Phoenix.ConnTest/LiveViewTest + ExMachina or fixtures, `mix precommit`. Companion ecosystem: Broadway (data pipelines), Nerves (embedded), Ash (resource framework on top of Ecto), Livebook, Nx/Bumblebee for ML; deployment with `mix release`, Docker, Fly.io, Gigalixir, or Kamal.

## Deployment/runtime model

Phoenix apps build with `mix release` into an OTP release containing the BEAM VM, the app, and all dependencies; runtime configuration comes from environment variables in `config/runtime.exs`. The release runs as a single OS process with an embedded supervision tree: Endpoint (web server), Repo pool, PubSub, Oban (if used), and all application processes. Clustering (libcluster, DNS) allows multiple nodes for realtime scaling and distributed PubSub; deployments are rolling restarts of containers or hot upgrades (rare). `mix phx.new --docker` generates a multi-stage Dockerfile, and `mix precommit` (format, compile --warnings-as-errors, test) is the standard pre-push check.

## How it compares to siblings

Phoenix is the Elixir equivalent of Rails: full-stack, generator-driven, convention-oriented, with contexts instead of models and LiveView instead of Hotwire. Ecto is its persistence layer (and can be used standalone), while Nerves and Broadway are not web frameworks at all — they extend the same OTP/Elixir runtime to embedded devices and data pipelines. Within web, the closest competitor is Rails (Ruby); Phoenix's differentiators are the BEAM's concurrency model, LiveView, and Channels rather than the MVC skeleton, which looks familiar.

## Dependencies and machine requirements

- **Runtime and toolchain:** the `phoenix` 1.8 library requires Elixir 1.15+, but the current `phx_new` 1.8.14 installer and install guide require Elixir 1.17+ and Erlang/OTP 25+. Also Mix, Hex and rebar3 (`mix local.hex`, `mix local.rebar`), Git, and `inotify-tools` on Linux for file watching.
- **Framework dependencies:** `phoenix` pulls `plug`, `plug_crypto`, `telemetry`, `phoenix_pubsub`, `phoenix_template`, and `websock_adapter`. Generated apps add a server (`bandit` by default, `plug_cowboy` optional), `phoenix_live_view` 1.1 with `phoenix_html`, `phoenix_ecto` + `ecto_sql` + an adapter (`postgrex` or `ecto_sqlite3`), `jason`, `swoosh` for mail, `oban` for jobs, and `tailwind`/`esbuild` via npm for assets.
- **External services:** PostgreSQL is the generated and recommended database; SQLite is supported, MySQL via `myxql`. No Redis is required for Phoenix itself (PubSub is in-BEAM on one node; multi-node uses Erlang clustering, or a Redis adapter only if chosen). Oban reuses the Postgres database; no broker unless you add Broadway.
- **Native build prerequisites:** none for Elixir itself; Node.js/npm for esbuild and Tailwind v4 assets (skip with `--no-assets` or API-only apps); a C compiler only for NIFs or some hex packages.
- **Machine requirements (practical, workload-dependent):** one BEAM node typically uses ~150–500 MB RSS for a small app; LiveView/Channel state scales with concurrent connections (per-process heaps), so size RAM for expected users. An 8 GB / 4-core laptop is comfortable for development; a small production node starts around 1–2 vCPU / 1 GB plus PostgreSQL. Disk: a few hundred MB for the release and deps.
- **Operating system and architecture:** macOS/Linux/Windows for development (Elixir runs on Windows; WSL2 is smoother); production is a `mix release` on Linux containers (amd64/arm64). Clustering needs TCP 4369 (`epmd`) plus the Erlang distribution port range (e.g. 9100–9109) open between nodes.

## Related notes

- `frameworks/elixir/phoenix/syntax.md`
- `frameworks/elixir/phoenix/strengths-and-weaknesses.md`
- `frameworks/elixir/ecto/purpose-and-work.md`
- `frameworks/elixir/broadway/purpose-and-work.md`
- `languages/elixir/syntax.md`
- `languages/elixir/strengths-and-weaknesses.md`
