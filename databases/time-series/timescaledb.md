---
title: TimescaleDB Database
type: database
status: draft
confidence: medium
sources:
  - https://docs.timescale.com/
  - https://github.com/timescale/timescaledb
  - https://docs.tigerdata.com/
tags: [databases, time-series, timescaledb]
created: 2026-12-23
updated: 2026-12-23
---

# TimescaleDB

A PostgreSQL extension that adds time-series capabilities to Postgres: automatic time partitioning (hypertables), columnar compression, continuous aggregates, and retention policies — while keeping full SQL, transactions, and the PostgreSQL ecosystem. Now developed by TigerData (formerly Timescale).

## Types of records it stores

- **Timestamped rows** — ordinary Postgres rows with a time column; any mix of numeric metrics, labels, JSONB, arrays, or relational foreign keys.
- **Hypertable chunks** — rows are transparently partitioned into time chunks (and optionally by space/hash dimension), each chunk a regular Postgres table with its own indexes.
- **Hot role** — recent chunks hold uncompressed (or lightly compressed) row-store data for fast inserts, updates, and point lookups.
- **Warm role** — older chunks are compressed into columnar form (segmented by label columns, ordered by time), typically 10x+ smaller; queries still use SQL transparently.
- **Cold role** — continuous aggregates store downsampled rollups (hourly/daily buckets); retention policies drop raw chunks older than the required window, leaving aggregates as the historical record.
- **Relational records** — normal Postgres tables coexist in the same database, so time-series and business entities share transactions and joins.

## Main reason to choose it

SQL time-series on PostgreSQL: teams pick it when they need time-series workloads and relational business data in one database, with full ACID transactions and joins instead of syncing between a TSDB and an RDBMS.

## Use cases

- Metrics and telemetry for applications that already run PostgreSQL.
- IoT data joined with device/asset/customer tables.
- Financial and trading time-series needing SQL and transactional consistency.
- SaaS product analytics with per-tenant rollups (continuous aggregates).
- Operational dashboards with retention and compression policies.
- Replacing a separate TSDB when the data volume fits Postgres scaling limits.
- Event/state history adjacent to business entities (orders, shipments).

## How it works

- **Storage model** — PostgreSQL heap storage for chunks; compression policy converts chunks to compressed columnar batches; `time_bucket`, `gapfill`, `locf`, `interpolate`, and other hyperfunctions extend SQL.
- **Query** — standard SQL via the `psql`/Postgres wire protocol; continuous aggregates are queried like regular tables/views; automatic chunk exclusion by time predicates.
- **Indexing** — ordinary B-tree/GIN indexes on chunks, typically `(time DESC)` plus space-dimension columns; no separate label index.
- **Ingestion** — regular `INSERT`/`COPY`; high-throughput bulk loading via `COPY` or parallel loaders; compression/aggregate refresh run as background jobs.
- **Consistency** — full PostgreSQL ACID and transactional semantics; no eventual consistency.
- **Replication / HA** — standard Postgres streaming replication, Patroni/managed failover; scaling is mainly vertical plus read replicas (distributed multi-node hypertables are no longer the vendor's recommended path; managed cloud is the scale route).
- **Licensing split** — Apache 2 Edition is unrestricted; Community Edition adds compression, continuous aggregates, and retention under the Timescale License (source-available, free self-hosted except offering it as a hosted DB service); managed cloud from TigerData.

## Strengths

- Full SQL, joins, transactions, and the entire Postgres extension/tooling ecosystem.
- Transparent time partitioning and chunk exclusion make time-window queries fast.
- Native compression and continuous aggregates give a real hot/warm/cold story.
- No separate TSDB to operate if Postgres is already your system of record.

## Weaknesses

- Bounded by PostgreSQL scaling: very high ingest and huge cardinality eventually outgrow a single primary.
- Advanced features (compression, continuous aggregates, retention) are under the Timescale License, not Apache 2.0.
- Less efficient than purpose-built columnar/TSDB engines for massive scan-heavy analytics.
- Operational tuning (chunk sizing, compression policies, aggregate refresh windows) is required.

## Key facts

| Attribute | Detail |
|---|---|
| License / hosting | Apache 2.0 core + Timescale License for community features; managed cloud (TigerData/Timescale Cloud); self-hosted or cloud |
| Query language / API | SQL (PostgreSQL wire protocol, drivers, ORMs); hyperfunctions; continuous aggregates |
| Consistency / transactions | Full PostgreSQL ACID; serializable snapshot isolation and all standard isolation levels |
| Scaling model | Vertical + read replicas; time/space partitioning via hypertables; managed cloud for larger scale |
| Typical records | Timestamped rows/metrics joined with relational tables; aggregated rollups |
| Maturity | Mature (since 2017); widely used in Postgres shops; vendor rebranded to TigerData in 2025 |

## When to choose it — and what to pair with it

- **Choose** when you want time-series plus relational data in one SQL database, or already run Postgres.
- **Choose** when you value transactions, joins, and one operational stack over raw ingest scale.
- **Avoid** for sub-second high-cardinality metrics at very large scale, or pure Prometheus-style scraping/alerting — use a dedicated TSDB/columnar engine.
- **Pair with** Postgres-native tools (pgBackRest, Patroni, pg_stat_statements) and Grafana for visualization.
- **Pair with** a dedicated TSDB/columnar store for high-volume raw metrics while keeping business metadata in Postgres.

## Related notes

- [Time-Series Databases](README.md)
- [Time-Series index](databases.md)
- [InfluxDB](influxdb.md), [QuestDB](questdb.md)
- [Relational Databases](../relational/README.md) — Postgres base and pairing for metadata
