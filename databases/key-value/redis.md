---
title: Redis Database
type: database
status: draft
confidence: medium
sources:
  - https://redis.io/docs/latest/
  - https://redis.io/docs/latest/develop/data-types/
  - https://redis.io/legal/licenses/
tags: [databases, key-value, redis]
created: 2026-12-23
updated: 2026-12-23
---

# Redis

Redis is the de facto in-memory data-structure store: key → value where values can be strings, hashes, lists, sets, sorted sets, streams, JSON, bitmaps, HyperLogLogs, geospatial indexes, and (since Redis 8) vector sets. It is primarily an in-memory cache/hot-state layer with optional persistence (RDB snapshots and AOF), replication, clustering, pub/sub, and server-side scripting.

## Types of records it stores

- **Hot ephemeral state** — sessions, auth tokens, shopping carts, rate-limit counters, feature flags, OTP codes, locks. Small keyed records with TTLs, read/written on nearly every request.
- **Cache entries** — serialized query results, API responses, rendered fragments, session blobs derived from a slower system of record; disposable and rebuildable.
- **Real-time structures** — leaderboards (sorted sets), queues/tasks (lists/streams), presence sets, counters, deduplication (HyperLogLog), pub/sub messages.
- **Warm data only by accident** — RDB/AOF persistence exists, but Redis is not the authoritative store for durable long-term business records; if Redis loses data, the system should still be correct.

## Main reason to choose it

**One primary reason:** sub-millisecond in-memory latency with rich atomic data structures and TTLs, making it the default cache and hot-state layer in front of slower databases.

Typical pairing contrast: **Redis holds hot, disposable cache/session/counter state; the authoritative hot/warm transactional records live in PostgreSQL/MySQL, historical analytics in ClickHouse, and durable long-term events in Kafka/object storage.** Redis is not a database of record — if you need durability and complex queries over your source of truth, pair it with an RDBMS rather than replacing it.

## Use cases

- Cache-aside / read-through cache for relational databases and APIs (reducing p99 latency and DB load).
- Session store for web/app authentication (shared sessions across stateless app servers).
- Rate limiting, API quotas, and throttling counters with TTL.
- Leaderboards, trending lists, and real-time rankings via sorted sets.
- Job queues and event streams (Streams, lists) for lightweight background work.
- Pub/sub for real-time notifications and chat fan-out.
- Feature flags, distributed locks (with caveats), idempotency keys, and geospatial queries.
- Vector similarity search (Redis Query Engine / vector sets) for RAG-style lookups.

## How it works

- **Storage/engine:** all data resident in RAM (with optional flash tiering in Redis Enterprise/Redis 8 features); persistence via RDB point-in-time snapshots and append-only file (AOF) with fsync policies; Redis 8 also supports tiered/disk options in commercial distributions; single-threaded command execution (I/O threads and Redis 8 multi-threaded I/O) gives atomic per-command semantics.
- **Query language/API:** RESP protocol with clients for every language; commands (GET/SET/HSET/ZADD/XADD...), Lua scripts and Functions, transactions via MULTI/EXEC or Lua, pipelines; Redis Query Engine (formerly RediSearch) for secondary indexes, full-text, aggregations, and vector search; JSON commands (RedisJSON built into Redis 8).
- **Indexing:** primarily key lookup in a hash table (O(1)); sorted sets for range-by-score; Redis Query Engine provides secondary indexes (numeric/tag/text/vector/geospatial) as an add-on core feature.
- **Replication/consistency:** asynchronous primary → replica replication (no automatic conflict resolution); Redis Sentinel for high availability/failover; Redis Cluster shards data across 16,384 hash slots; no strong consistency guarantee (acknowledged writes can be lost on failover) unless using `WAIT` (still best-effort).
- **Scaling model:** vertical (memory) plus read replicas; Redis Cluster for horizontal write/read scale; clients must handle MOVED/ASK redirects; sharded pub/sub; managed services (ElastiCache, MemoryDB, Azure Cache, Redis Cloud) abstract operations.

## Strengths

- Microsecond-to-millisecond latency; huge throughput per node.
- Rich, atomic data structures and TTLs beyond plain key-value.
- Simple operational model for caching; mature clients and managed offerings everywhere.
- Rich ecosystem: Redis Stack capabilities (search, JSON, probabilistic, time series in older stacks), Redis Streams, pub/sub, Lua/Functions.
- Excellent for reducing load on databases of record.

## Weaknesses

- Memory cost per GB is high; datasets must fit in RAM (or tiered commercial memory).
- Not a durable system of record: async replication and persistence can lose recent writes.
- Single-threaded command execution means one slow/expensive command (e.g. `KEYS`, big `ZRANGE` on huge sets) can block the server.
- No joins or ad-hoc queries without the Query Engine add-on; modeling around access patterns.
- License changed from BSD to RSALv2/SSPLv1 at 7.4 (Redis 8 adds AGPLv3 option), prompting forks like Valkey.
- Cluster resharding and data-locality design add complexity.

## Key facts

| Fact | Detail |
|---|---|
| License / hosting | Source-available: RSALv2 or SSPLv1 since 7.4; Redis 8 adds AGPLv3 option; managed via ElastiCache, MemoryDB, Azure Cache, Redis Cloud |
| Query language / API | RESP protocol; command API; Lua/Functions; Redis Query Engine; JSON; Streams; pub/sub |
| Consistency / transactions | Single-command atomicity, MULTI/EXEC/Lua scripts; async replication; no strong consistency guarantee |
| Scaling model | In-memory vertical scaling; async read replicas; Redis Cluster hash-slot sharding |
| Typical records | Hot cache/session/counter/queue state with TTL; ephemeral operational data |
| Maturity | First release 2009; the most widely used in-memory key-value store |

## When to choose it — and what to pair with it

- **Choose** for caching, sessions, rate limits, leaderboards, queues, pub/sub, and hot real-time state where sub-ms latency matters.
- **Choose** when ephemeral data loss is tolerable or rebuildable from the source of truth.
- **Do not choose** as a primary durable system of record for financial/business data, for datasets that cannot fit in RAM, or for complex ad-hoc queries/joins.
- **Pair with:** PostgreSQL/MySQL as the source of truth; ClickHouse for analytics; Kafka for durable event logs; Valkey if you need a BSD-licensed drop-in replacement.

## Related notes

- [Key-value databases README](./README.md)
- [Key-value databases index](./databases.md)
- [Valkey](./valkey.md) · [Amazon DynamoDB](./dynamodb.md) · [Aerospike](./aerospike.md)
- [Relational: PostgreSQL](../relational/postgresql.md)
