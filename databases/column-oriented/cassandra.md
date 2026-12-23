---
title: Apache Cassandra Database
type: database
status: draft
confidence: medium
sources:
  - https://cassandra.apache.org/doc/latest/
  - https://cassandra.apache.org/doc/5.0/cassandra/architecture/
  - https://cassandra.apache.org/_/index.html
tags: [databases, column-oriented, cassandra]
created: 2026-12-23
updated: 2026-12-23
---

# Apache Cassandra

Apache Cassandra is a peer-to-peer, wide-column (column-family) distributed database built for high write throughput, linear scale-out, and multi-datacenter replication with no primary node. It is an Apache Software Foundation project under Apache 2.0.

## Types of records it stores

- **High-volume append/write operational records** — timelines and feeds, messages, notifications, order/activity events, IoT and sensor readings, time-series-like rows keyed by time.
- **Large sparse entity data** — wide rows of keyed columns where only some columns are populated per entity.
- **Warm operational history:** Cassandra holds operational event/history records at write scale, modeled around query access patterns. It is not the hot source-of-truth for mutable transactional rows (PostgreSQL/MySQL own those); it is the scale-out history/activity layer fed by the OLTP system.

## Main reason to choose it

One primary reason: **linear write scaling across commodity nodes with multi-datacenter, always-on replication and tunable consistency**. Teams choose Cassandra when write volume or data size outgrows a single relational primary and the access patterns are known up front. It is typically paired with PostgreSQL for hot/warm transactional records and with a columnar engine (ClickHouse) for ad-hoc analytics; CDC/Kafka streams data from OLTP into Cassandra.

## Use cases

- User activity timelines, feeds, and messaging history.
- IoT/sensor reading storage keyed by device and time.
- Large-scale write-heavy event logging (operational, not analytics).
- Product catalogs and inventory snapshots with per-query access patterns.
- Multi-region applications needing local reads and writes in each datacenter.
- Recommendation and personalization lookup tables at scale.
- Session/state history where writes dominate reads.

## How it works

- **Storage model:** wide-column store — `partition key` determines placement, `clustering columns` sort rows within a partition; columns are sparse and schemaless per row in practice via CQL tables; storage engine is LSM-tree based (commit log + memtable, flushed to immutable SSTables, background compaction).
- **Data modeling:** query-driven; denormalize and duplicate data per query pattern, avoid joins and full scans; partition size/replica design drives performance and cost.
- **Query language/API:** CQL (Cassandra Query Language, SQL-like but limited: no joins, no subqueries, restricted aggregates), drivers (Java, Python, Node, Go, C#), `cqlsh`.
- **Indexing:** primary key index on partition key + clustering columns; secondary indexes (SAI in 5.0) sparingly; materialized views exist but are often discouraged.
- **Replication/consistency:** peer-to-peer ring with consistent hashing and virtual nodes; configurable replication factor per keyspace/datacenter (NetworkTopologyStrategy); tunable per-query consistency (`ONE`, `LOCAL_QUORUM`, `QUORUM`, `ALL`); hinted handoff, read repair, and anti-entropy repair (`nodetool repair`); lightweight transactions (Paxos CAS) exist but are expensive and limited.
- **Scaling:** add nodes and rebalance; linear scale-out for writes; multi-datacenter replication built in; no primary or failover promotion.
- **Operations:** garbage collection (tombstones from deletes/TTL), compaction strategies, repair scheduling, capacity planning; managed options include DataStax Astra DB and third-party providers.

## Strengths

- Excellent write throughput and linear horizontal scalability.
- No single point of failure; multi-datacenter replication is a core feature.
- Tunable consistency and very high availability when configured for local quorums.
- Proven at very large scale; Apache 2.0.
- Time-series/TTL support and append-heavy workload fit.

## Weaknesses

- Query-driven modeling is unforgiving; bad partition keys cause hotspots and unbounded partitions.
- No joins, no cross-partition transactions; multi-row atomicity is limited (lightweight transactions are costly).
- Deletes via tombstones hurt read performance; compaction/GC tuning required.
- Eventual consistency by default; read-modify-write patterns are awkward.
- Operational complexity (repair, compaction, monitoring); managed services may lag features.

## Key facts

| Aspect | Detail |
|---|---|
| License / hosting | Apache 2.0 (Apache Software Foundation); self-hosted, managed (DataStax Astra, cloud providers) |
| Query language/API | CQL; drivers for major languages; `cqlsh` |
| Consistency/transactions | Tunable per query; peer-to-peer eventual consistency; single-partition atomic; Paxos LWT for CAS |
| Scaling model | Linear scale-out via consistent-hash ring + vnodes; multi-DC replication |
| Typical records | High-volume append operational/event history, sparse wide rows |
| Maturity | High (open sourced 2008, Apache top-level 2010); widely deployed |

## When to choose it — and what to pair with it

- **Choose when** write volume, data size, or multi-region always-on requirements exceed a relational primary and access patterns are known.
- **Avoid** when you need ad-hoc queries, joins, multi-row transactions, or strong consistency without modeling work; use PostgreSQL instead.
- **Pair** with PostgreSQL for hot/warm transactional records (source of truth), a CDC pipeline (Debezium/Kafka) for writes into Cassandra, and ClickHouse for historical/statistical analytics over the same events.
- **Consider managed** (Astra, Keyspaces, Cosmos DB Cassandra API) if operating clusters is not a core competency.

## Related notes

- [Column-oriented / wide-column README](./README.md)
- [Column-oriented databases index](./databases.md)
- [ScyllaDB](./scylladb.md) · [HBase](./hbase.md) · [Keyspaces](./keyspaces.md)
- [Relational README](../relational/README.md) — hot/warm transactional counterpart
