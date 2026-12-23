---
title: Catalyst Purpose and Work
type: framework
status: draft
confidence: medium
sources:
  - https://metacpan.org/pod/Catalyst
  - https://www.catalystframework.org/
  - https://metacpan.org/dist/Catalyst-Runtime
tags: [frameworks, perl, catalyst, purpose]
created: 2026-12-23
updated: 2026-12-23
---

# Catalyst — purpose and work

## What it is / purpose

Catalyst is a mature **MVC web framework for Perl**, built on PSGI and designed for structured, long-lived web applications. Its purpose is to separate request handling (controllers and dispatch), domain data (models, typically DBIx::Class), and presentation (views such as Template Toolkit or JSON), while providing a component system, configuration loading, and a large ecosystem of plugins and action roles. Catalyst is the "enterprise Perl" framework: it favors explicit architecture, convention-free component wiring, and the rich DBIx::Class ORM over minimal ceremony.

It is the framework you inherit in established Perl shops and choose when a project needs a full MVC stack with an ORM, reusable controllers/actions, and a well-understood path to PSGI deployment. It is not realtime-first and not minimal: its strengths are structure and ecosystem, its cost is weight and moving parts spread across several CPAN distributions.

## How it works

**Architecture.** A Catalyst application is a class (`Shop`) built with Moose and `use Catalyst`, configured with plugins and `__PACKAGE__->config`, then `setup()` scans for components. Controllers (`Shop::Controller::*`) hold action methods annotated with attributes. The dispatcher matches the request path against the controller namespace and action attributes (`:Path`, `:Local`, `:Chained`/`:CaptureArgs`/`:Args`, `:Private`), building an action chain. Models (`Shop::Model::*`, usually DBIx::Class schemas) and views (`Shop::View::*`) are **components**: lazily constructed singletons per request context and fetched by name (`$c->model('DB::Product')`, `$c->view('HTML')`). Everything is exposed to actions through the context object `$c` (`$c->req`, `$c->res`, `$c->stash`, `$c->forward`, `$c->detach`). The whole application is a PSGI app (`Shop->psgi_app`), so Plack middleware and PSGI servers wrap and run it.

**Request lifecycle.**
1. A PSGI server (Starman, `HTTP::Server::PSGI`, FastCGI/CGI handler) accepts the request and calls the PSGI app returned by `Shop->psgi_app` (possibly wrapped in Plack middleware).
2. Catalyst builds a context `$c` (`Catalyst::Request`/`Catalyst::Response` plus config, stash, components).
3. `begin` actions run, then the dispatcher resolves the path to an action chain (controller namespace + attributes). `auto` actions run and may return false to stop dispatch.
4. The matched action runs with `($self, $c, @args)`. It reads params (`$c->req->params`), queries models (`$c->model('DB::Product')->search(...)`), stashes data (`$c->stash`), and either returns to the chain, forwards (`$c->forward`), detaches (`$c->detach`), or sets the response and returns.
5. `end` actions run: typically the RenderView action forwards to a view (`View::HTML`/`View::JSON`) that renders the stash into `$c->response->body`.
6. `$c->response` is returned as the PSGI response; the server writes it. The preforking worker becomes free for the next request.
7. Errors can route to `:Private` error actions or be thrown as exceptions (`$c->error`, `Catalyst::Exception`), rendered per configuration (`Catalyst::Plugin::StackTrace` in development).

**Core building blocks.**
- Application class (`Shop.pm`): `use Catalyst qw/.../`, config, `setup()`; plugins are Catalyst roles loaded at `use Catalyst`.
- Controllers and actions: attribute-based dispatch, chained actions, `begin`/`auto`/`end`, `:ActionClass` (REST/custom), `$c->forward`/`$c->detach`.
- Models: `Catalyst::Model` subclasses, DBIx::Class via `Catalyst::Model::DBIC::Schema`; resultsets and `txn_do` transactions.
- Views: `Catalyst::View::TT` (Template Toolkit), `Catalyst::View::JSON`, custom views; data flows via `$c->stash`.
- Context API: `$c->req`, `$c->res`, `$c->stash`, `$c->config`, `$c->model`, `$c->view`, `$c->component`, `$c->uri_for`, `$c->forward`, `$c->detach`, `$c->flash`/`$c->session` (with plugins).
- PSGI/Plack layer: `Shop->psgi_app`, `Plack::Builder` middleware, Starman/`plackup`.
- Tooling: `catalyst.pl` (skeleton), `shop_create.pl` (controller/model/view), `Catalyst::Test`, `Test::WWW::Mechanize::Catalyst`.

## Key concepts

| Concept | What it means in practice |
|---|---|
| Context `$c` | Per-request hub: request, response, stash, config, component access, forward/detach. |
| Action attribute | Dispatch metadata on a controller sub (`:Path`, `:Chained`, `:Args`, `:Private`). |
| Chained dispatch | Reusable parent actions capture path args; child actions consume the rest. |
| Component | Named, lazily built model/view/service object addressed via `$c->model`/`$c->view`/`$c->component`. |
| Stash | Hash of data passed from actions to views (`$c->stash(template => ..., products => ...)`). |
| `forward` vs `detach` | Forward calls an action and returns; detach transfers control permanently. |
| `begin`/`auto`/`end` | Special actions around dispatch/action/rendering; `auto` returning false stops the request. |
| PSGI app | `Shop->psgi_app` is the boundary to Plack middleware and PSGI servers. |

## Typical stack & ecosystem

- **Data:** DBIx::Class schema (`Catalyst::Model::DBIC::Schema`), `DBIx::Class::Migration` or `DBIx::Class::DeploymentHandler` for schema versioning, Postgres/MySQL/SQLite.
- **Views:** Template Toolkit (`Catalyst::View::TT` + `Catalyst::Action::RenderView`), JSON (`Catalyst::View::JSON`), or custom views; forms via `HTML::FormFu`/`Catalyst::Controller::FormFu` or hand-built templates.
- **Web plumbing (CPAN):** `Catalyst::Plugin::Session`, `Catalyst::Plugin::Session::Store::Redis`/DBIC, `Catalyst::Authentication::Store::DBIx::Class`, `Catalyst::Action::REST`, `Catalyst::Plugin::Cache`, `Catalyst::Plugin::I18N`, `Catalyst::Plugin::Static::Simple`.
- **Server/middleware:** `Catalyst::Devel` for scaffolding, `Starman` preforking PSGI server, `Plack::Builder` middleware (`Session`, `AccessLog`, `Static`, `CORS`), nginx in front for TLS/static files.
- **Testing:** `Catalyst::Test` (`ctx_request`), `Test::WWW::Mechanize::Catalyst`, `Test::DBIx::Class`, `Test::More`/`prove`.
- **Ops:** log4perl or Catalyst's debug log, `-Debug`/`ConfigLoader` modes, health route as a normal controller action.

## Deployment / runtime model

Catalyst apps deploy as PSGI applications: `app.psgi` builds the app (`Shop->psgi_app`, wrapped in Plack middleware) and a PSGI server runs it. Development uses `script/shop_server` (or `plackup`); production typically uses **Starman** with several preforking workers (`--workers N`, `--preload-app` to load the app once before forking), or a FastCGI/CGI handler through Plack for older hosts. Workers are synchronous: each handles one request at a time, so capacity is worker count times handler speed; slow DB queries or external HTTP calls need timeouts and background job queues. No shared memory exists between workers: sessions typically live in cookies or a shared store (Redis/DBIC), and caches must be externalized. Configuration comes from `shop.conf`/YAML/JSON via `ConfigLoader` plus `__PACKAGE__->config` defaults and environment variables; no hot reload (restart workers, with Starman/`plackup` graceful restart support). Logs go to stderr or log4perl appenders collected by the process supervisor.

## How it compares to siblings

Against **Mojolicious**, Catalyst is the heavier, older MVC framework: DBIx::Class models, Template Toolkit views, Moose components, and a huge CPAN plugin ecosystem, but no built-in event loop, WebSockets, or non-blocking I/O — while Mojolicious is dependency-light, realtime-first, and async. Against **Dancer2**, Catalyst is more structured (explicit MVC components, chained dispatch, Moose) and heavier to set up, whereas Dancer2 is a minimal route-DSL framework closer to Flask/Sinatra. Against **Plack**, Catalyst is a full application framework that runs on PSGI; Plack is the middleware/server toolkit underneath. Relative to modern non-Perl stacks, Catalyst's closest analogues are classic MVC frameworks like Catalyst-era Rails or Spring MVC before async/reactive shifts.

## Dependencies and machine requirements

- **Perl:** Catalyst-Runtime 5.90xx declares **Perl 5.8.3+** in its META, but real-world use targets **Perl 5.16+ (5.26–5.40 recommended)** — modern Moose, DBIx::Class, Template Toolkit, and CPAN tooling assume a maintained Perl. Core prerequisites come from CPAN and are installed automatically by cpanm.
- **Core Perl modules:** `Moose` ≥ 2.14, `MooseX::Getopt`, `MooseX::MethodAttributes`, `Plack` ≥ 0.9991, `HTTP::Body`, `HTTP::Request`/`HTTP::Response`, `LWP`, `URI`, `JSON::MaybeXS`, `Path::Class`, `Tree::Simple`, `Try::Tiny`, `namespace::clean`, `MIME::Base64`, `Encode` — a sizeable pure-Perl dependency tree.
- **Perl modules for a working app (separate dists):** `Catalyst::Devel` (`catalyst.pl`, `shop_create.pl`), `Catalyst::Action::RenderView`, `Catalyst::View::TT` + `Template`, `Catalyst::View::JSON`, `Catalyst::Model::DBIC::Schema` + `DBIx::Class` + `DBD::Pg`/`DBD::mysql`, `Catalyst::Plugin::Session` + a store, `Catalyst::Authentication::Store::DBIx::Class`, `Starman` for production.
- **System packages (Debian/Ubuntu example):** `build-essential cpanminus libpq-dev libmysqlclient-dev libssl-dev` — a C compiler and `make` for XS modules such as `DBD::Pg`/`DBD::mysql` (plus the DB client headers); add `libexpat1-dev`/`libgd-dev` only for optional XML/image add-ons. macOS: Xcode CLT; Windows: Strawberry Perl (some CPAN modules need extra work on Windows, so Linux/macOS is smoother).
- **External services:** none required to boot the framework. PostgreSQL/MySQL/SQLite when models use DBIx::Class; Redis/DBIC/file store for sessions if not using cookie sessions; TLS certificates only if the app terminates HTTPS itself (usually nginx does).
- **Machine (dev):** 2 cores / 4 GB RAM minimum (8 GB comfortable when installing the long CPAN chain and compiling templates/DBIC classes). Disk ~0.5–1.5 GB for Perl, modules, and build artifacts.
- **Machine (prod):** Starman workers are heavy because each loads Moose, DBIC, and plugins — budget **~80–200 MB RSS per worker**, so 4 workers already use ≈ 0.5–1 GB. Typical sizing: 2 vCPU / 2–4 GB for a modest app; 4+ vCPU / 4–8 GB for busier ones. Handlers block, so scale by adding workers (and DB connections), not just CPU.
- **OS / architecture:** Linux (preferred), macOS, BSD, Windows via Strawberry Perl (less tested); x86-64 and ARM; containers running `plackup -s Starman app.psgi`, typically behind nginx for TLS and static files.

## Related notes

- `frameworks/perl/catalyst/syntax.md` — app setup, controllers, dispatch, DBIC models, Plack middleware, testing.
- `frameworks/perl/catalyst/strengths-and-weaknesses.md` — when Catalyst still fits.
- `frameworks/perl/mojolicious/purpose-and-work.md` — modern async/WebSocket Perl alternative.
- `frameworks/perl/dancer2/purpose-and-work.md` — minimal route-DSL alternative.
- `frameworks/perl/plack/purpose-and-work.md` — PSGI runtime Catalyst depends on.
- `languages/perl/syntax.md` — Perl 5 and Moose basics.
