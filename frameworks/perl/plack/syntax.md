---
title: Plack Syntax
type: framework
status: draft
confidence: medium
sources:
  - https://metacpan.org/pod/Plack
  - https://plackperl.org/
  - https://metacpan.org/pod/PSGI
tags: [frameworks, perl, plack, syntax]
created: 2026-12-23
updated: 2026-12-23
---

# Plack — syntax

Plack is the Perl implementation of **PSGI (Perl Server Gateway Interface)** and its toolkit: a **PSGI app is just a coderef** that takes an `$env` hashref and returns `[$status, \@headers, $body]` (or a delayed-response callback for streaming). Plack supplies the `plackup` runner, server adapters (Starman, `HTTP::Server::PSGI`, Twiggy, FastCGI/CGI), a composable middleware stack (`Plack::Builder`, `Plack::Middleware::*`), request/response helpers (`Plack::Request`, `Plack::Response`), utility apps (`Plack::App::URLMap`, `File`, `Directory`, `Proxy`), and a test harness (`Plack::Test`). It is **not a full web framework and not MVC**: no ORM, routing DSL, templates, validation, or controllers — Catalyst, Dancer2, and Mojolicious (via `Mojo::Server::PSGI`) run *on* PSGI, and Plack glues them, middleware, and servers together.

## Brief history / versions

- **2009** — Tatsuhiko Miyagawa creates PSGI and Plack, modeled on Ruby's Rack and Python's WSGI: one interface so any Perl web framework can run on any Perl web server.
- **2009–2010** — `Plack::Request`/`Response`, `Plack::Builder`, `Plack::Middleware::*`, `plackup`, and `Plack::Test` appear; Catalyst, Dancer, and Mojo adapt to PSGI.
- **1.0 (2011)** — Stable middleware/runner API; Starman (preforking PSGI server) and Twiggy (event-loop server) become common handlers.
- **1.00xx–1.005x (2012–current)** — Middleware/handler additions (`Session`, `Auth::Basic`, `Static`, `Lint`, `StackTrace`, `ContentLength`, `Deflater`, `XSendfile`); `plackup` options stabilize; PSGI spec stays at 1.1 (`psgi.version => [1,1]`).

## Feature overview

**PSGI interface**
- App: `sub { my $env = shift; return [200, ['Content-Type' => 'text/plain'], ['hello']]; }`
- `$env`: `REQUEST_METHOD`, `SCRIPT_NAME`, `PATH_INFO`, `QUERY_STRING`, `HTTP_*`, `CONTENT_TYPE`/`CONTENT_LENGTH`, `psgi.input`, `psgi.errors`, `psgi.url_scheme`, `psgi.streaming`, `psgi.nonblocking`, `psgi.multithread`, `psgi.multiprocess`
- Response: status + flat arrayref of headers + arrayref of body chunks or an IO-like object with `getline`; streaming callback when `psgi.streaming` is true
- Servers/handlers: `HTTP::Server::PSGI` (dev), Starman (preforking), Twiggy (AnyEvent), FastCGI, CGI, Apache/mod_psgi; `plackup -s <handler>`

**Toolkit**
- `Plack::Request` (`method`, `path_info`, `param`, `headers`, `content`, `new_response`) and `Plack::Response` (`status`, `content_type`, `header`, `body`, `finalize`)
- `Plack::Builder`: `builder { enable 'Middleware'; enable_if ...; mount '/path' => $app; $app; }`
- `Plack::Middleware` base class; built-ins: `Static`, `Session`, `Session::Cookie`, `AccessLog`, `Auth::Basic`, `Runtime`, `StackTrace`, `Lint`, `Conditional`, `Recursive`, `ContentLength`, `Deflater`, `XSendfile`, `ReverseProxy`
- Apps: `Plack::App::URLMap`, `File`, `Directory`, `Proxy`, `WrapCGI`, `CGIBin`
- `plackup`/`Plack::Runner`: `-s` server, `-p` port, `-a` app file, `-e` inline app, `-M` middleware, `-E` environment, `-r` reload, `-D` daemonize
- `Plack::Test`: in-process requests against any PSGI app via `HTTP::Request`/`HTTP::Response`

## Outline

- Minimal PSGI app and `$env`
- Running apps with `plackup` / `Plack::Runner`
- Request/response helpers
- Routing and mounting apps
- Configuration and dependency access
- Middleware: writing and stacking `Plack::Middleware`
- Persistence and data access
- Validation and error handling
- Streaming and async handlers
- Testing with `Plack::Test`
- Unique-syntax / API cheat sheet
- Deliberately missing
- Pitfalls worth internalizing

## Minimal PSGI app and `$env`

```perl
# app.psgi — a PSGI app is a coderef: ($env) -> [status, \@headers, \@body]
use strict;
use warnings;
use Plack::Request;

my $app = sub {
    my ($env) = @_;
    my $req = Plack::Request->new($env);             # wraps $env with helpers

    if ($req->path_info eq '/healthz' && $req->method eq 'GET') {
        return [200, ['Content-Type' => 'application/json'], ['{"status":"ok"}']];
    }

    # Raw $env is always available: HTTP_* headers, psgi.* flags, psgi.input handle
    my $auth = $env->{HTTP_AUTHORIZATION} // '';
    if ($auth !~ /^Bearer \S+$/) {
        return [401, ['Content-Type' => 'application/json'], ['{"error":"unauthenticated"}']];
    }

    my $res = $req->new_response(404);               # Plack::Response
    $res->content_type('application/json');
    $res->body('{"error":"not found"}');
    return $res->finalize;                           # -> [status, headers, body]
};
```

## Running apps with `plackup` / `Plack::Runner`

```bash
# Development: built-in HTTP::Server::PSGI, single process
plackup -p 5000 app.psgi
plackup -r -p 5000 app.psgi                  # reload on file changes

# Production: Starman preforking workers, app preloaded before forking
plackup -s Starman --workers 8 --preload-app -p 5000 app.psgi

# Enable middleware from the command line (loads Plack::Middleware::*)
plackup -M Session -M AccessLog -s Starman --workers 4 app.psgi

# Inline app for quick checks
plackup -e 'sub { [200, ["Content-Type" => "text/plain"], ["hi"]] }'
```

```perl
# Programmatic runner (e.g. custom bin/ script)
use Plack::Runner;
my $runner = Plack::Runner->new;
$runner->parse_options('-s', 'Starman', '--workers', '4', '-p', '5000');
$runner->run($app);                              # $app is the PSGI coderef
```

## Request/response helpers

```perl
use Plack::Request;
use Plack::Response;
use Plack::Util;

my $req = Plack::Request->new($env);

my $method   = $req->method;                     # GET, POST, ...
my $path     = $req->path_info;                  # path after SCRIPT_NAME
my $page     = $req->query_parameters->get('page') // 1;
my $body_raw = $req->content;                    # raw request body
my %params   = $req->parameters;                 # merged query + form body
my $auth     = $req->header('Authorization');    # undef if absent

my $res = Plack::Response->new;
$res->status(201);
$res->content_type('application/json');
$res->header('Location' => '/api/v1/products/1');
$res->body('{"id":1}');
return $res->finalize;

# Bodies may also be an IO-like object with getline (and optionally close)
my $body = Plack::Util::inline_object(
    getline => do { my @lines = ("line 1\n", "line 2\n"); sub { shift @lines } },
    close   => sub {},
);
return [200, ['Content-Type' => 'text/plain'], $body];
```

## Routing and mounting apps

```perl
# Plack has no route DSL: dispatch on path/method yourself, or mount separate apps.
use Plack::Builder;
use Plack::App::File;

my $api = sub {
    my ($env) = @_;
    my $method = $env->{REQUEST_METHOD};
    my $path   = $env->{PATH_INFO};
    return [200, ['Content-Type' => 'application/json'], ['{"products":[]}']]
        if $method eq 'GET' && $path =~ m{^/api/v1/products/?$};
    return [405, ['Content-Type' => 'application/json'], ['{"error":"method not allowed"}']]
        if $path =~ m{^/api/v1/products};
    return [404, ['Content-Type' => 'application/json'], ['{"error":"not found"}']];
};

my $app = builder {
    mount '/api/v1' => $api;                          # PATH_INFO is rebased per mount
    mount '/static' => Plack::App::File->new(root => './public')->to_app;
    # mount '/' => Plack::App::Directory->new(root => './public')->to_app;
    $fallback_app;                                    # mounted at the root
};
```

## Configuration and dependency access

```perl
# No DI container or config object in Plack. Configuration is whatever your app
# closure captures plus environment variables (12-factor style).
use feature 'state';
my $config = {
    dsn     => $ENV{SHOP_DB_DSN} // 'dbi:Pg:dbname=shop',
    workers => $ENV{SHOP_WORKERS} // 4,
};

my $app = sub {
    my ($env) = @_;
    state $dbh = DBI->connect($config->{dsn}, undef, undef, { RaiseError => 1 });  # per worker
    # use $dbh in handlers
};

# Middleware is configured in the builder or via plackup -M with options.
# PLACK_ENV (development, deployment, test) is set by plackup; frameworks handle
# environment selection for their own configs.
```

## Middleware: writing and stacking `Plack::Middleware`

```perl
# lib/Plack/Middleware/RequestId.pm — middleware wraps $self->app (the next PSGI app)
package Plack::Middleware::RequestId;
use parent 'Plack::Middleware';
use Plack::Util;

sub call {
    my ($self, $env) = @_;
    my $id = sprintf('%x-%x', time, $$ ^ int(rand(1 << 30)));
    my $res = $self->app->($env);                     # call the wrapped app
    $res->[1] = [ @{ $res->[1] // [] } ];             # copy headers before modifying
    Plack::Util::header_set($res->[1], 'X-Request-Id', $id);
    return $res;
}
1;
```

```perl
# Wrap an app with middleware: enable loads Plack::Middleware::<Name> (or a class name).
use Plack::Builder;

my $app = builder {
    enable 'Lint';                                    # dev: validates PSGI compliance
    enable 'AccessLog', format => 'combined';
    enable 'Static', path => qr{^/static/}, root => './public';
    enable 'Session', state => 'cookie';              # Plack::Middleware::Session (CPAN)
    enable 'Auth::Basic', authenticator => sub { my ($u, $p, $env) = @_; $u eq 'api' && $p eq 'secret' };
    enable 'Deflater';                                # response compression
    enable_if { $_[0]->{PATH_INFO} =~ m{^/api/} } 'RequestId';
    enable 'StackTrace';                              # dev: HTML stack traces on die
    $core_app;
};
```

## Persistence and data access

```perl
# Plack has no data layer; PSGI apps use DBI/DBIx::Class/Redis directly.
# Typical pattern: build a DB handle per worker at startup and use placeholders.
use DBI;
use JSON::PP qw(encode_json decode_json);

my $dbh = DBI->connect($ENV{SHOP_DB_DSN}, $ENV{SHOP_DB_USER}, $ENV{SHOP_DB_PASSWORD},
    { RaiseError => 1, AutoCommit => 1, pg_enable_utf8 => 1 });

my $app = sub {
    my ($env) = @_;
    my $req = Plack::Request->new($env);
    my $res = Plack::Response->new;
    $res->content_type('application/json');

    my $row = $dbh->selectrow_hashref('SELECT id, name FROM products WHERE id = ?',
                                      undef, $req->param('id'));
    if (!$row) { $res->status(404); $res->body(encode_json({ error => 'not found' })); return $res->finalize; }
    $res->status(200);
    $res->body(encode_json($row));
    return $res->finalize;
};
```

## Validation and error handling

```perl
# Validation is hand-written; return a consistent JSON/HTTP error envelope.
# (encode_json / decode_json imported from JSON::PP or JSON::MaybeXS above.)
my $in = eval { decode_json($req->content // '') };
if (!$in || ref $in ne 'HASH') {
    return [400, ['Content-Type' => 'application/json'], [encode_json({ code => 'INVALID_JSON' }) ]];
}
my @errors;
push @errors, { field => 'name', message => 'required' }
    unless defined $in->{name} && length $in->{name} <= 100;

if (@errors) {
    return [422, ['Content-Type' => 'application/json'],
            [encode_json({ code => 'VALIDATION_FAILED', errors => \@errors }) ]];
}

# Uncaught die in a PSGI app bubbles to the server handler (500). In development add
# `enable 'StackTrace'`; in production, wrap handlers with eval and log.
```

## Streaming and async handlers

```perl
# Delayed/streaming response: available when $env->{'psgi.streaming'} is true.
my $streaming_app = sub {
    my ($env) = @_;
    return [200, ['Content-Type' => 'text/event-stream'], ["data: immediate\n\n"]]
        unless $env->{'psgi.streaming'};

    # Delayed response: return a callback that receives the responder
    return sub {
        my ($responder) = @_;
        my $writer = $responder->([200, ['Content-Type' => 'text/event-stream']]);
        $writer->write("data: hello\n\n");
        $writer->close;
    };
};

# Async servers: Twiggy (AnyEvent-based) supports psgi.nonblocking and streaming;
# Starman is preforking/synchronous and does not. Check $env flags before relying
# on delayed responses, or use a framework with first-class async (Mojolicious).
```

## Testing with `Plack::Test`

```perl
# t/app.t — call any PSGI app in-process with HTTP::Request/HTTP::Response
use strict;
use warnings;
use Test::More;
use Plack::Test;
use HTTP::Request::Common qw(GET POST);

my $test = Plack::Test->create($app);              # $app from app.psgi

my $res = $test->request(GET '/api/v1/products/1', 'Authorization' => 'Bearer test');
is $res->code, 200, 'product endpoint responds';
is $res->content_type, 'application/json';
like $res->content, qr/"id"\s*:\s*1/;

$res = $test->request(POST '/api/v1/products', 'Content-Type' => 'application/json', '{"name":""}');
is $res->code, 422;

$res = $test->request(GET '/api/v1/products/1');    # no auth header
is $res->code, 401;

done_testing;

# Or Plack::Test::MockHTTP; real integration coverage means running under Starman.
```

## Unique-syntax / API cheat sheet

| Feature | Syntax | Note |
|---|---|---|
| PSGI app | `sub { my ($env) = @_; return [200, ['Content-Type'=>'text/plain'], ['hi']]; }` | coderef in, triple out |
| Env keys | `$env->{REQUEST_METHOD}`, `$env->{PATH_INFO}`, `$env->{HTTP_AUTHORIZATION}`, `$env->{'psgi.input'}` | CGI-style keys + `psgi.*` flags |
| Request helper | `my $req = Plack::Request->new($env);` | `param`, `path_info`, `content`, `header` |
| Response helper | `my $res = Plack::Response->new(200); $res->content_type('application/json'); $res->finalize;` | `finalize` returns PSGI triple |
| Builder | `builder { enable 'Static', ...; mount '/api' => $app; $app; }` | `enable_if`, `mount`, `wrap_if` |
| Middleware | `package My::MW; use parent 'Plack::Middleware'; sub call { my ($self,$env)=@_; $self->app->($env) }` | wrap and return PSGI response |
| Mount | `mount '/api' => $api_app;` | rebases `PATH_INFO`/`SCRIPT_NAME` |
| URL map | `Plack::App::URLMap->new->map('/a' => $app)` | or `mount` in builder |
| File serving | `Plack::App::File->new(root => './public')->to_app` | `Directory` for listings |
| CLI | `plackup -s Starman --workers 8 -p 5000 app.psgi` | `-M` middleware, `-r` reload, `-e` inline app |
| Test | `my $test = Plack::Test->create($app); my $res = $test->request(GET '/x');` | `HTTP::Request::Common` helpers |
| Streaming | return `sub { my $responder = shift; my $writer = $responder->([200, [...]]); ... }` | needs `psgi.streaming` server (Twiggy) |
| Lint | `enable 'Lint';` | dev-only PSGI compliance checker |

## Deliberately missing

- No router, controllers, MVC, or path-parameter DSL — apps dispatch on `$env->{PATH_INFO}` or mount other apps/frameworks.
- No ORM, DB layer, migrations, or connection pool management — DBI/DBIx::Class/Redis are used directly.
- No validation, authentication, sessions, templates, or JSON helpers in the core toolkit (middleware/serializers/frameworks supply them).
- No production server in the core runtime — `HTTP::Server::PSGI` is for development; Starman/Twiggy/FastCGI handlers are separate CPAN distributions.
- No built-in async runtime (depends on the PSGI server, e.g. Twiggy) and no configuration system or DI.

## Pitfalls worth internalizing

- **Response headers must be a flat arrayref, not a hashref.** `[$status, \%headers, $body]` is invalid PSGI; use `['Content-Type' => 'application/json']` (or `Plack::Util::headers`). `enable 'Lint'` catches this in development.
- **Body must be encoded bytes, and an arrayref or IO-like object.** Return `[encode_json($data)]` (UTF-8 bytes), not a raw wide-character Perl string, and never a plain string as the body.
- **Middleware must clone headers before modifying.** `$res->[1]` may be shared; assign a new arrayref (as in the RequestId example) and use `Plack::Util::header_set`.
- **No `$env` mutation after the app returns.** Handlers may read `$env`; writing to it affects downstream middleware and tests unpredictably.
- **Synchronous servers block on slow handlers.** Starman workers handle one request at a time; a sleeping handler stalls that worker. Long work belongs in background queues; async servers (Twiggy) have different caveats.
- **`psgi.input` is a stream, not a string.** Read it once (`$req->content`), and do not expect `CONTENT_LENGTH` to exist for chunked requests; some servers don't support streaming or non-blocking flags.
- **State is per worker.** DB handles created at startup must be recreated after forking (connect after fork, or use lazy connections); in-memory caches are not shared across Starman workers.
- **Mounted apps see a rebased `PATH_INFO`/`SCRIPT_NAME`.** Routes inside a mounted app must not include the mount prefix; verify with `Plack::Test`.
- **Error pages in production.** `StackTrace` and `Lint` leak internals and cost performance; never enable them in production. Catch exceptions and return your error envelope.
- **`plackup` is not a production server.** It uses `HTTP::Server::PSGI`, a single blocking process; production means Starman/Twiggy/FastCGI via a process supervisor.
