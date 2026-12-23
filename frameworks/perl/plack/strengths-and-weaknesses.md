---
title: Plack Strengths and Weaknesses
type: framework
status: draft
confidence: medium
sources:
  - https://metacpan.org/pod/Plack
  - https://plackperl.org/
  - https://metacpan.org/pod/PSGI
tags: [frameworks, perl, plack, strengths, weaknesses]
created: 2026-12-23
updated: 2026-12-23
---

# Plack — strengths and weaknesses

One file, both sides. TL;DR: Plack is the PSGI interface and toolkit, not a web framework — choose it as the portability/middleware layer under Perl apps, for writing reusable middleware, or for very small PSGI apps; do not choose it expecting routing, MVC, ORM, validation, or batteries. Its value is in standardization and composition: any PSGI app, any PSGI server, any middleware.

## Quick verdict table

| | Good fit | Poor fit |
|---|---|---|
| Domain | Middleware, server adapters, app/glue layers, micro PSGI apps, static/proxy mounts | Full web apps/APIs with routing, auth, validation, templates |
| Team | Perl infrastructure developers; teams integrating multiple frameworks | Application teams wanting batteries and conventions |
| Runtime | Any PSGI server (Starman, Twiggy, FastCGI/CGI); dev with `plackup` | Async apps without an async server; non-Perl stacks |
| Data | Whatever your app uses (DBI/DBIC/Redis) directly | Anyone expecting an ORM or data layer |

## One overall reason to choose Plack

If you can only remember one thing: **Plack is Perl's Rack/WSGI — one tiny interface that makes every framework run on every server and every middleware wrap every app; its value is compatibility and composition, not features.** Learn it to deploy, wrap, and connect Perl web code; don't mistake it for the framework you'd write a business app in.

## Reasons to use Plack (the why, not the where)

1. **One interface, many servers/frameworks.** Write to PSGI once and run under Starman, Twiggy, FastCGI, CGI, or in tests; mix Catalyst/Dancer2/Mojolicious/raw apps in one stack.
2. **Middleware composition without framework lock-in.** `Plack::Builder` stacks middleware around any app, so sessions, logging, static files, CORS, and compression are shared concerns.
3. **Small, stable spec.** The PSGI contract (coderef → triple + `$env` flags) is easy to reason about, test, and implement; it has been stable for over a decade.
4. **Test any PSGI app in-process.** `Plack::Test` exercises apps and middleware without sockets or servers.
5. **Server ecosystem.** Starman (preforking) and Twiggy (event loop) are mature, separate, and interchangeable at the interface boundary.
6. **Minimal dependencies for glue code.** A hand-written PSGI dispatch app or a custom middleware needs only Plack and core Perl.

## Strengths

1. **Portability.** The same app runs on CGI, FastCGI, preforking, and event-loop servers — critical for shared hosting, legacy migrations, and containers.
2. **Middleware model is simple and powerful.** Wrapping `$self->app` with pre/post logic covers auth, sessions, logging, caching, static files, compression, and error pages.
3. **Framework interoperability.** Mount a Mojolicious realtime app next to a Catalyst admin app and a Dancer2 API under one URL map; they share middleware and servers.
4. **Standardized testing.** `Plack::Test` + `HTTP::Request::Common` make every app/middleware testable in-process with plain `Test::More`.
5. **Useful helper classes.** `Plack::Request`/`Plack::Response` bring structure to hand-written apps; `Plack::Util` handles headers and IO bodies.
6. **Development tooling.** `plackup -r` reload, `Lint` middleware for spec compliance, `StackTrace` for HTML exceptions, `AccessLog` for request logs.
7. **Composable apps.** `Plack::App::URLMap`, `File`, `Directory`, `Proxy`, `WrapCGI` cover common infrastructure without writing code.
8. **Frozen, dependable spec.** PSGI 1.1 has not needed breaking changes; code and middleware written years ago still compose.

## Weaknesses

1. **Not a framework.** No router/controllers/MVC, ORM, migrations, validation, auth, templates, sessions-by-default, or JSON helpers — you write dispatch and pick libraries.
2. **PSGI's synchronous core model.** A request is a function call that returns a response; concurrency is delegated to the server (preforking vs event loop), and async/streaming depends on server cooperation and `$env` flags.
3. **Streaming/non-blocking is fragile across servers.** Delayed responses only work when `psgi.streaming` is true; Twiggy vs Starman behavior differs; many frameworks don't support streaming at all.
4. **No server in the core distribution.** Production server (Starman/Twiggy) is a separate distribution to install, configure, and keep updated; `plackup`/`HTTP::Server::PSGI` is development-only.
5. **Middleware quality and ordering pitfalls.** Middleware order changes behavior significantly; abandoned or old middleware can break on new PSGI apps, and writing correct middleware (header cloning, response body handling, streaming) is subtle.
6. **Performance overhead of stacked middleware.** Each layer adds Perl subroutine calls and response copying; deep stacks and buffering middleware can hurt latency/memory for large bodies.
7. **Per-worker state and forking gotchas.** DB connections created before fork are shared incorrectly; sessions/caches need external stores; preforking multiplies memory.
8. **Configuration is DIY.** No config object, DI, or environment framework beyond `PLACK_ENV` and `Plack::Runner` options; every app invents its own startup convention.
9. **Aging community and documentation.** Core docs are good but examples are scattered; newer Perl developers often skip Plack and go straight to a full framework, so middleware maintenance is thin.
10. **Not where the ecosystem's energy is.** New Perl web development centers on Mojolicious (with its own PSGI adapter) or non-Perl stacks; Plack's role is stable plumbing rather than active feature growth.

## When to use Plack

- Deploying or wrapping an existing PSGI-based framework/app, especially under Starman or FastCGI.
- Writing reusable middleware (auth, logging, headers, static serving, CORS) shared across Perl apps.
- Mounting multiple apps (a realtime Mojolicious/AnyEvent app, an admin Catalyst app, static files) under one URL map.
- Building tiny internal PSGI apps where only static files, a proxy, or a health endpoint are needed.
- Testing PSGI apps and middleware in-process with `Plack::Test`.

## When NOT to use Plack

- Building a typical web application or JSON API — use Mojolicious, Dancer2, or Catalyst on top of PSGI instead.
- Anything needing an ORM, validation, auth, sessions, and templates out of the box.
- Event-driven or streaming-heavy services without an event-loop PSGI server (Twiggy) and careful compatibility work.
- Non-Perl environments or teams without PSGI familiarity.
- Production deployments that expect the toolkit to provide a supported server, process manager, and config system (Starman + supervisor + config are separate choices).

## Related notes

- `frameworks/perl/plack/syntax.md` — PSGI app, `plackup`, middleware, mounting, streaming, `Plack::Test`.
- `frameworks/perl/plack/purpose-and-work.md` — interface, architecture, deployment.
- `frameworks/perl/mojolicious/strengths-and-weaknesses.md` — full framework with its own stack and PSGI adapter.
- `frameworks/perl/catalyst/strengths-and-weaknesses.md` — MVC framework running on PSGI.
- `frameworks/perl/dancer2/strengths-and-weaknesses.md` — lightweight framework on PSGI.
- `languages/perl/strengths-and-weaknesses.md` — Perl language trade-offs.

## Open questions

- Is PSGI/Plack essentially finished (stable plumbing), and is that a strength or a sign of ecosystem stagnation?
- How much middleware is actually shared across Catalyst/Dancer2/Mojolicious apps in practice, versus each framework's own equivalents?
- For streaming/realtime in Perl, is Twiggy + PSGI a viable path, or does Mojolicious's own event loop make PSGI streaming irrelevant?
- Does Starman remain the default production PSGI server for new Perl services, or are FastCGI/container setups eroding it?
