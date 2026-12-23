# Rust — backend frameworks

Rust web frameworks are all built on the Tokio/Hyper ecosystem and trade off ergonomics, opinionation, and compile-time magic. Adoption is small compared to Go/Java/JS, but growing strongly in infrastructure, fintech, and performance-sensitive services.

## What each framework is mostly for

| Framework | Mostly for | Notes |
|---|---|---|
| Axum | General-purpose Rust APIs/services, Tokio-native | Built on Tower/Hyper; extractors, typed state, great ecosystem fit; most popular Rust web framework |
| Actix Web | High-performance APIs and realtime services | Mature, very fast, actor-rooted but now a normal service framework; its own runtime-ish abstractions |
| Rocket | Developer-friendly typed APIs and smaller services | Declarative macros, guards/responders, fairings; slower release cadence |
| Warp | Small composable filters/services, prototypes | Filter-combinator API; clever but harder to read at scale |
| Poem | OpenAPI-first/typed Rust APIs and small services | Native async, poem-openapi, compact API |

## Popularity and employability

**Ranked (most → least):**

1. **Axum** — the current ecosystem default; highest recent growth/usage and the most Rust backend job mentions.
2. **Actix Web** — historically the most benchmarked/popular and still widely deployed; strong second in job listings.
3. **Rocket** — recognizable name with a loyal user base, but fewer new projects and fewer job ads.
4. **Warp** — niche; mostly older projects and small services.
5. **Poem** — niche; used mainly for contract-first/OpenAPI APIs.

**Employability note:** Rust backend jobs are far fewer than Go/Java/JS, and employers typically care more about Rust fundamentals, Tokio, and async than a specific framework. Axum + Tokio is the safest current keyword.

## Learning curve (hardest → easiest)

1. **Actix Web** — its own runtime/actor heritage, `Send`/`'static` handler constraints, and historical API churn make it the toughest to get fully comfortable with.
2. **Warp** — filter combinators and deeply nested types produce notoriously dense compiler errors for newcomers.
3. **Axum** — clean API but demands Tower/Hyper concepts, extractors, state, and strong async Rust skills (lifetimes, `Send` bounds).
4. **Rocket** — macros hide a lot and the request guards/responders model is approachable, but async/Rocket 0.5 migration and macros still require care.
5. **Poem** — small, async-native endpoint API; among the gentler ones once basic Tokio is understood.

## Best overall

**Axum** — best overall. Reasons it is chosen most: it is the Tokio ecosystem's natural default (Hyper/Tower), has excellent composability with tower middleware and the wider `tower-http`/`sqlx` stack, avoids Actix's proprietary abstractions, and has the most active community and examples today. It is also where new crates and tutorials target first.

**Alternatives:** **Actix Web** when raw throughput/benchmarks and a long-established framework matter; **Rocket** when you want a friendly macro-driven API for a smaller service; **Poem** for OpenAPI-first APIs; **Warp** mostly for existing codebases.
