---
title: Amazon Redshift Database
type: database
status: draft
confidence: medium
sources:
  - https://docs.aws.amazon.com/redshift/
  - https://docs.aws.amazon.com/redshift/latest/dg/c_high_level_system_architecture.html
  - https://docs.aws.amazon.com/redshift/latest/mgmt/welcome.html
tags: [databases, column-oriented, redshift]
created: 2026-12-23
updated: 2026-12-23
---

# Amazon Redshift

Amazon Redshift is AWS's columnar, massively parallel processing (MPP) data warehouse. It offers provisioned clusters, Redshift Serverless, managed storage (RMS) separate from compute, and Spectrum queries over data lake files in S3.

## Types of records it stores

- **Historical/statistical/analytical records** — fact tables of transactions, events, clicks, orders, and telemetry history loaded from operational systems; dimension tables for BI.
- **Aggregates and marts** — modeled star schemas, summary tables, and materialized views used for reporting.
- **Warm/cold historical warehouse:** the analytical/historical layer. Hot/warm transactional records live in Aurora/RDS/PostgreSQL; Redshift holds the historical/statistical record loaded via COPY, CDC, or streaming, and is optimized for large scans/joins, not single-row updates.

## Main reason to choose it

One primary reason: **a fully managed AWS MPP columnar warehouse that scales to petabytes and integrates natively with S3, Glue, Aurora, and the AWS BI ecosystem.** Teams choose it when their data warehouse and operational systems already live on AWS and they want SQL-based BI/reporting at scale without running their own warehouse infrastructure. Pair with Aurora PostgreSQL for hot/warm transactional records and S3 as the lake; load historical records into Redshift for BI and aggregations.

## Use cases

- Enterprise data warehousing and BI reporting.
- Star-schema data marts for finance, sales, and operations.
- Aggregating historical transaction/event data from operational databases.
- Data lake analytics via Redshift Spectrum over S3.
- Streaming ingestion (Kinesis/MSK) with materialized views for near-real-time reporting.
- Federated queries joining warehouse tables with Aurora/RDS operational data.
- Log/event analysis and clickstream reporting at warehouse scale.

## How it works

- **Architecture:** leader node (SQL parsing/planning, result aggregation) + compute nodes split into slices; each slice runs a columnar query engine with local SSD cache; RA3 nodes separate compute from managed storage (RMS on S3) so compute and storage scale independently; Redshift Serverless provisions capacity automatically.
- **Storage/modeling:** columnar storage with compression encodings (AZ64, LZO, ZSTD, delta, run-length); tables have distribution styles (Key, Even, All, Auto) and sort keys (compound/interleaved, or automatic since RA3) with zone maps/block metadata for pruning.
- **Query language:** PostgreSQL-derived SQL (SELECT/JOIN/window functions/CTEs), stored procedures (PL/pgSQL), UDFs, SUPER type for semi-structured JSON, PartiQL for SUPER; JDBC/ODBC, Data API, Redshift Query Editor.
- **Indexing:** no user-managed B-tree indexes; sort keys, zone maps, and distribution keys are the performance model; materialized views with automatic refresh; Late Binding Views.
- **Loading/ingestion:** COPY from S3/DynamoDB/EMR, UNLOAD to S3, AWS Glue/Data Pipeline, Kinesis Data Streams/MSK streaming ingestion with materialized views, Redshift Data API; CDC from Aurora/RDS via zero-ETL integrations.
- **Consistency/transactions:** ACID transactions with Serializable isolation by default (Snapshot isolation can be configured); single-statement atomicity; MVCC; concurrency via WLM queues and Concurrency Scaling; no OLTP-style high-frequency single-row update pattern.
- **Query acceleration:** AQUA (hardware-accelerated cache, RA3), Short Query Acceleration, Result Caching, Redshift Spectrum (external tables on S3, shared via Lake Formation), federated query to RDS/Aurora/DynamoDB.
- **Scaling:** elastic resize/classic resize, RA3 independent scaling, Concurrency Scaling, Redshift Serverless base capacity (RPU); data sharing across clusters/namespaces.

## Strengths

- Proven petabyte-scale MPP warehouse performance for BI and SQL analytics.
- Deep AWS integration (S3, Glue, Lake Formation, Kinesis, Aurora zero-ETL, IAM, KMS).
- RA3 separates storage/compute; Serverless removes cluster sizing.
- Familiar PostgreSQL-style SQL and broad BI tool support.
- Spectrum extends SQL across S3 data lake without loading.

## Weaknesses

- Not OLTP: row-by-row updates/deletes and high-concurrency short transactions are a poor fit.
- Provisioned clusters require sizing, sort/distribution key design, WLM tuning, VACUUM/ANALYZE awareness; Serverless simplifies but costs need monitoring.
- Concurrency and workload isolation need Concurrency Scaling/WLM configuration.
- Vendor lock-in to AWS; while SQL is familiar, Redshift has PostgreSQL-specific extensions/limitations versus real Postgres.
- Cost can be high for spiky or small workloads.

## Key facts

| Aspect | Detail |
|---|---|
| License / hosting | Commercial, Amazon Web Services (provisioned clusters and Serverless) |
| Query language/API | PostgreSQL-derived SQL; JDBC/ODBC, Data API, Query Editor v2; SUPER/PartiQL |
| Consistency/transactions | ACID; Serializable (default) or Snapshot isolation; MVCC |
| Scaling model | MPP leader + compute nodes/slices; RA3 elastic scaling; Serverless; Concurrency Scaling |
| Typical records | Historical/statistical records: fact tables, events, aggregates, data marts (warm/cold) |
| Maturity | Widely used (GA 2012); standard AWS warehouse choice |

## When to choose it — and what to pair with it

- **Choose when** your organization is AWS-centric and needs a managed SQL data warehouse for BI/reporting over historical data, with S3 lake integration.
- **Avoid** for transactional/OLTP workloads, frequent single-row updates, or sub-second high-concurrency serving of fresh event streams (consider ClickHouse/Druid).
- **Pair** with Aurora PostgreSQL/RDS for hot/warm transactional records and S3 as the source of truth for the lake; load historical/statistical records into Redshift via CDC/zero-ETL, COPY, or streaming.
- **Compare** with BigQuery/Snowflake when multi-cloud, serverless simplicity, or data sharing are more important.

## Related notes

- [Column-oriented / wide-column README](./README.md)
- [Column-oriented databases index](./databases.md)
- [BigQuery](./bigquery.md) · [Snowflake](./snowflake.md)
- [Relational README](../relational/README.md) — hot/warm transactional counterpart
