---
title: Caching
type: concept
status: draft
confidence: medium
sources:
  - https://martinfowler.com/eaaDev/CacheAside.html
  - https://redis.com/
researched-with: [claude]
verified-on:
tags: [fundamentals, performance, distributed-systems]
created: 2026-12-12
updated: 2026-12-12
---

# What it is (plain words)

Caching stores a copy of data close to the reader so repeated reads don't hit the slow source. Think of it as a fast, throwaway memory in front of something slow (disk, another service, the CPU's L1). When a value is read, you check the fast copy first; if it's there, you return it. If not, you fetch it from the slow source and store it in the cache for next time.

# Why it exists / problem it solves

Slow sources — disk, network, CPU cache misses — dominate latency. Caching trades consistency for speed: instead of always reading the most-up-to-date value, you accept a short window of staleness to get a much faster read.

# How it works

Three main patterns:

**Cache-aside** (lazy loading)
The application code owns the cache. On read: check cache; miss → read source → store in cache. On write: update source; delete (or invalidate) the cache entry. No explicit write-through logic.

**Write-through**
On every write the app writes to the cache *and* the source synchronously. The cache is the source of truth for subsequent reads; the source keeps a consistent copy. Slow writes are the cost; reads are fast and consistent.

**Write-back**
On write, the cache is updated immediately and marked dirty. The source is updated later by a background flush. Faster writes; risk of losing data if the cache dies before flush.

**TTL (time-to-live)**
Cache entries expire after a set duration. Simple, predictable staleness bound, but expiry timing is independent of actual writes.

**Invalidation**
The write side actively removes the stale key from the cache. Cleanest correctness story, but the two sides must agree — distributed invalidation is where most cache bugs live.

# Trade-offs

- **Stale reads** vs. **write amplification**: cache-aside gives you fast writes but stale reads until invalidation. Write-through gives fast, consistent reads but every write is as slow as the slowest cache commit.
- **Memory cost**: cache capacity vs. hit rate. Oversized cache wastes RAM; undersized cache causes frequent misses.
- **Invalidation complexity**: local invalidation is easy; distributed invalidation (pub/sub, event bus, or per-node polling) is where correctness bugs appear.
- **Cache stampede** (thundering herd): a popular key expires, a burst of requests all miss and hit the source at once, overloading it.

# When to use

- Reads vastly outnumber writes (content sites, config, user profiles).
- Data is expensive to compute or fetch (API fan-out, aggregation, ML inference results).
- A bounded staleness window is acceptable (seconds, not microseconds).
- You can measure hit ratio and it exceeds your break-even threshold.

# When NOT to use

- Write-heavy workloads where invalidation cost exceeds read savings.
- Strongly-consistency-sensitive data (financial balances, distributed locks) without a very short TTL and robust invalidation.
- Unpredictable, cold access patterns — cache hit rate stays low, memory is wasted.
- The dataset fits in memory anyway — just keep it in memory, skip the cache layer.

# Related notes

- `fundamentals/concurrency.md` — invalidation races are concurrency bugs.
- `system-design/concepts/queues.md` — use queues for async invalidation fan-out.
- `comparisons/databases.md` — cache + DB is not the same as a fast database.

# My own summary (written without AI)

Cache = "remember the last answer I got." Cache-aside is the default: check cache, if miss fetch source and store it. Write-through makes writes slow but reads clean; write-back is the opposite. TTL is the lazy option; explicit invalidation is the honest one. Two things always bite in practice: (1) distributed invalidation — how do five app nodes learn that key K just changed? (2) stampede — the moment a hot key expires, all traffic converges on the slow source at once. For most services: cache-aside + short TTL + single-flight guard on misses is enough.

# Open questions

- What's the right TTL for a key whose write frequency I don't know yet?
- Should I use a distributed cache (Redis) or per-node cache (Caffeine) — when does the extra network hop not pay off?
- How do I measure cache stampede severity in a real system?