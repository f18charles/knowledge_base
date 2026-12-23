---
title: Roda Syntax
type: framework
status: draft
confidence: medium
sources:
  - https://roda.jeremyevans.net/
  - https://roda.jeremyevans.net/documentation.html
  - https://github.com/jeremyevans/roda
tags: [frameworks, ruby, roda, syntax]
created: 2026-12-23
updated: 2026-12-23
---

# Roda syntax

Roda is a lightweight web toolkit for Ruby built on Rack, designed around a **routing tree**. Instead of a flat list of route regexes, each request descends a tree of `r.on` (prefix match) and `r.is` (exact match) blocks, with `r.get`/`r.post` dispatching by verb at the leaves. It is smaller than Sinatra's flat router, much faster than regex-based routing because matching is done incrementally, and it stays lean by making nearly everything a plugin. The class body of a `Roda` subclass is either the route block itself or a `route do |r| ... end` block; helpers and plugins extend that class. Roda is commonly paired with Sequel and the Rodauth authentication library by the same author.

## Brief history and versions

- **2011–2012** — Jeremy Evans creates Roda as a Rack web toolkit with a routing tree, explicitly optimizing for speed and low overhead.
- **2014–2015** — Roda 1.x/2.0 mature the plugin system, `roda` command, and `Roda::RodaPlugins`; the routing tree and `route` block become standard.
- **2018** — Roda 3.0 modernizes internals and drops old Ruby versions; the 3.x line continues with frequent minor releases.
- **2019–2024** — Ecosystem grows around the same author's Sequel and Rodauth; plugins for assets, content security policy, JSON, sessions, mailer, and more; Roda remains Rack 2/3 compatible.
- **2025–today** — steady 3.x maintenance releases with Rack 3 support; Roda is a common choice for high-performance Ruby APIs and for apps that want explicit structure with Sequel.

## Feature overview

**Routing tree**
- `r.on "posts"` (prefix match), `r.is "new"` (exact match), `r.get`/`r.post`/`r.put`/`r.patch`/`r.delete`
- `r.root`, `r.redirect`, `r.halt`, `r.params`, `r.session`, `r.cookies`, `r.headers`
- Match blocks capture values, `r.remaining_path`, `r.matched_path`, `r.path_info`

**Plugin architecture**
- `plugin :render, engine: "erubi", views: "views"` — ERB/Haml/Slim templates
- `plugin :json`, `plugin :sessions`, `plugin :flash`, `plugin :cookies`, `plugin :csrf`
- `plugin :content_security_policy`, `plugin :assets`, `plugin :public`, `plugin :error_handler`
- `plugin :hash_routes` for larger apps; `plugin :multi_route` legacy alternative

**Structure and extensions**
- `Roda` subclass per app; `hash_branch`/`hash_routes` split large route trees into named branches
- `helpers` methods; `include` modules; per-environment `configure` blocks
- Sequel for persistence, Rodauth for authentication, Rack::Test for tests

## Outline

- App class and routing tree
- Request handling, helpers, and filters
- Configuration and dependency wiring
- Middleware and the Rack stack
- Persistence with Sequel
- Validation and error handling
- Background work, streaming, and async
- Testing
- Unique-syntax / API cheat sheet
- Deliberately missing
- Pitfalls worth internalizing

## App class and routing tree

```ruby
# app.rb — `route do |r|` block; Roda matches incrementally down the tree
require "roda"

class App < Roda
  plugin :render, engine: "erubi", views: "views"
  plugin :json, content_type: "application/json"

  route do |r|
    r.root do
      "Hello from Roda"
    end

    r.on "orders" do
      r.is do
        r.get do
          json OrderRepo.recent
        end

        r.post do
          order = OrderService.create!(r.params)
          r.redirect "/orders/#{order[:id]}", 303
        end
      end

      r.on Integer do |id|                 # captures integer segment as id
        r.is do
          r.get do
            order = OrderRepo.find(id)
            r.halt(404, json(error: "not found")) unless order
            json order
          end

          r.post "cancel" do
            OrderService.cancel!(id)
            r.redirect "/orders/#{id}", 303
          end
        end
      end
    end
  end
end

# config.ru
require_relative "app"
run App
```

## Request handling, helpers, and filters

```ruby
class App < Roda
  plugin :flash
  plugin :sessions, secret: ENV.fetch("SESSION_SECRET")

  def current_user
    @current_user ||= UserRepo.find_by_token(r.session[:token])
  end

  def authenticate!
    r.redirect "/login" unless current_user
  end

  route do |r|
    # Matching happens top-down; shared setters run before branching
    r.on "admin" do
      authenticate!
      r.halt(403) unless current_user[:admin]
      r.on "users" do
        r.is { json UserRepo.all }
      end
    end

    r.is "login" do
      r.get { view("login") }
      r.post do
        user = UserRepo.authenticate(r.params["email"], r.params["password"])
        user or r.halt(422, json(error: "invalid credentials"))
        r.session[:token] = user[:token]
        r.redirect "/"
      end
    end
  end
end
```

## Configuration and dependency wiring

```ruby
class App < Roda
  # Roda plugins are declared at class level before the route block
  plugin :render, engine: "erubi", views: "views", layout: "layout"
  plugin :public, root: "public"
  plugin :caching if ENV["RACK_ENV"] == "production"

  configure :production do
    plugin :content_security_policy do |csp|
      csp.default_src :self
    end
  end

  # No DI container: Sequel databases and service objects are constants on the class
  DB = Sequel.connect(ENV.fetch("DATABASE_URL"))
  OrderRepo = Repo.new(DB)
end

# Multiple apps per process: mount sub-apps with `route` blocks or `r.run`
class AdminApp < Roda
  route do |r|
    r.is("health") { "ok" }
  end
end
# Inside App: r.on("admin") { r.run AdminApp }
```

## Middleware and the Rack stack

```ruby
class App < Roda
  # `use` adds Rack middleware before Roda's dispatch
  use Rack::Attack

  plugin :default_headers,
         "Content-Type" => "text/html",
         "X-Frame-Options" => "deny"

  # Roda runs: Rack middleware -> Roda dispatch -> matched branch blocks
  # Inspect with: App.new  (an app instance is the Rack app)
end
```

## Persistence with Sequel

```ruby
require "sequel"

DB = Sequel.connect(ENV.fetch("DATABASE_URL"))

# Migrations: sequel -m db/migrations -M 001 DATABASE_URL
DB.create_table?(:orders) do
  primary_key :id
  Integer :user_id, null: false
  String :status, null: false, default: "pending"
  DateTime :created_at, null: false, default: Sequel::CURRENT_TIMESTAMP
  index :user_id
end

class OrderRepo
  def initialize(db = DB) = @db = db
  def recent = @db[:orders].order(Sequel.desc(:created_at)).limit(50).all
  def find(id) = @db[:orders].where(id: id).first
  def create!(attrs) = @db[:orders].insert(attrs)
end
```

## Validation and error handling

```ruby
class App < Roda
  plugin :error_handler do |e|
    # Handles exceptions raised anywhere in the route tree
    warn "#{e.class}: #{e.message}"
    response.status = 500
    json(error: "internal error")
  end

  plugin :not_found do
    json(error: "not found")
  end

  route do |r|
    r.on "orders" do
      r.post do
        # Validate at the boundary (dry-schema or plain checks)
        errors = {}
        errors[:user_id] = "is required" unless r.params["user_id"].to_i.positive?
        r.halt(422, json(errors: errors)) unless errors.empty?
        r.halt(201, json(OrderRepo.create!(r.params)))
      end
    end
  end
end
```

## Background work, streaming, and async

```ruby
# Long work goes to a job queue (Sidekiq, Solid Queue, Que); Roda is request/response
r.post "reports" do
  job = ReportJob.perform_async(r.params["id"])
  r.halt(202, json(job_id: job))
end

# Streaming: Roda ships `streaming` plugin or you return a Rack body
plugin :streaming

r.get "events" do
  stream do |out|
    5.times do |i|
      out << "data: tick #{i}\n\n"
      sleep 1
    end
  end
end
```

## Testing

```ruby
# Rack::Test + Minitest/RSpec — the app class is the Rack app
require "rack/test"
require "minitest/autorun"
require_relative "../app"

class AppTest < Minitest::Test
  include Rack::Test::Methods

  def app = App

  def test_not_found_is_json
    get "/orders/999999"
    assert_equal 404, last_response.status
    assert_equal({ "error" => "not found" }, JSON.parse(last_response.body))
  end

  def test_create_redirects
    post "/orders", user_id: 1, items: [1]
    assert_equal 303, last_response.status
  end
end
```

## Unique-syntax / API cheat sheet

| Feature | Syntax | Note |
|---|---|---|
| Route block | `route do \|r\| ... end` | the tree root |
| Prefix match | `r.on "orders" do ... end` | matches `/orders...`, yields captures |
| Exact match | `r.is "new" do ... end` | matches `/orders/new` only |
| Typed capture | `r.on Integer do \|id\| ... end` | converts segment via class |
| Verb dispatch | `r.get { ... }` / `r.post { ... }` | at the matched leaf |
| Root | `r.root { ... }` | `r.is` at empty remaining path |
| Halt | `r.halt 404, json(error: "x")` | stops the tree immediately |
| Redirect | `r.redirect "/orders/#{id}", 303` | halts with a redirect |
| Plugin | `plugin :render, engine: "erubi"` | class-level feature toggle |
| Error handler | `plugin :error_handler do \|e\| ... end` | catches exceptions in the tree |
| Not found | `plugin :not_found do ... end` | custom 404 |
| Session | `r.session[:token]` (with `:sessions` plugin) | signed cookie session |
| Middleware | `use Rack::Attack` | Rack middleware before dispatch |
| Sub-app | `r.run AdminApp` | mount another Rack app |

## Deliberately missing

- No ORM, migrations, or model layer (Sequel is the usual companion, not bundled).
- No built-in validation, serialization, or job queue.
- No HTML templating unless you enable `render` (and add a template gem).
- No dependency-injection container, autoloader, generators, or project skeleton — a Roda app is a class you structure.
- No default authentication; Rodauth is a separate (excellent) library by the same author.
- No asset pipeline unless `plugin :assets` is added.

## Pitfalls worth internalizing

- **Route tree order is execution order** — code in outer `r.on` blocks runs for every nested request; put shared auth/loading there deliberately.
- **`r.on` matches prefixes, `r.is` matches the full remaining path** — mixing them up yields surprising 404s or swallowed subpaths.
- **Matched blocks run and return; unmatched branches fall through** — after an `r.on` block finishes without halting, Roda keeps trying later routes.
- **Plugins are class-level and inherited** — load order matters (sessions before flash, render before view use); subclassing Roda apps inherits plugins.
- **No reloader by default** — use `rerun`, `puma` with code reloading, or a development-only reloader gem; never reload in production.
- **`r.params` are strings** — coerce and validate explicitly; Roda will not coerce params for you.
- **In-process state is per-worker** — caches/constants that mutate are shared per Puma worker; use DB/Redis/Memcached for shared state.
- **Roda is fast because it does little** — performance erodes if you add per-request work in outer branches; keep the tree shallow where possible.
