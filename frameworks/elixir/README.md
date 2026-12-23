# Elixir — frameworks

Elixir's ecosystem is built on OTP and the BEAM: a web framework (Phoenix), a data layer (Ecto), an embedded/IoT platform (Nerves), and a data-pipeline framework (Broadway). They complement rather than compete with each other.

## What each framework is mostly for

| Framework | Mostly for | Notes |
|---|---|---|
| Phoenix | Realtime web apps, APIs, full-stack products (LiveView) | Channels/Presence/PubSub, LiveView server-rendered realtime UI, Ecto integration; the Elixir web default |
| Ecto | Database access/ORM + migrations across Elixir apps | Changesets, composable queries, migrations, multiple adapters (Postgres/MySQL/SQLite/etc.) |
| Nerves | Embedded/IoT firmware and device fleets | Cross-compiled Elixir firmware, OTA updates, supervisor-based reliability |
| Broadway | High-volume data ingestion, ETL, event/queue pipelines | GenStage-based back-pressure, batching, retries; producers for Kafka/RabbitMQ/SQS/etc. |

## Popularity and employability

**Ranked (most → least):**

1. **Phoenix** — the defining Elixir framework; almost every Elixir web job asks for it.
2. **Ecto** — effectively always used with Phoenix; widely required as the data layer.
3. **Broadway** — known in data-heavy Elixir roles; a differentiator in job ads.
4. **Nerves** — niche embedded/IoT demand; small but distinctive job pool.

**Employability note:** Elixir's job market is much smaller than mainstream languages, concentrated in startups and realtime/IoT/fintech companies. Phoenix (+ LiveView) and Ecto are the core employability skills; Broadway/Nerves open specialized roles.

## Learning curve (hardest → easiest)

1. **Phoenix LiveView** (part of the Phoenix framework) — realtime UI state model, LiveView lifecycle, assigns/streams, hooks, PubSub; conceptually new even for Phoenix devs.
2. **Ecto** — changesets, association handling, query composition, transactions, and adapter specifics; idioms take practice.
3. **Broadway** — GenStage/back-pressure concepts, producer configuration, batching/ack semantics.
4. **Nerves** — firmware cross-compilation, target systems, hardware provisioning/OTA; hard to even test without devices.
5. **Phoenix (core)** — routing, controllers, plugs, channels are approachable; Elixir/FP itself is the main prerequisite.

## Best overall

**Phoenix** — best overall and most chosen. Reasons: it is the de facto Elixir web framework and the gateway to the ecosystem; LiveView provides realtime UIs without a JS SPA; Channels handle massive WebSocket concurrency on the BEAM; it pairs cleanly with Ecto; and it is the skill every Elixir employer expects.

**Layered picks:** **Ecto** for all persistence (it's the standard, not really optional), **Broadway** when you need robust high-volume ingestion pipelines, and **Nerves** only for embedded/IoT products.
