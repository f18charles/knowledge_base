---
title: Valkey Database
type: database
status: draft
confidence: medium
sources:
  - https://valkey.io/docs/
  - https://valkey.io/blog/
  - https://github.com/valkey-io/valkey
tags: [databases, key-value, valkey]
created: 2026-12-23
updated: 2026-12-23
---

# Valkey

Valkey is the Linux Foundation fork of Redis 7.2, created in 2024 after Redis moved to its source-available license. It is BSD-3 licensed and drop-in compatible with Redis (RESP protocol, commands, modules), developed by a broad group of contributors and adopted by AWS, Google, Oracle, and others as the open-source Redis replacement.

## Types of records it stores

- **Hot ephemeral state** — sessions, tokens, shopping carts, rate-limit counters, feature flags, locks; small keyed values with TTLs.
- **Cache entries** — serialized query results, API responses, fragments derived from a slower system of record; disposable and rebuildable.
- **Real-time structures** — leaderboards (sorted sets), queues/streams, presence sets, counters, dedup sketches (HyperLogLog), pub/sub messages.
- **Warm data only by accident** — RDB/AOF persistence exists, but Valkey is a hot cache/state layer, not the durable system of record for long-term business records.

## Main reason to choose it

**One primary reason:** it provides the same in-memory data-structure store and RESP API as Redis under a permissive BSD-3 license, so teams can keep Redis semantics without the source-available license terms.

Typical pairing contrast: **Valkey holds hot cache/session/counter state in front of PostgreSQL/MySQL/other systems of record; historical analytics live in ClickHouse and durable events in Kafka/object storage.** If you are happy with Redis's license and managed offerings, Redis itself or a managed cache works; choose Valkey when open licensing and community governance are required.

## Use cases

- Drop-in replacement for Redis caches and session stores in existing applications.
- Open-source-first organizations avoiding RSALv2/SSPLv1/AGPL licensing.
- Managed cloud caches: Amazon ElastiCache for Valkey / MemoryDB, Google Cloud Memorystore for Valkey, Oracle Cloud Cache.
- Rate limiting, leaderboards, queues, and pub/sub workloads identical to Redis patterns.
- Development/CI environments wanting a permissively licensed Redis-compatible server.
- As a base for module-based extensions (JSON, search, probabilistic structures) via Valkey modules/bundled modules in recent releases.

## How it works

- **Storage/engine:** fork of the Redis 7.2 codebase; in-memory hash table plus specialized encodings (listpack, skiplist, stream radix tree); RDB and AOF persistence; single-threaded command execution with I/O threading options; recent releases add performance and reliability improvements (e.g. asynchronous I/O threading, improved replication).
- **Query language/API:** RESP2/RESP3 protocol and the Redis command set (GET/SET/HSET/ZADD/XADD...), Lua scripting/Functions, MULTI/EXEC, pub/sub, Streams; Valkey modules (search, JSON, Bloom) provide extra types/commands.
- **Indexing:** key lookup in memory hash table; sorted sets for score range; module-based secondary indexes (Valkey Search/JSON) rather than built-in query engine in the core.
- **Replication/consistency:** asynchronous primary → replica replication; Valkey Sentinel for HA; Valkey Cluster with 16,384 hash slots for sharding; no strong consistency guarantee; replication improvements in recent versions (e.g. dual-channel replication in 8.1/9.0) reduce failover risk.
- **Scaling model:** vertical memory scaling plus read replicas; Cluster for horizontal scale; managed offerings by major clouds; client compatibility with Redis clients.

## Strengths

- BSD-3 license and Linux Foundation governance; no vendor license risk.
- Drop-in compatibility with Redis clients, commands, and modules for most workloads.
- Broad industry backing and multi-vendor managed services.
- Active development cadence (Valkey 8.x and 9.x) with performance and replication improvements.
- Same operational model and talent pool as Redis.

## Weaknesses

- Younger project and ecosystem than Redis; some Redis commercial features (e.g. certain Redis Stack/Enterprise capabilities) are not identical.
- Same in-memory constraints: RAM cost, single-threaded hot paths, async replication durability caveats.
- Some newer Redis 8-specific features (e.g. vector sets, Redis Query Engine maturity) may lag or differ.
- Managed offering availability depends on cloud provider region/service.
- Module ecosystem is less mature than Redis's historical ecosystem.

## Key facts

| Fact | Detail |
|---|---|
| License / hosting | BSD-3-Clause, Linux Foundation; managed via ElastiCache/MemoryDB, Memorystore, Oracle Cloud, and others |
| Query language / API | RESP2/RESP3, Redis-compatible command set, Lua/Functions, Streams, pub/sub; Valkey modules |
| Consistency / transactions | Single-command atomicity, MULTI/EXEC, Lua; async replication; no strong consistency guarantee |
| Scaling model | In-memory vertical scaling; async replicas; Valkey Cluster hash-slot sharding |
| Typical records | Hot cache/session/counter/queue state with TTL; ephemeral operational data |
| Maturity | Forked from Redis 7.2 in 2024; rapid adoption, production-used at major clouds |

## When to choose it — and what to pair with it

- **Choose** when you need Redis-compatible caching/sessions/hot state under a BSD license and foundation governance.
- **Choose** on AWS/GCP where managed Valkey is available as the default open-source Redis-compatible cache.
- **Do not choose** when you depend on Redis-specific commercial/Redis 8 features not yet in Valkey, or as a durable system of record.
- **Pair with:** PostgreSQL/MySQL/your RDBMS as source of truth; ClickHouse for analytics; Kafka for durable events; Redis if licensed features are required.

## Related notes

- [Key-value databases README](./README.md)
- [Key-value databases index](./databases.md)
- [Redis](./redis.md) · [Amazon DynamoDB](./dynamodb.md) · [etcd](./etcd.md)
- [Relational: PostgreSQL](../relational/postgresql.md)
