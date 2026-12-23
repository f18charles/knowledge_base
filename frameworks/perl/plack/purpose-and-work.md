---
title: Plack Purpose and Work
type: framework
status: draft
confidence: medium
sources:
  - https://metacpan.org/pod/Plack
  - https://plackperl.org/
  - https://metacpan.org/pod/PSGI
tags: [frameworks, perl, plack, purpose]
created: 2026-12-23
updated: 2026-12-23
---

# Plack — purpose and work

## What it is / purpose

Plack is the reference implementation of **PSGI (Perl Server Gateway Interface)** and a toolkit around it. Its purpose is to be Perl's universal web boundary: one tiny interface (an app is a coderef `($env) -> [status, headers, body]`) so that any framework or application can run on any web server, and any middleware can wrap any app. Around that interface Plack provides the `plackup` runner, server adapters/handlers, a middleware stack and builder, request/response helpers, small utility apps (static files, URL mapping, proxying), and an in-process test harness.

Plack is **not a full web framework and not MVC**: it has no ORM, routing DSL, controllers, templates, validation, or built-in authentication. It is the layer *under* frameworks — Catalyst, Dancer2, and Mojolicious (via `Mojo::Server::PSGI`) all expose or consume PSGI — and a toolkit for people who want to write a small app or custom middleware directly on the interface. Choose Plack when you need middleware/glue between apps and servers, when writing reusable middleware, or when a minimal PSGI app is all you need.

## How it works

**Architecture.** PSGI defines the contract; Plack implements the moving parts. A **PSGI application** is a coderef that gets an `$env` hashref (CGI-like request variables plus `psgi.*` capability flags and `psgi.input`/`psgi.errors` handles) and returns a three-element arrayref: HTTP status, flat arrayref of headers, and a body (arrayref of byte strings or an IO-like object with `getline`). For streaming, the app returns a callback instead of the triple if `psgi.streaming` is enabled. A **PSGI server/handler** (Starman, Twiggy, `HTTP::Server::PSGI`, FastCGI, CGI) translates HTTP sockets/records into `$env` and writes the response back. **Middleware** is just a function from app to app: a `Plack::Middleware` object wraps `$self->app` and can inspect/modify `$env` before, post-process the response after, short-circuit with its own response, or enable streaming. `Plack::Builder` provides the declarative DSL (`enable`, `mount`, `wrap_if`) to compose middleware and apps, and `Plack::Runner`/`plackup` loads the app and starts a chosen handler.

**Request lifecycle.**
1. `plackup app.psgi` (or Starman/FastCGI) loads the file; its last expression must be a PSGI app coderef. `Plack::Builder` wraps it with the configured middleware stack.
2. A server handler accepts a connection, parses the HTTP request, and builds `$env`: `REQUEST_METHOD`, `SCRIPT_NAME`, `PATH_INFO`, `QUERY_STRING`, `SERVER_*`, `HTTP_*`, `CONTENT_*`, `psgi.input` (body stream), `psgi.errors`, `psgi.url_scheme`, and capability flags.
3. The handler calls the outermost middleware with `$env`; each middleware does pre-processing, calls `$self->app->($env)`, and post-processes the response (headers, body, logging).
4. The inner app (a framework's PSGI adapter, a mounted Plack app, or hand-written dispatch) reads `$env` or wraps it in `Plack::Request`, runs business logic, and returns the PSGI triple (or uses `Plack::Response->finalize`).
5. Streaming apps return a callback; the server calls it with a responder, the app writes chunks via `$writer->write(...)` and calls `$writer->close` (or `$writer->close` with no args).
6. The handler serializes headers/body to HTTP (chunked encoding for streams when needed) and closes or keeps the connection. Exceptions bubble to the handler (500) unless middleware catches them.

**Core building blocks.**
- Interface: the PSGI spec (`PSGI::FAQ`, `psgi.*` env keys).
- Runner/servers: `Plack::Runner` (`plackup`), `Plack::Handler::*` (HTTP::Server::PSGI, Starman, Twiggy, FCGI, CGI).
- Middleware: `Plack::Middleware` base class, `Plack::Builder` (`enable`, `enable_if`, `mount`, `wrap_if`), built-ins (`Static`, `Session`, `AccessLog`, `Runtime`, `StackTrace`, `Lint`, `Conditional`, `ContentLength`, `Deflater`, `Auth::Basic`, `XSendfile`, `ReverseProxy`).
- Helpers: `Plack::Request`, `Plack::Response`, `Plack::Util` (headers, `inline_object`, `load_psgi`), `Plack::MIME`.
- Apps: `Plack::App::URLMap`, `Plack::App::File`, `Plack::App::Directory`, `Plack::App::Proxy`, `Plack::App::WrapCGI`/`CGIBin`.
- Testing: `Plack::Test`, `Plack::Test::MockHTTP`.

## Key concepts

| Concept | What it means in practice |
|---|---|
| PSGI app | Coderef `sub { my $env = shift; return [200, \@headers, \@body] }` — the only required interface. |
| `$env` | Hashref with CGI-style request keys, `psgi.input`/`psgi.errors` handles, and `psgi.*` flags. |
| PSGI response | `[status, flat header arrayref, body arrayref-or-IO]`; streaming returns a callback instead. |
| Middleware | App-to-app wrapper: `call($env)` does pre/post work around `$self->app->($env)`. |
| Builder | DSL for the middleware stack: `enable`, `enable_if`, `mount`, `wrap_if`. |
| Handler/server | Adapter that speaks HTTP/CGI/FastCGI and calls the PSGI app; Starman/Twiggy are separate distributions. |
| `plackup` | Runner CLI: `-s` server, `-p` port, `-M` middleware, `-a` app file, `-r` reload. |
| Mounting | `mount '/prefix' => $app` strips the prefix from `PATH_INFO` and extends `SCRIPT_NAME`. |

## Typical stack & ecosystem

- **Under frameworks:** Catalyst (`Shop->psgi_app`), Dancer2 (`Dancer2->psgi_app`), Mojolicious (`Mojo::Server::PSGI`), and many smaller apps all plug into PSGI; Plack middleware wraps any of them.
- **Servers:** Starman (preforking, synchronous, production workhorse), Twiggy (AnyEvent event loop, non-blocking/streaming), `HTTP::Server::PSGI` (development), FastCGI/CGI handlers for shared/legacy hosting, `uWSGI`/mod_psgi adapters.
- **Middleware:** `Static`, `Session`/`Session::Cookie`/`Session::Store::*`, `AccessLog`, `Runtime`, `StackTrace`, `Lint`, `ContentLength`, `Deflater`, `Conditional`, `Recursive`, `Auth::Basic`, `XSendfile`, `ReverseProxy`, `Head`.
- **Apps/utilities:** `Plack::App::URLMap`, `File`, `Directory`, `Proxy`, `WrapCGI`, `CGIBin`; `Plack::Request`/`Response` for hand-written apps.
- **Testing:** `Plack::Test` with `HTTP::Request::Common` + `Test::More`/`prove`.
- **Ops:** systemd/container + Starman; nginx in front for TLS/HTTP2/static; logs via `AccessLog` and app logging; health-check app mounted at `/healthz`.

## Deployment / runtime model

Development: `plackup -r app.psgi` (single-process `HTTP::Server::PSGI` with reload). Production: run under **Starman** (`plackup -s Starman --workers N --preload-app app.psgi`, or the `starman` binary) supervised by systemd/container orchestration, usually behind nginx/Traefik terminating TLS and serving static files. Starman workers are forked, synchronous processes handling one request at a time; connections and DB handles must be created after fork (lazy per worker), and in-memory state is per worker. For event-driven/streaming workloads, Twiggy (AnyEvent) or another async server can host PSGI apps that respect `psgi.nonblocking`/`psgi.streaming`, but frameworks must cooperate with the event loop. Configuration is environment variables plus whatever the app file or builder reads (`PLACK_ENV` is set by `plackup` for development/deployment/test); there is no configuration framework or hot reload in production — restart workers to deploy.

## How it compares to siblings

Plack is not a competitor to Mojolicious, Catalyst, or Dancer2 so much as the ground they stand on: all three run on PSGI, and Plack middleware can wrap any of them. Compared with writing raw CGI/mod_perl handlers, Plack gives a portable interface, middleware, and modern servers. Compared with Mojolicious's self-contained stack (own event loop, server, client), Plack is only the interface and toolkit — it does not provide routing, realtime, or async APIs; those come from frameworks. In Ruby/Python terms, Plack is Rack + Rack::Builder + rackup, and PSGI is Rack/WSGI.

## Related notes

- `frameworks/perl/plack/syntax.md` — PSGI app, runner, middleware, mounting, streaming, testing.
- `frameworks/perl/plack/strengths-and-weaknesses.md` — what Plack is and isn't good for.
- `frameworks/perl/mojolicious/purpose-and-work.md` — full framework that can also be served via PSGI.
- `frameworks/perl/catalyst/purpose-and-work.md` — MVC framework on PSGI.
- `frameworks/perl/dancer2/purpose-and-work.md` — lightweight framework on PSGI.
- `languages/perl/syntax.md` — Perl coderefs and closures used by PSGI apps.
