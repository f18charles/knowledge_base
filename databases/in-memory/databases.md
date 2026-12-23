# In-Memory Databases in Use

Index of in-memory stores and data grids. Key-value caches (Redis, Valkey) live in `databases/key-value/` but are cross-referenced here because they are the most used in-memory stores. Detailed notes for each database live in its own `<db>.md` file (linked below); Redis and Valkey notes are in [`../key-value/`](../key-value/databases.md).

## Index

| Database | Model/type | Records stored | Main reason to choose it | License / hosting | Status |
|---|---|---|---|---|---|
| [Redis](../key-value/redis.md) | In-memory key-value + data structures, optional persistence | Cache entries, sessions, counters, sorted-set leaderboards, streams, queues — hot/volatile | Default in-memory store for rich data structures plus persistence/replication/cluster | Source-available RSALv2/SSPLv1 (Redis 8 also AGPLv3); Redis Cloud managed | Dominant in-memory store |
| [Valkey](../key-value/valkey.md) | Redis-compatible in-memory key-value + data structures | Same as Redis — hot/volatile cache, session, counter, queue records | Open-source drop-in Redis replacement without license restrictions | BSD-3 (Linux Foundation); self-managed and cloud-managed (AWS ElastiCache/MemoryDB, GCP, etc.) | Growing rapidly |
| [Memcached](./memcached.md) | In-memory key-value cache (opaque blobs) | Key → byte-blob cache entries with TTL — hot, volatile, recomputable only | Simplest possible read-through cache with no data-structure overhead | BSD-3; self-managed / cloud cache services | Ubiquitous legacy cache |
| [Hazelcast](./hazelcast.md) | JVM in-memory data grid (maps, caches, queues, compute) | Distributed map/cache entries, sessions, locks, queue items — hot, reloadable state | JVM data grid with embeddable shared in-memory state and co-located compute | Community Apache 2.0 + Hazelcast Community License; Enterprise commercial; Hazelcast Cloud | Established in JVM shops |
| [Apache Ignite](./ignite.md) | In-memory data grid / memory-first distributed database (SQL + KV + compute) | Cache entries, SQL rows, compute tasks — hot working sets; optional disk persistence | Open-source grid combining caching, SQL, co-located compute, and native persistence | Apache 2.0; self-managed or GridGain commercial | Established / niche (Ignite 2 recommended; 3.x newer) |
| [SAP HANA](./sap-hana.md) | In-memory relational RDBMS (column + row store) with analytics | Relational tables, ERP business documents, analytical views — hot/warm system of record | In-memory ERP and real-time analytics tied to SAP S/4HANA | Commercial (SAP); on-premise and SAP HANA Cloud | Enterprise niche (SAP-centric) |
| [Oracle TimesTen](./timesten.md) | In-memory RDBMS (SQL/PLSQL) + Oracle cache | Relational rows/indexes, Oracle cache-group tables — hot latency-critical OLTP state | Ultra-low-latency Oracle-compatible OLTP and Oracle Database caching | Commercial (Oracle); self-managed | Legacy / niche |
| [Dragonfly](./dragonfly.md) | In-memory key-value, Redis/Memcached-compatible, multi-threaded | Redis-model keys/values: cache entries, sessions, counters, leaderboards, streams — hot/volatile | Redis-compatible cache with much higher throughput and density per node | Source-available DSAL since v2.1 (free ≤100 vCPUs production); earlier BSL 1.1; Dragonfly Cloud | Emerging / growing |

## How to choose (short)

- Default cache/session/data-structure store: **Redis** (or **Valkey** for open-source licensing).
- Plain simple cache: **Memcached** if already operated; otherwise Redis/Valkey.
- JVM data grid: **Hazelcast**; in-memory SQL/compute with optional native persistence: **Apache Ignite**.
- High-throughput Redis-compatible cache: **Dragonfly** (check license and command compatibility).
- Enterprise SAP real-time ERP/analytics: **SAP HANA**; legacy ultra-low-latency Oracle workloads: **TimesTen**.
- In all cases, keep a durable database as the system of record and treat in-memory stores as the hot, recomputable tier unless persistence is explicitly designed for.
