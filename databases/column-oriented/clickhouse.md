---
title: ClickHouse Database
type: database
status: draft
confidence: medium
sources:
  - https://clickhouse.com/docs
  - https://clickhouse.com/docs/engines/table-engines/mergetree-family/mergetree
  - https://clickhouse.com/docs/en/intro
tags: [databases, column-oriented, clickhouse]
created: 2026-12-23
updated: 2026-12-23
---

# ClickHouse

ClickHouse is the leading open-source real-time analytical database. It is a columnar, SQL-native engine built on the MergeTree storage family, designed to scan and aggregate billions of rows with low latency through vectorized execution and aggressive compression.

## Types of records it stores

- **Historical/statistical/analytical records** — events, logs, telemetry history, clickstream, metrics, traces, and append-only time-ordered observations.
- **Aggregates and rollups** — pre-aggregated states (AggregatingMergeTree, materialized views), stored as historical/statistical data rather than live transactional rows.
- **Warm/cold historical data:** ClickHouse is the analytical history layer. It is append-heavy and bad at frequent single-row updates/deletes. Hot/warm transactional rows and the source of truth live in PostgreSQL/MySQL; ClickHouse is fed from them via CDC (Debezium), Kafka, or batch exports.
- **Mental model:** "Postgres owns the current transactional record; ClickHouse owns the historical/statistical record of what happened."

## Main reason to choose it

One primary reason: **extremely fast real-time SQL analytics over billions of historical rows at low hardware cost, with an open-source (Apache 2.0) engine and a managed cloud option.** Teams choose it when dashboards and queries need sub-second to second response over large append-heavy historical datasets and a warehouse-style batch latency is too slow or too expensive. Typical pairing: PostgreSQL for hot/warm transactional records + ClickHouse for historical/statistical records, connected by CDC/Kafka.

## Use cases

- Observability: logs, metrics, traces, and APM analytics (many observability vendors build on ClickHouse).
- Product and clickstream analytics with sessionization and funnels.
- Real-time dashboards over event streams.
- IoT/telemetry history and device analytics.
- Security/SIEM log analytics and threat hunting.
- Ad-tech impression/click aggregation and billing statistics.
- Business intelligence on large historical fact tables.
- Storing rollups/materialized aggregates for high-cardinality metrics.

## How it works

- **Storage engine:** columnar, MergeTree family — data is written as immutable **parts** (sorted by primary key, split into granules of 8192 rows), merged in the background; variants: ReplacingMergeTree, SummingMergeTree, AggregatingMergeTree, CollapsingMergeTree, ReplicatedMergeTree; partitioning by expression (usually month/day).
- **Compression/indexing:** per-column compression (LZ4 default, ZSTD options); sparse primary index (one mark per granule) and skip indexes (min-max, set, bloom filter, ngram, token) instead of traditional B-tree row indexes; projections for alternate sort orders.
- **Query language/API:** SQL dialect (SELECT, JOIN, window functions, CTEs, arrays/maps/JSON, approximate uniq/quantiles), HTTP interface, native TCP protocol, `clickhouse-client`, JDBC/ODBC drivers, and many client libraries.
- **Materialized views:** insert-time triggers that write transformed/aggregated data into target tables; commonly used to maintain rollups; dictionaries for lookup enrichment.
- **Replication/consistency:** ReplicatedMergeTree replicates via ClickHouse Keeper (or ZooKeeper) — multi-master, asynchronous replication; reads from different replicas may briefly lag; `insert_quorum` and `select_sequential_consistency` offer stronger guarantees at a cost; inserts are atomic per part/block but there are no general multi-statement ACID transactions.
- **Scaling:** shared-nothing — shard across nodes with Distributed tables (or ClickHouse Cloud's separated storage/compute model); reads parallelize across shards; vertical scaling is very effective because of the columnar engine.
- **Ingestion/updates:** batch inserts are the happy path; Kafka/ClickPipes/native connectors; asynchronous inserts buffer small inserts; updates/deletes are heavyweight asynchronous **mutations** or lightweight deletes with background cleanup; TTL moves/drops old data.
- **Operations:** ClickHouse Cloud (managed, separated storage/compute), self-managed packages, ClickHouse Keeper, monitoring via system tables/Prometheus.

## Strengths

- Exceptional scan/aggregation performance over billions of rows with a single-node-friendly footprint.
- Columnar compression cuts storage cost dramatically.
- SQL with rich functions, arrays, JSON, approximations, and materialized views.
- Apache 2.0 open source with a large ecosystem, fast releases, and managed ClickHouse Cloud.
- Scales vertically very well; horizontally via sharding/replication.
- Excels at append-heavy historical data with TTL lifecycle policies.

## Weaknesses

- **Not OLTP and not a source-of-truth for mutable hot rows:** frequent single-row updates/deletes are expensive (mutations), and general multi-statement ACID transactions are absent.
- Joins are supported but large distributed joins are costly; star-schema/denormalized wide tables are preferred.
- Operational complexity when self-managing sharding, replication, and Keeper.
- Asynchronous replication means replicas can be stale; consistency tooling is limited compared with RDBMS.
- Small/chatty inserts hurt performance unless buffered (async inserts or batching).
- Cost/performance tuning (sort key, partition key, materialized views) requires expertise.

## Key facts

| Aspect | Detail |
|---|---|
| License / hosting | Apache 2.0 open source + ClickHouse Cloud (commercial managed) |
| Query language/API | SQL dialect; HTTP/native protocols; `clickhouse-client`; JDBC/ODBC |
| Consistency/transactions | Async multi-master replication; atomic inserts per block; no general ACID transactions |
| Scaling model | Shared-nothing sharding + replication; vertical scaling; Cloud separated storage/compute |
| Typical records | Historical/statistical/analytical records: events, logs, telemetry history, aggregates (warm/cold) |
| Maturity | Very popular, fast-growing; open sourced 2016 (Yandex), ClickHouse Inc. since 2021 |

## When to choose it — and what to pair with it

- **Choose when** you need fast, interactive analytics over large append-heavy historical event/log/telemetry data, with SQL and manageable cost.
- **Avoid** as the primary OLTP store, for heavy single-row updates, or for workloads needing multi-statement ACID transactions across tables.
- **Pair** with PostgreSQL (or MySQL/Aurora) for hot/warm transactional records — the source of truth — and ClickHouse for historical/statistical records; replicate with Debezium/Kafka or scheduled batch loads.
- **Consider managed** ClickHouse Cloud if you want separated storage/compute and fewer operations duties.

## Related notes

- [Column-oriented / wide-column README](./README.md)
- [Column-oriented databases index](./databases.md)
- [Druid](./druid.md) · [DuckDB](./duckdb.md)
- [Relational README](../relational/README.md) — hot/warm transactional counterpart to pair with ClickHouse
