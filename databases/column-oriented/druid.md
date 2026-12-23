---
title: Apache Druid Database
type: database
status: draft
confidence: medium
sources:
  - https://druid.apache.org/docs/latest/design/
  - https://druid.apache.org/docs/latest/querying/
  - https://druid.apache.org/docs/latest/ingestion/
tags: [databases, column-oriented, druid]
created: 2026-12-23
updated: 2026-12-23
---

# Apache Druid

Apache Druid is a real-time analytical database designed for event-driven ingestion and sub-second slice-and-dice queries. It combines columnar storage, inverted and bitmap indexes, and immutable time-partitioned segments, with streaming and batch ingestion built in.

## Types of records it stores

- **Historical/statistical/analytical event records** — clickstream, user-activity events, application logs, network flows, security events, and time-stamped observations.
- **Pre-aggregated rollups** — ingestion-time rollup compresses events into metric sums/counts/min/max per dimension combination, stored as historical statistics.
- **Warm/cold historical analytics:** Druid stores analytical event history, not live transactional rows. Hot/warm operational records stay in PostgreSQL/MySQL; Druid is fed from Kafka/Kinesis or batch sources and typically paired with a data lake/warehouse for raw historical retention.

## Main reason to choose it

One primary reason: **sub-second interactive OLAP on continuously streaming event data with time-based partitioning, automatic indexing, and a real-time ingestion pipeline built in.** Teams choose it when dashboards and exploratory "slice-and-dice" queries must run interactively on fresh streaming events at scale, with high concurrency and immediate visibility of new data. Pair with PostgreSQL for hot/warm transactional records and ClickHouse/warehouses for large batch/sQL-heavy analytics; Druid is the real-time event analytics tier.

## Use cases

- User-activity and clickstream analytics with immediate data freshness.
- Real-time operational dashboards and slice-and-dice exploration.
- Application/network/security event analytics (SIEM-style).
- Ad-tech event analytics and campaign reporting.
- IoT/event stream monitoring with time filters and dimension grouping.
- A/B testing and product analytics on streaming events.
- Metrics/time-series exploration with rollup.

## How it works

- **Data model:** datasources are time-partitioned into immutable **segments** (typically a time interval per segment, hour/day); each segment stores columns with dictionary encoding, compression, and indexes (inverted indexes for strings, bitmap indexes / Roaring bitmaps, min/max for numerics). Segments are loaded into memory-mapped segment files for scans.
- **Ingestion:** streaming (Kafka/Kinesis, real-time tasks) and batch (Hadoop, Spark, native batch with S3/GCS/HDFS/HTTP inputs); optional rollup at ingestion; exactly-once or at-least-once depending on ingestion spec and Kafka transactional settings; handoff from real-time tasks to Historical processes.
- **Processes/architecture:** Coordinator (load balancing), Overlord (task scheduling), Broker (query routing/merging), Historical (serves immutable segments from deep storage + local cache), MiddleManager/Indexer (ingestion), optional Router; **deep storage** (S3/GCS/HDFS) holds all segments; metadata store (PostgreSQL/MySQL/Derby) holds schema/segment metadata.
- **Query API:** Druid SQL (Calcite-based, with a broad SQL surface) and native JSON queries (timeseries, topN, groupBy, scan, search); HTTP API, JDBC/ODBC; many client libraries.
- **Indexing:** automatic for all dimensions (inverted + bitmap), no user-managed indexes; time and dimension filters use indexes to skip segments/rows; no general arbitrary secondary indexes beyond this.
- **Consistency/transactions:** append-only; segments are immutable, so updates/deletes are done by re-ingestion/replacing segments (mark/unmark, drop, compaction, kill tasks); no multi-row ACID transactions; query visibility of streaming data is configurable (include real-time segments or not).
- **Scaling/fault tolerance:** horizontal scale-out of Historical/Broker/Ingestion processes; segment replication factor and deep storage provide durability; if a node fails, segments are re-fetched from deep storage; query concurrency scales with Brokers/Historicals.
- **Operations:** many moving JVM processes, deep storage, metadata DB, ZooKeeper for coordination; managed options (Imply, cloud providers) exist.

## Strengths

- Sub-second interactive queries on streaming event data with low latency to freshness.
- Ingestion-time rollup + bitmap indexes give fast high-concurrency slice-and-dice.
- Separation of compute and deep storage gives elasticity and cost control.
- Handles high-cardinality dimensions better than many warehouses for filtered/grouped queries.
- Mature Apache 2.0 project with a broad SQL layer and managed offerings.

## Weaknesses

- Operationally complex: many process types, deep storage, metadata DB, ZooKeeper.
- No general updates/deletes or ACID transactions; late-arriving data requires re-ingestion/replace strategies.
- Joins are limited compared with a warehouse (lookups/broadcast joins; large joins are costly).
- Not a general-purpose SQL warehouse for complex multi-table modeling or heavy ETL.
- Smaller talent pool and ecosystem than ClickHouse/Snowflake/BigQuery.
- Storage cost can be higher than pure columnar warehouses due to pre-built indexes and rollups/config.

## Key facts

| Aspect | Detail |
|---|---|
| License / hosting | Apache 2.0 (Apache Software Foundation); self-hosted, managed (Imply, cloud partners) |
| Query language/API | Druid SQL (Calcite), native JSON queries; HTTP, JDBC/ODBC |
| Consistency/transactions | Append-only immutable segments; no ACID transactions; configurable real-time visibility |
| Scaling model | Horizontal scale-out of Broker/Historical/Ingestion; deep storage + segment replication |
| Typical records | Historical/statistical event records: clickstream, logs, telemetry, rolled-up metrics (warm/cold) |
| Maturity | Established (open sourced 2012, Apache top-level 2015) |

## When to choose it — and what to pair with it

- **Choose when** you need interactive, sub-second analytics on continuously streaming event data with high concurrency and fast data freshness.
- **Avoid** when you need a general SQL warehouse with complex joins/updates, ACID transactions, or minimal operational overhead (BigQuery/Snowflake/ClickHouse are simpler).
- **Pair** with PostgreSQL for hot/warm transactional records, Kafka/Kinesis as the event backbone, and a data lake/warehouse for raw historical retention and complex batch SQL.
- **Compare** with ClickHouse: ClickHouse is often simpler and faster for append-only log/telemetry SQL analytics; Druid shines with indexed slice-and-dice on streaming events and deep-storage elasticity.

## Related notes

- [Column-oriented / wide-column README](./README.md)
- [Column-oriented databases index](./databases.md)
- [ClickHouse](./clickhouse.md) · [BigQuery](./bigquery.md)
- [Relational README](../relational/README.md) — hot/warm transactional counterpart
