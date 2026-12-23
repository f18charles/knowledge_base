# Time-Series Databases in Use

Index of time-series databases: native TSDBs plus relational/columnar systems whose time-series capabilities are widely used. Detailed per-database notes (record shape, engine, API, strengths/weaknesses, when to choose and what to pair) live in the linked `<db>.md` files.

## Index

| Database | Type | Records stored | Main reason to choose it | License / hosting | Status |
|---|---|---|---|---|---|
| [InfluxDB](influxdb.md) | Native TSDB (TSM in 1.x/2.x; columnar in 3.x) | Timestamped metrics/events with tags + fields | Turnkey TSDB for IoT/metrics with tasks, retention, client libraries | 3.x Core MIT/Apache 2.0; 1.x/2.x MIT; Enterprise/Cloud commercial | Mature; current generation 3.x |
| [Prometheus](prometheus.md) | Pull-based metrics TSDB | Numeric samples with labels scraped from `/metrics` | Pull-based Kubernetes metrics + PromQL alerting | Apache 2.0; self-hosted (managed via vendors) | Standard for cloud-native metrics |
| [TimescaleDB](timescaledb.md) | PostgreSQL extension (hypertables) | Timestamped rows joined with relational tables | SQL time-series on Postgres (ACID, joins, one database) | Apache 2.0 core + Timescale License community features; TigerData cloud | Mature; popular with Postgres shops |
| [QuestDB](questdb.md) | Native columnar TSDB (SQL) | Tick/IoT timestamped rows | High-ingest SQL time-series (`SAMPLE BY`, `ASOF JOIN`, line protocol) | Apache 2.0; Enterprise/Cloud commercial | Growing (fintech/IoT) |
| [VictoriaMetrics](victoriametrics.md) | Prometheus-compatible TSDB | Prometheus-style metric samples | Scalable, low-footprint Prometheus-compatible long-term storage | Apache 2.0; Enterprise/Cloud commercial | Mature; widely used |
| [ClickHouse](../column-oriented/clickhouse.md) | Columnar analytics (not a dedicated TSDB) | Events/logs/metrics rows | Large-scale historical analytics over telemetry | Apache 2.0 + Cloud | Very popular |
| [Amazon Timestream](timestream.md) | Managed TSDB (AWS) | IoT/metrics points with dimensions + measures | Serverless AWS-native TSDB; use Timestream for InfluxDB for new work | Commercial, AWS only | LiveAnalytics closed to new customers 20 Jun 2025; InfluxDB variant active |
| [TDengine](tdengine.md) | Native TSDB (device-per-table) | Device telemetry rows with supertable tags | High-ingest industrial/IoT telemetry with device-centric model | AGPL-3.0 community; Enterprise/Cloud commercial | Niche/growing in industrial (esp. China) |
| [Graphite](graphite.md) | Legacy metrics stack (Carbon/Whisper) | Path-named metric points with fixed archives | Maintaining legacy path-based metrics / Render API | Apache 2.0; self-hosted | Legacy |
| [OpenTSDB](opentsdb.md) | Legacy TSDB on HBase | Metric + tags + timestamp + value | Maintaining Hadoop-era HBase metrics | LGPL-2.1+ / GPL-3.0+; self-hosted on HBase | Legacy |
| [GreptimeDB](greptimedb.md) | Cloud-native observability DB | Metrics, logs, events (+ experimental traces) | Unified metrics + logs with SQL + PromQL on object storage | Apache 2.0; Enterprise/Cloud commercial | Emerging (1.0 early 2026) |

## How to choose (short)

- Cloud-native metrics/monitoring: **Prometheus** (+ **VictoriaMetrics**/Thanos/Mimir for long term).
- General-purpose TSDB with broad adoption: **InfluxDB**; analytics-heavy telemetry: **ClickHouse**.
- Time-series + SQL/relational in one database: **TimescaleDB**.
- High-ingest SQL TSDB (tick/IoT): **QuestDB**; industrial device fleets: **TDengine**.
- AWS-managed: **Timestream for InfluxDB** (Timestream for LiveAnalytics is closed to new customers).
- Unified metrics + logs on object storage: **GreptimeDB**.
- Do not start new projects on **Graphite** or **OpenTSDB**; migrate to Prometheus/VictoriaMetrics/ClickHouse.
