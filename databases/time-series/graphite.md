---
title: Graphite Database
type: database
status: draft
confidence: medium
sources:
  - https://graphite.readthedocs.io/en/latest/
  - https://github.com/graphite-project
  - https://graphite.readthedocs.io/en/latest/feeding-carbon.html
tags: [databases, time-series, graphite]
created: 2026-12-23
updated: 2026-12-23
---

# Graphite

The legacy open-source metrics stack: Carbon for ingestion, Whisper (or Ceres) for storage, and Graphite-Web for querying and rendering. It popularized the `dotted.metric.path` naming model and is still found in older infrastructure monitoring deployments, though largely replaced by Prometheus/VictoriaMetrics/Grafana stacks.

## Types of records it stores

- **Metric points** — `(metric path, timestamp, value)` under a hierarchical dotted name (`servers.web01.cpu.user`), typically numeric gauges/counters derived from StatsD-style feeds.
- **Fixed-schema storage** — each metric has a fixed archive resolution/retention defined by `storage-schemas.conf`; Whisper files are pre-allocated to the maximum retention.
- **Hot role** — Carbon caches recent points in memory before flushing to Whisper; Graphite-Web serves recent ranges from the highest-resolution archive.
- **Warm/cold role** — Whisper downsamples automatically as points age: older ranges are consolidated (average/sum/min/max/last per `storage-aggregation.conf`) into lower-resolution archives; data past the oldest archive is lost.
- **Tags/events** — Graphite 1.1+ supports tagged series (`seriesByTag`) and a simple events API; the classic model is path-based, not label-based.

## Main reason to choose it

Legacy path-based metrics with the Render API: teams keep Graphite because existing dashboards, metric names, and tooling depend on its hierarchy and function-rich render endpoint. It is not a choice for new platforms.

## Use cases

- Maintaining existing legacy infrastructure monitoring dashboards.
- Simple StatsD-style application counters and gauges.
- Capacity and utilization trending from collectd/StatsD/nagios feeds.
- Migrating old Whisper data to Prometheus/VictoriaMetrics/Grafana.
- Small self-hosted environments that already run Graphite.
- Render-API-driven reporting where a Graphite-compatible datasource is required.

## How it works

- **Components** — Carbon (Twisted daemons: `carbon-cache` writes Whisper files, `carbon-relay` shards by consistent hashing, `carbon-aggregator` combines metrics), Whisper (RRD-like fixed-size file per metric), Ceres (alternative backend, little used), Graphite-Web (Django app with a render engine and a SQLite/Postgres metric index).
- **Query** — HTTP Render API (`/render?target=...`) with functions (`sumSeries`, `averageSeries`, `movingAverage`, `derivative`, `scale`, `aliasByNode`, etc.); `/metrics/find`, `/metrics/index.json`; no SQL and no PromQL.
- **Indexing** — metric path hierarchy; optional tag index; no label-based inverted index.
- **Ingestion** — Carbon plaintext and pickle protocols (default ports 2003/2004), StatsD (`statsd`/`graphite-statsd`), collectd; writes are fire-and-forget UDP/TCP with no acknowledgements or transactions.
- **Consistency / replication** — no transactions, no built-in replication; durability depends on Carbon flushing and disk; HA requires external duplication/relay setup.
- **Scaling** — shard Whisper files across carbon-cache instances via `carbon-relay` consistent hashing; per-file Whisper design limits huge series counts and long retention updates.

## Strengths

- Simple, well-understood path-based model and a rich library of render functions.
- Extremely easy to feed (Carbon/StatsD plaintext).
- Fixed-size Whisper files are predictable on disk.
- Large existing dashboard/config ecosystem (Graphite datasource in Grafana).

## Weaknesses

- Effectively legacy: slow development, limited scalability, no replication or modern label model.
- No alerting/recording rules in the stack by itself; no PromQL.
- Dotted path naming and fixed retention schemas are inflexible.
- Query rendering and data ingest are less efficient than modern TSDBs; high cardinality causes file explosion.

## Key facts

| Attribute | Detail |
|---|---|
| License / hosting | Apache 2.0; self-hosted only |
| Query language / API | HTTP Render API with Graphite functions; no SQL/PromQL; tag support in 1.1+ |
| Consistency / transactions | No transactions or replication; best-effort writes |
| Scaling model | Vertical + sharding via carbon-relay consistent hashing; no native cluster |
| Typical records | Path-named numeric metric points with fixed downsampling archives |
| Maturity | Legacy; mature but minimally maintained; not for new projects |

## When to choose it — and what to pair with it

- **Choose** only to maintain existing Graphite deployments or Graphite-compatible dashboards.
- **Do not choose** for new monitoring — use Prometheus/VictoriaMetrics for metrics, Grafana for visualization.
- **Migration path** — scrape/forward or backfill Whisper data into VictoriaMetrics or Prometheus-compatible storage; `vmctl` can import Graphite data.
- **Pair with** Grafana, StatsD/collectd shippers, and carbon-relay for sharding while still in use.
- **Pair with** a relational database only if you need to store dashboard/ownership metadata outside Graphite.

## Related notes

- [Time-Series Databases](README.md)
- [Time-Series index](databases.md)
- [OpenTSDB](opentsdb.md), [VictoriaMetrics](victoriametrics.md)
- [Relational Databases](../relational/README.md) — legacy metric metadata pairing
