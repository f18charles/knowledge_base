---
title: Dancer2 Purpose and Work
type: framework
status: draft
confidence: medium
sources:
  - https://metacpan.org/pod/Dancer2
  - https://perldancer.org/
  - https://github.com/PerlDancer/Dancer2
tags: [frameworks, perl, dancer2, purpose]
created: 2026-12-23
updated: 2026-12-23
---

# Dancer2 — purpose and work

## What it is / purpose

Dancer2 is a **lightweight, Sinatra-inspired web framework for Perl**. Its purpose is to make small-to-medium web applications and JSON APIs quick to write and easy to read: define routes with `get`/`post` keywords, read parameters, render a template or `to_json`, and you have an app. It runs on PSGI (so any PSGI server and Plack middleware can host it), and its functionality is assembled from pluggable engines — routes, logger, template engine (Template Toolkit default), serializer (JSON built in), session engine — plus CPAN plugins that add keywords (`schema` for DBIx::Class, `database` for DBI, auth helpers, etc.).

Dancer2 is aimed at teams that want a minimal route-DSL framework without giving up Perl's ecosystem: small APIs, prototypes, internal tools, microsites, and small business apps. It is not an MVC framework (no models/controllers convention), not realtime/async, and not batteries-included: ORM, validation, and auth come from plugins or application code.

## How it works

**Architecture.** A Dancer2 app is a class (often the default `Dancer2` app, or a subclass like `Shop`) plus a set of routes registered by the `get`/`post`/... keywords. Under the hood, `Dancer2::Core::App` collects routes, engines, plugins, hooks, and config. Each request enters through the PSGI app returned by `Dancer2->psgi_app`: `Dancer2::Core` builds a `Dancer2::Core::Request` and `Dancer2::Core::Response`, creates or reuses the app's context, runs `before` hooks and routing, then invokes the matching route handler, runs `after` hooks, and returns the PSGI response through the PSGI runner (`Dancer2::Core::Runner`, or `Dancer2::Handler` for dev). **Engines** are swappable components: `Dancer2::Template::TemplateToolkit`, `Dancer2::Serializer::JSON`, `Dancer2::Session::YAML`, `Dancer2::Logger::*`. Each app works synchronously: one request is handled to completion on one worker.

**Request lifecycle.**
1. A PSGI server (Starman, `plackup`, `dancer2` dev runner) calls the PSGI app with the environment hash.
2. `Dancer2::Core` builds the request/response objects and invokes the app's `before` hooks (path/headers available; may `send_error`/`halt`).
3. The router matches `method + path` against routes in registration order, extracting `:param` and splat segments. `before_routing` runs before matching; `pass` in a handler continues to the next matching route.
4. The route handler runs. It reads `route_param`, `query_parameters`, `body_parameters`, `params`, or `request->body`; calls plugins/services; and builds a response with `to_json`, `template`, `status`+`return`, `redirect`, or `send_error`.
5. `after` hooks run (headers, logging). Template rendering hooks (`before_template_render`) apply when a template is rendered.
6. The response is serialized to the PSGI tuple, written by the server, and the worker moves on. Exceptions in route handlers trigger `on_route_exception` or the default error response (`show_errors` in development).

**Core building blocks.**
- Route keywords: `get`, `post`, `put`, `patch`, `del`, `any`; `prefix`; `pass`, `halt`, `redirect`, `send_error`.
- Request/response access: `request`, `response`, `route_param`, `query_parameters`, `body_parameters`, `params`, `splat`, `status`, `content_type`.
- Rendering/serialization: `template` (Template Toolkit engine by default), `to_json`/`from_json`, `session`.
- Configuration: `set`, `config`, YAML files (`config.yml`, `environments/*.yml`), `DANCER_ENVIRONMENT`/`DANCER_CONFDIR`.
- Extensibility: `plugin` (Dancer2::Plugin subclasses adding keywords), `hook` (lifecycle interception), PSGI/Plack middleware around the app.

## Key concepts

| Concept | What it means in practice |
|---|---|
| Route keyword | `get '/p/:id' => sub {...}` registers method+pattern to a handler; first match wins. |
| `prefix` | Adds a path prefix to subsequent routes in the file/package. |
| Keywords | Exported functions (`params`, `to_json`, `template`, `session`, `send_error`) — the whole DSL. |
| Engine | Swappable implementation of templates, serialization, sessions, or logging. |
| Plugin | CPAN module that adds keywords/services (`plugin 'DBIC'` → `schema`). |
| Hook | Lifecycle callback (`before`, `after`, `before_template_render`, `on_route_exception`). |
| `pass` / `halt` / `send_error` | Continue to next route, stop quietly, or stop with an error status. |
| Synchronous request | Handler runs to completion on one worker; no event loop or promises. |

## Typical stack & ecosystem

- **HTTP:** Dancer2 app as PSGI, served by Starman (preforking) or `plackup`; nginx in front for TLS/HTTP2/static files.
- **Data:** `Dancer2::Plugin::DBIC` (DBIx::Class schema + migrations via DBIC extensions) or `Dancer2::Plugin::Database` (raw DBI with placeholders); `Dancer2::Plugin::Redis`/cache plugins for external state.
- **Views:** Template Toolkit by default (`views/*.tt`), `Dancer2::Template::Mason`/`Hood`/`Handlebars` via CPAN; JSON APIs usually skip templates.
- **Plugins:** `Dancer2::Plugin::Auth::Tiny` (route-level login requirement), `Session::YAML`/`Session::DBIC`/cookie sessions, `Dancer2::Plugin::I18N`, `Dancer2::Plugin::PageNation`? (pagination), `Dancer2::Plugin::WebService`? Many small community plugins.
- **Config:** `config.yml` + `environments/{development,production,test}.yml`; env vars via `DANCER_ENVIRONMENT`, `DANCER_CONFDIR`.
- **Testing:** `Dancer2::Test` (`get_ok`, `status_is`, `content_like`) in-process; `Plack::Test` for PSGI-level tests; `Test::More`/`prove`.
- **Ops:** Dancer2 logger engine (`Dancer2::Logger::File`/`Console`), Starman workers, health-check route; no built-in metrics.

## Deployment / runtime model

Development: `dancer2 -p 5000 app.pl` (or `plackup app.pl`) runs a single-process server; `DANCER_ENVIRONMENT=development` picks `environments/development.yml` and enables `show_errors`. Production: run the PSGI app under **Starman** (`plackup -s Starman --workers 8 --preload-app bin/app.pl` or `starman bin/app.pl`) behind nginx, or as a FastCGI/CGI app on older hosts. Workers are forked, synchronous processes: each handles one request at a time, and memory/state is per worker (sessions must use YAML/DBIC/Redis or signed cookies, not in-memory). Configuration ships as YAML files per environment, with `DANCER_ENVIRONMENT` selecting the overlay; secrets come from environment variables (read via `$ENV{...}` in config, since YAML files should not hold production secrets). There is no hot reload in production and no shared state; restart workers to deploy. Logging goes to the configured logger engine (often stderr captured by systemd/container logging).

## How it compares to siblings

Against **Mojolicious**, Dancer2 is smaller and simpler — pure route DSL, no bundled server/event loop/WebSockets/promises, synchronous handlers — while Mojolicious is a complete realtime stack with its own server and async tooling. Against **Catalyst**, Dancer2 is intentionally unopinionated about models/views: no Moose components, no chained-action MVC, much less setup, but also no DBIx::Class integration in core and fewer enterprise plugins. Against **Plack**, Dancer2 is an application framework built for PSGI; Plack is the interface, middleware, and server adapter layer that Dancer2 runs on and can be wrapped with. In the broader Perl world, Dancer2 is to Catalyst roughly what Flask is to Django (though Mojolicious is also a strong Flask-ish option).

## Dependencies and machine requirements

- **Perl:** current Dancer2 (2.3.x, 2026) requires **Perl 5.14+**; earlier 0.4xxx releases accepted older Perls. Optional XS "recommends" (`Cpanel::JSON::XS`, `YAML::XS`, `Class::XSAccessor`, `HTTP::XSHeaders`, `HTTP::XSCookies`) are used automatically when installed — they need a C compiler.
- **Dependencies (installed by cpanm):** `Plack` ≥ 1.0040, `Moo` ≥ 2, `Type::Tiny`, `Template`/`Template::Tiny`, `YAML`, `JSON::MaybeXS`, `HTTP::Headers::Fast`, `Hash::MultiValue`, `Config::Any`, `CLI::Osprey`, `Crypt::URandom`, `Path::Tiny`, `MIME::Base64`, `Ref::Util`, `Safe::Isa`, `Data::Censor`, and others — mostly pure Perl unless recommended XS modules build.
- **Optional modules:** Template Toolkit (`Template`) for richer views, `Dancer2::Plugin::DBIC` + `DBIx::Class` + `DBD::Pg`/`DBD::mysql`, `Dancer2::Plugin::Database` (DBI), `Dancer2::Plugin::Auth::Tiny`, `Starman` or `Twiggy` as production server, `YAML::XS`/`Cpanel::JSON::XS` for speed.
- **System packages (Debian/Ubuntu example):** `build-essential cpanminus libssl-dev libexpat1-dev` for XS builds, plus `libpq-dev` (DBD::Pg) and/or `libmysqlclient-dev`/`libmariadb-dev` for MySQL, `libyaml-dev` for YAML::XS. macOS: Xcode CLT; Windows: Strawberry Perl.
- **External services:** none required for core. PostgreSQL/MySQL/SQLite only when a DB plugin is used; Redis or a shared file store for sessions across workers; TLS certificates only for HTTPS (usually terminated by the reverse proxy).
- **Machine (dev):** 1–2 cores / 2 GB RAM is sufficient (4 cores / 4–8 GB comfortable when also running a DB locally and building XS modules). Disk ~200–500 MB for Perl + modules.
- **Machine (prod):** Starman workers are lighter than Catalyst's (no Moose/DBIC unless your plugins add them) — roughly **40–100 MB RSS per worker** plus the app. A small API runs on 1 vCPU / 512 MB–1 GB (2 workers); plan 2 vCPU / 2 GB for moderate traffic and one DB pool per worker. Put nginx/Traefik in front for TLS, HTTP/2, and static files.
- **OS / architecture:** Linux, macOS, BSD, Windows (Strawberry Perl); x86-64 and ARM; containers (`plackup -s Starman bin/app.pl`). Because it is PSGI, it runs on any PSGI server.

## Related notes

- `frameworks/perl/dancer2/syntax.md` — routes, config, hooks/plugins, DBIC/DBI, sessions, tests.
- `frameworks/perl/dancer2/strengths-and-weaknesses.md` — fit and trade-offs.
- `frameworks/perl/mojolicious/purpose-and-work.md` — realtime-first Perl framework.
- `frameworks/perl/catalyst/purpose-and-work.md` — MVC-heavy alternative.
- `frameworks/perl/plack/purpose-and-work.md` — PSGI interface underneath Dancer2.
- `languages/perl/syntax.md` — Perl 5 syntax used in handlers.
