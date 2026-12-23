---
title: Grape Syntax
type: framework
status: draft
confidence: medium
sources:
  - https://github.com/ruby-grape/grape
  - https://rubydoc.info/gems/grape
  - https://github.com/ruby-grape/grape-entity
tags: [frameworks, ruby, grape, syntax]
created: 2026-12-23
updated: 2026-12-23
---

# Grape syntax

Grape is a REST-like API framework for Ruby that runs on Rack. It is not a full MVC stack: it gives you an API DSL for versioned endpoints, parameter declaration and coercion, entities/serialization, and error handling, and expects you to bring your own persistence and business logic. A Grape API is a class inheriting `Grape::API` whose body nests `resource`/`namespace`/`route_param` blocks around `get`/`post`/`put`/`patch`/`delete` endpoints. It is commonly mounted inside Rails or Sinatra, or run standalone in `config.ru`, which makes it a frequent choice for versioned JSON APIs in otherwise Rails codebases.

## Brief history and versions

- **2010** — Intridea releases Grape as a DSL for building RESTful JSON APIs in Ruby, built on Rack.
- **2010–2016** — Grape 0.x/1.x grow the DSL: `params` validation/coercion, `version`, `resources`, `helpers`, `rescue_from`, `present`; `grape-entity` (now `grape-entity` gem) provides serializers.
- **2017–2022** — Grape 1.x migrates parameter coercion to dry-types, adds `route_setting`, improves Swagger/OpenAPI integration (grape-swagger), and tracks Rack 2.
- **2023–today** — Grape 2.0/2.x modernize internals, raise minimum Ruby versions, drop deprecated DSL bits, and add Rack 3 support in 2.x releases; maintenance is steady and API-focused.

## Feature overview

**API definition**
- `Grape::API` classes mounted via `mount` or `run` in `config.ru`; multiple versions mounted side by side
- Routing: `resource`, `resources`, `namespace`, `route_param`, `get`/`post`/`put`/`patch`/`delete`, `head`, `options`
- Versioning: `version "v1", using: :path | :header | :accept_version_header | :param`
- Format negotiation: `format :json`, `content_type :json, "application/json"`, `default_format`

**Parameters and validation**
- `params do ... end` blocks with `requires`, `optional`, `type:`, `default:`, `values:`, `regexp:`, `allow_blank:`, nested `group`/`given`
- Coercion via dry-types (`types`), `declared(params, include_missing: false)`
- Automatic 400/422 errors for invalid parameters, `error!` for custom failures

**Cross-cutting features**
- `helpers` modules, `before`/`after`/`before_validation`/`after_validation` callbacks
- `rescue_from` error mapping; `error_formatter` for custom error envelopes
- Authentication helpers and middleware via Rack (`use`)

**Serialization and documentation**
- `present` + `Grape::Entity` (or plain hashes) for response shaping
- `grape-swagger` / `grape-swagger-entity` generate OpenAPI/Swagger docs from the DSL

## Outline

- API class, mounting, and routing
- Endpoints, params, and helpers
- Configuration, versioning, and dependency wiring
- Middleware and request pipeline
- Persistence and data access
- Validation and error handling
- Background work, streaming, and async
- Testing
- Unique-syntax / API cheat sheet
- Deliberately missing
- Pitfalls worth internalizing

## API class, mounting, and routing

```ruby
# app/api/v1/orders.rb
module API
  module V1
    class Orders < Grape::API
      version "v1", using: :path          # /v1/orders
      format :json
      default_error_formatter :json

      resource :orders do
        desc "List orders"
        params do
          optional :status, type: String, values: %w[pending paid cancelled]
          optional :page, type: Integer, default: 1, values: 1..100
        end
        get do
          present OrderRepo.page(declared(params)), with: API::Entities::Order
        end

        route_param :id, type: Integer do
          get do
            order = OrderRepo.find(params[:id]) or error!({ error: "not found" }, 404)
            present order, with: API::Entities::Order
          end
        end

        post do
          order = OrderService.create!(declared(params))
          status 201
          present order, with: API::Entities::Order
        end
      end
    end
  end
end

# config.ru — standalone, or `mount API::V1::Orders` inside Rails routes
require_relative "app/api/v1/orders"
run API::V1::Orders
```

## Endpoints, params, and helpers

```ruby
class Orders < Grape::API
  helpers do
    def current_user
      @current_user ||= UserRepo.find_by_token(headers["Authorization"])
    end

    def authenticate!
      error!({ error: "unauthorized" }, 401) unless current_user
    end
  end

  before do
    authenticate! unless request.path == "/v1/health"
  end

  # Nested, conditional params
  params do
    requires :items, type: Array, allow_blank: false do
      requires :product_id, type: Integer
      requires :quantity, type: Integer, values: 1..100
    end
    given :coupon_code do
      requires :coupon_code, type: String, regexp: /\A[A-Z0-9]{8}\z/
    end
  end
  post "/orders" do
    OrderService.create!(user: current_user, items: params[:items])
    status 201
  end
end
```

## Configuration, versioning, and dependency wiring

```ruby
class API::Base < Grape::API
  # Inheritable API-level settings; subclasses mount with `mount API::V1::Orders`
  prefix :api
  format :json
  default_format :json
  content_type :json, "application/json"

  # Global error handlers and callbacks defined once on the base class
  rescue_from Sequel::NoMatchingRow do
    error!({ error: "not found" }, 404)
  end
end

class API::V1::Orders < API::Base
  version "v1", using: :path
  # Version 2 can coexist: version "v2", using: :header, vendor: "example"
end

# No DI container: dependencies are constants or service objects passed via helpers
helpers do
  def order_service = @order_service ||= OrderService.new(OrderRepo.new(DB))
end
```

## Middleware and request pipeline

```ruby
# Rack middleware on a Grape API (inherited by mounted APIs)
class API::Base < Grape::API
  use Rack::Attack
  use Rack::Cors do
    allow do
      origins "*"
      resource "/api/*", headers: :any, methods: %i[get post patch delete]
    end
  end

  # Grape runs: router -> before_validation -> validation -> before -> endpoint -> after
end
```

## Persistence and data access

```ruby
# Grape ships no ORM — Sequel or ActiveRecord are common, often shared with a host Rails app
require "sequel"
DB = Sequel.connect(ENV.fetch("DATABASE_URL"))

class OrderRepo
  def initialize(db = DB) = @db = db

  def page(params)
    ds = @db[:orders].order(Sequel.desc(:created_at)).limit(20)
                 .offset((params[:page] - 1) * 20)
    ds = ds.where(status: params[:status]) if params[:status]
    ds.all
  end

  def find(id) = @db[:orders].where(id: id).first
end
```

## Validation and error handling

```ruby
class API::Base < Grape::API
  # Validation failures are handled by Grape (400) unless overridden
  rescue_from Grape::Exceptions::ValidationErrors do |e|
    error!({ error: "validation failed", details: e.full_messages }, 422)
  end

  rescue_from :all do |e|
    # `:all` catches StandardError subclasses; log and return a stable envelope
    warn "#{e.class}: #{e.message}"
    error!({ error: "internal error" }, 500)
  end

  # Custom error body format for the whole API
  error_formatter :json, ->(message, _backtrace, _options, _env, _original_exception) {
    message.to_json
  }
end

# Inside endpoints: halt with error!
# error!({ error: "forbidden" }, 403)
```

## Background work, streaming, and async

```ruby
# Long-running work is delegated to a job queue (Sidekiq, Solid Queue, Que)
post "/reports" do
  status 202
  job_id = ReportJob.perform_async(params[:id])
  { job_id: job_id }
end

# Chunked responses: return a streaming Rack body
get "/export" do
  header "Content-Type", "text/csv"
  body Enumerator.new do |out|
    OrderRepo.each_row { |row| out << row.to_csv }
  end
end
```

## Testing

```ruby
# Rack::Test + Minitest/RSpec — no server required
require "rack/test"
require "minitest/autorun"
require_relative "../app/api/v1/orders"

class OrdersApiTest < Minitest::Test
  include Rack::Test::Methods

  def app = API::V1::Orders

  def test_rejects_bad_status
    get "/v1/orders?status=unknown"
    assert_equal 400, last_response.status
  end

  def test_creates_order
    post "/v1/orders", JSON.generate(items: [{ product_id: 1, quantity: 2 }]),
         { "CONTENT_TYPE" => "application/json", "Authorization" => "Bearer test" }
    assert_equal 201, last_response.status
  end
end
```

## Unique-syntax / API cheat sheet

| Feature | Syntax | Note |
|---|---|---|
| Mount API | `run API::V1::Orders` in `config.ru` | or `mount` inside Rails routes |
| Resource | `resource :orders do ... end` | `resources` is an alias |
| Route param | `route_param :id, type: Integer do get do ... end` | typed segment |
| Version | `version "v1", using: :path` | `:header`, `:param`, `:accept_version_header` |
| Params block | `params do requires :id, type: Integer end` | runs before the endpoint |
| Defaults/enums | `optional :page, type: Integer, default: 1, values: 1..100` | coerced by dry-types |
| Declared params | `declared(params, include_missing: false)` | strips undeclared keys |
| Halt | `error!({ error: "x" }, 404)` | sets status + body and aborts |
| Present | `present order, with: Entity` | serialization via grape-entity |
| Helpers | `helpers do def current_user ... end end` | available in endpoints |
| Callbacks | `before`, `after`, `before_validation`, `after_validation` | API-level or inherited |
| Error mapping | `rescue_from Sequel::NoMatchingRow do ... end` | class or `:all` |
| Middleware | `use Rack::Attack` | Rack stack inside the API class |
| Docs | `add_swagger_documentation` (grape-swagger) | OpenAPI from DSL |

## Deliberately missing

- No models, migrations, ORM, or database layer — persistence is entirely external.
- No MVC views, HTML rendering, asset pipeline, or session-based UI.
- No built-in authentication/authorization — helpers + middleware are expected.
- No job queue, websockets, or mailers.
- No dependency-injection container, autoloader, or generators — plain Ruby require paths and constants.
- No built-in validation error envelope beyond default JSON — customize with `rescue_from`.

## Pitfalls worth internalizing

- **Params validation runs before `before` hooks** — `before_validation` exists for logic that must run first; authenticating in `before` means invalid params fail before auth.
- **`params` includes undeclared keys** — use `declared(params, include_missing: false)` before mass assignment or service calls.
- **`type:` coercion is strict** — `"1.5"` for an Integer fails with 400; use `type: Float` or accept strings explicitly.
- **Grape's 400 vs 422** — validation errors default to 400; APIs that expect 422 must map `Grape::Exceptions::ValidationErrors` themselves.
- **`rescue_from :all` hides bugs** — always log or report the original exception; silent 500s make debugging painful.
- **Mounted-in-Rails path confusion** — `prefix`/`version` interact with the mount path; test the real URL through `Rails.application.routes`.
- **Versioning by header is invisible to caches** — path versioning is easier to route, cache, and document.
- **Entities are separate from params** — `grape-entity` controls output; forgetting `with:` returns raw hashes/records and may leak columns.
