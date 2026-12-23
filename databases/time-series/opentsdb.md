---
title: OpenTSDB Database
type: database
status: draft
confidence: medium
sources:
  - http://opentsdb.net/docs/build/html/
  - https://github.com/OpenTSDB/opentsdb
  - http://opentsdb.net/docs/build/html/api_http/query/index.html
tags: [databases, time-series, opentsdb]
created: 2026-12-23
updated: 2026-12-23
---

# OpenTSDB

A distributed time-series database built on top of Apache HBase, from the Hadoop era. Stateless TSD (Time Series Daemon) servers handle ingestion and queries while HBase stores the data. It is mostly legacy today, but its metric/tag data model influenced later systems.

## Types of records it stores

- **Data points** — a metric name, a timestamp (seconds or milliseconds, configured at table creation), a numeric value (integer or float), and a set of key/value tags; tags identify the source and dimensions.
- **Metadata** — metric/tag names and descriptions stored in a UID table, mapping names to compact UIDs; search and metadata plugins add more.
- **Hot role** — HBase region servers serving recent rows (HBase handles caching/memstore and compaction); there is no separate TSDB hot tier in OpenTSDB itself.
- **Warm/cold role** — HBase's column-family storage and its compaction/TTL settings manage aging; downsampling is query-time only (`1m-avg`, etc.), not stored rollups, so historical queries aggregate raw points unless an external rollup pipeline writes them. HBase TTL can expire old data.
- **No updates or deletes** — the same metric/tag/timestamp cell can be overwritten, but there is no row update/delete model or transaction log beyond HBase semantics.

## Main reason to choose it

HBase-backed metrics at Hadoop-era scale: teams historically chose OpenTSDB when they already operated an HBase cluster and wanted metrics stored on it. Today the only reason to choose it is maintaining an existing deployment.

## Use cases

- Maintaining legacy Hadoop-ecosystem monitoring.
- Long-retained infrastructure metrics already stored in HBase.
- Environments with existing HBase operational expertise.
- Exporting/metric migration source for Prometheus/VictoriaMetrics (`vmctl` supports OpenTSDB import).
- Tag-dimensioned metrics where HBase scale-out is the storage strategy.
- Legacy Grafana dashboards using the OpenTSDB datasource.

## How it works

- **Storage engine** — HBase wide-column tables; the row key is composed of metric UID, timestamp (reversed/salted as configured), and sorted tag key/value UIDs, so points for the same series cluster together; separate UID and metadata tables.
- **Architecture** — one or more stateless TSD HTTP servers in front of HBase; optional masters for metadata/RPC; no TSD-side replication or storage — HBase provides durability and replication.
- **Query** — HTTP `/api/query` (and `/api/query/last`, `/api/suggest`, `/api/aggregators`), JSON or CLI; supports aggregators (`sum`, `avg`, `min`, `max`, `count`, `dev`, `zimsum`, etc.), downsampling (`1m-avg`), rate conversion, and tag filters (wildcards/regex).
- **Ingestion** — HTTP `put`, telnet, and batch import; writes are unacknowledged beyond HBase.
- **Indexing** — UID lookup + HBase row-key range scans by metric/tag/time; no SQL, no arbitrary secondary indexes; high tag cardinality creates huge row-key space.
- **Scaling / consistency** — scales with HBase region servers; HBase provides strong consistency per row and replication (async); no multi-point transactions.
- **Salting** — optional salting tables/salting buckets spread hot metric regions across region servers.

## Strengths

- Scales storage horizontally via HBase at large data volumes.
- Flexible tag-based data model with query-time aggregation/downsampling.
- Simple HTTP/telnet ingestion and a straightforward query API.
- Existing integration in Grafana and monitoring tooling.

## Weaknesses

- Heavy dependency on HBase (and ZooKeeper) — high operational overhead.
- Legacy project with minimal maintenance and activity; not for new deployments.
- No stored rollups, no SQL, no alerting; query-time downsampling can be expensive.
- Tag cardinality and UID metadata management are painful; ingestion has no rich durability controls at the TSD layer.

## Key facts

| Attribute | Detail |
|---|---|
| License / hosting | LGPL-2.1+ / GPL-3.0+ dual-licensed; self-hosted on HBase only |
| Query language / API | HTTP query API (JSON), CLI; aggregators + query-time downsampling; no SQL/PromQL |
| Consistency / transactions | HBase row-level consistency; no cross-point transactions; async HBase replication |
| Scaling model | Horizontal via HBase region servers; stateless TSD servers |
| Typical records | Metric name + tags + timestamp + numeric value |
| Maturity | Legacy; minimal maintenance, not for new projects |

## When to choose it — and what to pair with it

- **Choose** only to maintain existing HBase-backed OpenTSDB deployments.
- **Do not choose** for new projects — use Prometheus/VictoriaMetrics (metrics) or ClickHouse (analytics).
- **Migration path** — export points via the query API or HBase scan and import into VictoriaMetrics/Prometheus-compatible storage; plan an HBase decommission.
- **Pair with** Grafana while still in use, and a relational database only for external metadata.
- **Avoid** where you cannot operate HBase/ZooKeeper reliably.

## Related notes

- [Time-Series Databases](README.md)
- [Time-Series index](databases.md)
- [Graphite](graphite.md), [VictoriaMetrics](victoriametrics.md)
- [Columnar / ClickHouse](../column-oriented/clickhouse.md) — modern analytics comparison
