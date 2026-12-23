---
title: Catalyst Syntax
type: framework
status: draft
confidence: medium
sources:
  - https://metacpan.org/pod/Catalyst
  - https://www.catalystframework.org/
  - https://metacpan.org/dist/Catalyst-Runtime
tags: [frameworks, perl, catalyst, syntax]
created: 2026-12-23
updated: 2026-12-23
---

# Catalyst — syntax

Catalyst is a classic **MVC web framework for Perl** built on PSGI: an app class (`use Catalyst`), controllers with action attributes (`:Path`, `:Args`, `:Chained`, `:Local`, `:Private`), models usually backed by DBIx::Class, and views (Template Toolkit for HTML, JSON views for APIs). It is Moose-based and component-oriented (`$c->model('DB::Product')`, `$c->view('HTML')`) and relies on Plack for middleware and servers (Starman, HTTP::Server::PSGI, FastCGI). Unlike Mojolicious it is synchronous: actions block until they return a response, and concurrency comes from preforking workers. `catalyst.pl` and `shop_create.pl` generate the skeleton and components.

## Brief history / versions

- **2005** — Sebastian Riedel (sri) and contributors release Catalyst as a successor to Maypole: Moose-based MVC with DBIx::Class, Template Toolkit, and attribute-driven dispatch.
- **5.0–5.6 (2006–2008)** — `:Path`/`:Args`/`:Chained` dispatch stabilizes; `Catalyst::Plugin::*` ecosystem grows; `Catalyst::Devel` scaffolds apps.
- **5.7–5.8 (2009–2011)** — PSGI/Plack migration replaces the old engines; `catalyst.pl`, `shop_create.pl`, `Catalyst::Action::RenderView` becomes the default end action.
- **5.9–5.90 (2012–2020) and 5.90xx (current)** — Incremental releases: `Catalyst::Controller::ActionRole`, `forward`/`detach` refinements, deprecations removed, `Catalyst::Runtime` as the core distribution; companions (`Catalyst::Devel`, `View::TT`, `View::JSON`, `Model::DBIC::Schema`, `Action::REST`, `Plugin::Session`, `Authentication::*`) stay separately versioned.

## Feature overview

**Dispatch and controllers**
- Attribute actions: `sub index :Path :Args(0)`, `:Local`, `:Private`, `:PathPart('products') :CaptureArgs(1)` with `:Chained('/')`/`:Chained('product')`
- Dispatch types: `Path`, `Local`, `Chained`, `Args`, `CaptureArgs`, `Private`; `begin`/`auto`/`end` special actions; `:ActionClass` for REST/custom dispatch
- `$c->forward('action')`, `$c->detach('action')`, `$c->redirect_to`, `$c->uri_for`; REST via `Catalyst::Action::REST` (`:ActionClass('REST')` + `GET`/`POST`/`PUT`/`DELETE`) from CPAN

**Models, views, and components**
- Models: DBIx::Class through `Catalyst::Model::DBIC::Schema` (`$c->model('DB::Product')->search(...)`) or any `Catalyst::Model`
- Views: Template Toolkit (`Catalyst::View::TT`) for HTML, `Catalyst::View::JSON` for JSON APIs; `$c->stash` carries data to views
- `ConfigLoader` plugin reads `shop.conf`/YAML/JSON; `$c->config` for settings; components are lazy singletons per request context
- Validation/auth/sessions from CPAN: `Catalyst::Plugin::Session`, `Catalyst::Authentication::Store::DBIx::Class`, form handlers — not in core

**PSGI, middleware, deployment**
- App is a PSGI app (`Shop->psgi_app`); Plack middleware (`Plack::Builder`) adds sessions, logging, CORS, static files
- Servers: Starman (preforking), `Catalyst::Engine::HTTP` dev server, FastCGI/CGI via Plack handlers
- Core is synchronous/blocking — no built-in promises, WebSockets, or event loop

## Outline

- Project layout and bootstrap
- Controllers, actions, and chained dispatch
- Configuration and component wiring
- Middleware: Plack builder, begin/auto, plugins
- Models and persistence with DBIx::Class
- Validation and error handling
- Async, streaming, and concurrency
- Testing
- Unique-syntax / API cheat sheet
- Deliberately missing
- Pitfalls worth internalizing

## Project layout and bootstrap

```text
Shop/  lib/Shop.pm  lib/Shop/Controller/{Root,Products}.pm  lib/Shop/Model/DB.pm
       lib/Shop/View/HTML.pm  root/  script/{shop_server,shop_create.pl}  t/
```

```perl
# lib/Shop.pm
package Shop;
use Moose;
use namespace::autoclean;
use Catalyst qw/ConfigLoader Static::Simple/;     # plugins loaded as Catalyst roles

our $VERSION = '0.01';

__PACKAGE__->config(
    name         => 'Shop',
    default_view => 'HTML',
    'View::HTML' => { INCLUDE_PATH => [ Shop->path_to('root', 'src') ] },
);

__PACKAGE__->setup();                             # loads config, models, views; finalizes dispatch
1;
```

```perl
# lib/Shop/Controller/Root.pm (generated, trimmed)
package Shop::Controller::Root;
use Moose;
use namespace::autoclean;
BEGIN { extends 'Catalyst::Controller' }
__PACKAGE__->config(namespace => '');

sub index :Path :Args(0) {
    my ($self, $c) = @_;
    $c->stash(template => 'index.tt');
}

sub default :Path {
    my ($self, $c) = @_;
    $c->response->status(404);
    $c->stash(template => 'error/404.tt');
}
__PACKAGE__->meta->make_immutable;
1;
```

## Controllers, actions, and chained dispatch

```perl
# lib/Shop/Controller/Products.pm — chained actions: /products/:id and /products/:id/edit
package Shop::Controller::Products;
use Moose;
use namespace::autoclean;
BEGIN { extends 'Catalyst::Controller' }

# Chained parent: matches /products and captures one arg from /products/42
sub product :Chained('/') :PathPart('products') :CaptureArgs(1) {
    my ($self, $c, $id) = @_;
    my $product = $c->model('DB::Product')->find($id);
    $c->detach('not_found') unless $product;           # private error action (same controller)
    $c->stash(product => $product);
}

# GET /products/42 -> Template Toolkit view
sub view :Chained('product') :PathPart('') :Args(0) {
    my ($self, $c) = @_;
    $c->stash(template => 'products/view.tt');
}

# GET /products/42/edit -> requires login
sub edit :Chained('product') :PathPart('edit') :Args(0) {
    my ($self, $c) = @_;
    $c->detach('forbidden') unless $c->user_exists;    # private error action
    $c->stash(template => 'products/edit.tt');
}

# Plain path actions on the same controller: GET /products/list?page=2
sub list :Path :Args(0) {
    my ($self, $c) = @_;
    my $page = $c->req->query_params->{page} // 1;
    my $rs = $c->model('DB::Product')->search(undef, {
        rows => 20, page => $page, order_by => { -asc => 'id' },
    });
    $c->stash(products => [$rs->all], template => 'products/list.tt');
}
__PACKAGE__->meta->make_immutable;
1;
```

## Configuration and component wiring

```perl
# ConfigLoader merges shop.conf (or .yml/.json) from the app home into $c->config;
# __PACKAGE__->config(...) in Shop.pm supplies defaults.
$c->config->{items_per_page};
$c->config->{'Model::DB'}{connect_info}{dsn};

# Components are the DI mechanism: models, views, and custom components are
# constructed lazily, cached, and addressed by name from controllers.
my $schema = $c->model('DB');                    # Shop::Model::DB instance
my $tt     = $c->view('HTML');                   # view component
my $svc    = $c->component('Shop::Service::Pricing');

# Custom component: package Shop::Service::Pricing; use Moose; extends 'Catalyst::Component';
#   sub quote { ... }   ->  $c->component('Shop::Service::Pricing')->quote($item);
```

## Middleware: Plack builder, begin/auto, plugins

```perl
# app.psgi — Catalyst is a PSGI app; Plack middleware wraps it.
use Plack::Builder;
use Shop;

builder {
    enable 'AccessLog', format => 'combined';
    enable 'Session', state => 'cookie';         # Plack::Middleware::Session (CPAN)
    enable 'Static', path => qr{^/static/}, root => 'root/static';
    Shop->psgi_app;
};
```

```perl
# Catalyst-level interception: special actions run around every request.
sub begin :Private {
    my ($self, $c) = @_;
    $c->stash(api_version => $c->config->{api_version} // 'v1');
}

sub auto :Private {
    my ($self, $c) = @_;
    if ($c->req->path =~ m{^api/} &&
        !(($c->req->headers->header('Authorization') // '') =~ /^Bearer \S+$/)) {
        $c->response->status(401);
        $c->response->content_type('application/json');
        $c->response->body('{"error":"unauthenticated"}');
        return 0;                                # false stops dispatch
    }
    return 1;                                    # true continues to the action
}

sub end :Private {
    my ($self, $c) = @_;
    return if $c->response->body || $c->response->status == 401;
    $c->forward('View::HTML');
}
```

## Models and persistence with DBIx::Class

```perl
# lib/Shop/Model/DB.pm — DBIx::Class schema bound as model "DB"
package Shop::Model::DB;
use strict;
use warnings;
use base 'Catalyst::Model::DBIC::Schema';        # CPAN: Catalyst::Model::DBIC::Schema

__PACKAGE__->config(
    schema_class => 'Shop::Schema',
    connect_info => {
        dsn      => 'dbi:Pg:dbname=shop',
        user     => 'shop',
        password => $ENV{SHOP_DB_PASSWORD},
        RaiseError => 1,
        AutoCommit => 1,
    },
);
1;
```

```perl
# lib/Shop/Schema/Result/Product.pm — DBIx::Class result class (excerpt)
package Shop::Schema::Result::Product;
use DBIx::Class::Core;
__PACKAGE__->table('products');
__PACKAGE__->add_columns(
    id          => { data_type => 'integer', is_auto_increment => 1 },
    name        => { data_type => 'varchar', size => 100 },
    price_cents => { data_type => 'integer' },
);
__PACKAGE__->set_primary_key('id');
1;

# Usage in controllers: search/rspec chaining, find, create, update, delete
my $rs   = $c->model('DB::Product')->search({ price_cents => { '>' => 100 } }, { order_by => 'name' });
my $prod = $c->model('DB::Product')->find($id);
my $new  = $c->model('DB::Product')->create({ name => $n, price_cents => $p });
$prod->update({ price_cents => $p });
$prod->delete;
# Transactions: $c->model('DB')->txn_do(sub { ... });
```

## Validation and error handling

```perl
# Validation: core has no validator. Use HTML::FormFu / Catalyst::Controller::FormValidator
# from CPAN, or check params/body directly and put errors in stash.
my $p = $c->req->params;                         # hashref of GET+POST params
my @errors;
push @errors, 'name is required'        unless defined $p->{name} && length $p->{name};
push @errors, 'price_cents must be int' unless defined $p->{price_cents} && $p->{price_cents} =~ /\A\d+\z/;

if (@errors) {
    $c->response->status(422);
    $c->stash(errors => \@errors, template => 'products/form.tt');
    $c->detach;                                  # stop after rendering the error view
}

# JSON request bodies: decode with JSON::MaybeXS (or let Catalyst::View::JSON handle it)
my $body = eval { decode_json($c->req->body) } or do {
    $c->response->status(400);
    $c->res->content_type('application/json');
    $c->res->body('{"error":"invalid JSON"}');
    $c->detach;
};

# Error actions: $c->detach('not_found') / $c->detach('forbidden') run Private actions
sub not_found :Private {
    my ($self, $c) = @_;
    $c->response->status(404);
    $c->stash(template => 'error/404.tt', message => 'Not found');
}

sub forbidden :Private {
    my ($self, $c) = @_;
    $c->response->status(403);
    $c->stash(template => 'error/403.tt', message => 'Forbidden');
}
```

## Async, streaming, and concurrency

```perl
# Core Catalyst is synchronous: an action holds a worker until it returns. Concurrency
# comes from the PSGI server (Starman preforking workers); slow DB/HTTP calls block.
#   plackup -s Starman --workers 8 --port 5000 app.psgi
#   # or: STARMAN_WORKERS=8 shop_server

# Realtime/streaming: mount a non-blocking PSGI app (e.g. Mojolicious or an
# AnyEvent/Twiggy endpoint) alongside Catalyst routes in app.psgi.
#   use Mojo::Server::PSGI;
#   my $realtime = Mojo::Server::PSGI->new(app => MyRealtimeApp->new)->to_psgi_app;
#   builder { mount '/ws' => $realtime; Shop->psgi_app; };

# External jobs (email, payments, image processing): push to Gearman/Redis/Minion
# and return 202 Accepted; never do slow work in the request worker.
```

## Testing

```perl
# t/products.t — in-process PSGI requests (Catalyst::Test) + Test::More
use Test::More;
use Catalyst::Test 'Shop';

my ($res, $c) = ctx_request('/products/1');
is $res->code, 200, 'product page responds';
like $res->content, qr/Widget/, 'renders product name';
is $c->stash->{product}->name, 'Widget', 'product stashed for the view';

# 404 path through the chained action's private error action
my ($missing) = ctx_request('/products/999999');
is $missing->code, 404, 'missing product renders 404';

done_testing;

# Browser-like flows: Test::WWW::Mechanize::Catalyst (CPAN)
#   my $mech = Test::WWW::Mechanize::Catalyst->new(catalyst_app => 'Shop');
#   $mech->get_ok('/products'); $mech->submit_form_ok({ with_fields => { name => 'X' } });
# DB fixtures: Test::DBIx::Class or a test DSN pointing at a disposable database.
```

## Unique-syntax / API cheat sheet

| Feature | Syntax | Note |
|---|---|---|
| App class | `use Catalyst qw/ConfigLoader/; __PACKAGE__->setup;` | `setup()` loads components and finalizes dispatch |
| Controller | `BEGIN { extends 'Catalyst::Controller' }` + `__PACKAGE__->meta->make_immutable;` | Moose-based |
| Path action | `sub index :Path :Args(0) { my ($self, $c) = @_; }` | matches the controller's namespace path |
| Local action | `sub create :Local :Args(0)` | matches under the controller path only |
| Chained | `:Chained('parent') :PathPart('edit') :Args(0)` | parent uses `:CaptureArgs(n)` |
| Private | `sub not_found :Private` | reachable via `$c->detach('not_found')` |
| Forward/detach | `$c->forward('View::HTML'); $c->detach('action')` | forward returns; detach stops the chain |
| Params | `$c->req->params->{name}`, `$c->req->query_params` | hashrefs; no automatic validation |
| Model | `$c->model('DB::Product')->search({...}, {...})` | DBIx::Class resultset |
| View | `$c->stash(template => 'products/view.tt')` | Template Toolkit; JSON via `forward('View::JSON')` |
| Config | `$c->config->{key}` | merged from `shop.conf` by ConfigLoader |
| Middleware | `builder { enable 'Session'; Shop->psgi_app }` | Plack middleware around the PSGI app |
| PSGI | `Shop->psgi_app` | hand to Starman/plackup/FastCGI |
| Test | `my ($res, $c) = ctx_request('/path');` | `Catalyst::Test` in-process request |
| URL building | `$c->uri_for('/products', $id)` | absolute URI for links/redirects |

## Deliberately missing

- No ORM, migrations, or DB layer in core — DBIx::Class (`Catalyst::Model::DBIC::Schema`) or plain DBI is added separately; migrations via DBIC extensions.
- No JSON view, template engine, session, authentication, validation, or REST dispatch in the core runtime — all separately versioned CPAN distributions.
- No async/await, promises, event loop, or WebSocket support; handlers are synchronous.
- No built-in HTTP server for production (development server and PSGI handlers only).
- No static typing or parameter binding; Moose adds object structure, not request validation.

## Pitfalls worth internalizing

- **Missing `$c->detach` after rendering an error.** Setting status/body and continuing lets the action fall through to `end` and the default RenderView, overwriting or double-rendering the response.
- **`auto` must return true.** Returning nothing/false silently stops dispatch; forgetting `return 1` turns every request into a 404/empty response.
- **`forward` vs `detach`.** `$c->forward` returns to the caller (and its return value is the action's result); `$c->detach` never returns. Using `forward` for error paths leads to code after the call running unexpectedly.
- **Chained action argument order.** `:CaptureArgs` consume path segments in chain order; `:Args` must come last and matches the remaining segments. Mismatched `Args(0)` vs `Args(1)` yields 404s that look like routing bugs.
- **Action attribute typos become 404s.** `:PathPart` vs `:Path`, missing `:Args`, or wrong case silently change matching (`:Local` vs `:Path`); check routes with the debug log.
- **Implicit end action and content type.** RenderView renders a template when stash has one; a response with a body already set can still be overwritten unless `end` checks `$c->response->body`. Set `content_type` for JSON and forward to the JSON view explicitly.
- **Blocking workers.** A slow DB query or external HTTP call blocks a Starman worker; with N workers, N slow requests queue everything. Set timeouts and move long work to background jobs.
- **Per-worker state.** Models/components are cached per request context, and prefork workers mean in-memory caches are per worker and not shared or invalidated across processes.
- **Generated app versions.** `catalyst.pl` output depends on `Catalyst::Devel`; old tutorials use removed plugins and pre-PSGI deployment (`mod_perl`); verify against installed versions.
- **Regex path checks in `auto`.** `$c->req->path =~ m{^api/}` must account for the app's base path/namespace; prefer `$c->action->namespace` or chained controllers for auth boundaries.
