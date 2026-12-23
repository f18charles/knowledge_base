# Key-Value Databases in Use

Stores built around key → value access. Many products overlap with in-memory or wide-column categories; overlaps are noted rather than duplicated in depth.

## Quick table

| Database | Type | Primary use | License / hosting | Status |
|---|---|---|---|---|
| Redis | In-memory KV / data structures | Caching, sessions, queues, rate limits, pub/sub | Source-available (RSALv2/SSPLv1 since 7.4) + managed | Extremely widely used |
| Valkey | In-memory KV (Redis fork) | Open-source drop-in Redis replacement | Open source (BSD-3) | Growing fast, Linux Foundation |
| Amazon DynamoDB | Managed KV / document | Serverless high-scale KV, sessions, gaming, IoT | Commercial (AWS) | Very widely used |
| etcd | Distributed KV (Raft) | Kubernetes cluster state, service discovery, config | Open source (Apache 2.0) | Critical infrastructure |
| RocksDB | Embedded KV (LSM) | Storage engine inside other DBs/apps | Open source (Apache 2.0 / GPLv2) | Widely embedded |
| LevelDB | Embedded KV (LSM) | Lightweight local storage, learning, embedded apps | Open source (BSD-3) | Stable / legacy-ish |
| LMDB | Embedded KV (B+tree, mmap) | Fast local reads, (OpenLDAP), edge, read-heavy | Open source (OpenLDAP Public License) | Niche but respected |
| Aerospike | Distributed KV (hybrid memory/SSD) | Ad-tech, real-time bidding, huge KV at low latency | Source-available + commercial | Niche, high performance |
| FoundationDB | Distributed KV (ordered) | Foundation for other databases (Apple), strong transactions | Open source (Apache 2.0) | Niche / infrastructure-level |

## Profiles

**Redis** — the de facto in-memory data structure store: strings, hashes, lists, sets, sorted sets, streams, pub/sub, TTL expiration, Lua scripting, and optional persistence (RDB/AOF). Used as cache, session store, queue/stream, rate limiter, and leaderboard. Since 7.4 it is source-available (RSALv2/SSPLv1); Redis 8 returned AGPLv3 as an option. Managed everywhere (ElastiCache, MemoryDB, Azure Cache, Redis Cloud).

**Valkey** — the Linux Foundation fork of Redis 7.2 after the license change; BSD-3 licensed, drop-in compatible. Adopted by AWS, Google, Oracle, and others as the default open-source Redis replacement. Active development (Valkey 8/9).

**Amazon DynamoDB** — AWS's fully managed serverless key-value/document store: single-digit-ms latency at any scale, automatic partitioning, optional streams and global tables. Widely used for sessions, shopping carts, gaming state, and IoT. Query flexibility is limited to keys and secondary indexes; cost is per-request and can surprise at scale.

**etcd** — a strongly consistent distributed key-value store (Raft) used as the control-plane state for Kubernetes (and many other systems). Small data volume, high consistency, watch support; not a general application database.

**RocksDB** — an embeddable LSM-tree storage engine (fork of LevelDB) used as the backend of many databases and systems (CockroachDB, TiKV, MyRocks, Kafka Streams state stores, etc.). Used by application developers mostly indirectly or via wrappers.

**LevelDB** — Google's small embedded LSM key-value library. Fast for sequential writes and simple lookups; mostly superseded by RocksDB in production systems but still seen in embedded/lightweight use.

**LMDB** — memory-mapped B+tree embedded store (used by OpenLDAP, some backup/indexing tools). Very fast reads, MVCC, single-writer; uncommon as a primary backend.

**Aerospike** — a distributed key-value database optimized for huge datasets with predictable low latency, keeping indexes in RAM and data on SSD/flash. Strong in ad-tech/real-time bidding.

**FoundationDB** — a distributed, ordered, transactional key-value store (ACID, multi-key transactions) that serves as a foundation layer for other databases. Open-sourced by Apple; used via layers rather than directly.

## How to choose (short)

- Cache/session/hot state: **Redis** (or **Valkey** for open-source licensing).
- Serverless AWS at scale: **DynamoDB**.
- Kubernetes/control-plane coordination: **etcd**.
- Embedded inside an app or storage engine: **RocksDB** / **LMDB**; **FoundationDB** for transactional distributed KV infrastructure.
