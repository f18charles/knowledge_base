---
title: Amazon Timestream Database
type: database
status: draft
confidence: medium
sources:
  - https://docs.aws.amazon.com/timestream/latest/developerguide/what-is.html
  - https://docs.aws.amazon.com/timestream/latest/developerguide/AmazonTimestreamForLiveAnalytics-availability-change.html
  - https://docs.aws.amazon.com/timestream/latest/developerguide/timestream-for-influxdb.html
tags: [databases, time-series, timestream]
created: 2026-12-23
updated: 2026-12-23
---

# Amazon Timestream

AWS's managed time-series database service. It has two offerings: **Timestream for LiveAnalytics**, the original serverless TSDB (now closed to new customers), and **Timestream for InfluxDB**, a managed InfluxDB service introduced as the forward path for AWS-native time-series workloads.

## Types of records it stores

- **Time-series points** — timestamped records with dimensions (string tags) and measures (numeric values, multi-measure records), written as single or batched records or via batch load from S3.
- **Hot role** — the memory store holds recent data for fast, low-latency queries; its retention window is configurable (hours to days, or longer).
- **Warm/cold role** — older data is automatically tiered to the magnetic store, where it is stored in a time-partitioned, compressed form for historical queries; adaptive query processing and scheduled queries summarize it. No manual downsampling is required, but data past the magnetic retention is removed.
- **InfluxDB variant** — stores InfluxDB-style measurements/tags/fields and is queried through the InfluxDB APIs.

## Main reason to choose it

Fully managed, serverless AWS-native time-series: teams pick it when they want time-series storage integrated with AWS IAM, VPC, IoT Core, Kinesis, and CloudWatch without operating any servers. For new work, note that only **Timestream for InfluxDB** is open to new customers.

## Use cases

- AWS IoT telemetry and device metrics.
- Application and infrastructure metrics from CloudWatch/Kinesis pipelines.
- Serverless event and sensor data with unpredictable ingest volume.
- Scheduled aggregation queries and anomaly detection over historical data.
- AWS-native dashboards and alerting integrated with other AWS services.
- Managed InfluxDB workloads inside AWS (Timestream for InfluxDB).
- Existing LiveAnalytics workloads (migration planning only, for new designs prefer the InfluxDB variant).

## How it works

- **LiveAnalytics storage** — serverless, time-partitioned store with a memory store (recent data) and a magnetic store (long-term, compressed and partitioned by time); data is routed automatically by age policy.
- **Query** — Timestream SQL (SQL with time-series functions: `time_series`, `interpolate`, `locf`, `bin`, window functions); query via AWS SDK/CLI, JDBC driver, and console; batch load and scheduled queries supported.
- **InfluxDB variant** — managed InfluxDB 3 (line protocol, InfluxQL, SQL/Flux APIs) with storage/compute managed by AWS.
- **Indexing** — dimensions and time are the access paths; no arbitrary secondary indexes; query filters usually combine dimensions and time ranges.
- **Consistency** — writes are eventually visible within seconds (LiveAnalytics); no multi-record transactions; serverless auto-scaling handles throughput.
- **Scaling / retention** — fully serverless in LiveAnalytics; retention is set per table for memory and magnetic stores. InfluxDB variant scales via provisioned/managed InfluxDB instances.
- **Status** — LiveAnalytics closed to new customers on 20 June 2025; existing customers can continue, no end-of-life date announced. Timestream for InfluxDB is the recommended option for new workloads.

## Strengths

- Zero server management; automatically tiers recent and historical data.
- Native AWS integration (IAM, VPC, Kinesis, IoT Core, Glue, QuickSight).
- Time-series SQL functions built in (interpolation, smoothing, windowing).
- Predictable pay-per-use model for spiky workloads (LiveAnalytics).

## Weaknesses

- Vendor lock-in and AWS-only availability.
- LiveAnalytics is closed to new customers and has declining momentum; the InfluxDB variant diverges from the original SQL API.
- No transactions/joins; limited query flexibility compared with SQL databases.
- Cost can grow with high-cardinality queries and long retention; per-query cost model on LiveAnalytics requires care.

## Key facts

| Attribute | Detail |
|---|---|
| License / hosting | Commercial, AWS-managed only; no self-hosted option |
| Query language / API | Timestream SQL (LiveAnalytics); InfluxDB APIs — InfluxQL, SQL, line protocol (Timestream for InfluxDB) |
| Consistency / transactions | Eventually consistent writes; no multi-record transactions |
| Scaling model | Serverless auto-scaling (LiveAnalytics); managed InfluxDB instances (InfluxDB variant) |
| Typical records | Timestamped metrics/telemetry with dimensions and measures |
| Maturity | LiveAnalytics closed to new customers 20 June 2025 (existing workloads continue); Timestream for InfluxDB is the active path |

## When to choose it — and what to pair with it

- **Choose Timestream for InfluxDB** when you want a managed time-series store inside AWS with InfluxDB compatibility.
- **Do not choose Timestream for LiveAnalytics** for new projects — it is closed to new customers; migrate existing designs toward Timestream for InfluxDB or alternatives.
- **Choose** when AWS integration and zero operations outweigh portability.
- **Avoid** for multi-cloud, on-premises, transactional, or relational workloads.
- **Pair with** AWS IoT Core/Kinesis for ingest, CloudWatch/Managed Grafana for dashboards, and a relational store (RDS/Aurora) for metadata.
- **Pair with** S3/Athena for long-term archival analytics if needed.

## Related notes

- [Time-Series Databases](README.md)
- [Time-Series index](databases.md)
- [InfluxDB](influxdb.md), [Prometheus](prometheus.md)
- [Relational Databases](../relational/README.md) — metadata pairing
