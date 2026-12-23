# Time-Series Databases

Data is stored **in time order**, append-only or near-append-only, with **timestamps as the primary dimension**. Queries are almost always by time interval and aggregation over windows.

## Types of records

- **Records stored** — timestamped observations: metrics, sensor/device telemetry, events, and counters, shaped as timestamp + tags/labels + numeric or string values, plus series metadata. Writes are append-only in practice.
- **Hot** — recent raw data (minutes to days) for fast ingest, latest-value reads, dashboards, and alerting.
- **Warm** — older raw data and/or first-level rollups kept for recent-history queries, typically compressed or on cheaper storage.
- **Cold** — long-term downsampled/retained historical statistics (hourly/daily aggregates) or archived raw partitions, usually with TTL/retention policies; raw data is dropped past its retention window.
- Detailed per-database notes (record shape, engine, API, strengths/weaknesses, when to choose) live in the `<db>.md` files listed in [`databases.md`](databases.md).

## Typical scenarios

- IoT sensor and device telemetry
- Application and infrastructure monitoring metrics
- DevOps observability (metrics, traces/logs)
- Industrial telemetry and energy metering
- Financial tick data and real-time dashboards

## Strengths

- **High scalability for time-ordered data** — optimized for append writes and high-cardinality timestamped series.
- **Built-in time-series functions** — retention policies, downsampling, continuous queries/materialized views, time-window aggregation (`avg_over_time`, `rate`, bucketing).
- **Compression** — delta/gorilla/dictionary compression on timestamps and values; far smaller than row storage for the same data.
- **Efficient range scans** — partitioning by time makes recent-data queries cheap.

## Weaknesses

- **Not suitable for non-time-series data** — documents, catalogs, user profiles, and arbitrary relational data are not their strength.
- **Updates and deletes are awkward** — designed around append; corrections and GDPR deletes are limited (retention/TTL is the usual answer).
- **Cardinality and retention costs** — high-cardinality labels/series can explode memory and index size; long retention needs downsampling or tiered storage.
- **Limited joins/transactions** — not general-purpose OLTP.

## Unique characteristics

**"Time is the primary key."** It doesn't care about arbitrary updates; it cares about "what happened at what time." Storage, indexes, and query functions are all specialized around timestamps, making it dramatically better than a general database for metrics and telemetry at scale.

## When to use / avoid

- **Use** for metrics, monitoring, telemetry, sensor data, and any append-heavy timestamped observations.
- **Avoid** when you need mutable business entities, joins/transactions, or ad-hoc relational modeling. Pair with a relational store for metadata.

## Related

- `databases/time-series/databases.md` — time-series databases in active use.
- `databases/column-oriented/README.md` — columnar engines that also handle time-series analytics.
- `databases/relational/README.md` — Postgres/TimescaleDB as a relational route.
