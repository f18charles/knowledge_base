# Time-Series Databases in Use

Databases designed around timestamped append-heavy data, plus relational/columnar systems whose time-series capabilities are widely used.

## Quick table

| Database | Type | Primary use | License / hosting | Status |
|---|---|---|---|---|
| InfluxDB | Native TSDB | IoT, monitoring, metrics; Flux/SQL (v3) | Open source (Apache/MIT parts) + Cloud | Very widely used |
| Prometheus | TSDB (pull-based metrics) | Kubernetes/app monitoring, alerting | Open source (Apache 2.0) | Standard for cloud-native metrics |
| TimescaleDB | PostgreSQL extension (hypertables) | SQL time-series + relational in Postgres | Open source (Apache 2.0) + Cloud | Popular with Postgres shops |
| QuestDB | Native columnar TSDB (SQL) | High-ingest financial/IoT telemetry | Open source (Apache 2.0) | Growing |
| VictoriaMetrics | Native TSDB (Prometheus-compatible) | High-cardinality metrics, long-term Prometheus storage | Open source (Apache 2.0) | Growing, widely used |
| ClickHouse | Columnar analytics (common TSDB use) | Logs/metrics/telemetry analytics at scale | Open source (Apache 2.0) + Cloud | Very popular |
| Amazon Timestream | Managed TSDB (AWS) | AWS-native IoT/metrics | Commercial (AWS) | Niche/declining momentum |
| TDengine | Native TSDB (IoT/industrial) | Industrial/IoT telemetry, high ingest | Open source (AGPL) + commercial | Niche/growing in industrial |
| Graphite | Legacy metrics TSDB | Traditional infra metrics (carbon/whisper) | Open source (Apache 2.0) | Legacy |
| OpenTSDB | Legacy TSDB on HBase | Hadoop-era metrics | Open source (Apache 2.0) | Legacy |
| GreptimeDB | Native TSDB (cloud-native) | Unified metrics/logs/events, SQL | Open source (Apache 2.0) | Emerging |

## Profiles

**InfluxDB** — the best-known dedicated TSDB. InfluxDB 1.x/2.x use its own storage and query languages (InfluxQL, Flux); InfluxDB 3 (formerly IOX) adds a columnar engine (Apache Arrow/DataFusion), SQL, and high-cardinality support. Sold open-source/core + managed InfluxDB Cloud; common for IoT and DevOps metrics.

**Prometheus** — the de facto cloud-native metrics system: pulls metrics over HTTP, local TSDB with PromQL, alerting rules, and service discovery. Not a general long-term store by itself; paired with remote-write systems (Thanos, Mimir, VictoriaMetrics) for retention and HA. Certified-style API (PromQL) is an industry standard.

**TimescaleDB** — a PostgreSQL extension that adds hypertables (automatic time partitioning), continuous aggregates, compression, and retention policies while keeping full SQL and Postgres ecosystem. Best choice when you need time-series plus relational data in one database.

**QuestDB** — a columnar time-series database with high ingestion throughput (line protocol, SQL), time-based partitioning, and limited updates (dedup). Popular for financial tick data and telemetry where SQL and ingest speed matter.

**VictoriaMetrics** — a fast, resource-efficient Prometheus-compatible TSDB (MetricsQL) used as a long-term remote storage and high-cardinality metrics backend. Single-node and cluster versions; strong ops adoption.

**ClickHouse** — not a dedicated TSDB, but widely used as one because of its merge-tree columnar storage, fast time-window aggregation, and SQL. Often replaces InfluxDB/Prometheus storage for large telemetry and observability workloads.

**Amazon Timestream** — AWS-managed serverless time-series database for IoT/metrics with tiered storage and SQL/Flux-like query. AWS has signaled reduced investment (Timestream for InfluxDB is the newer option); less momentum than native alternatives.

**TDengine** — a purpose-built IoT/industrial TSDB with a "one table per device" model, super-tables, and high ingest rates; popular in industrial/energy projects, especially in China.

**Graphite** — the older-generation metrics stack (Carbon ingestion, Whisper storage, Graphite Web). Still found in legacy infrastructure monitoring; largely replaced by Prometheus/VictoriaMetrics/Grafana stacks.

**OpenTSDB** — a TSDB built on HBase for Hadoop-era large-scale metrics. Mostly legacy today.

**GreptimeDB** — a newer cloud-native TSDB unifying metrics, logs, and events with SQL, object-storage-backed engine. Emerging.

## How to choose (short)

- Cloud-native metrics/monitoring: **Prometheus** (+ **VictoriaMetrics**/Thanos/Mimir for long term).
- General-purpose TSDB with broad adoption: **InfluxDB** (or **ClickHouse** for analytics-heavy telemetry).
- Time-series + SQL/relational in one: **TimescaleDB**.
- High-ingest SQL TSDB: **QuestDB**.
- AWS-managed: **Timestream** (or Timestream for InfluxDB).
