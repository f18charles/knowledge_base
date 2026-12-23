---
title: Rails Syntax
type: framework
status: draft
confidence: medium
sources:
  - https://guides.rubyonrails.org/
  - https://api.rubyonrails.org/
  - https://rubyonrails.org/
tags: [frameworks, ruby, rails, syntax]
created: 2026-12-23
updated: 2026-12-23
---

# Rails syntax

Rails is a full-stack MVC framework built on convention over configuration: file names, class names, and table names line up so most wiring is implicit. A request is routed to a controller action, the action talks to ActiveRecord models, and the result is rendered as HTML (usually Turbo/Hotwire) or JSON. The syntax is plain Ruby plus a dense set of DSLs — `resources`, `has_many`, `validates`, `before_action`, `perform_later` — that are just class-body method calls with blocks and option hashes.

## Brief history and versions

- **2004–2005** — DHH extracts Rails from Basecamp; Rails 1.0 ships as a full-stack Ruby web framework.
- **2007–2010** — Rails 2 adds RESTful routing; Rails 3 (2010) modularizes the stack (ActiveRecord, ActionPack, ActiveSupport) and adopts Bundler and Arel.
- **2013–2016** — Rails 4/5 bring Turbolinks, strong parameters, API mode, Action Cable, and encrypted credentials.
- **2019–2021** — Rails 6 adds Zeitwerk, Action Mailbox/Text, multiple databases; Rails 7 (2021) makes Hotwire (Turbo + Stimulus) the default frontend and adds import maps and Active Record encryption.
- **2024** — Rails 8: Solid Queue/Cache/Cable are database-backed defaults (no Redis required), built-in authentication generator, Propshaft, Kamal 2 + Thruster deploys.
- **2025–today** — Rails 8.1 continues the Solid trifecta and built-in auth, with improved local CI and production defaults.

## Feature overview

**Request layer**
- `config/routes.rb` DSL: `resources`, `namespace`, `member`, `collection`, `resource`, `scope`, constraints
- Controllers with `before_action` filters, strong parameters, `respond_to`, `redirect_to`, `render`
- Rack middleware stack, cookies/session/flash, `Current` per-request state

**Data layer**
- ActiveRecord: associations, scopes, enums, validations, callbacks, concerns; migrations and schema
- Active Job + Solid Queue, Action Cable + Solid Cable, `solid_cache_store`, encrypted attributes, `has_secure_password`

**Views and tooling**
- ERB templates, layouts, partials, helpers, `form_with`; Hotwire (Turbo Drive/Frames/Streams + Stimulus)
- Generators, `bin/rails console/routes/middleware`, credentials, initializers, Zeitwerk
- Minitest suite (model, controller, integration, system), fixtures, parallel tests

## Outline

- Routing and controllers
- Configuration, credentials, and dependency injection
- Middleware and the Rack stack
- Models, migrations, and queries
- Validations and errors
- Background jobs, realtime, and async
- Testing
- Unique-syntax / API cheat sheet
- Deliberately missing
- Pitfalls worth internalizing

## Routing and controllers

```ruby
# config/routes.rb — RESTful routes, nesting, namespaces
Rails.application.routes.draw do
  root "home#index"
  resources :orders, only: %i[index show create] do
    member { post :cancel }                         # POST /orders/:id/cancel -> orders#cancel
    resources :line_items, only: %i[create destroy]
  end
  namespace :admin do
    resources :users, only: %i[index show]
  end
  resource :session, only: %i[new create destroy]   # Rails 8 auth generator
end

# app/controllers/orders_controller.rb
class OrdersController < ApplicationController
  before_action :set_order, only: %i[show cancel]

  def index
    @orders = Current.user.orders.order(created_at: :desc).includes(:line_items)
  end

  def create
    @order = Current.user.orders.new(order_params)
    if @order.save
      redirect_to @order, notice: "Order created."
    else
      render :new, status: :unprocessable_entity    # Turbo needs non-200 on validation failure
    end
  end

  private

  def set_order = @order = Current.user.orders.find(params[:id])   # scoped, raises RecordNotFound
  def order_params = params.require(:order).permit(:note, line_items_attributes: %i[product_id quantity])
end
```

## Configuration, credentials, and dependency injection

```ruby
# config/application.rb — framework-wide switches
config.load_defaults 8.0
config.autoload_lib(ignore: %w[assets tasks])

# config/environments/production.rb — Solid adapters are the Rails 8 defaults
config.active_job.queue_adapter = :solid_queue
config.cache_store              = :solid_cache_store
config.action_cable.cable       = { adapter: "solid_cable" }
config.assume_ssl = true
config.force_ssl  = true

# Encrypted credentials: bin/rails credentials:edit -> Rails.application.credentials.stripe[:secret_key]
# Initializers run once at boot — the only global wiring step
Rails.application.config.active_record.encryption.primary_key =
  Rails.application.credentials.active_record_encryption[:primary_key]

# No DI container: keyword arguments with defaults stay testable
class OrderNotifier
  def initialize(client: TwilioClient.new) = @client = client
  def notify(order) = @client.sms(order.user.phone, "Order #{order.id} confirmed")
end
```

## Middleware and the Rack stack

```ruby
# config/application.rb — insert into the Rack middleware stack
config.middleware.use Rack::Attack                       # throttling (gem)
config.middleware.insert_after ActionDispatch::HostAuthorization, Rack::Cors do |cors|
  cors.allow { origins "*"; resource "/api/*", headers: :any, methods: %i[get post] }
end
# bin/rails middleware — default: HostAuthorization, SSL, Cookies, Session, Flash, Params, Executor

# Controller-layer cross-cutting behavior via concerns
module Authenticatable
  extend ActiveSupport::Concern
  included { before_action :require_login }
  def require_login = redirect_to(new_session_path) unless Current.user
end
```

## Models, migrations, and queries

```ruby
# app/models/order.rb
class Order < ApplicationRecord
  belongs_to :user
  has_many :line_items, dependent: :destroy
  accepts_nested_attributes_for :line_items
  enum :status, { pending: "pending", paid: "paid", cancelled: "cancelled" }, default: :pending
  scope :recent, -> { where(created_at: ..7.days.ago) }   # beginless range predicate
end

# db/migrate/20260101000000_create_orders.rb
class CreateOrders < ActiveRecord::Migration[8.0]
  def change
    create_table :orders do |t|
      t.references :user, null: false, foreign_key: true
      t.string  :status, null: false, default: "pending"
      t.decimal :total, precision: 10, scale: 2, null: false, default: 0
      t.timestamps
    end
    add_index :orders, %i[user_id status]
  end
end

# Queries — scopes compose, includes avoids N+1
Order.includes(:line_items).where(status: :paid).recent
Order.find_by(id: 42)                                  # nil, does not raise
Order.where("total > ?", 100).order(total: :desc).limit(10)
```

## Validations and errors

```ruby
class Order < ApplicationRecord
  validates :total, numericality: { greater_than_or_equal_to: 0 }
  validate :must_have_items
  def must_have_items = errors.add(:base, "needs at least one item") if line_items.empty?
end

# Controllers map specific exceptions to responses
class ApplicationController < ActionController::Base
  rescue_from ActiveRecord::RecordNotFound, with: -> { head :not_found }
  rescue_from ActionController::ParameterMissing, with: ->(e) {
    render json: { error: e.message }, status: :bad_request
  }
end
# On validation failure: render json: { errors: @order.errors.full_messages }, status: :unprocessable_entity
```

## Background jobs, realtime, and async

```ruby
class ChargeOrderJob < ApplicationJob
  queue_as :default
  retry_on PaymentGateway::Timeout, wait: :polynomially_longer, attempts: 5
  def perform(order) = PaymentGateway.charge!(order)   # ActiveJob serializes GlobalID
end

ChargeOrderJob.set(wait: 10.minutes).perform_later(@order)
# Solid Queue: DB-backed workers — config/queue.yml, `bin/jobs` or SOLID_QUEUE_IN_PUMA=true
class Order < ApplicationRecord
  broadcasts_refreshes            # Turbo Streams over Solid Cable
end
class OrderStatusChannel < ApplicationCable::Channel
  def subscribed = stream_for Order.find(params[:id])
end
```

## Testing

```ruby
# test/models/order_test.rb — Minitest is the Rails default; RSpec is popular
class OrderTest < ActiveSupport::TestCase
  test "rejects negative total" do
    order = Order.new(total: -1)
    assert_not order.valid?
    assert_includes order.errors[:total], "must be greater than or equal to 0"
  end
end

class OrdersControllerTest < ActionDispatch::IntegrationTest
  test("requires login") { get orders_path; assert_redirected_to new_session_path }
end

# system test drives a real browser — the honest way to test Hotwire flows
class CheckoutTest < ApplicationSystemTestCase
  test "buyer checks out" do
    visit order_path(orders(:one)); click_on "Pay"; assert_text "Order paid"
  end
end
```

## Unique-syntax / API cheat sheet

| Feature | Syntax | Note |
|---|---|---|
| Routes | `resources :orders, only: %i[index show]` | RESTful routes in one line |
| Custom route | `member { post :cancel }` | `/orders/:id/cancel` |
| Filters | `before_action :set_order, only: %i[show]` | run before listed actions |
| Strong params | `params.require(:order).permit(:note)` | allowlist for mass assignment |
| Associations | `has_many :line_items, dependent: :destroy` | table name is `line_items` by convention |
| Migrations | `t.references :user, foreign_key: true` | index + FK column |
| Scope | `scope :recent, -> { where(...) }` | composable named query |
| Enum | `enum :status, { paid: "paid" }` | predicate/bang/scope helpers |
| Job | `ChargeOrderJob.perform_later(order)` | Active Job + Solid Queue |
| Broadcast | `broadcasts_refreshes` | Turbo Streams over Solid Cable |
| Auth | `has_secure_password` + `authenticate_by` | Rails 8 built-in auth |
| Test | `ActionDispatch::IntegrationTest` | request-level test |
| Fixtures | `orders(:one)` | YAML fixtures loaded per test |
| Generator | `bin/rails generate model Order total:decimal` | scaffold files + migration |

## Deliberately missing

- No built-in dependency-injection container — constructor defaults, `Current`, and initializers cover wiring.
- No service/repository layer by default — models, concerns, and plain Ruby objects (POROs) are the Rails answer.
- No required frontend build or SPA framework — Hotwire is the default; JS bundling is opt-in.
- No built-in contract-first API design — Rails is HTML-first; `--api` trims the stack but is not JSON:API.
- No enforced static typing; RBS/Sorbet are optional add-ons.

## Pitfalls worth internalizing

- **Callbacks breed invisible control flow** — `after_save`, `dependent: :destroy`, and `before_validation` fire in a fixed order; move side effects to jobs/services.
- **N+1 queries** — iterating `order.line_items` in a view fires a query per row; use `includes`/`preload` and check logs.
- **Strong parameters are mandatory** — unpermitted keys are dropped silently, not rejected.
- **`render` returning 200 on a failed form breaks Turbo** — return `:unprocessable_entity` (or `:see_other` after updates).
- **Autoloading and Zeitwerk** — file path must match constant name; constants referenced during boot (initializers) need explicit `require`.
- **`find` raises, `find_by` returns nil** — scope lookups to the current user so authorization bugs become 404s.
- **Migrations are not reversible for free** — `change` cannot infer `execute`, data updates, or column removals; use `up`/`down`.
- **Solid Queue needs a worker process** — enqueuing jobs without running `bin/jobs` (or `SOLID_QUEUE_IN_PUMA`) looks like jobs "disappearing".
