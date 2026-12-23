---
title: Mojolicious Purpose and Work
type: framework
status: draft
confidence: medium
sources:
  - https://docs.mojolicious.org/
  - https://mojolicious.org/
  - https://metacpan.org/pod/Mojolicious
tags: [frameworks, perl, mojolicious, purpose]
created: 2026-12-23
updated: 2026-12-23
---

# Mojolicious — purpose and work

## What it is / purpose

Mojolicious is a **full realtime web framework for Perl** built to be self-contained: one CPAN distribution with zero non-core dependencies that bundles an HTTP/1.1 and WebSocket server, a non-blocking event loop, a router, controllers, a template system, sessions, validation, JSON, a non-blocking HTTP/1.1 user agent, promises, and test tooling. Its purpose is to let a Perl developer ship modern, long-lived, realtime web applications — JSON APIs, WebSocket feeds, streaming endpoints, server-rendered sites — on a non-blocking event loop without assembling a stack from dozens of CPAN modules or depending on mod_perl/CGI-era deployment.

Mojolicious targets both prototypes and production services: `Mojolicious::Lite` turns a single script into a running API, and the same router/controller/plugin concepts scale to a structured application served by `hypnotoad` (a preforking, non-blocking prefork server).

## How it works

**Architecture.** At the base is `Mojo::Reactor` — an event loop using EV when installed, otherwise a pure-Perl `IO::Poll` implementation. `Mojo::IOLoop` wraps the reactor with timers, streams, and promises. On top sits the transaction layer (`Mojo::Transaction::HTTP`, `Mojo::Message::Request`/`Response`, `Mojo::UserAgent`), then `Mojo::Server` implementations (`Daemon`, `Prefork`/`hypnotoad`, CGI, PSGI via `Mojo::Server::PSGI`), then `Mojolicious` itself: routes, controllers, rendering, plugins, helpers, sessions, and validation. Because every connection and outbound request is non-blocking, one worker process can hold many idle and active connections.

**Request lifecycle.**
1. The server accepts a connection and reads the HTTP request into a `Mojo::Message::Request` (method, URL, headers, body; JSON bodies are parsed lazily into `$c->req->json`).
2. A `Mojo::Transaction::HTTP` pairs request and response, wrapped by the controller object `$c` (the `Mojolicious::Controller` instance for this request).
3. `before_dispatch` hooks and the router run. Routes are matched in definition order; `:param` segments are captured; a `under` route can render an error and stop matching. WebSocket requests match `websocket` routes and upgrade the connection.
4. The matched controller action (or Lite closure) runs with `$c`. It may render immediately (`$c->render(json => ...)`) or return after calling `$c->render_later` while timers, promises, async DB queries, or WebSocket events later render/send.
5. The response is finalized (templates rendered, JSON encoded, headers added), `after_dispatch` hooks run, and the server writes the response. For WebSockets the connection stays open and `$c->on(...)` handlers fire on messages, JSON frames, and finish.
6. Keep-alive reuses the connection for the next request; the event loop returns to waiting for events.

**Core building blocks.**
- Routing: `$self->routes` (`Mojolicious::Routes`), `get`/`post`/`put`/`delete`/`any`/`websocket`/`under`, `->to('controller#action')`, `->name(...)`.
- Controllers/actions: `Mojolicious::Controller` (`$c->param`, `$c->render`, `$c->redirect_to`, `$c->reply`, `$c->on`).
- Rendering: `Mojolicious::Renderer` with Embedded Perl (`.ep`) templates, layouts, includes; JSON/text/file rendering through `$c->render`.
- Services: `$app->helper(...)` lazy accessors, `$app->plugin(...)` (`Mojolicious::Plugin`), `$app->hook(...)`, `config`.
- Async: `Mojo::IOLoop` timers/streams, `Mojo::Promise`, non-blocking `Mojo::UserAgent`, `Mojo::Pg`/`Mojo::SQLite` thenable queries.
- Servers and tooling: `morbo` (development, auto-reload), `hypnotoad` (production prefork), `mojo generate app`, `Test::Mojo`.

## Key concepts

| Concept | What it means in practice |
|---|---|
| `$c` (controller) | Per-request object: params, request/response, stash, render, sessions, WebSocket events. |
| Route table | Ordered list of routes; first match wins; `under` nests guards/prefixes. |
| Helper | Lazily built named service (`$app->helper(pg => sub {...})`) accessed as `$c->pg`. |
| Plugin | Reusable extension with `register($self, $app, $conf)` adding helpers/hooks/routes. |
| Hook | Global interception points: `before_dispatch`, `after_dispatch`, `around_dispatch`, etc. |
| `render_later` | Tells Mojolicious the action will render asynchronously; without it, returning renders an empty response. |
| Promise | `Mojo::Promise` for non-blocking composition (`then`, `catch`, `all`, `race`, `wait`). |
| Prefork server | `hypnotoad` runs multiple worker processes, each with its own event loop. |

## Typical stack & ecosystem

- **HTTP/API:** Mojolicious router + controllers, `$c->render(json => ...)`, `Mojo::JSON`; nginx/Traefik in front for TLS, HTTP/2, compression, and static files.
- **Database:** `Mojo::Pg` or `Mojo::SQLite` (separate CPAN distributions, same author) with thenable queries; migrations via `Mojo::Pg::Migrations` or external tools; DBI/DBIx::Class for legacy schemas.
- **Async/integration:** `Mojo::UserAgent` (blocking or `get_p`/`post_p` non-blocking), `Mojo::IOLoop->timer`, `Mojo::Promise`, Minion (separate CPAN job queue) for background work.
- **Templates:** Embedded Perl `.ep` templates with layouts; `Mojo::Template` for ad-hoc rendering.
- **Realtime:** built-in WebSockets; `Mojo::Redis` or Postgres LISTEN/NOTIFY for fan-out across workers.
- **Testing:** `Test::Mojo` in-process requests with JSON/DOM assertions; `Test::More` + `prove`/`yath`.
- **Config/ops:** `Config` or `JSONConfig` plugin, environment variables (`MOJO_MODE`, `MOJO_LOG_LEVEL`), `hypnotoad` with `Mojo::Server::Prefork` tuning (workers, heartbeat, graceful shutdown), `systemd` unit or container.

## Deployment / runtime model

Development uses `morbo app.pl` (single process, reloads on file changes, listens on 3000). Production uses `hypnotoad app.pl` (or `mojo prefork`), which pre-forks worker processes that each run an event loop and share listening sockets; `hypnotoad` supports graceful hot restarts (send `USR2`/`HUP` per its docs) and worker recycling. A single worker handles thousands of idle WebSocket/keep-alive connections because nothing blocks; CPU-bound work must be moved out of the loop (external jobs like Minion, or a separate service). Apps are started from a script or module path via `hypnotoad.conf`/plugin config; logs go to `log/` or stderr depending on `MOJO_LOG_LEVEL`. No shared in-memory state exists across workers — sessions are cookies (client-side, signed), and WebSocket fan-out/background state needs Redis/Postgres/queue. Containers typically run `hypnotoad` as PID 1 or behind `tini`/systemd, with readiness via an HTTP health route.

## How it compares to siblings

Against **Catalyst**, Mojolicious is newer, lighter to install (zero non-core dependencies), and realtime/async-first with its own event loop and WebSocket support, while Catalyst is a classic MVC framework leaning on DBIx::Class and Template Toolkit with a large plugin ecosystem for traditional request/response sites. Against **Dancer2**, both are lightweight and route-DSL-driven, but Dancer2 is PSGI/Plack-based and synchronous, whereas Mojolicious owns its full stack (server, client, event loop) and targets realtime and non-blocking use cases. Against **Plack**, Mojolicious is a complete framework (and can run as a PSGI app via `Mojo::Server::PSGI`), while Plack is only the PSGI interface, middleware toolkit, and server adapters.

## Dependencies and machine requirements

- **Perl:** Mojolicious 9 requires **Perl 5.16+** (current 9.55 META declares `perl 5.016`); a maintained Perl (5.26–5.40) is recommended. Runtime prereqs are tiny: `IO::Socket::IP` ≥ 0.37 and `Sub::Util` ≥ 1.41 (core in modern Perls; otherwise cpanm installs them).
- **Install tooling:** `cpanm Mojolicious` (or `cpan`). The distribution is pure Perl; a C compiler + `make` are needed only for optional XS modules — `EV` (fast event-loop backend), `IO::Socket::SSL` + `Mozilla::CA` (HTTPS/WSS client/server), `DBD::Pg` (with `libpq` headers) for `Mojo::Pg`, `DBD::SQLite` for `Mojo::SQLite`.
- **Optional ecosystem (separate CPAN distributions):** `Mojo::Pg`, `Mojo::SQLite`, `Mojo::Redis`/`Mojo::Redis2`, `Minion` (background jobs, needs a database), `Test::Mojo` (in core). None of them is needed to start a Lite app.
- **System packages (Debian/Ubuntu example):** `perl cpanminus build-essential` for the core; add `libssl-dev libpq-dev libsqlite3-dev` only when building SSL/DB drivers. macOS: Xcode CLT; Windows: Strawberry Perl (bundles `gcc`/`gmake` for XS builds).
- **External services:** none required. PostgreSQL/SQLite only if the app uses Mojo::Pg/Mojo::SQLite; Redis or Postgres for cross-worker WebSocket fan-out and Minion queues; TLS certificates only if `hypnotoad` terminates HTTPS (usually a reverse proxy does).
- **Machine (dev):** any machine with Perl — 1–2 cores / 2 GB RAM is enough; 4 cores / 8 GB if you also build XS modules or run several services locally. Disk ~100–300 MB for Perl + modules (XS build dependencies add a few hundred MB).
- **Machine (prod):** `hypnotoad` is preforking, so memory grows with worker count — budget roughly **50–150 MB RSS per idle worker** plus your app's working set, while non-blocking workers hold many connections cheaply. A small service fits in 1 vCPU / 512 MB–1 GB (2 workers); use 2 vCPU / 2–4 GB with 4–8 workers for typical load. Serve TLS/static assets from nginx/Traefik in front.
- **OS / architecture:** Linux, macOS, BSD, Windows (Strawberry Perl); x86-64 and ARM; containers and PaaS (e.g. `web: hypnotoad app.pl`), no dependency on systemd or a specific init system.

## Related notes

- `frameworks/perl/mojolicious/syntax.md` — Lite/full app, routes, helpers, validation, async, WebSockets, tests.
- `frameworks/perl/mojolicious/strengths-and-weaknesses.md` — fit and trade-offs.
- `frameworks/perl/catalyst/purpose-and-work.md` — MVC alternative with DBIx::Class.
- `frameworks/perl/dancer2/purpose-and-work.md` — lightweight Sinatra-style alternative.
- `frameworks/perl/plack/purpose-and-work.md` — the PSGI interface Mojolicious can also speak.
- `languages/perl/syntax.md` — Perl 5 syntax used in controllers and routes.
