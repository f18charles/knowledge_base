---
title: Memcached Database
type: database
status: draft
confidence: medium
sources:
  - https://memcached.org/
  - https://github.com/memcached/memcached/wiki
  - https://docs.memcached.org/
tags: [databases, in-memory, memcached]
created: 2026-12-23
updated: 2026-12-23
---

# Memcached

Memcached is a simple, multi-threaded in-memory **key-value cache** that stores opaque blobs (strings, serialized objects, rendered pages) in RAM and serves them over a text or binary protocol. It has no persistence, no query language, and no server-side clustering — it is deliberately a cache, not a database.

## Types of records it stores

- **Cache entries** — a key (up to 250 bytes) mapped to a value (opaque bytes, default max item size 1 MB, configurable) with an optional expiration.
- **Hot, volatile, recomputable data only** — session blobs, rendered HTML, serialized query results, counters, user profiles, rate-limit counters.
- **Role:** hot cache tier. Every entry must be reproducible from a durable source of truth; Memcached treats eviction and loss as normal. There is no warm/cold storage concept inside Memcached itself.

## Main reason to choose it

**The simplest possible read-through cache with no data-structure overhead.** Teams pick Memcached when they just need "GET key → value" at high throughput in front of a durable database, with predictable per-item memory behavior and trivial client integration across languages. Its multi-threaded slab allocator is efficient, and there is almost nothing to configure or operate conceptually.

**Typical pairing:** a cache layer in front of MySQL/PostgreSQL or another durable system of record. Applications check Memcached, fall back to the database on a miss, and populate the cache. It is never the system of record.

## Use cases

- Read-through caching of database query results and object rows.
- Full-page/HTML fragment caching for web applications.
- Session storage (when sticky/session loss is acceptable).
- Simple counters and rate-limit counters (via atomic increment).
- Caching rendered API responses and serialized objects.
- Reducing load on legacy relational databases with minimal app changes.
- Ephemeral locks/coordination flags with TTL (lightweight use).

## How it works

- **Storage model:** all data in RAM; slab allocator with fixed-size chunks and per-slab-class LRU lists; items expire via lazy expiration and LRU eviction when memory is full. Optional extstore can use flash for cold items in recent versions.
- **Protocols/APIs:** ASCII text protocol and binary protocol over TCP/UDP; SASL authentication in the binary protocol; no query language. Clients exist for virtually every language (libmemcached, spymemcached, pymemcache, etc.).
- **No persistence:** no snapshot, no log, no disk-backed store. Restart empties the cache.
- **Consistency:** single-node, eventually consistent by construction; atomic per-key operations including `incr`/`decr`, `add`, `cas` (compare-and-swap).
- **Scaling model:** client-side sharding — clients hash keys (commonly consistent hashing) across independent Memcached servers; servers do not know about each other. No replication, no rebalancing, no failover. Proxies such as mcrouter or twemproxy add routing/replication layers externally.
- **Multi-threading:** one process uses multiple worker threads and scales across cores better than single-threaded stores.

## Strengths

- Very simple, stable, and ubiquitous; mature clients in every language.
- Efficient multi-threaded design and predictable slab-based memory management.
- Extremely fast GET/SET path with minimal CPU overhead per item.
- Small operational surface; easy to add or remove nodes from a client-side ring.
- Permissive BSD-3 license and long track record.

## Weaknesses

- No persistence: restart or crash loses all data (fine for a cache, fatal as a primary store).
- No replication, failover, or server-side clustering; clients must handle sharding and node failures.
- Opaque values only — no data structures, no queries, no secondary indexes, no pub/sub.
- No built-in authentication/encryption in the text protocol (SASL only in binary); must live on a trusted network or behind TLS proxies.
- 1 MB default item limit and no iteration/scanning of keys.
- Generally superseded by Redis/Valkey/Dragonfly when richer features or persistence are needed.

## Key facts

| Aspect | Detail |
|---|---|
| License / hosting | BSD-3-Clause open source; self-managed (managed caches available from cloud providers, e.g. ElastiCache/Memorystore engines) |
| Query language / API | No query language; ASCII and binary protocols (get/set/delete/incr/cas) over TCP/UDP |
| Consistency / transactions | Single-key atomic operations; no transactions; no replication — cache semantics |
| Scaling model | Client-side sharding across independent nodes; no native cluster/replication |
| Typical records | Opaque key → byte-blob cache entries with TTL, evictable under LRU |
| Maturity | Very mature (since 2003); ubiquitous legacy cache tier |

## When to choose it — and what to pair with it

- **Choose** when you only need a plain cache, already have operational familiarity, want minimal features and maximal simplicity, or need a multi-threaded single process that uses all cores.
- **Avoid** when you need persistence, replication/HA, data structures (lists, sets, sorted sets), streams, pub/sub, or server-side clustering — use Redis/Valkey or Dragonfly instead.
- **Pair with** MySQL/PostgreSQL (or any durable DB) as a read-through cache; consider a proxy layer for consistent hashing and failover if the cache tier must be resilient.

## Related notes

- [In-Memory Databases README](./README.md) — type overview and when to use memory-first storage.
- [In-memory databases index](./databases.md) — all in-memory stores in use.
- [Redis](../key-value/redis.md) — richer in-memory data structures with persistence and clustering.
- [Dragonfly](./dragonfly.md) — Memcached/Redis-compatible modern engine with higher per-node throughput.
