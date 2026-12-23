---
title: Prometheus Database
type: database
status: draft
confidence: medium
sources:
  - https://prometheus.io/docs/introduction/overview/
  - https://prometheus.io/docs/prometheus/latest/storage/
  - https://prometheus.io/docs/prometheus/latest/querying/basics/
tags: [databases, time-series, prometheus]
created: 2026-12-23
updated: 2026-12-23
---

# Prometheus

The de facto cloud-native monitoring system and metrics TSDB (CNCF graduated). Prometheus is a pull-based monitoring system with its own local time-series database, PromQL query language, alerting rules, and service discovery — not just a storage engine.

## Types of records it stores

- **Samples** — `(metric name + label set)` series with `(timestamp, float64 value)` pairs; labels are key/value strings, values are numeric (no strings/events).
- **Exposition shape** — scraped from HTTP `/metrics` endpoints in text or protobuf format; exporters provide metrics for databases, hardware, and apps.
- **Metadata** — series labels, metric help/type metadata, targets and scrape health, alert state (the latter stored separately by Alertmanager).
- **Hot role** — the local TSDB holds recent data (default retention 15 days) on local disk for fast queries and rule evaluation.
- **Warm/cold role** — not a long-term store by itself; blocks are compacted locally, and older data is shipped via remote write to Thanos, Grafana Mimir, Cortex, or VictoriaMetrics for durable warm/cold history.
- **Rule state** — recording rules pre-compute expensive queries and store results back as new series.

## Main reason to choose it

Pull-based Kubernetes/service-discovery metrics with PromQL and alerting as one tightly integrated system. PromQL and the `/metrics` exposition format are industry standards; teams pick Prometheus for monitoring and alerting, not for general long-term storage.

## Use cases

- Kubernetes and cloud-native infrastructure monitoring.
- Application metrics (RED/USE dashboards) and SLO alerting.
- Pull-based blackbox/probe monitoring (endpoints, DNS, TLS expiry).
- Autoscaling signals (e.g., via Prometheus Adapter / KEDA).
- Configuration drift and capacity trending over the retention window.
- Recording-rule pipelines feeding dashboards and alerting.

## How it works

- **Storage engine** — local TSDB: WAL for crash recovery, in-memory head block, immutable 2-hour blocks written to disk, background compaction merging blocks into larger ones; default retention 15 days (`--storage.tsdb.retention.time`).
- **Query** — PromQL (instant queries, range queries, recording/alerting rules); HTTP API (`/api/v1/query`, `/query_range`, `/series`, `/targets`); PromQL is not SQL.
- **Indexing** — label-based inverted index; high-cardinality labels (user IDs, request IDs) blow up memory and series count.
- **Collection** — pull model with service discovery (Kubernetes, Consul, file_sd, EC2, DNS); push via Pushgateway for batch jobs only.
- **Replication/HA** — no clustering of the TSDB itself; HA is two identical servers scraping the same targets, with deduplication downstream (Thanos/Mimir).
- **Long-term scaling** — remote write to horizontally scalable backends; remote read for historical queries; federation for hierarchical aggregation.
- **Alerting** — alerting rules evaluated in Prometheus, notifications de-duplicated/routed by Alertmanager.

## Strengths

- Pull model + service discovery is a natural fit for dynamic Kubernetes environments.
- PromQL is expressive and widely understood; a huge exporter ecosystem exists.
- Simple single-binary deployment; very reliable for its intended job.
- Alerting, recording rules, and metrics live in one system.

## Weaknesses

- Local storage is not durable long-term retention (default ~15 days) and not HA by itself.
- No horizontal scaling or multi-tenancy in the server itself — needs Thanos/Mimir or VictoriaMetrics.
- Loses visibility of short-lived job metrics unless push gateways are used.
- Cardinality explosions and scaling rule evaluation are common operational pain points.

## Key facts

| Attribute | Detail |
|---|---|
| License / hosting | Apache 2.0; self-hosted single binary/containers; CNCF project; managed via vendors (Grafana Cloud, Amazon Managed Prometheus) |
| Query language / API | PromQL; HTTP API; `/metrics` exposition format; remote write/read |
| Consistency / transactions | Single-node local TSDB; no transactions; HA via duplicate scrapers and downstream dedup |
| Scaling model | Vertical per server; scale out with sharding/federation + remote-write backends (Thanos, Mimir, VictoriaMetrics) |
| Typical records | Numeric counter/gauge/histogram/summary samples with labels |
| Maturity | Very mature; industry standard for cloud-native metrics (CNCF graduated 2018) |

## When to choose it — and what to pair with it

- **Choose** for Kubernetes/app monitoring and alerting where PromQL and service discovery matter.
- **Don't choose** it alone when you need years of retention, multi-tenant global querying, or high availability — add Thanos, Mimir, or VictoriaMetrics.
- **Don't choose** it as an event/log store or for high-cardinality business analytics; use a columnar store (ClickHouse) or a TSDB with stronger cardinality handling.
- **Pair with** Alertmanager, Grafana, exporters, and a long-term remote-write backend.
- **Pair with** a relational database for service catalogs, ownership metadata, and CMDB data.

## Related notes

- [Time-Series Databases](README.md)
- [Time-Series index](databases.md)
- [VictoriaMetrics](victoriametrics.md), [ClickHouse for long-term analytics](../column-oriented/clickhouse.md)
- [Relational Databases](../relational/README.md) — metadata pairing
