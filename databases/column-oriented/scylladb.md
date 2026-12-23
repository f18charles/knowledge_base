---
title: ScyllaDB Database
type: database
status: draft
confidence: medium
sources:
  - https://docs.scylladb.com/
  - https://docs.scylladb.com/stable/architecture/architecture-overview.html
  - https://www.scylladb.com/
tags: [databases, column-oriented, scylladb]
created: 2026-12-23
updated: 2026-12-23
---

# ScyllaDB

ScyllaDB is a C++ reimplementation of the Cassandra model built on a shard-per-core, shared-nothing architecture. It is driver- and CQL-compatible with Cassandra (and offers a DynamoDB-compatible API called Alternator), aiming for higher throughput and lower tail latency on the same hardware.

## Types of records it stores

- **High-volume append/write operational records** — timelines, messages, notifications, activity events, IoT/sensor readings, and time-keyed operational history.
- **Large sparse entity data** — wide rows keyed by partition key with clustering columns, where many columns are sparsely populated.
- **Warm operational history:** the scale-out history/activity layer. Hot/warm transactional rows and source-of-truth entities stay in PostgreSQL/MySQL; ScyllaDB holds high-volume operational event records and lookups fed from the OLTP system.

## Main reason to choose it

One primary reason: **Cassandra-compatible scale-out with lower latency and higher throughput per node thanks to the shard-per-core C++/Seastar design (no JVM, no GC pauses)**. Teams choose it when Cassandra's model fits but its tail latency, node count, or operational overhead do not. Pair with PostgreSQL for hot/warm transactional records and ClickHouse for historical/statistical analytics; feed ScyllaDB via CDC/Kafka.

## Use cases

- Low-latency, high-throughput versions of Cassandra workloads (timelines, feeds, messaging).
- IoT and telemetry ingestion where p99 latency matters.
- Real-time personalization, recommendations, and feature lookups.
- Fraud/risk and session stores with heavy writes and known key access.
- Replacing large Cassandra clusters to cut node count and operational cost.
- Applications wanting a DynamoDB-compatible API on self-managed infrastructure (Alternator).

## How it works

- **Architecture:** shared-nothing, shard-per-core — one Seastar reactor thread and its own memory/CPU core per shard; no JVM or garbage collection; direct userspace networking and async I/O.
- **Storage model:** wide-column, LSM-tree based (commitlog, memtables, SSTables, compaction); CQL tables with partition key + clustering columns; sparse columns; TTL and counters supported.
- **Query API:** CQL (Cassandra-compatible drivers and `cqlsh`), plus Alternator (DynamoDB-compatible HTTP API); CDC for change capture.
- **Indexing:** primary key partition/clustering design is the main index; secondary indexes and materialized views are available but must be used carefully; vector search available in recent versions.
- **Replication/consistency:** peer-to-peer ring with tunable consistency (`ONE`, `LOCAL_QUORUM`, `QUORUM`, `ALL`), rack/DC-aware replication, lightweight transactions (Paxos) for CAS; Raft-based cluster metadata and topology management in 6.x; tablets (6.0) replace vnodes for finer-grained, elastic data distribution.
- **Data modeling:** query-driven like Cassandra; denormalization, no joins, partition-size limits, and hot-partition avoidance remain the core rules.
- **Scaling/operations:** scale out by adding nodes; ScyllaDB Manager for repair/backup; ScyllaDB Monitoring stack; ScyllaDB Cloud managed offering.

## Strengths

- Very high throughput and low tail latency per node; efficient use of modern hardware.
- Drop-in driver/CQL compatibility with Cassandra reduces migration risk.
- No JVM/GC pauses; simpler performance tuning.
- DynamoDB-compatible API (Alternator) broadens application options.
- Managed ScyllaDB Cloud and enterprise tooling (Manager, Monitoring).

## Weaknesses

- Smaller community and ecosystem than Cassandra; fewer third-party integrations.
- Feature/behavior differences from Cassandra despite compatibility; some Cassandra tools and internals do not carry over.
- Open-source edition is AGPL v3 (copyleft) — a licensing consideration for some organizations; enterprise features are commercial.
- Same query-driven modeling constraints: no joins, no cross-partition transactions, deletes via tombstones.
- Operational expertise still needed for compaction, repair, and capacity planning.

## Key facts

| Aspect | Detail |
|---|---|
| License / hosting | Open source (AGPL v3) + commercial Enterprise; ScyllaDB Cloud managed |
| Query language/API | CQL (Cassandra-compatible), Alternator (DynamoDB API) |
| Consistency/transactions | Tunable per-query consistency; single-partition atomic; Paxos LWT for CAS |
| Scaling model | Linear scale-out, shard-per-core, tablets; multi-DC replication |
| Typical records | High-volume append operational/event history, sparse wide rows |
| Maturity | Growing (founded 2015 as Seastar-based DB); production-proven at scale |

## When to choose it — and what to pair with it

- **Choose when** Cassandra's data model fits but you need better latency/throughput density, less operational overhead, or a DynamoDB-compatible API.
- **Avoid** if you need joins, ad-hoc queries, multi-row ACID transactions, or a large open-source community with permissive licensing.
- **Pair** with PostgreSQL for hot/warm transactional records and ClickHouse for historical/statistical analytics; stream changes into ScyllaDB with CDC and Kafka.
- **Validate compatibility** and AGPL obligations before migrating existing Cassandra tooling.

## Related notes

- [Column-oriented / wide-column README](./README.md)
- [Column-oriented databases index](./databases.md)
- [Cassandra](./cassandra.md) · [Keyspaces](./keyspaces.md)
- [Relational README](../relational/README.md) — hot/warm transactional counterpart
- [ClickHouse](./clickhouse.md) — historical/statistical analytics counterpart
