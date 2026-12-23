---
title: Hazelcast Database
type: database
status: draft
confidence: medium
sources:
  - https://docs.hazelcast.com/hazelcast/latest/
  - https://docs.hazelcast.com/hazelcast/latest/getting-started/editions
  - https://github.com/hazelcast/hazelcast
tags: [databases, in-memory, hazelcast]
created: 2026-12-23
updated: 2026-12-23
---

# Hazelcast

Hazelcast is an **in-memory data grid (IMDG)** for the JVM (and a platform with clients for other languages). It runs as an embeddable Java library or as a client/server cluster and provides distributed maps, caches, queues, locks, and compute primitives, plus stream processing and SQL in the Platform editions. It is aimed at sharing in-memory state across application instances.

## Types of records it stores

- **Distributed key-value entries** — `IMap`/`ICache` entries, `MultiMap`, `ReplicatedMap`, and cache entries keyed by application objects; commonly sessions, user profiles, reference data, and computed results.
- **Data-structure records** — queue items, topic messages, ring buffer items, atomic counters, locks, semaphores.
- **Hot, volatile, recomputable state** — the grid holds hot working sets that can be reloaded from a system of record (via `MapLoader`/`MapStore`) or recomputed. Persistence (Hot Restart) and WAN replication exist only in the commercial Enterprise edition.

## Main reason to choose it

**A JVM data grid for shared in-memory state.** Teams pick Hazelcast when they have many Java services that need a shared, partition-tolerant in-memory map/cache with near-cache, entry processors (compute on the node that owns the key), and distributed locks/queues — and they want to embed the grid in the application JVM or run a dedicated cluster, rather than adding an external Redis-style server. It is a natural fit for existing Java/Spring/Hibernate estates.

**Typical pairing:** in front of a relational database as a distributed L2/Hibernate cache or shared session store; the database remains the system of record, and maps are loaded through `MapStore`/`MapLoader` or written behind.

## Use cases

- Distributed Hibernate/JPA second-level cache and reference-data caching.
- Shared HTTP session state across a Java application cluster.
- Near-cache for hot data close to each application instance.
- Distributed locks, counters, queues, and semaphores for coordination.
- Co-located compute (entry processors, executors) on cached data.
- Stream/batch processing with the Jet engine (Kafka/IoT pipelines).
- In-memory SQL queries over distributed maps (Enterprise feature).

## How it works

- **Storage model:** partitioned in-memory key-value store; the cluster splits keys into partitions (271 by default) spread across members, with synchronous backups (configurable) for resilience. Values are Java objects (serialized or compact serialization).
- **Data structures/API:** `IMap` (java.util.Map-like, with predicates, indexes, queries), `ICache` (JCache), `MultiMap`, `ReplicatedMap`, `IQueue`, `ITopic`, `Ringbuffer`, `IAtomicLong`, locks; near cache on clients/members; entry processors run on the owning member.
- **Querying:** predicates and indexes over map values; **SQL** (Calcite-based) over maps and external sources is an Enterprise feature (the CLC command-line client can run SQL against Enterprise clusters). Jet provides a pipeline API for stream/batch processing.
- **Consistency:** per-entry operations are strongly consistent on the primary partition owner; transactions on maps/queues are `READ_COMMITTED` per partition (with XA support). Historic CP Subsystem (Raft-based strongly consistent locks/counters) moved to Enterprise in 5.5. Split-brain protection via minimum cluster size and merge policies.
- **Scaling:** add members to scale memory and throughput; partitions rebalance automatically; clients are thin or embedded members; no external coordinator required (multicast/static/TCP-IP discovery).
- **Editions:** Community Edition is free (Apache 2.0 plus the Hazelcast Community License for some modules); Enterprise adds security (TLS/auth), persistence/hot restart, WAN replication, rolling upgrades, SQL, Kubernetes Operator, CP Subsystem. Managed offering: Hazelcast Cloud.

## Strengths

- Natural fit for JVM applications: embeddable, Spring/Hibernate integration, Java-native API.
- Rich distributed data structures and co-located compute (entry processors, Jet).
- Near-cache reduces latency for hot keys without extra infrastructure.
- Simple cluster model: members discover each other and rebalance partitions automatically.
- Low-latency in-process access when embedded in the app.

## Weaknesses

- Production-critical features (security, persistence, WAN replication, SQL, CP subsystem, rolling upgrades) are Enterprise-only; Community receives security fixes mainly with minor releases.
- JVM-centric; non-Java clients are limited compared to Redis or Memcached ecosystems.
- Memory overhead per entry is relatively high (Java objects/serialization) vs compact native stores.
- No disk-first storage; data must fit in memory (Enterprise Hot Restart helps only with recovery, not capacity).
- Split-brain and merge behavior need careful configuration; query capabilities are modest compared to a database.

## Key facts

| Aspect | Detail |
|---|---|
| License / hosting | Community Edition free (Apache 2.0 + Hazelcast Community License for some modules); Enterprise commercial; Hazelcast Cloud managed |
| Query language / API | Java/JVM API (IMap, ICache, queues, locks, entry processors), Jet pipeline API; SQL in Enterprise; clients for .NET, C++, Python, Node.js, Go |
| Consistency / transactions | Per-partition strong consistency; synchronous backups; READ_COMMITTED transactions; CP Subsystem (Enterprise) for linearizable primitives |
| Scaling model | Partitioned cluster, add/remove members with automatic rebalancing; near-cache; WAN replication (Enterprise) |
| Typical records | Serialized key-value cache entries, distributed collections, session/state objects |
| Maturity | Established (since 2008), especially in JVM shops; Community feature set reduced since 5.4/5.5 |

## When to choose it — and what to pair with it

- **Choose** when the estate is JVM-heavy, you need an embeddable/distributed data grid with compute-next-to-data, and commercial licensing for Enterprise features is acceptable (or the needed features are in Community).
- **Avoid** when you need a fully open-source feature-complete store, polyglot clients, disk persistence in the free edition, or maximum memory density per node.
- **Pair with** a relational database as the system of record (Hibernate L2 cache, `MapStore` write-through) and Kafka for stream ingestion into Jet; keep the grid as the hot state/cache tier.

## Related notes

- [In-Memory Databases README](./README.md) — type overview and when to use memory-first storage.
- [In-memory databases index](./databases.md) — all in-memory stores in use.
- [Apache Ignite](./ignite.md) — another JVM data grid with SQL, compute grid, and native persistence.
- [Memcached](./memcached.md) — minimal non-JVM cache alternative.
