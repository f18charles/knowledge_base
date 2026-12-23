---
title: VictoriaMetrics Database
type: database
status: draft
confidence: medium
sources:
  - https://docs.victoriametrics.com/
  - https://github.com/VictoriaMetrics/VictoriaMetrics
  - https://docs.victoriametrics.com/metricsql/
tags: [databases, time-series, victoriametrics]
created: 2026-12-23
updated: 2026-12-23
---

# VictoriaMetrics

An open-source, high-performance time-series database and monitoring toolkit that is fully Prometheus-compatible. It is widely used as long-term remote storage for Prometheus and as a resource-efficient, high-cardinality metrics backend, with PromQL plus its extended MetricsQL.

## Types of records it stores

- **Prometheus-compatible samples** — metric name + labels + timestamp + float64 value, ingested via scraping, Prometheus remote write, InfluxDB line protocol, Graphite, OpenTSDB, or CSV/JSON import.
- **Events/alerts** — vmalert evaluates recording/alerting rules over the TSDB; alert state lives in vmalert/Alertmanager, not in storage.
- **Hot role** — recent raw samples and the inverted index in vmstorage; designed for high-cardinality labels and fast recent-series queries.
- **Warm/cold role** — monthly partitions are merged and kept according to `-retentionPeriod` (per-tenant in cluster/enterprise); downsampling (e.g., `-downsampling.period`) and retention reduce older data to historical statistics.
- **Multi-signal extension** — VictoriaLogs and VictoriaTraces are companion products in the same ecosystem for logs and traces; the core TSDB itself stores metrics.

## Main reason to choose it

A drop-in, resource-efficient Prometheus-compatible long-term TSDB: teams pick VictoriaMetrics when Prometheus's local storage and single-node limits are reached and they want PromQL compatibility with lower memory/disk cost and higher cardinality headroom.

## Use cases

- Long-term Prometheus remote-write storage and global querying across clusters.
- High-cardinality metrics (Kubernetes pods, tenants, per-customer labels).
- Replacing or consolidating multiple Prometheus servers with one cluster.
- Metrics backend for vmalert-driven alerting and recording rules.
- Ingesting InfluxDB line protocol / Graphite / OpenTSDB data from legacy systems.
- Multi-tenant metrics platforms (cluster with per-tenant isolation).
- Edge/lightweight single-node monitoring with a small footprint.

## How it works

- **Storage engine** — merge-tree-like columnar storage: per-day partitions of time series, values stored in compressed blocks indexed by an inverted index; high compression ratios and fast label-filter lookups.
- **Query** — PromQL and MetricsQL (PromQL superset with extensions such as `range_*`, `default_rollup`, `median`); HTTP API, Grafana, vmui; MetricsQL is not SQL.
- **Deployment modes** — single-node binary (`victoria-metrics`) for vertical scaling; cluster mode splits into `vminsert` (ingest), `vmstorage` (storage), `vmselect` (query) — all Apache 2.0 open source.
- **Components** — `vmagent` (scraping/remote write), `vmalert` (rules/alerting), `vmauth` (routing/auth), `vmctl` (migration), `vmbackup`/`vmrestore` for backups to object storage.
- **Consistency / replication** — no transactions; cluster replication via `-replicationFactor`; deduplication by scrape interval and optional replica labels; eventual consistency across replicas.
- **Retention / scaling** — partition-based retention (`-retentionPeriod`, months/days), per-tenant retention in cluster/enterprise; scale storage and query nodes horizontally in cluster mode.
- **Licensing tiers** — Apache 2.0 open source (single-node + cluster); VictoriaMetrics Cloud and Enterprise (commercial) add managed hosting and enterprise features.

## Strengths

- Strong Prometheus compatibility (scraping, remote write, PromQL/MetricsQL) with easy migration via `vmctl`.
- Efficient memory/disk usage and high-cardinality performance.
- Both simple single-node and horizontally scalable cluster editions are open source.
- Rich companion tooling (vmagent, vmalert, vmauth, vmui).

## Weaknesses

- Not a general-purpose database: metrics only, no joins, no transactions, no SQL (outside MetricsQL).
- Cluster mode has several moving parts and requires operational expertise.
- Advanced multi-tenancy/HA features push toward Enterprise/Cloud.
- MetricsQL extensions are non-standard; PromQL portability is one-way.

## Key facts

| Attribute | Detail |
|---|---|
| License / hosting | Apache 2.0 (single-node and cluster open source); Enterprise and VictoriaMetrics Cloud commercial |
| Query language / API | PromQL + MetricsQL; Prometheus remote write/read; InfluxDB line, Graphite, OpenTSDB ingestion APIs |
| Consistency / transactions | No transactions; replication factor + dedup; eventual consistency across replicas |
| Scaling model | Single-node vertical; cluster mode with vminsert/vmstorage/vmselect horizontally scaled |
| Typical records | Prometheus-style metric samples with labels; counters/gauges/histograms |
| Maturity | Mature and widely adopted (since 2018) as Prometheus long-term storage |

## When to choose it — and what to pair with it

- **Choose** when you need scalable, low-cost long-term storage for Prometheus metrics with PromQL compatibility.
- **Choose** as a high-cardinality metrics backend or a Prometheus replacement at larger scale.
- **Avoid** for logs/events (use VictoriaLogs or a log store) or relational/transactional data.
- **Avoid** if you need a single system for SQL analytics over metrics and business data — consider ClickHouse or TimescaleDB.
- **Pair with** Prometheus/vmagent scraping, Grafana dashboards, Alertmanager, and object storage for backups.
- **Pair with** a relational database for service/ownership metadata.

## Related notes

- [Time-Series Databases](README.md)
- [Time-Series index](databases.md)
- [Prometheus](prometheus.md), [Graphite](graphite.md)
- [Relational Databases](../relational/README.md) — metadata pairing
