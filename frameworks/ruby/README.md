# Ruby — frameworks

Ruby's backend world is overwhelmingly Rails, with a small set of lighter frameworks for APIs and microservices. The language's developer-happiness philosophy and strong testing culture are baked into all of them.

## What each framework is mostly for

| Framework | Mostly for | Notes |
|---|---|---|
| Rails | Full-stack web apps, SaaS products, CRUD backends, admin tools | Convention over configuration; ActiveRecord, migrations, ActiveJob/Solid Queue, Hotwire, built-in auth (Rails 8) |
| Sinatra | Tiny web apps, prototypes, small HTTP services | Minimal DSL over Rack; bring your own everything else |
| Hanami | Modern, modular, clean-architecture Ruby apps | 2.x rebuilt on dry-rb/ROM; slices, explicit architecture, smaller community |
| Grape | RESTful JSON APIs, especially mounted in Rails | DSL for API endpoints, versioning, parameter validation |
| Roda | Fast, lightweight web apps and routing trees | Rack-based routing tree; very small and fast, plugin system |

## Popularity and employability

**Ranked (most → least):**

1. **Rails** — by far the most used and the dominant keyword in Ruby job postings; nearly synonymous with "Ruby backend".
2. **Sinatra** — well known and still appears in job descriptions for small services and internal tooling.
3. **Grape** — used in Rails API ecosystems; occasional job mentions.
4. **Hanami** — growing visibility and respect, but few job ads.
5. **Roda** — niche; known for performance and elegance, rare in hiring.

**Employability note:** Ruby job demand overall is much smaller than Java/JS/Python/Go and mostly Rails. Rails knowledge is the whole game for Ruby employability.

## Learning curve (hardest → easiest)

1. **Rails** — vast feature set and convention magic: ActiveRecord, callbacks, routing, migrations, jobs, Hotwire/Turbo, initializers; easy to start, deep to master, and debugging "Rails magic" takes time.
2. **Hanami** — explicit architecture (slices, actions, ROM repositories, DI-like dependencies, dry-rb) is more concepts up front than Rails for simple apps.
3. **Grape** — small DSL, but its parameter/validation conventions and mounting/versioning require learning.
4. **Sinatra** — tiny API; easy if you know Rack/HTTP, though you assemble the stack yourself.
5. **Roda** — small, but the routing-tree model and plugin selection are unusual compared to standard MVC.

## Best overall

**Rails** — best overall and the reason people choose Ruby for backend work. Reasons: nothing else in Ruby matches its completeness (ORM, migrations, jobs, email, caching, websockets, auth, admin-friendly scaffolding), its ecosystem of gems and tutorials, its testing culture, and its job market. Rails 8's Solid Queue/Cache/Cable, built-in auth, and Hotwire/Turbo make it a full-stack product framework with minimal extra infrastructure.

**Alternatives:** **Sinatra** for very small services/prototypes; **Grape** for API-only endpoints mounted alongside a Rails app; **Hanami** for teams that want Rails-alternative architecture and are comfortable with a smaller ecosystem; **Roda** for lightweight high-performance Rack apps.
