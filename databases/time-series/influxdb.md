---
title: InfluxDB Database
type: database
status: draft
confidence: medium
sources:
  - https://docs.influxdata.com/influxdb3/core/
  - https://docs.influxdata.com/influxdb/v2/
  - https://docs.influxdata.com/influxdb/v1/
tags: [databases, time-series, influxdb]
created: 2026-12-23
updated: 2026-12-23
---

# InfluxDB

A purpose-built time-series database from InfluxData, widely used as the default turnkey TSDB for IoT, DevOps, and application metrics. It has two generations in active use: InfluxDB 1.x/2.x (TSM storage engine, InfluxQL/Flux) and InfluxDB 3 (columnar engine built on Apache Arrow/DataFusion/Parquet, SQL + InfluxQL).

## Types of records it stores

- **Metric points** — a measurement name, a timestamp, one or more numeric/string/boolean fields, and string tags (indexed labels).
- **Events/annotations** — point-in-time markers and state changes stored with the same timestamped shape.
- **Write shape** — line protocol (`measurement,tag=v field=1 1700000000000000000`), append-only in practice; corrections are overwritten only within the current shard window.
- **Hot role** — recent data (the "recent data engine" for InfluxDB 3 Core): fast ingest, last-hours/days dashboards, alerting.
- **Warm/cold role** — older data summarized by tasks/continuous queries and downsampled into lower-precision rollups; retention policies/buckets drop raw data past their window.
- **3.x specifics** — data is written into the catalog and stored as Parquet files on local disk or object storage, which is what makes longer retention and cheap historical scans possible.

## Main reason to choose it

It is the turnkey TSDB: a single product with ingestion, retention policies, downsampling tasks, dashboards, and client libraries for IoT and metrics use cases. Teams pick it when they want batteries-included time-series without assembling a stack.

## Use cases

- IoT device and sensor telemetry ingestion.
- Application/infrastructure metrics and DevOps dashboards.
- Real-time operational monitoring with alerts (InfluxDB 2.x tasks / 3.x alerting).
- Event and state-change tracking (device online/offline, job status).
- High-cardinality metrics and log/event-like analytics on InfluxDB 3.
- Rolling up raw metrics into hourly/daily summaries for long-term reporting.

## How it works

- **1.x/2.x storage** — Time-Structured Merge Tree (TSM): write-ahead log, in-memory cache, immutable sorted TSM files per shard; shards are grouped by time and series cardinality.
- **Query** — InfluxQL (SQL-like, 1.x/2.x and compatibility layer in 3.x); Flux (functional pipeline language, 2.x); SQL (InfluxDB 3, via DataFusion); writes via HTTP line protocol.
- **Indexing** — series key (measurement + tag set) is indexed; field values are not; high-cardinality tags are the main cost driver in 1.x/2.x.
- **3.x architecture** — ingest/query/compaction separated, Parquet files in object storage, catalog for file metadata; Core is a single-node recent-data engine, Enterprise adds clustering/HA and long-term storage features.
- **Retention and downsampling** — retention policies (1.x), buckets with retention + tasks (2.x), database retention (3.x); continuous queries/tasks pre-aggregate data.
- **Consistency** — single-node durable writes (WAL); no multi-node ACID transactions; query consistency is eventual across replicas/servers.

## Strengths

- Complete, mature TSDB toolkit: line protocol, client libraries, tasks, dashboards, alerting.
- Strong ecosystem and documentation; large talent pool relative to other TSDBs.
- InfluxDB 3 adds a columnar engine, SQL, and much better high-cardinality handling.
- Flexible tag/field model is easy to adopt without a schema migration.

## Weaknesses

- Query/storage semantics changed across 1.x → 2.x → 3.x; upgrades and Flux/SQL migration are real work.
- InfluxDB 3 Core is optimized for recent data; long-term clustering/HA is an Enterprise or Cloud feature.
- High-cardinality tags cause memory and index blowups in 1.x/2.x.
- No joins/transactions with relational data; not a system of record.

## Key facts

| Attribute | Detail |
|---|---|
| License / hosting | InfluxDB 3 Core open source (MIT/Apache 2.0); 1.x/2.x open source (MIT); Enterprise and Cloud commercial (InfluxData) |
| Query language / API | InfluxQL, Flux (2.x), SQL (3.x); HTTP line protocol writes; client libraries |
| Consistency / transactions | Durable writes (WAL/TSM); no multi-record transactions; not a transactional system of record |
| Scaling model | Vertical on single node; InfluxDB 3 Enterprise / Cloud for cluster, HA, long-term storage |
| Typical records | Timestamped metrics, sensor readings, events, counters |
| Maturity | Mature and widely adopted; 3.x is the current generation |

## When to choose it — and what to pair with it

- **Choose** when you want a single mature TSDB for IoT/metrics with built-in retention, downsampling, and client libraries.
- **Choose InfluxDB 3** for SQL, object-storage backing, and high-cardinality data; **avoid** if you need a purely relational, transactional store.
- **Not the best fit** when your needs are pure Prometheus scraping/alerting (use Prometheus) or relational time-series joins (use TimescaleDB).
- **Pair with** a relational database for device catalogs, customer metadata, and business entities; pair with Kafka for durable ingest buffering.
- **Pair with** Grafana for visualization and long-term object storage for cheap archival.

## Related notes

- [Time-Series Databases](README.md)
- [Time-Series index](databases.md)
- [Prometheus](prometheus.md), [TimescaleDB](timescaledb.md)
- [Relational Databases](../relational/README.md) — metadata/system of record pairing
