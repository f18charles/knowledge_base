---
title: GreptimeDB Database
type: database
status: draft
confidence: medium
sources:
  - https://docs.greptime.com/
  - https://github.com/GreptimeTeam/greptimedb
  - https://docs.greptime.com/user-guide/query-data/promql/
tags: [databases, time-series, greptimedb]
created: 2026-12-23
updated: 2026-12-23
---

# GreptimeDB

A cloud-native observability database from Greptime that unifies metrics, logs, and (experimental) traces in one engine. It pairs SQL with PromQL compatibility, stores data in object storage, and reached its 1.0 release in early 2026 with a goal of being a single OpenTelemetry backend.

## Types of records it stores

- **Metric points** — timestamp plus tag/label columns and numeric field columns, written via OpenTelemetry, Prometheus remote write, InfluxDB line protocol, or SQL `INSERT`.
- **Logs and events** — timestamped, semi-structured rows with a string message body and attribute columns; queried with SQL; full-text indexing is available for log search.
- **Traces** — experimental OpenTelemetry trace storage in recent/1.x versions (not the primary workload).
- **Hot role** — active-time-partitioned regions in local disk/object storage with WAL durability and an in-memory memtable; recent data is served for dashboards and alerting.
- **Warm/cold role** — older time partitions in object storage are compacted to larger columnar files; TTL policies expire old data, and continuous aggregation/downsampling into materialized views produces lower-resolution historical rollups for warm/cold queries.
- **Unified observability** — metrics, logs, and events can be joined by SQL and time, unlike separate Prometheus + Loki stacks.

## Main reason to choose it

Unified metrics, logs, and events with SQL + PromQL on cloud-native object storage: teams pick GreptimeDB when they want one observability store instead of separate Prometheus/Loki/Elasticsearch backends, with SQL joins across signal types and cheap object-storage retention.

## Use cases

- OpenTelemetry-native observability backend (metrics and logs).
- Replacing or complementing Prometheus with long-term metrics storage.
- Unified dashboards over metrics + logs correlated by time/tags.
- IoT and edge telemetry (single-node/edge deployment).
- Multi-tenant observability platforms (distributed deployment).
- Cost-sensitive long-retention telemetry on S3-compatible object storage.
- Application metrics with SQL analytics and PromQL compatibility.

## How it works

- **Storage engine** — custom columnar time-series engine (Mito) with time-partitioned regions, LSM-style memtable + SST/compaction files on object storage (S3/OSS/MinIO) or local disk; WAL (local or Kafka) provides durability in distributed mode; full-text index for logs and inverted index for labels.
- **Query** — SQL (DataFusion-based, with `range`/`date_bin`/time-series functions) and PromQL; HTTP API, PostgreSQL wire protocol, gRPC; Grafana and OpenTelemetry integrations.
- **Ingestion** — OpenTelemetry OTLP (metrics/logs/traces), Prometheus remote write, InfluxDB line protocol, Loki push API, Kafka, SQL.
- **Deployment** — standalone single binary for dev/edge; distributed mode with frontend, datanode, metasrv, and object storage (plus WAL/Kafka) for scale-out.
- **Sharding / scaling** — data divided into regions distributed across datanodes; metasrv coordinates placement and routing; compute (frontend) and storage (datanode) scale separately.
- **Consistency** — WAL-backed durability; region-level consistency; no multi-row transactions across tables; Prometheus remote-write/metrics ingestion is append-only.
- **Streaming** — Flow engine computes continuous aggregations/transforms from streams into tables for downsampling.
- **Editions** — Apache 2.0 open source; GreptimeDB Enterprise (25.x) and GreptimeCloud commercial, adding bulk ingestion, compatibility layers, and managed service.

## Strengths

- One engine for metrics, logs, and events with both SQL and PromQL.
- Object-storage-first architecture gives low-cost long-term retention and elastic scaling.
- OpenTelemetry-first ingestion fits modern observability pipelines.
- Active development and clear separation of compute/storage in distributed mode.

## Weaknesses

- Young project (1.0 in early 2026): smaller ecosystem, fewer production references than Prometheus or ClickHouse.
- Trace support is experimental; log search is less mature than dedicated log stores (Loki/Elasticsearch).
- Distributed deployment (metasrv, datanodes, WAL/Kafka, object storage) is operationally involved.
- Not a general-purpose OLTP/relational database; transactional guarantees are limited.

## Key facts

| Attribute | Detail |
|---|---|
| License / hosting | Apache 2.0 open source; GreptimeDB Enterprise and GreptimeCloud commercial |
| Query language / API | SQL + PromQL; HTTP, PostgreSQL wire, gRPC; OTLP, Prometheus remote write, InfluxDB line protocol, Loki push |
| Consistency / transactions | WAL-backed durable writes; region-level; no multi-table ACID transactions |
| Scaling model | Standalone single node; distributed frontend/datanode/metasrv with object storage |
| Typical records | Metrics, logs/events, experimental traces; timestamped tag+field rows |
| Maturity | Emerging; 1.0 released early 2026, active development |

## When to choose it — and what to pair with it

- **Choose** when you want a single observability store for metrics + logs with SQL and PromQL on object storage.
- **Choose** for OpenTelemetry-native pipelines and cost-effective long retention.
- **Avoid** for mission-critical transactional/relational data or when you need a very mature, widely supported platform.
- **Avoid** if your team cannot operate distributed storage/WAL components.
- **Pair with** Grafana, OpenTelemetry Collector, and a relational database for alert rules, service catalogs, and tenant metadata.
- **Pair with** Prometheus for local scraping/alerting while GreptimeDB handles long-term storage (or use it as the primary backend).

## Related notes

- [Time-Series Databases](README.md)
- [Time-Series index](databases.md)
- [VictoriaMetrics](victoriametrics.md), [Prometheus](prometheus.md)
- [Columnar / ClickHouse](../column-oriented/clickhouse.md) — analytics comparison
- [Relational Databases](../relational/README.md) — metadata pairing
