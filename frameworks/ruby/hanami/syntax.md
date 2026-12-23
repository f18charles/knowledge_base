---
title: Hanami Syntax
type: framework
status: draft
confidence: medium
sources:
  - https://guides.hanamirb.org/
  - https://hanamirb.org/
  - https://github.com/hanami/hanami
tags: [frameworks, ruby, hanami, syntax]
created: 2026-12-23
updated: 2026-12-23
---

# Hanami syntax

Hanami is a modern full-stack Ruby framework built around explicit boundaries instead of Rails-style convention and callbacks. Applications are split into **slices** (domain modules), and every object — action, view, repository, operation, provider — is its own class registered in a per-slice dependency-injection container. Hanami 2 assembles proven dry-rb and ROM libraries: `dry-system` for the container, `dry-validation` for contracts, ROM for persistence, `dry-operation` for business logic, and Rack for HTTP. The syntax feels like plain Ruby with small, deliberate DSLs.

## Brief history and versions

- **2014–2017** — Luca Guidi starts Hanami (originally Lotus) as a cleaner, modular alternative to Rails; 0.x/1.x ship a full MVC stack with ROM and dry-rb.
- **2019–2022** — The team rewrites the framework around dry-system containers, slices, and Rack; Hanami 2.0 lands in November 2022 with actions, slices, settings, and providers (no view or persistence layer yet).
- **2024** — Hanami 2.1 (February) adds the view layer (ERB views with explicit exposures, parts, helpers) and asset pipeline with `hanami dev`; Hanami 2.2 (November) adds ROM-based persistence, repositories, migrations, and dry-operation operations.
- **2025–today** — Hanami 2.2.x is the current full-stack line: actions + views + assets + ROM repositories + operations, with slices as the primary modularity tool.

## Feature overview

**Application structure**
- `slices/` for domain modules, each with its own container, actions, views, relations, repos, settings, providers
- `hanami generate slice|action|view|repo|relation|migration|part` generators
- `Hanami.app` container with auto-registration by path

**HTTP layer**
- Rack-based router in `config/routes.rb` with named routes (`routes.path(:books_index)`)
- Actions as classes with a `handle` method, `params`, `response`, `halt`, and `include Deps[...]`
- `Hanami::Action` base with request/response objects, formats, and MIME negotiation

**Data and domain layer**
- ROM relations (`app/relations/books.rb`), repositories (`app/repos/book_repo.rb`), migrations (`db/migrate`)
- Contracts via dry-validation (`dry-validation` schema + rules)
- Operations via dry-operation (`Success`/`Failure` results) as service objects

**Configuration, DI, and views**
- `config/settings.rb` with typed `setting :database_url`
- Providers in `config/providers/*.rb` registered in the slice container
- Views (`app/views/books/index.rb`) declaring `expose :books` and templates in `app/templates`
- Assets via esbuild (default), Tailwind, and `hanami assets`; `hanami dev` runs server + watcher

## Outline

- Slices, routes, and actions
- Dependency injection, settings, and providers
- Middleware and HTTP pipeline
- Persistence: relations, repositories, migrations
- Validation with contracts and error handling
- Operations and async work
- Testing
- Unique-syntax / API cheat sheet
- Deliberately missing
- Pitfalls worth internalizing

## Slices, routes, and actions

```ruby
# config/routes.rb
module Bookshelf
  class Routes < Hanami::Routes
    root to: "home.index"
    get "/books", to: "books.index", as: :books_index
    get "/books/:id", to: "books.show", as: :book
    post "/books", to: "books.create"
    resources :authors, only: %i[index show]   # slice "authors"
  end
end

# app/actions/books/index.rb — one action per class, injected dependencies
module Bookshelf
  module Actions
    module Books
      class Index < Bookshelf::Action
        include Deps["repos.book_repo"]

        def handle(request, response)
          response.render(view, books: book_repo.all)   # Hanami 2.2 response.render
        end
      end
    end
  end
end
```

```ruby
# app/views/books/index.rb — explicit exposures, no controller ivars leaking in
module Bookshelf
  module Views
    module Books
      class Index < Bookshelf::View
        expose :books
      end
    end
  end
end
# app/templates/books/index.html.erb
# <h1>Books</h1><% books.each do |book| %><p><%= book.title %></p><% end %>
```

## Dependency injection, settings, and providers

```ruby
# config/settings.rb — typed, validated settings from ENV
module Bookshelf
  class Settings < Hanami::Settings
    setting :database_url, constructor: Types::String
    setting :redis_url, constructor: Types::String.optional, default: nil
  end
end

# Any component can inject registered dependencies by key
class Books::Index < Bookshelf::Action
  include Deps["repos.book_repo", "views.books.index"]
end

# config/providers/database.rb — register an external client once at boot
Hanami.app.register_provider(:database) do
  prepare { require "pg" }
  start do
    target["db"] = PG.connect(Hanami.app["settings"].database_url)
  end
end

# Overrides in tests: `Hanami.app.register "repos.book_repo", fake_repo`
```

## Middleware and HTTP pipeline

```ruby
# config/app.rb — Rack middleware stack
module Bookshelf
  class App < Hanami::App
    config.middleware.use Rack::Cors do
      allow do
        origins "*"
        resource "/api/*", headers: :any, methods: %i[get post]
      end
    end
    config.middleware.use Rack::Attack
  end
end

# Action-level before/after hooks and halt
class Books::Create < Bookshelf::Action
  before do |request, response|
    halt 415, "Unsupported Media Type" unless request.media_type == "application/json"
  end

  def handle(request, response)
    contract = CreateBookContract.new
    result = contract.call(request.params.to_h)
    halt 422, result.errors.to_h.to_json unless result.success?
    # ...
  end
end
```

## Persistence: relations, repositories, migrations

```ruby
# db/migrate/20260101000000_create_books.rb — ROM migration
ROM::SQL.migration do
  change do
    create_table :books do
      primary_key :id
      column :title, String, null: false
      column :author_id, Integer
      column :created_at, DateTime, null: false, default: Sequel::CURRENT_TIMESTAMP
    end
  end
end

# app/relations/books.rb — a relation is a queryable dataset, not a model
module Bookshelf
  module Relations
    class Books < Bookshelf::DB::Relation
      schema :books, infer: true
    end
  end
end

# app/repos/book_repo.rb — repository wraps relations with intent-named methods
module Bookshelf
  module Repos
    class BookRepo < Bookshelf::DB::Repo
      def all = books.to_a
      def find(id) = books.by_pk(id).one
      def create(attrs) = books.command(:create).call(attrs)
    end
  end
end
```

## Validation with contracts and error handling

```ruby
# app/contracts/create_book.rb — dry-validation schema + rules
module Bookshelf
  module Contracts
    class CreateBook < Dry::Validation::Contract
      params do
        required(:title).filled(:string, min_size?: 1)
        required(:author_id).filled(:integer)
      end

      rule(:title) do
        key.failure("is too long") if value.length > 200
      end
    end
  end
end

# Errors in actions: halt with status, or rescue_from at the action base class
class Bookshelf::Action < Hanami::Action
  rescue_from ROM::SQL::UniqueConstraintError do |response|
    response.status = 409
    response.body = { error: "already exists" }.to_json
  end
end
```

## Operations and async work

```ruby
# app/operations/books/create.rb — dry-operation service object with Success/Failure
module Bookshelf
  module Operations
    module Books
      class Create < Bookshelf::Operation
        include Deps["repos.book_repo"]

        def call(params)
          attrs = step validate(params)
          book = step persist(attrs)
          Success(book)
        end

        private

        def validate(params) = CreateBookContract.new.call(params)
        def persist(attrs) = book_repo.create(attrs.to_h)
      end
    end
  end
end

# No job queue is built in: Sidekiq or Solid Queue run alongside the app
# config/providers/sidekiq.rb registers the client in the container
```

## Testing

```ruby
# spec/actions/books/index_spec.rb — Rack::Test against the action
RSpec.describe Bookshelf::Actions::Books::Index do
  let(:action) { described_class.new }
  let(:response) { action.call({}) }

  it "returns 200" do
    expect(response.status).to eq(200)
  end
end

# Request specs exercise slices through Hanami.app
RSpec.describe "GET /books", type: :request do
  it "lists books" do
    get "/books"
    expect(last_response.status).to eq(200)
  end
end

# Container overrides isolate units from the database
Hanami.app.register "repos.book_repo", fake_repo
```

## Unique-syntax / API cheat sheet

| Feature | Syntax | Note |
|---|---|---|
| Route | `get "/books", to: "books.index", as: :books_index` | slice + action name |
| Action | `class Index < Bookshelf::Action; def handle(request, response)` | one class per endpoint |
| Inject | `include Deps["repos.book_repo"]` | container lookup at boot |
| Setting | `setting :database_url, constructor: Types::String` | ENV-backed, typed |
| Provider | `Hanami.app.register_provider(:database) do ... end` | start/stop external clients |
| Middleware | `config.middleware.use Rack::Attack` | app- or slice-level Rack stack |
| View | `expose :books` + `app/templates/books/index.html.erb` | explicit template inputs |
| Relation | `schema :books, infer: true` | ROM dataset definition |
| Repo | `books.by_pk(id).one` | query via relation interface |
| Contract | `params do required(:title).filled(:string) end` | dry-validation |
| Operation | `Success(book)` / `Failure(...)` | dry-operation result monads |
| Halt | `halt 422, body` | stop an action early |
| Generator | `hanami generate slice billing` | slice with its own container |
| Dev | `hanami dev` | server + assets watcher |

## Deliberately missing

- No ActiveRecord, model callbacks, or "fat model" — ROM relations + repositories + operations instead.
- No autoloading of arbitrary constants — the container registers components by path; files outside `app/`/`slices/` need explicit `require` or a provider.
- No built-in admin, authentication, or job queue — those are gems or slices you add.
- No asset pipeline by default — esbuild (and optionally Tailwind) plus `hanami assets`.
- No implicit controller instance variables in templates — views declare exposures explicitly.

## Pitfalls worth internalizing

- **More objects, more files** — a simple CRUD endpoint spans action, view, template, repo, relation, contract; that is the cost of explicit boundaries.
- **Container keys are strings by convention** — `Deps["repos.book_repo"]` must match the auto-registered path; typos fail at boot with a `Dry::Core::Container::KeyError`.
- **Slices are isolated containers** — a slice cannot see another slice's components unless exported/imported in `config/slices/*.rb`.
- **ROM is not ActiveRecord** — relations return immutable structs, not records with `save`/`update`; use repository commands.
- **`request.params` is a `Dry::Core::Hash`/hash with string keys** — convert with `to_h` before passing to contracts or operations.
- **Callbacks are absent by design** — side effects belong in operations or explicit calls, not model hooks; do not re-create callbacks.
- **Generated assets/templates live in the slice** — editing the app-level template when the action renders a slice view silently shows nothing.
