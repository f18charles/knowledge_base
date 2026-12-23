---
title: Apache HBase Database
type: database
status: draft
confidence: medium
sources:
  - https://hbase.apache.org/book.html
  - https://hbase.apache.org/
  - https://hbase.apache.org/2.5/book.html
tags: [databases, column-oriented, hbase]
created: 2026-12-23
updated: 2026-12-23
---

# Apache HBase

Apache HBase is the open-source implementation of Google's Bigtable design: a distributed, wide-column store running on Hadoop HDFS with strong per-row consistency. It is an Apache Software Foundation project under Apache 2.0.

## Types of records it stores

- **High-volume append/write operational records** — activity logs, messages, timelines, click/event streams, and time-keyed rows.
- **Huge sparse entity tables** — sparse `row key → column family → qualifier → timestamped value` cells; billions of rows and millions of columns per table.
- **Warm operational history (Hadoop-estate):** the scale-out history/activity store alongside HDFS data lakes. Relational OLTP systems remain the hot source of truth; HBase holds large operational histories and lookup tables, while historical analytics often land in Hive/Spark/warehouse layers.

## Main reason to choose it

One primary reason: **Bigtable-style random read/write access at massive scale on existing Hadoop/HDFS infrastructure with strong per-row consistency**. Teams choose it when they already run a Hadoop big-data estate and need a consistent, low-latency random-access layer over huge sparse tables. Pair with PostgreSQL/MySQL for hot/warm transactional records, HDFS/Spark/Hive for batch, and a cloud warehouse/columnar engine for historical analytics.

## Use cases

- Large sparse entity stores and lookup tables in Hadoop ecosystems.
- Time-series and IoT data stored as wide rows keyed by entity + timestamp.
- Event/log history with random access by row key.
- Message and inbox storage (historically Facebook Messages, WhatsApp-class patterns).
- Data serving layer for batch-computed results (recommendations, aggregates).
- Metadata catalogs and graph-like adjacency tables.
- Legacy big-data platforms (HDP/Cloudera/EMR/HBase on Kubernetes).

## How it works

- **Storage model:** wide-column sorted map — rows sorted lexicographically by row key; column families declared up front, qualifiers within families are dynamic; each cell is timestamped and versioned; rows are routed to Regions by key range.
- **Storage engine:** LSM-like — writes go to the RegionServer WAL and MemStore, flushed to immutable HFiles on HDFS; compaction (minor/major) and block cache/Bloom filters tune reads.
- **Architecture:** HMaster for metadata/admin, RegionServers hosting regions (auto-split), ZooKeeper for coordination/leader election; HDFS provides replication and durability (typically 3x).
- **Query/API:** Java client API (Get/Put/Scan/Mutate), HBase Shell, REST/Thrift gateways, Coprocessors for server-side logic, Apache Phoenix for SQL over HBase.
- **Consistency:** strong consistency per single row (atomic row mutations); no multi-row/cross-row ACID transactions; reads see the latest committed data for a row; region failover replays WAL.
- **Replication/scaling:** horizontal scale-out by adding RegionServers; regions split and rebalance; async cluster replication for DR; rowkey design must avoid monotonic hotspots (salting, hashing, reverse timestamps).
- **Operations:** notoriously heavy — ZooKeeper, HDFS, JVM/GC tuning, region management, compactions, monitoring; alternatives include managed HBase or cloud Bigtable.

## Strengths

- Linear scale to very large sparse tables; strong per-row consistency.
- Native fit with Hadoop/HDFS/Spark/Hive ecosystems.
- Flexible sparse schema: new qualifiers without migrations.
- Cell-level TTL and versioning built in.
- Mature, proven at web scale (Facebook, Yahoo, others); Apache 2.0.

## Weaknesses

- Heavy operational footprint (HDFS + ZooKeeper + JVM clusters).
- Rowkey hotspots and region management are easy to get wrong.
- No cross-row transactions, no joins; secondary indexes only via Phoenix or coprocessors.
- Declining share as cloud-native warehouses/lakes (BigQuery, Snowflake, Delta/Iceberg) and managed Bigtable replace on-prem clusters.
- Not an analytics engine: aggregations over billions of rows are slow without Phoenix/Spark.

## Key facts

| Aspect | Detail |
|---|---|
| License / hosting | Apache 2.0 (Apache Software Foundation); self-managed Hadoop; managed (EMR, Cloudera, cloud HBase offerings) |
| Query language/API | Java API, HBase Shell, REST/Thrift; SQL via Apache Phoenix |
| Consistency/transactions | Strong consistency per row; single-row atomic; no multi-row transactions |
| Scaling model | Horizontal scale-out with auto-sharded regions on HDFS; async replication |
| Typical records | High-volume append operational history, huge sparse entity tables |
| Maturity | Established (since 2008, Apache top-level 2010); legacy big-data estate |

## When to choose it — and what to pair with it

- **Choose when** you have an existing Hadoop/HDFS estate and need random-access serving over huge sparse tables with per-row consistency.
- **Avoid** on greenfield cloud projects: managed Bigtable, DynamoDB, or a warehouse/lake is usually a better fit.
- **Pair** with PostgreSQL/MySQL for hot/warm transactional records, Spark/Hive for batch, and ClickHouse/BigQuery/Snowflake for historical/statistical analytics.
- **Consider cloud-managed Bigtable** if you want the same data model without operating HBase.

## Related notes

- [Column-oriented / wide-column README](./README.md)
- [Column-oriented databases index](./databases.md)
- [Cassandra](./cassandra.md) · [Bigtable](./bigtable.md)
- [Relational README](../relational/README.md) — hot/warm transactional counterpart
