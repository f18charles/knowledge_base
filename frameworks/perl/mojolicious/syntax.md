---
title: Mojolicious Syntax
type: framework
status: draft
confidence: medium
sources:
  - https://docs.mojolicious.org/
  - https://mojolicious.org/
  - https://metacpan.org/pod/Mojolicious
tags: [frameworks, perl, mojolicious, syntax]
created: 2026-12-23
updated: 2026-12-23
---

# Mojolicious — syntax

Mojolicious is a **full realtime web framework** for Perl 5: a non-blocking event loop (`Mojo::Reactor` via EV or `IO::Poll`), HTTP/1.1 + WebSocket servers (`Mojo::Server::Daemon`, `hypnotoad`, `morbo`), a router, controllers, Embedded Perl (`.ep`) templates, sessions, validation, JSON, a non-blocking user agent, and promises (`Mojo::Promise`) — in one CPAN distribution with no non-core dependencies. It comes in two syntaxes: **Mojolicious::Lite** (one file: `get '/p/:id' => sub ($c) { ... }`) and the **full app** (`use Mojo::Base 'Mojolicious', -signatures; sub startup ($self) { ... }`). Both use the per-request controller object `$c` (`$c->param`, `$c->render(json => ...)`, `$c->validation`).

## Brief history / versions

- **2008–2009** — Sebastian Riedel (sri) releases Mojolicious (after leading Catalyst) as a self-contained next-generation Perl web framework with bundled templates and WebSockets.
- **1.0 (2010)** — Stable API; `Mojolicious::Lite`, `$c->render`, route DSL.
- **2.0–4.0 (2011–2013)** — Non-blocking event loop, `Mojo::IOLoop`, WebSockets, `hypnotoad` preforking server, `Test::Mojo`.
- **5.0–8.0 (2015–2019)** — `Mojo::Promise`, non-blocking `Mojo::UserAgent`, `Mojolicious::Validator`, `Mojo::JSON`, improved realtime support.
- **9.0 (2022) and 9.x (current line)** — Modern Perl baseline, signatures in examples (`-signatures`), `Mojo::Base` role composition, faster startup; `Mojo::Pg`/`Mojo::SQLite` (separate distributions) as the standard data layer.

## Feature overview

**Routing and controllers**
- `$r->get('/api/v1/products/:id')->to('product#show')`, `post`/`put`/`delete`/`any`/`websocket`, named routes `->name('product_show')`
- Placeholders (`:id`, `*path`), `under` for nested guards/prefixes, `Mojolicious::Lite` for one-file apps, `mojo generate app` scaffolding
- Controllers inherit `Mojolicious::Controller`: `$c->param`, `$c->render`, `$c->redirect_to`, `$c->reply->not_found`, `$c->on(...)` for WebSockets

**HTTP, views, realtime**
- `$c->render(json => {...}, status => 201)`; `template`, `text`, `data`; Embedded Perl `.ep` templates with layouts
- Sessions (`$self->secrets`, `$c->session`), `CSRFProtect` plugin, `Mojolicious::Validator` (`$c->validation`)
- `Mojo::IOLoop` timers/streams, `Mojo::Promise`, non-blocking `Mojo::UserAgent` (`get_p`), thenable `Mojo::Pg`/`Mojo::SQLite`
- Servers: `hypnotoad` (production prefork), `morbo` (dev reload), `Mojo::Server::Daemon`

**Testing and tooling**
- `Test::Mojo`: `get_ok`, `status_is`, `json_is`, `post_ok ... json => {...}`, DOM/CSS selectors for HTML
- `mojo generate app`, `mojo routes`, `mojo eval`, `mojo get`; `Config`/`JSONConfig` plugins for configuration

## Outline

- Lite app vs full app
- Routing, controllers, and `under` guards
- Configuration, helpers, and dependency access
- Middleware: hooks, plugins, and `under`
- Persistence with Mojo::Pg / Mojo::SQLite
- Validation and error responses
- Async: IOLoop, promises, non-blocking DB calls
- WebSockets and realtime
- Testing with Test::Mojo
- Unique-syntax / API cheat sheet
- Deliberately missing
- Pitfalls worth internalizing

## Lite app vs full app

```perl
# app.pl — Mojolicious::Lite: routes and handlers in one file
use Mojolicious::Lite -signatures;

get '/api/v1/products/:id' => sub ($c) {
    my $id = $c->param('id');
    return $c->render(status => 404, json => { error => 'not found' }) unless $id =~ /^\d+$/;
    $c->render(json => { id => $id, name => 'Widget' });
};

app->start;
```

```perl
# lib/Shop.pm — full app (mojo generate app Shop produces this layout)
package Shop;
use Mojo::Base 'Mojolicious', -signatures;

sub startup ($self) {
    $self->secrets([$ENV{SHOP_SECRET} // 'dev-only-secret-change-me']);
    $self->sessions->default_expiration(86_400);
    $self->plugin('JSONConfig', file => $self->home->child('shop.json'));

    my $r = $self->routes;
    $r->get('/api/v1/products/:id')->to('product#show');
    $r->post('/api/v1/products')->to('product#create');
    $r->websocket('/ws/stock')->to('stock#feed');
}
1;
```

```perl
# lib/Shop/Controller/Product.pm
package Shop::Controller::Product;
use Mojo::Base 'Mojolicious::Controller', -signatures;

sub show ($c) {
    my $row = $c->pg->db->query('SELECT id, name FROM products WHERE id = ?',
                                $c->param('id'))->hash;
    return $c->render(status => 404, json => { error => 'not found' }) unless $row;
    $c->render(json => $row);
}
1;
```

## Routing, controllers, and `under` guards

```perl
# Route DSL: placeholders, HTTP verbs, and nested "under" routes
my $api = $r->under('/api/v1' => sub ($c) {
    my $auth = $c->req->headers->header('Authorization') // '';
    return 1 if $auth =~ /^Bearer \S+$/;             # true = continue matching
    $c->render(status => 401, json => { error => 'unauthenticated' });
    return undef;                                    # false = stop, response already sent
});

$api->get('/products')->to('product#list')->name('product_list');
$api->get('/products/:id')->to('product#show');
$api->post('/products')->to('product#create');
$api->delete('/products/:id')->to('product#destroy');

# Inside an action: persist and render
sub create ($c) {
    my $id = $c->pg->db->query(
        'INSERT INTO products (name, price_cents) VALUES (?, ?) RETURNING id',
        $c->param('name'), $c->param('price_cents'))->hash->{id};
    $c->render(status => 201, json => { id => 0 + $id });
}
```

## Configuration, helpers, and dependency access

```perl
# Config: core Config (Perl) or JSONConfig plugin reads a file into $self->config
$self->plugin('JSONConfig', file => $self->home->child('shop.json'));
my $dsn = $self->config->{database_url};

# Helpers are the DI mechanism: named services lazily built once per process.
$self->helper(pg => sub ($self) {
    state $pg = Mojo::Pg->new($self->config->{database_url});
    return $pg;
});
# Use from controllers: $c->pg->db->query(...)
# Environment: SHOP_SECRET, MOJO_MODE (development/production), MOJO_LOG_LEVEL
```

## Middleware: hooks, plugins, and `under`

```perl
# Global hook — runs before routing for every request (logging, security headers)
$self->hook(before_dispatch => sub ($c) {
    $c->res->headers->header('X-Content-Type-Options' => 'nosniff');
    $c->app->log->info($c->tx->remote_address . ' ' . $c->req->method . ' ' . $c->req->url->path);
});

# A plugin is a class with register(); it adds helpers, routes, hooks, or commands.
package Shop::Plugin::Auth;
use Mojo::Base 'Mojolicious::Plugin', -signatures;

sub register ($self, $app, $conf) {
    $app->helper(current_user => sub ($c) {
        my $token = $c->req->headers->header('Authorization') // '';
        return undef unless $token =~ /^Bearer (\S+)$/;
        return $c->pg->db->query('SELECT id, email FROM users WHERE token = ?', $1)->hash;
    });
}
1;
# In startup: $self->plugin('Shop::Plugin::Auth');
# Per-route guard: the `under` route above. Forms: $self->plugin('CSRFProtect');
```

## Persistence with Mojo::Pg / Mojo::SQLite

```perl
# Separate CPAN distributions by the same author: Mojo::Pg, Mojo::SQLite.
# Synchronous style (fine for short queries): ? placeholders everywhere.
my $db = $c->pg->db;
my $one = $db->query('SELECT * FROM products WHERE id = ?', $id)->hash;    # single row or undef
my $all = $db->query('SELECT id, name FROM products ORDER BY id LIMIT ?', 20)->hashes;
my $rows = $db->query('SELECT id, name, price_cents FROM products WHERE price_cents > ?', 100);
while (my $row = $rows->hash) { push @{$c->stash->{products}}, { %$row, id => 0 + $row->{id} }; }

# Async style: Mojo::Pg queries return thenable results, so handlers stay non-blocking.
$c->render_later;
$c->pg->db->query('SELECT id, name FROM products WHERE id = ?', $id)
    ->then(sub ($results) {
        my $row = $results->hash;
        return $c->render(status => 404, json => { error => 'not found' }) unless $row;
        $c->render(json => $row);
    })
    ->catch(sub ($err) {
        $c->app->log->error("db: $err");
        $c->render(status => 500, json => { error => 'internal' });
    });
```

## Validation and error responses

```perl
# Mojolicious::Validator: $c->validation checks params (including JSON body fields).
sub create ($c) {
    my $v = $c->validation;
    $v->required('name')->size(1, 100);
    $v->required('price_cents')->like(qr/^\d+$/);
    if ($v->has_error) {
        return $c->render(status => 422, json => {
            code   => 'VALIDATION_FAILED',
            errors => $v->errors,                 # { name => { message => ... }, ... }
        });
    }
    my $name = $v->param('name');
    # persist, then:
    $c->render(status => 201, json => { name => $name });
}

# JSON bodies are parsed automatically: $c->req->json gives the decoded structure.
# Errors: render explicit status + JSON; let exceptions bubble to the default 500 page in
# development, and catch at action boundaries (logging details server-side) in production.
```

## Async: IOLoop, promises, non-blocking DB calls

```perl
use Mojo::IOLoop;
use Mojo::Promise;

# Timers and deferred rendering: return control to the event loop immediately.
$c->render_later;
Mojo::IOLoop->timer(2 => sub { $c->render(json => { ready => 1 }) });

# Compose parallel outbound calls with promises (no ->wait inside a handler!)
$c->render_later;
my $p1 = $c->ua->get_p('https://inventory.internal/stock/42');   # non-blocking user agent
my $p2 = $c->ua->get_p('https://pricing.internal/price/42');
Mojo::Promise->all($p1, $p2)->then(sub ($results) {
    my ($stock_tx, $price_tx) = @$results;
    $c->render(json => { stock => $stock_tx->res->json, price => $price_tx->res->json });
})->catch(sub ($err) {
    $c->render(status => 502, json => { error => 'upstream unavailable' });
});   # callbacks run on the event loop
```

## WebSockets and realtime

```perl
# Route: $r->websocket('/ws/stock')->to('stock#feed');
sub feed ($c) {
    $c->on(message => sub ($c, $msg) { $c->send("echo: $msg") });
    $c->on(json => sub ($c, $data) {
        $c->send({ type => 'tick', price_cents => 1299 }) if $data->{subscribe};
    });
    $c->on(finish => sub ($c, $code, $reason) {
        $c->app->log->info("ws closed: $code $reason");
    });
    # Push from server-side events (Mojo::IOLoop timer, pub/sub) with $c->send
}
```

## Testing with Test::Mojo

```perl
# t/api.t — run with `prove -lv t/`
use Test::More;
use Test::Mojo;

my $t = Test::Mojo->new('Shop');                     # loads the app in-process, no socket
$t->get_ok('/api/v1/products/1')->status_is(200)->json_is('/id' => 1);

$t->post_ok('/api/v1/products' => json => { name => 'Widget', price_cents => 1299 })
   ->status_is(201)->json_has('/id');

$t->post_ok('/api/v1/products' => json => { name => '' })
   ->status_is(422)->json_is('/code' => 'VALIDATION_FAILED');

$t->get_ok('/api/v1/products')->status_is(401);      # hits the `under` guard

done_testing;
```

## Unique-syntax / API cheat sheet

| Feature | Syntax | Note |
|---|---|---|
| Lite app | `use Mojolicious::Lite -signatures; get '/p/:id' => sub ($c) { ... }; app->start;` | one file, no app class |
| Full app | `use Mojo::Base 'Mojolicious', -signatures; sub startup ($self) { ... }` | `mojo generate app` scaffolds |
| Route | `$r->get('/products/:id')->to('product#show')` | controller `product`, action `show` |
| Guard | `$r->under('/api/v1' => sub ($c) { ... })` | return true to continue; render + undef to stop |
| Param | `$c->param('id')`, `$c->req->json` | params include JSON body fields |
| Render | `$c->render(json => {...}, status => 201)` | also `template`, `text`, `redirect_to` |
| Validation | `$c->validation->required('name')->size(1, 100)` | `->has_error`, `->errors`, `->param` |
| Helper | `$app->helper(pg => sub ($self) { ... })` | lazy service accessor: `$c->pg` |
| Plugin | `Mojo::Base 'Mojolicious::Plugin'` + `sub register ($self, $app, $conf)` | `$app->plugin('Name', %conf)` |
| Hook | `$app->hook(before_dispatch => sub ($c) { ... })` | global request interception |
| Async timer | `Mojo::IOLoop->timer(2 => sub { ... })` + `$c->render_later` | never block the loop |
| Promise | `Mojo::Promise->all($p1, $p2)->then(...)->catch(...)` | non-blocking composition |
| WebSocket | `$r->websocket('/ws')->to('stock#feed')` + `$c->on(message => ...)` | `send`, `on(json => ...)` |
| Test | `my $t = Test::Mojo->new('Shop'); $t->get_ok('/x')->status_is(200)->json_is(...)` | in-process, no socket needed |
| Server | `morbo app.pl` (dev), `hypnotoad app.pl` (prod) | preforking, non-blocking |

## Deliberately missing

- No ORM in core — Mojo::Pg / Mojo::SQLite are thin async query layers; use DBIx::Class or SQL for richer mapping.
- No migrations in core (Mojo::Pg::Migrations is separate; otherwise Sqitch-style tools).
- No authentication/authorization plugin suite — sessions and helpers are provided; auth is application code (some CPAN plugins exist).
- No model layer or Rails-style scaffolding — full apps are routes + controllers + helpers + templates.
- No HTTP/2 server; `hypnotoad`/`Daemon` speak HTTP/1.1 + WebSockets (front with nginx for HTTP/2/TLS).

## Pitfalls worth internalizing

- **Never block the event loop.** `sleep`, synchronous DNS, heavy regex, or long CPU loops inside a handler freeze every connection the worker serves. Use `Mojo::IOLoop->timer`, promises, non-blocking `Mojo::UserAgent` (`get_p`), and async DB queries.
- **`render_later` must be paired with a later render.** Forgetting it makes Mojolicious auto-render an empty response when the action returns; calling it without eventually rendering leaks the request until timeout.
- **Render exactly once.** A second `$c->render` after an async callback already rendered logs an error and is ignored; branch with `return` carefully.
- **`under` must return true to continue.** Returning a false value (including `undef`) stops matching; render before returning false or the client gets a bare 404 from the router.
- **Secrets and sessions.** Set `$self->secrets` to a strong, stable value from the environment; changing it invalidates all sessions. Never commit secrets; cookies are signed, not encrypted by default.
- **Route matching order matters.** Routes match in definition order; a greedy placeholder defined before a specific route can shadow it.
- **Stash and templates are not auto-escaped everywhere.** In `.ep` templates `<%= $x %>` escapes, `<%== $x %>` is raw; be deliberate with raw output to avoid XSS.
- **Preforking servers and in-memory state.** `hypnotoad` runs multiple workers; WebSocket registries, caches, and rate limits in process memory are per worker — use Postgres/Redis for shared state.
