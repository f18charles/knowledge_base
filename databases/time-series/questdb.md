---
title: QuestDB Database
type: database
status: draft
confidence: medium
sources:
  - https://questdb.io/docs/
  - https://github.com/questdb/questdb
  - https://questdb.io/docs/reference/sql/overview/
tags: [databases, time-series, questdb]
created: 2026-12-23
updated: 2026-12-23
---

# QuestDB

An open-source columnar time-series database with a strong focus on high-throughput ingestion and SQL. It is popular for financial tick data, market data, and IoT telemetry where ingest speed, time-ordered storage, and SQL analytics matter together.

## Types of records it stores

- **Timestamped rows** — a designated timestamp column plus typed columns (symbols/tags, numeric, string, timestamp, boolean); stored in columnar, time-partitioned tables.
- **Write shape** — append-only by design; ingestion via InfluxDB line protocol, PostgreSQL `INSERT`, CSV import, or REST.
- **Hot role** — recent time partitions and the in-memory/WAL buffers absorb high-rate writes and serve latest-value queries (`LATEST ON`).
- **Warm/cold role** — older partitions remain on disk in compressed columnar form for historical SQL analytics; retention is enforced by dropping or detaching old partitions (TTL) or downsampling via materialized views.
- **Deduplication/corrections** — WAL tables support deduplication on configured upsert keys; there is no general-purpose in-place update/delete model like an OLTP database.

## Main reason to choose it

High-ingest SQL time-series: it combines very high write throughput (line protocol, ordered and out-of-order ingestion) with a SQL dialect built for time series (`SAMPLE BY`, `LATEST ON`, `ASOF JOIN`), which is why financial and IoT teams pick it over general TSDBs.

## Use cases

- Financial market data and tick storage.
- Real-time trading/risk dashboards and time-weighted analytics.
- IoT/industrial telemetry with high ingest rates.
- Order-book and event streams with `ASOF JOIN` enrichment.
- Deduplication of at-least-once feeds (WAL table upsert keys).
- Time-bucketed aggregations and latest-value lookups via SQL.

## How it works

- **Storage engine** — columnar, partitioned by time (default daily partitions); each partition stores columns in separate files; WAL tables (since 7.x) apply writes asynchronously through a sequencer/apply model, while non-WAL tables write directly.
- **Query language** — SQL over PostgreSQL wire protocol (JDBC, psycopg), HTTP `/exec`, and the Web Console; extensions include `SAMPLE BY`, `LATEST ON`, `ASOF JOIN`, `FILL`, and `ALIGN CALENDAR`; Grafana plugin.
- **Indexing** — per-column storage with symbol columns dictionary-encoded and indexed; partition pruning by timestamp; no secondary B-tree indexes like Postgres.
- **Ingestion** — InfluxDB line protocol (TCP/HTTP), PostgreSQL wire, CSV/REST; out-of-order ingestion with configurable commit lag (`maxUncommittedRows`, `commitLag` on non-WAL tables) and WAL-based dedup for WAL tables.
- **Consistency** — single-node ACID-ish at the table/partition level for WAL commits; no multi-table transactions or distributed transactions in the open-source edition.
- **Scaling / HA** — primary single-node design with multi-threaded ingestion and queries; high availability/clustering is a QuestDB Enterprise feature; QuestDB Cloud is the managed offering.

## Strengths

- Extremely high ingest throughput and fast time-window scans.
- SQL with useful time-series extensions; PostgreSQL wire compatibility eases tooling.
- Columnar storage with time partitioning compresses well and scans quickly.
- Dedup and out-of-order handling make real-world feeds practical.

## Weaknesses

- Open-source edition is single-node; no built-in clustering/replication.
- No full OLTP semantics: limited updates/deletes, no multi-table transactions, no joins beyond ASOF/relational joins.
- No built-in alerting/recording-rule layer like Prometheus; not a drop-in Prometheus replacement.
- Smaller ecosystem and talent pool than Postgres or ClickHouse.

## Key facts

| Attribute | Detail |
|---|---|
| License / hosting | Apache 2.0 (open source); QuestDB Enterprise and QuestDB Cloud commercial |
| Query language / API | SQL (PostgreSQL wire, HTTP REST, Web Console); InfluxDB line protocol ingestion |
| Consistency / transactions | Single-node durable WAL commits; no distributed transactions; eventual apply for WAL tables |
| Scaling model | Multi-threaded single node; Enterprise clustering/HA; Cloud managed |
| Typical records | Tick/market data, IoT telemetry, event streams with timestamps |
| Maturity | Active and growing (since 2018); production use in fintech and IoT |

## When to choose it — and what to pair with it

- **Choose** when ingest throughput and SQL time-series analytics are the priority, especially financial tick data.
- **Choose** when you want line-protocol ingestion plus `ASOF JOIN`/`SAMPLE BY` without assembling multiple systems.
- **Avoid** when you need multi-row transactions, general OLTP, or built-in Prometheus-style alerting.
- **Avoid** as a system of record for mutable business entities.
- **Pair with** a relational database for reference/master data, and Kafka for buffering upstream event feeds.
- **Pair with** Grafana for dashboards and Postgres for business metadata.

## Related notes

- [Time-Series Databases](README.md)
- [Time-Series index](databases.md)
- [TimescaleDB](timescaledb.md), [InfluxDB](influxdb.md)
- [Columnar / ClickHouse](../column-oriented/clickhouse.md) — analytics comparison
- [Relational Databases](../relational/README.md) — metadata pairing
