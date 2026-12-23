# In-Memory Databases in Use

Memory-resident stores and data grids. Key-value caches (Redis, Valkey) are covered in `databases/key-value/` but cross-referenced here because they are the most used in-memory stores.

## Quick table

| Database | Type | Primary use | License / hosting | Status |
|---|---|---|---|---|
| Redis | In-memory KV/data structures | Cache, sessions, queues, pub/sub, rate limits | Source-available (RSALv2/SSPLv1) + AGPL option | Dominant in-memory store |
| Valkey | Redis-compatible in-memory KV | Open-source Redis replacement | Open source (BSD-3) | Growing rapidly |
| Memcached | In-memory KV cache | Simple distributed caching in front of DBs | Open source (BSD-3) | Ubiquitous legacy cache |
| Hazelcast | In-memory data grid (IMDG) | Distributed caching, compute, state for Java apps | Open source + commercial | Established in JVM shops |
| Apache Ignite | In-memory data grid / distributed DB | In-memory compute, caching, SQL over memory | Open source (Apache 2.0) | Established/niche |
| SAP HANA | In-memory relational + analytics | Enterprise real-time ERP/analytics (SAP) | Commercial | Enterprise niche |
| Oracle TimesTen | In-memory RDBMS | Ultra-low-latency telecom/finance, Oracle cache | Commercial | Legacy/niche |
| Dragonfly | In-memory KV (Redis-compatible, modern) | High-throughput caching, Redis drop-in | Source-available/commercial + open | Emerging/growing |

## Profiles

**Redis** — the default in-memory data store: data structures, expiration, persistence (RDB/AOF), replication, Cluster, Sentinel, Streams, pub/sub, Lua/Functions. Used for caching, sessions, leaderboards, rate limiting, queues, and locks. Redis 8 is available under AGPLv3 in addition to RSALv2/SSPLv1. See `key-value/databases.md` for detail.

**Valkey** — BSD-3 Linux Foundation fork of Redis 7.2, drop-in compatible and backed by major clouds; the open-source default when Redis's license is a blocker.

**Memcached** — a simple, multi-threaded in-memory key-value cache (strings/blobs only) with LRU eviction and no persistence or clustering beyond client-side sharding. Still widely deployed as a read-through cache in front of MySQL/Postgres, but generally replaced by Redis/Valkey when richer features are needed.

**Hazelcast** — an in-memory data grid for the JVM: distributed `IMap`/`ICache`/queues/locks, near-cache, compute via entry processors, and clustering. Used in Java enterprise apps for shared state and caching; commercial editions add persistence/security features.

**Apache Ignite** — distributed in-memory database/data grid with SQL, key-value, compute grid, and persistence to disk (native persistence). Can act as an in-memory cache or a memory-first database; heavier operations than Redis.

**SAP HANA** — an in-memory relational database with columnar and row engines plus advanced analytics, core to SAP S/4HANA and real-time ERP reporting. High cost, tightly coupled to SAP ecosystems.

**Oracle TimesTen** — an in-memory relational database used for extreme low-latency OLTP (telecom, finance) and as a cache for Oracle Database. Legacy commercial niche.

**Dragonfly** — a modern C++/multi-threaded Redis-compatible in-memory store aiming for much higher throughput per node and lower memory overhead. Growing as a drop-in cache alternative; younger ecosystem.

## How to choose (short)

- Default cache/session/data-structure store: **Redis** (or **Valkey** for open-source licensing).
- Plain simple cache: **Memcached** if already operated; otherwise Redis/Valkey.
- JVM data grid: **Hazelcast**; in-memory SQL/compute: **Apache Ignite**.
- Enterprise SAP real-time ERP: **SAP HANA**; legacy low-latency RDBMS: **TimesTen**.
