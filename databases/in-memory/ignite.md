---
title: Apache Ignite Database
type: database
status: draft
confidence: medium
sources:
  - https://ignite.apache.org/
  - https://ignite.apache.org/docs/ignite2/latest/
  - https://ignite.apache.org/faq
tags: [databases, in-memory, ignite]
created: 2026-12-23
updated: 2026-12-23
---

# Apache Ignite

Apache Ignite is a distributed **in-memory database and data grid** under the Apache Software Foundation. Ignite 2.x is a memory-first key-value store with SQL, a compute grid, and optional native persistence to disk; Ignite 3.x (3.0 in 2025, 3.1 in late 2025) re-architected around a memory-first distributed SQL database with Raft consensus and Calcite-based SQL. As of late 2026 the project recommends Ignite 2.x for new production deployments.

## Types of records it stores

- **Cache/table entries** — key-value pairs in partitioned in-memory caches, optionally mapped to SQL tables with schemas and indexes.
- **SQL rows** — structured records queried with ANSI SQL over in-memory or persisted data.
- **Hot, memory-first working sets** — caching layers in front of external databases (read-through/write-through), session/state data, and compute inputs. With native persistence (Ignite 2) or the persistent storage engines (Ignite 3), the dataset may exceed RAM and be served from disk while hot data stays in memory.

## Main reason to choose it

**An in-memory data grid that can also be a memory-first SQL database.** Teams pick Ignite when they need distributed caching plus co-located compute (send code to data), and want the option to persist data natively and query it with SQL — so the same platform can act as a cache in front of an RDBMS or as a memory-first system of record. It suits JVM/enterprise environments wanting a single open-source grid for caching, compute, and streaming.

**Typical pairing:** in front of an existing RDBMS (PostgreSQL, Oracle) as a read/write-through cache with SQL, or used as the primary memory-first database with native persistence for high-throughput transactional workloads. In Ignite 2, the durable RDBMS can remain the system of record while Ignite accelerates it.

## Use cases

- Distributed caching in front of relational databases (read-through/write-through).
- In-memory SQL querying and aggregation over hot data.
- Co-located compute and distributed lambda/executor processing.
- High-throughput transactional state for trading, pricing, or risk.
- Session and application state for clustered JVM services.
- Streaming/event ingestion with in-memory processing (Ignite 2).
- Memory-first distributed SQL applications (Ignite 3).

## How it works

- **Ignite 2 storage model:** partitioned in-memory key-value store with configurable backups; binary object format; optional native persistence writes data and indexes to disk (WAL + partition files) so data survives restarts and can exceed RAM with a memory/disk tier.
- **SQL:** ANSI-99 subset SQL with JDBC/ODBC and thin/thick clients; H2-based SQL engine in Ignite 2 with indexes (sorted, hash, composite). Ignite 3 uses Apache Calcite, a table-first schema, and SQL as the primary interface with NoSQL key-value APIs sharing the same transactions.
- **Consistency/transactions:** Ignite 2 supports ACID transactions across caches/tables (two-phase commit; several concurrency modes) plus atomic mode; Raft-based consistency optional for some features. Ignite 3 uses Raft consensus and MVCC with strict serializable transactions by default.
- **Compute grid:** co-located execution, map-reduce style tasks, distributed closures; data colocation by affinity key to avoid network hops.
- **Scaling:** add nodes to grow memory, storage, and compute; partition redistribution is automatic; discovery via static IPs, multicast, or ZooKeeper (Ignite 2). Clients in Java, .NET, C++, Python, and others.
- **Ignite 3 status:** 3.1 (Oct 2025) offers memory-first engines (`aimem`, `aipersist`, RocksDB) and zone-based Raft replication; the project states no plans for further 3.x releases as of October 2026 and recommends 2.x for production.
- **Commercial:** GridGain Enterprise is the commercial edition built on Ignite.

## Strengths

- Open source (Apache 2.0) with no license restrictions; Apache Foundation governance.
- Combines key-value caching, SQL queries, compute grid, and optional persistence in one platform.
- Native persistence lets datasets exceed RAM without abandoning the memory-first model.
- Co-located compute via affinity colocation reduces data movement.
- Rich multi-language clients and Spring integration.

## Weaknesses

- Complex configuration and operations; many knobs (memory policies, persistence, discovery, backups).
- Ignite 3 is not feature-complete relative to 2.x and had no planned follow-up release as of late 2026 — version choice is a real risk.
- SQL support is less complete than a mainstream RDBMS (especially Ignite 2's H2-based engine).
- JVM garbage-collection and memory overhead concerns at scale; requires heap/off-heap tuning.
- Smaller ecosystem and fewer managed offerings than Redis or cloud-native caches.

## Key facts

| Aspect | Detail |
|---|---|
| License / hosting | Apache 2.0; self-managed (Kubernetes, VMs) or via GridGain commercial; no first-party managed service |
| Query language / API | SQL (JDBC/ODBC, thin/thick clients), key-value cache API, compute grid API; multi-language clients |
| Consistency / transactions | ACID transactions (2PC in Ignite 2); Raft + MVCC strict serializable in Ignite 3 |
| Scaling model | Horizontally scalable partitioned cluster with backups and automatic rebalancing |
| Typical records | Cache entries / SQL rows, compute tasks, hot working sets; optional disk persistence |
| Maturity | Ignite 2 mature and production-recommended; Ignite 3 newer (3.1, 2025) with uncertain roadmap |

## When to choose it — and what to pair with it

- **Choose** when you need an open-source in-memory data grid with co-located compute and SQL, and persistence beyond RAM is useful; choose Ignite 2.x for production today unless Ignite 3's specific features are required and its status is acceptable.
- **Avoid** when you only need a simple cache (Redis/Valkey/Memcached are simpler), or when you need a fully featured, long-established SQL database.
- **Pair with** PostgreSQL/Oracle as system of record for read-through/write-through caching, and with Kafka or external streams for ingestion; if using native persistence as a primary store, ensure backup and operational expertise exist.

## Related notes

- [In-Memory Databases README](./README.md) — type overview and when to use memory-first storage.
- [In-memory databases index](./databases.md) — all in-memory stores in use.
- [Hazelcast](./hazelcast.md) — JVM in-memory data grid focused on caching and stream processing.
- [SAP HANA](./sap-hana.md) — commercial in-memory relational database for enterprise analytics.
