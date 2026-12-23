---
title: Dancer2 Syntax
type: framework
status: draft
confidence: medium
sources:
  - https://metacpan.org/pod/Dancer2
  - https://perldancer.org/
  - https://github.com/PerlDancer/Dancer2
tags: [frameworks, perl, dancer2, syntax]
created: 2026-12-23
updated: 2026-12-23
---

# Dancer2 — syntax

Dancer2 is a **lightweight, Sinatra-inspired web framework for Perl**: a small set of exported keywords (`get`, `post`, `prefix`, `set`, `params`, `template`, `to_json`, `session`, `send_error`) that define routes and handlers directly in a Perl file. It runs on PSGI (`Dancer2->psgi_app`) and is built around pluggable engines — templates (Template Toolkit by default), serializer (JSON built in), sessions, logger — plus CPAN plugins that add keywords such as `schema` (DBIC) or `database` (DBI). Structure is left to you: a Dancer2 app can be one `app.pl` or `bin/app.pl` + `lib/Shop.pm`. There is no ORM, model layer, async handler API, or WebSocket support in core.

## Brief history / versions

- **2009** — Dancer 1 (Alexis Sukrieh) brings a Sinatra-style route DSL to Perl on PSGI; tiny single-file apps become popular.
- **2012–2014** — Dancer2 begins as a clean-slate rewrite (independent codebase, not backwards compatible) with a modular core: engines, plugins, hooks, `Dancer2::Core::App`; stable 0.15/0.16 by 2014.
- **0.2xxx (2017–2019)** — App/route architecture settles: hooks (`before`, `after`, `before_template_render`), serializers, session engines, `Dancer2::Test`; Dancer 1 is deprecated.
- **0.3xxx (2021–2023) and 0.4xxx (current)** — Perl compatibility and performance work, plugin ecosystem (`Dancer2::Plugin::DBIC`, `Database`, `Auth::Tiny`), UTF-8/config fixes; still PSGI/synchronous around short route handlers.

## Feature overview

**Routes and handlers**
- `get '/path' => sub { ... }`, `post`, `put`, `patch`, `del`, `any`; `prefix '/api/v1'` groups routes
- Route params `:id` via `route_param 'id'`; splat via `splat`; `query_parameters`/`body_parameters`/`params`
- `pass` falls through to the next matching route; `halt` stops; `redirect '/url'`; routes in one file or modules loaded via `load_app`

**Responses and views**
- `to_json($data)` / `from_json($body)` built in (JSON serializer); `content_type 'application/json'`
- `template 'products/list', { products => [...] }` (Template Toolkit default), `status`, `send_error('message', 401)`
- Sessions via `set session => 'YAML'` (or other engines) and the `session` keyword

**Configuration, plugins, middleware**
- `set key => 'value'` plus `config.yml` / `environments/<env>.yml`; `config->{key}`; `DANCER_ENVIRONMENT`/`DANCER_CONFDIR`
- Plugins add keywords: `plugin 'DBIC'` → `schema('default')`; `plugin 'Database'` → `database()`; auth/session plugins from CPAN
- Hooks: `before`, `after`, `before_routing`, `before_template_render`, `on_route_exception`; PSGI middleware via `Plack::Builder` around `Dancer2->psgi_app`

## Outline

- Single-file app and bootstrap
- Routes, prefixes, params, JSON
- Configuration and dependency access
- Hooks, plugins, and middleware
- Persistence with DBIC or DBI
- Validation and error handling
- Async, streaming, and concurrency
- Templates and sessions
- Testing with Dancer2::Test
- Unique-syntax / API cheat sheet
- Deliberately missing
- Pitfalls worth internalizing

## Single-file app and bootstrap

```perl
# app.pl — config in code; run with `dancer2 -p 5000` or `plackup -s Starman app.pl`
use Dancer2;
set port        => 5000;
set serializer  => 'JSON';
set show_errors => 1;                    # development only

get '/' => sub { template 'index', { title => 'Shop' } };

get '/api/v1/products/:id' => sub {
    my $id = route_param 'id';
    return to_json({ id => 0 + $id, name => 'Widget' });
};

# Main scripts end with the PSGI coderef that plackup/Starman call
Dancer2->psgi_app;
```

```perl
# lib/Shop.pm — structured app: routes in a class, started by bin/app.pl
package Shop;
use Dancer2;

get '/api/v1/products' => sub {
    return to_json([ { id => 1, name => 'Widget' } ]);
};
1;

# bin/app.pl
use Dancer2;
use FindBin;
use lib "$FindBin::Bin/../lib";
use Shop;                                # registers Shop's routes on the current app
Dancer2->psgi_app;
```

## Routes, prefixes, params, JSON

```perl
prefix '/api/v1';                        # groups following routes

get '/products' => sub {
    my $page = query_parameters->get('page') // 1;
    return to_json({ page => 0 + $page, items => [] });
};

get '/products/:id' => sub {
    my $id = route_param 'id';
    if ($id !~ /\A[1-9]\d*\z/) {
        status 400;
        return to_json({ code => 'INVALID_ID' });
    }
    my $p = find_product($id);
    unless ($p) {
        status 404;
        return to_json({ error => 'not found' });
    }
    return to_json($p);
};

post '/products' => sub {
    my $body = from_json(request->body);           # request->body is raw bytes
    # ... validate and insert ...
    status 201;
    return to_json({ id => 1 });
};

del '/products/:id' => sub { status 204; return ''; };

prefix '';                                       # back to un-prefixed routes

# `pass` lets another route match (e.g. a fallback handler later in the file)
get '/legacy/:name' => sub { pass if route_param('name') eq 'new'; ... };
```

## Configuration and dependency access

```perl
# Code defaults + YAML files: config.yml, environments/development.yml, production.yml
set db_dsn         => $ENV{SHOP_DB_DSN} // 'dbi:Pg:dbname=shop';
set items_per_page => 20;
set session        => 'YAML';
set template       => 'template_toolkit';

my $per_page = config->{items_per_page};

# DI style: small factory helpers or plugins that read config and return services.
use feature 'state';                        # or `use v5.10;` at the top of the app file
sub db_handle {
    state $dbh = DBI->connect(config->{db_dsn}, $ENV{SHOP_DB_USER}, $ENV{SHOP_DB_PASSWORD},
                              { RaiseError => 1 });
    return $dbh;
}
# In a route: my $rows = db_handle()->selectall_arrayref(...);
```

```yaml
# config.yml
serializer: JSON
session: YAML
plugins:
  DBIC:
    default:
      schema: Shop::Schema
      dsn: dbi:Pg:dbname=shop
      user: shop
      password: secret
```

## Hooks, plugins, and middleware

```perl
# Built-in hooks intercept the request lifecycle without middleware plumbing.
hook before => sub {
    if (request->path =~ m{^/api/v1/} && !request->header('Authorization')) {
        send_error('unauthenticated', 401);   # sets response and halts the request
    }
};
hook after => sub { response->header('X-Content-Type-Options' => 'nosniff'); };
hook before_template_render => sub ($tokens) { $tokens->{app_name} = 'Shop'; };

# Plugins are Perl modules that add keywords via Dancer2::Plugin
plugin 'DBIC';                                # config above -> schema('default')
plugin 'Auth::Tiny' => { login_route => '/login' };   # CPAN plugin example
```

```perl
# app.psgi — PSGI middleware wraps the Dancer2 app with Plack::Builder
use Plack::Builder;
use Dancer2;
use Shop;

builder {
    enable 'AccessLog';
    enable 'Session', state => 'cookie';
    enable 'Static', path => qr{^/static/}, root => 'public';
    Dancer2->psgi_app;
};
```

## Persistence with DBIC or DBI

```perl
# Option A: Dancer2::Plugin::DBIC gives `schema`, `resultset`, `rset` keywords.
plugin 'DBIC';

get '/products' => sub {
    my $rs = schema('default')->resultset('Product')->search(
        undef, { rows => 20, order_by => { -asc => 'id' } });
    return to_json([ map { +{ id => $_->id, name => $_->name } } $rs->all ]);
};

post '/products' => sub {
    my $in = from_json(request->body);
    my $product = schema('default')->resultset('Product')->create({
        name => $in->{name}, price_cents => $in->{price_cents},
    });
    status 201;
    return to_json({ id => $product->id });
};
```

```perl
# Option B: Dancer2::Plugin::Database gives `database()` (raw DBI). Placeholders always.
plugin 'Database';

get '/products/:id' => sub {
    my $row = database->selectrow_hashref(
        'SELECT id, name FROM products WHERE id = ?', undef, route_param('id'));
    return to_json($row) if $row;
    status 404;
    return to_json({ error => 'not found' });
};
```

## Validation and error handling

```perl
# No validator in core: decode, check, return errors. Keep the error shape consistent.
sub validate_product ($in) {
    my @errors;
    push @errors, { field => 'name', message => 'required' }
        unless defined $in->{name} && length $in->{name} <= 100;
    push @errors, { field => 'price_cents', message => 'non-negative integer required' }
        unless defined $in->{price_cents} && $in->{price_cents} =~ /\A\d+\z/;
    return @errors;
}

post '/api/v1/products' => sub {
    my $in = eval { from_json(request->body) } or do {
        status 400;
        return to_json({ code => 'INVALID_JSON' });
    };
    my @errors = validate_product($in);
    if (@errors) {
        status 422;
        return to_json({ code => 'VALIDATION_FAILED', errors => \@errors });
    }
    # persist...
};

# Error halts: send_error($message, $status) sets the response and halts the request
get '/api/v1/secret' => sub {
    send_error('unauthenticated', 401) unless session('user_id');
    return to_json({ ok => 1 });
};

# Global exception hook: log details, return a generic 500 (show_errors => 0 in prod)
hook on_route_exception => sub ($error) {
    warn "route error: $error";
    response->status(500);
    response->content_type('application/json');
    response->content(to_json({ code => 'INTERNAL' }));
};
```

## Async, streaming, and concurrency

```perl
# Dancer2 handlers are synchronous under PSGI: they block one server worker until they
# return. There is no event loop, promise API, WebSocket support, or async DB layer.
# Scale with preforking workers: `plackup -s Starman --workers 8 bin/app.pl`.

# Long-running work: return 202 and push to a background queue (Minion, Gearman, Redis).
post '/api/v1/reports' => sub {
    my $id = enqueue_report(from_json(request->body));
    status 202;
    return to_json({ report_id => $id, status => 'queued' });
};

# Streaming/SSE: build the PSGI response manually with a writer when your PSGI server
# supports psgi.streaming; otherwise mount a separate streaming app in Plack.
```

## Templates and sessions

```perl
# Template Toolkit is the default engine; tokens come from the hashref argument.
get '/products' => sub {
    my $rows = schema('default')->resultset('Product')->search(undef, { rows => 20 });
    return template 'products/list', {
        title    => 'Products',
        products => [ map { +{ id => $_->id, name => $_->name } } $rows->all ],
    };
};

# Sessions: configure an engine (YAML files, DBIC, Redis, cookie...) then use keywords.
set session => 'YAML';
post '/login' => sub {
    my $in = from_json(request->body);
    session user_id => authenticate($in->{email}, $in->{password});
    return to_json({ ok => 1 });
};
get '/me' => sub {
    my $uid = session('user_id') or send_error('unauthenticated', 401);
    return to_json({ user_id => $uid });
};
```

```tt
[%# views/products/list.tt — use the `html` filter on every user-supplied value %]
[% INCLUDE header.tt title=title %]
<h1>[% title | html %]</h1>
<ul>
[% FOR p IN products %]
  <li><a href="/products/[% p.id %]">[% p.name | html %]</a></li>
[% END %]
</ul>
```

## Testing with Dancer2::Test

```perl
# t/api.t — run with `prove -lv t/`
use Dancer2::Test apps => ['Shop'];       # loads the app in-process, no socket needed
use Test::More;

get_ok '/api/v1/products';
status_is 200;
content_like qr/"id"/;
content_type_is 'application/json';

post_ok '/api/v1/products', { name => '' };
status_is 422;

done_testing;

# Alternative: Plack::Test against Dancer2->psgi_app for full PSGI-level assertions.
# For DB tests, point config at a disposable test database and wrap each test in a
# transaction or reload fixtures.
```

## Unique-syntax / API cheat sheet

| Feature | Syntax | Note |
|---|---|---|
| App file | `use Dancer2; get '/' => sub { ... };` | keywords exported into the package |
| PSGI app | `Dancer2->psgi_app` | what `plackup`/Starman runs |
| Route | `get '/products/:id' => sub { ... }` | `post`, `put`, `patch`, `del`, `any` |
| Prefix | `prefix '/api/v1';` | applies to following routes; reset with `prefix ''` |
| Route param | `route_param 'id'` | `params->{id}` / `route_parameters` also work |
| Query/body | `query_parameters->get('page')`, `request->body`, `body_parameters` | `params` merges all sources |
| JSON | `to_json($data)`, `from_json($body)` | set `serializer => 'JSON'` |
| Status | `status 201;` | pair with `return to_json(...)` |
| Halt/error | `send_error('msg', 401)`, `halt`, `redirect '/x'`, `pass` | error halts skip remaining code |
| Config | `set key => $v;` + `config.yml` | read with `config->{key}`; env via `DANCER_ENVIRONMENT` |
| Template | `template 'products/list', { ... }` | Template Toolkit by default |
| Session | `session user_id => $id;` / `session('user_id')` | configure `set session => 'YAML'` (or other engine) |
| Hook | `hook before => sub { ... };` | also `after`, `before_template_render`, `on_route_exception` |
| Plugin | `plugin 'DBIC';` then `schema('default')` | CPAN plugins add keywords |
| Test | `use Dancer2::Test apps => ['Shop']; get_ok '/x'; status_is 200;` | in-process requests |

## Deliberately missing

- No ORM, migrations, or data layer in core — `Dancer2::Plugin::DBIC` (DBIx::Class) or `Dancer2::Plugin::Database` (DBI) from CPAN.
- No validation, form builder, authentication, or authorization in core — CPAN plugins or hand-written checks.
- No async/await, promises, event loop, WebSockets, or streaming helper; handlers are synchronous under PSGI.
- No controllers/actions/MVC convention — routes live in files or app classes; structure is a team choice.
- No built-in HTTP/2, TLS termination, or production server (PSGI servers such as Starman/plackup are used); no static typing or request/response schema binding.

## Pitfalls worth internalizing

- **`return` from route blocks.** The route handler's return value is not automatically the response body unless you return a serialized string or use `template`/`to_json`; forgetting `return` before `to_json` can produce an empty 200. Use `return to_json(...)` consistently.
- **`status` before `to_json`, and `return` immediately.** Setting the status after building the body or continuing after an error path overwrites the intended response; each error branch must `return`.
- **`send_error` halts by exception.** Code after it does not run (good), but `send_error` inside a broad `eval`/`try` can be caught accidentally; do not wrap route bodies in broad `eval` blocks.
- **`request->body` is raw.** JSON bodies are not auto-parsed: call `from_json(request->body)` in an `eval` and return 400 on parse failure.
- **`prefix` sticks until reset.** Routes after `prefix '/api/v1'` stay prefixed until `prefix ''`; each route file should set (or reset) its own prefix.
- **Hooks run for everything.** A `before` hook that `send_error`s on missing `Authorization` also blocks public routes and static assets; match paths carefully or scope checks per prefix.
- **Blocking workers.** There is no event loop: slow DB queries or external HTTP calls block a Starman worker. Set DB/HTTP timeouts, keep handlers short, and push slow work to a queue.
- **Sessions need a configured engine and secret.** `set session => 'YAML'` writes files on disk (shared storage required across workers); cookie-based sessions need a strong secret and are signed, not encrypted. Never ship the default session config.
- **`show_errors => 1` is development-only.** In production, disable it, log exceptions in `on_route_exception`, and return consistent JSON errors instead of HTML stack traces.
- **Template escaping is opt-in.** Template Toolkit does not HTML-escape by default; use the `html` filter on every user-supplied value to avoid XSS.
