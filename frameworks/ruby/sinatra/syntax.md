---
title: Sinatra Syntax
type: framework
status: draft
confidence: medium
sources:
  - https://sinatrarb.com/intro.html
  - https://github.com/sinatra/sinatra
  - https://sinatrarb.com/
tags: [frameworks, ruby, sinatra, syntax]
created: 2026-12-23
updated: 2026-12-23
---

# Sinatra syntax

Sinatra is a small, Rack-based DSL for building Ruby web applications and JSON APIs without the structure of Rails. An app is a subclass of `Sinatra::Base` whose class body declares routes with `get`/`post`/`put`/`delete`, filters with `before`/`after`, and settings with `set`. It ships as a single gem with few dependencies; everything else — ORM, templating, auth, validation — is a choice you make explicitly. Sinatra 4 requires Ruby 2.6+ (in practice modern Ruby 3.x), runs on Rack 3, and is maintained by the Sinatra team.

## Brief history and versions

- **2007** — Blake Mizerany writes Sinatra at Heroku as a thin DSL over Rack; the one-file "Hello world" style makes it popular for microservices and prototypes.
- **2009–2011** — Sinatra 0.9/1.0; `Sinatra::Base`, modular apps, and the `sinatra-contrib` extension set mature.
- **2013–2018** — Sinatra 1.4/2.0 track Rack 1.x → 2.x, add better streaming and `sinatra/reloader`, and see wide use in internal APIs and gem dashboards.
- **2020–2023** — Sinatra 2.1/3.0/3.1/3.2 track Rack 2/3 and Ruby 3 keyword-argument compatibility; Puma becomes the default server in most deployments.
- **2024–today** — Sinatra 4.0/4.1 require Rack 3 and drop old Ruby versions; the 4.x line is maintenance-focused and intentionally minimal.

## Feature overview

**Routing and requests**
- Route verbs `get`, `post`, `put`, `patch`, `delete`, `options`, `head`
- Patterns with named parameters (`/users/:id`), wildcards (`/files/*`), optional segments, and regexes
- `params`, `request`, `response`, `headers`, `session`, `cookies`, `halt`, `redirect`, `pass`

**Structure and configuration**
- `Sinatra::Base` subclass (modular style) vs classic top-level style
- `set`/`enable`/`disable`/`configure` per environment (`development?`, `production?`)
- `before`/`after` filters, `helpers` modules, `error`/`not_found` handlers
- `sinatra-contrib` extensions: `sinatra/reloader`, `sinatra/json`, `sinatra/namespace`, `sinatra/streaming`

**Ecosystem choices (not built in)**
- Persistence: Sequel, ActiveRecord, or plain SQL; views: ERB (built in), Haml, Slim, Liquid
- Validation: dry-schema, dry-validation, or hand-written checks; tests: Rack::Test + Minitest/RSpec

## Outline

- Modular app and routing
- Controllers, helpers, and filters
- Configuration and dependency wiring
- Middleware
- Persistence and data access
- Validation and error handling
- Background work, streaming, and concurrency
- Testing
- Unique-syntax / API cheat sheet
- Deliberately missing
- Pitfalls worth internalizing

## Modular app and routing

```ruby
# app.rb
require "sinatra/base"
require "json"

class App < Sinatra::Base
  set :port, ENV.fetch("PORT", 4567)
  set :show_exceptions, false          # never leak stack traces in production
  set :sessions, same_site: :lax, secure: production?

  get "/" do
    "Hello from Sinatra"
  end

  # Named params, JSON content negotiation
  get "/users/:id", provides: :json do
    user = UserRepo.find(params[:id].to_i) or halt 404, json(error: "not found")
    json(id: user.id, name: user.name)
  end

  post "/orders" do
    status 201
    json(order: OrderService.create!(params))
  end

  # Wildcard: params[:splat] is an array
  get "/assets/*" do
    send_file File.join("public", params[:splat].first)
  end
end

# config.ru — mount the app; `rackup` or Puma serves it
require_relative "app"
run App
```

## Controllers, helpers, and filters

```ruby
class App < Sinatra::Base
  helpers do
    def json(payload)
      content_type :json
      JSON.generate(payload)
    end

    def current_user
      @current_user ||= UserRepo.find_by_token(session[:token])
    end

    def authenticate!
      halt 401, json(error: "unauthorized") unless current_user
    end
  end

  before { content_type :json }

  before "/admin/*" do
    authenticate!
    halt 403 unless current_user.admin?
  end

  after do
    logger.info "#{request.request_method} #{request.path} -> #{response.status}"
  end

  not_found { json(error: "route not found") }
end
```

## Configuration and dependency wiring

```ruby
# Per-environment configuration; no container — set values and read them via settings
class App < Sinatra::Base
  configure :development do
    enable :logging
    set :db, Sequel.sqlite("db/development.sqlite3")
  end

  configure :production do
    set :db, Sequel.connect(ENV.fetch("DATABASE_URL"), max_connections: 10)
  end

  configure do
    disable :method_override
    enable :protection unless test?          # Rack::Protection in the default stack
    set :host_authorization, permitted_hosts: []
    set :views, File.join(settings.root, "views")
  end
end

# test override — re-point a setting before the app boots
App.set :db, Sequel.sqlite
```

## Middleware

```ruby
class App < Sinatra::Base
  # `use` pushes Rack middleware onto the stack in declaration order
  use Rack::Attack
  use Rack::Cors do
    allow do
      origins "*"
      resource "/api/*", headers: :any, methods: %i[get post]
    end
  end

  # Rack::Protection is enabled with `enable :protection`; `App.new` builds the Rack app
end
```

## Persistence and data access

```ruby
# Sequel is the idiomatic Sinatra partner: lightweight, explicit, no magic
require "sequel"
DB = Sequel.connect(ENV.fetch("DATABASE_URL", "sqlite://db/dev.sqlite3"))

DB.create_table?(:orders) do
  primary_key :id
  String  :status, null: false, default: "pending"
  Integer :user_id, null: false
  index   :user_id
end

class OrderService
  def self.create!(params)
    id = DB[:orders].insert(user_id: params[:user_id], status: "pending")
    DB[:orders].where(id: id).first
  end

  def self.find(id) = DB[:orders].where(id: id).first
end
```

## Validation and error handling

```ruby
# Hand-rolled validation keeps the app dependency-free (dry-validation is the bigger option)
def validate_order!(params)
  errors = {}
  errors[:user_id] = "is required" unless params[:user_id].to_i.positive?
  errors[:items]   = "must not be empty" if Array(params[:items]).empty?
  halt 422, json(errors: errors) unless errors.empty?
end

class App < Sinatra::Base
  error JSON::ParserError do
    status 400
    json(error: "invalid json")
  end

  error do
    err = env["sinatra.error"]
    logger.error "#{err.class}: #{err.message}"
    status 500
    json(error: "internal error")
  end
end
```

## Background work, streaming, and concurrency

```ruby
# Sinatra is request/response; long work belongs in a job queue (Sidekiq, Solid Queue, Que)
post "/reports" do
  job_id = ReportJob.perform_async(params[:id])
  status 202
  json(job_id: job_id)
end

# Streaming response: chunked body via `stream`
get "/events" do
  content_type "text/event-stream"
  stream do |out|
    5.times { |i| out << "data: tick #{i}\n\n"; sleep 1 }
    out.close
  end
end
```

## Testing

```ruby
# Rack::Test drives the app in-process; no server needed
require "minitest/autorun"
require "rack/test"
require_relative "../app"

class AppTest < Minitest::Test
  include Rack::Test::Methods

  def app = App

  def setup
    App.set :db, Sequel.sqlite       # fresh in-memory DB per test
    App.set :protection, false       # avoid CSRF/host checks in test
  end

  def test_order_requires_user
    post "/orders", JSON.generate({}), { "CONTENT_TYPE" => "application/json" }
    assert_equal 422, last_response.status
    assert_includes JSON.parse(last_response.body)["errors"].keys, "user_id"
  end
end
```

## Unique-syntax / API cheat sheet

| Feature | Syntax | Note |
|---|---|---|
| Route | `get "/users/:id" do ... end` | `params[:id]` is a string |
| Verb matching | `get "/x", provides: :json` | content negotiation via `provides` |
| Halt | `halt 404, json(error: "missing")` | stops the action immediately |
| Pass | `pass` | try the next matching route |
| Redirect | `redirect to("/login")` | 302 by default |
| Filters | `before "/admin/*" do ... end` | path-scoped or global |
| Helpers | `helpers do def current_user ... end end` | available in routes/views |
| Settings | `set :db, ...` → `settings.db` | per-environment config |
| Environment | `configure :production do ... end` | runs only in that environment |
| Subclassing | `class App < Sinatra::Base` | modular app, mountable in `config.ru` |
| Error handler | `error 404 do ... end` / `error do ... end` | by status or exception |
| Streaming | `stream do \|out\| ... end` | chunked / SSE response |
| Static files | `set :public_folder, "public"` | served by Sinatra static handling |

## Deliberately missing

- No ORM, migrations, model layer, or database conventions — Sequel/ActiveRecord are separate choices.
- No built-in validation, serializer, or command/query structure.
- No dependency-injection container, autoloader (run `require` by hand), or code generators.
- No built-in job queue, websockets, asset pipeline, or admin/auth system.
- No default project layout — one file is a valid Sinatra app; `sinatra-contrib` and `sinatra/namespace` are opt-in.

## Pitfalls worth internalizing

- **Classic vs modular style** — top-level `get` routes run on `Sinatra::Application`; production apps should subclass `Sinatra::Base` so the app is testable and mountable.
- **`show_exceptions` in development** — the default error page leaks bindings and stack traces; production should set `show_exceptions false` and provide JSON error handlers.
- **`halt` is not `raise`** — `halt` writes the body and ends the request; raising and rescuing is a different flow.
- **Params are strings** — `params[:id]` and query values are strings; coerce explicitly and validate before touching the DB.
- **Protection and host authorization** — Sinatra 4 enables Rack::Protection and host authorization by default; tests and API clients may get 403s until configured.
- **Blocking the request** — Sinatra runs on Puma threads; a slow call in a route ties up a thread; push slow work to jobs or streaming.
- **In-memory state per process** — class variables and `settings` are per-process; use the DB/queue for shared state.
- **No reloader in production** — `sinatra/reloader` is development-only; code changes require a process restart.
