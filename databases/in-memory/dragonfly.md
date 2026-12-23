---
title: Dragonfly Database
type: database
status: draft
confidence: medium
sources:
  - https://www.dragonflydb.io/docs
  - https://www.dragonflydb.io/docs/about/license
  - https://github.com/dragonflydb/dragonfly
tags: [databases, in-memory, dragonfly]
created: 2026-12-23
updated: 2026-12-23
---

# Dragonfly

Dragonfly is a modern, multi-threaded **in-memory key-value store** that is wire-compatible with Redis and Memcached. Written in C++ with a shared-nothing, fiber-based architecture, it aims to deliver much higher throughput and memory density per node than single-threaded Redis, while letting existing clients connect unchanged.

## Types of records it stores

- **Key-value entries** — the Redis data model: strings, hashes, lists, sets, sorted sets, streams, and related commands, stored in memory with optional TTL expiration.
- **Volatile cache/session/hot-working-set records** — session state, cached API responses, counters, leaderboards, rate-limit keys, queue-like streams.
- **Role:** hot in-memory tier in front of a durable database. Snapshots can persist state to disk (RDB-compatible), but RAM remains the primary store; data must be recomputable or reloadable from a system of record.

## Main reason to choose it

**Redis-compatible caching with much higher throughput per node and lower memory overhead.** Teams choose Dragonfly as a drop-in replacement for Redis (or Memcached) when a single Redis instance becomes a CPU/memory bottleneck: because it uses all cores with a shared-nothing design, one Dragonfly node can replace several Redis shards, simplifying operations and reducing per-GB memory cost. Existing Redis clients, protocols, and commands mostly work unchanged.

**Typical pairing:** in front of a relational/document database as a cache or session store, or replacing an existing Redis cluster for throughput/memory reasons. The durable database remains the system of record; Dragonfly holds hot state and supports snapshot/replication for faster recovery.

## Use cases

- High-throughput caching in front of PostgreSQL/MySQL/NoSQL databases.
- Session storage and user-state caching at scale.
- Rate limiting, counters, and real-time leaderboards.
- Pub/sub and lightweight job/stream queues (Redis Streams compatible).
- Drop-in migration from a Redis cluster to reduce node count.
- Memcached-protocol caching for legacy clients.
- Feature-store/hot-working-set serving for real-time ML.

## How it works

- **Storage model:** in-memory keyspace using a modern hash-table design (DashTable) and compact value encodings; shared-nothing threads each own a shard of the keyspace, avoiding global locks and making multi-core scaling efficient. Uses fibers for asynchronous I/O.
- **Protocols/APIs:** Redis RESP protocol (RESP2/RESP3) and Memcached text protocol; compatible with standard Redis clients/drivers; supports Lua scripts, transactions (`MULTI`/`EXEC`), pub/sub, streams, and most core data-type commands. Some Redis modules/commands are unsupported or behave differently — verify against the compatibility docs.
- **Persistence:** point-in-time snapshots in Redis RDB format (and DFS format for faster loading); optional append-only/log-style persistence is more limited than Redis's AOF. Primary durability mechanism is snapshotting.
- **Replication/HA:** primary-replica replication with automatic failover in Dragonfly Cloud/managed offerings; self-managed high availability can also use Redis Sentinel-style tooling or external orchestrators. Cluster mode uses a Redis Cluster-compatible protocol layer; sharding across nodes is less mature than single-node vertical scaling (which Dragonfly prefers).
- **Memory efficiency:** compact data structures and a modern allocator reduce memory overhead; tiered storage (SSD) is offered in newer versions/commercial editions.
- **Deployment and licensing:** self-hosted binary/Docker/Kubernetes; Dragonfly Cloud managed (AWS/GCP). Since v2.1 Dragonfly is released under the Dragonfly Source-Available License (DSAL): free for production use up to 100 vCPUs in aggregate across all instances, non-production unlimited, commercial license beyond that, and no offering it as a standalone database/caching service. Releases before v2.1 remain under BSL 1.1 (converting to Apache 2.0 four years after release).

## Strengths

- Multi-threaded shared-nothing design scales vertically across cores; high throughput per node.
- Redis/Memcached wire compatibility means existing clients and code work with little change.
- Lower memory overhead and fewer nodes/shard management than a Redis cluster at the same load.
- Snapshot persistence and replication support recovery.
- Active development and a managed cloud option.

## Weaknesses

- Not fully feature-identical to Redis: some commands, modules, and AOF semantics differ; test compatibility before migrating.
- Younger project with a smaller community and shorter production track record than Redis/Valkey.
- Source-available license (DSAL since v2.1; BSL before) — not OSI open source; production free only up to 100 vCPUs.
- Snapshot-only persistence implies a potential data-loss window between snapshots; not for data that cannot be recomputed.
- Clustering/sharding and HA in self-managed deployments are less mature than vertical scaling on one node.

## Key facts

| Aspect | Detail |
|---|---|
| License / hosting | Source-available: DSAL since v2.1 (free production up to 100 vCPUs aggregate, commercial beyond); earlier releases BSL 1.1; Dragonfly Cloud managed; self-hosted |
| Query language / API | Redis RESP protocol (Redis clients/commands, Lua, transactions, streams, pub/sub); Memcached protocol |
| Consistency / transactions | Single-node strong per-key consistency, MULTI/EXEC transactions, Lua atomicity; async replication by default |
| Scaling model | Vertical scale-up via multi-threaded shared-nothing design on one node; replication for reads/HA; Redis Cluster-compatible sharding layer (less mature) |
| Typical records | Redis-compatible in-memory keys/values: strings, hashes, lists, sets, sorted sets, streams, TTL cache entries |
| Maturity | Emerging/growing (since 2022); production use increasing but ecosystem younger than Redis |

## When to choose it — and what to pair with it

- **Choose** when an existing Redis/Memcached cache is hitting single-node CPU or memory limits, when you want higher throughput and density per node, and when the DSAL free tier (≤100 vCPUs) or a commercial license fits.
- **Avoid** when full Redis feature/module parity, an OSI open-source license, mature clustering, or a long support track record are hard requirements — use Redis or Valkey instead.
- **Pair with** the durable relational/document database as the system of record; treat Dragonfly as the hot cache/session/queue tier with snapshots for fast restart, and enable replication if cache availability is business-critical.

## Related notes

- [In-Memory Databases README](./README.md) — type overview and when to use memory-first storage.
- [In-memory databases index](./databases.md) — all in-memory stores in use.
- [Redis](../key-value/redis.md) — the reference in-memory data-structure store.
- [Memcached](./memcached.md) — the simpler cache protocol Dragonfly also speaks.
