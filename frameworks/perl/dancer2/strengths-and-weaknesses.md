---
title: Dancer2 Strengths and Weaknesses
type: framework
status: draft
confidence: medium
sources:
  - https://metacpan.org/pod/Dancer2
  - https://perldancer.org/
  - https://github.com/PerlDancer/Dancer2
tags: [frameworks, perl, dancer2, strengths, weaknesses]
created: 2026-12-23
updated: 2026-12-23
---

# Dancer2 — strengths and weaknesses

One file, both sides. TL;DR: pick Dancer2 when you want Perl's simplest route-DSL web framework — a readable app in one file, PSGI deployment, Template Toolkit/JSON, plugins for DBIC/DBI/auth — for small APIs, internal tools, microsites, and prototypes. Avoid it for realtime/async workloads, complex MVC domains, or anything needing built-in ORM, validation, and auth out of the box; Mojolicious or Catalyst usually fit those better.

## Quick verdict table

| | Good fit | Poor fit |
|---|---|---|
| Domain | Small JSON APIs, internal tools, microsites, admin UIs, prototypes | Realtime/WebSocket apps, streaming, large MVC domains |
| Team | Perl developers who want minimal ceremony and fast onboarding | Teams needing built-in ORM, MVC conventions, auth suites |
| Runtime | Synchronous PSGI apps on Starman; modest concurrency | High-concurrency/long-lived connections, async I/O fan-out |
| Data | DBIC or DBI via plugins; small schemas | Complex relational domains needing first-class ORM conventions and migrations |

## One overall reason to choose Dancer2

If you can only remember one thing: **Dancer2 is the shortest path from "an idea for a Perl web app" to a running PSGI application — a tiny keyword DSL, JSON and templates built in, pluggable engines, and a plugin for whatever database/auth you need.** It is at its best for small, synchronous web apps and APIs where readability and low ceremony beat framework features; when the app grows into async/realtime or heavy domain modeling, move to Mojolicious or Catalyst.

## Reasons to use Dancer2 (the why, not the where)

1. **Minimal, readable DSL.** `get '/products/:id' => sub { route_param 'id'; ... }` — a Perl developer can read an entire Dancer2 app in minutes.
2. **One-file to structured app.** Start with `app.pl`, grow into `lib/Shop.pm` + `bin/app.pl` + config files without changing the DSL.
3. **PSGI-native.** Runs on Starman/plackup/FastCGI and accepts any Plack middleware; no proprietary server or process model.
4. **Pluggable engines.** Template Toolkit, JSON, sessions, and logging are swappable via config — use defaults, change only what you need.
5. **Keyword-adding plugins.** `Dancer2::Plugin::DBIC`, `Database`, `Auth::Tiny`, session engines, and more extend the app without subclassing or boilerplate.
6. **Low dependency footprint compared with Catalyst.** Core plus a few plugins gets a working app running quickly.
7. **Quick JSON APIs.** `serializer => 'JSON'`, `to_json`/`from_json`, and `status` make small REST-style endpoints short and clear.

## Strengths

1. **Lowest ceremony in Perl web frameworks.** Route definitions, params, rendering, and sessions are all simple keywords; a working API fits in a screenful.
2. **Fast onboarding.** Familiar to anyone who has seen Sinatra/Flask; Perl teams can hand off an app without a framework manual.
3. **Hooks cover common cross-cutting needs.** `before`, `after`, `before_routing`, `before_template_render`, and `on_route_exception` handle auth checks, headers, and logging without middleware plumbing.
4. **Template Toolkit and JSON built in.** Server-rendered HTML and JSON responses both work out of the box; sessions are a config line plus a keyword.
5. **Config layering by environment.** `config.yml` + `environments/*.yml` + `DANCER_ENVIRONMENT` gives clean dev/test/prod separation.
6. **DBIC support via plugin.** `plugin 'DBIC'; schema('default')->resultset('Product')` brings the DBIx::Class ORM into a minimal framework with little glue.
7. **Testability.** `Dancer2::Test` provides in-process HTTP assertions (`get_ok`, `status_is`, `content_like`) without sockets.
8. **Runs anywhere PSGI runs.** Starman, plackup, FastCGI, CGI handlers, or embedded in a larger Plack app; middleware composes cleanly.
9. **Lightweight mental model.** Engines, plugins, hooks, routes — small surface area, easy to reason about and debug.

## Weaknesses

1. **No ORM, models, or migrations in core.** Data access depends on Dancer2::Plugin::DBIC/Database and DBIC extensions; there is no model layer or schema convention.
2. **No validation, auth, or form framework in core.** Input checking is hand-written (`from_json` + `if`), and authentication relies on plugins of varying maturity.
3. **Synchronous only.** No promises, event loop, WebSockets, or async HTTP; handlers block Starman workers, and realtime requires a different framework or a mounted async app.
4. **No MVC conventions.** Routes can live in one file or many; on large projects, without discipline, apps become a pile of routes with scattered DB calls.
5. **Plugin ecosystem is smaller and unevenly maintained.** Compared with Catalyst's plugin history or Mojolicious's core+blessed companions, some Dancer2 plugins are lightly maintained.
6. **Global keyword DSL can blur boundaries.** `params`, `request`, `session`, `config` are global keywords; testability and reuse outside routes need deliberate service extraction.
7. **Per-worker state and sessions.** Preforked workers do not share memory; YAML/file sessions need shared storage, and cookie sessions need careful secret management.
8. **Template escaping is opt-in.** Template Toolkit does not auto-escape HTML; forgetting `| html` on user input causes XSS.
9. **Smaller community and fewer examples.** Less documentation, fewer blog posts and answers than mainstream frameworks; some docs lag behind versions.
10. **Not ideal for long-lived connections or CPU-bound work.** No streaming helper, no background workers in core; queues and external services are added separately.
11. **Perl's general weaknesses apply.** Dynamic typing, CPAN dependency drift, and a shrinking hiring pool — Dancer2 doesn't solve them.

## When to use Dancer2

- Small-to-medium JSON APIs and internal tools where a short, readable Perl app is the goal.
- Microsites and server-rendered HTML pages using Template Toolkit with sessions and simple forms.
- Prototypes and proofs of concept that may grow into a structured Dancer2 app.
- Teams that know Perl and PSGI and want something lighter than Catalyst with fewer dependencies.
- Services that need to run as a PSGI app behind Starman/FastCGI on existing infrastructure.
- Small admin UIs over an existing DBIC schema or raw DBI database.

## When NOT to use Dancer2

- Realtime/WebSocket apps, streaming endpoints, or async-heavy services (Mojolicious or a non-Perl stack).
- Large, complex domains needing a first-class MVC structure, ORM conventions, and migrations (Catalyst + DBIC, or a modern non-Perl framework).
- Applications requiring built-in validation, authentication, authorization, and admin tooling out of the box.
- High-traffic APIs where per-worker blocking and memcached/Redis-backed sessions would need significant extra infrastructure.
- Teams without Perl experience or with no appetite for CPAN dependency management.

## Related notes

- `frameworks/perl/dancer2/syntax.md` — routes, config, plugins/hooks, DBIC/DBI, sessions, tests.
- `frameworks/perl/dancer2/purpose-and-work.md` — engines, request lifecycle, deployment.
- `frameworks/perl/mojolicious/strengths-and-weaknesses.md` — realtime/async Perl alternative.
- `frameworks/perl/catalyst/strengths-and-weaknesses.md` — MVC/DBIC Perl alternative.
- `frameworks/perl/plack/strengths-and-weaknesses.md` — PSGI layer Dancer2 runs on.
- `languages/perl/strengths-and-weaknesses.md` — Perl language trade-offs.

## Open questions

- For a new Perl app, what does Dancer2 offer over a single-file Mojolicious::Lite or a thin Plack app besides familiarity?
- How actively are the key plugins (DBIC, Database, Auth::Tiny, session engines) maintained, and are any a security risk to depend on?
- Should teams standardize on Dancer2 for small internal tools or treat it as a stepping stone to Mojolicious as requirements grow?
- Is Dancer2's 0.4xxx line heading to a 1.0 with stronger compatibility guarantees, or will it stay in incremental maintenance?
