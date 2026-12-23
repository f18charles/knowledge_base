# In-Memory Databases

Primary data resides in **RAM**, with optional persistence (snapshots/AOF) to disk. Access latency is microsecond-level and throughput is measured in hundreds of thousands to millions of operations per second.

## Typical scenarios

- Caching and session storage
- Leaderboards, counters, rate limiting
- Real-time analytics and feature serving
- Hot working sets and queues
- Low-latency trading/risk state, gaming state

## Strengths

- **Extremely low latency** — microsecond reads, sub-millisecond writes; no disk I/O on the hot path.
- **Millions of operations per second** — well suited to high-concurrency real-time workloads.
- **Rich in-memory data structures** — hashes, sorted sets, streams, pub/sub, Lua functions often come built in.
- **Simple scaling** — sharding/clustering is common (Redis Cluster, Hazelcast, Ignite) for horizontal capacity.

## Weaknesses

- **Memory cost** — capacity is limited by RAM and costs far more per GB than SSD/disk.
- **Durability risk** — pure memory stores lose data on crash/power loss unless persistence is enabled; even with AOF/RDB there can be a small loss window.
- **Eviction and cold-cache behavior** — data that doesn't fit gets evicted or must be recomputed/reloaded; cold starts hurt.
- **Operational care** — memory fragmentation, big keys, hot keys, and replication failover need attention.

## Unique characteristics

**"Memory is the database."** It trades memory cost for extreme speed. Ideal when data can be recomputed/reloaded and the response must be extremely fast; often used as a cache or hot-state layer in front of a durable system of record.

## When to use / avoid

- **Use** for caching, sessions, real-time counters/leaderboards, rate limiting, pub/sub, and ephemeral state.
- **Avoid** as the only copy of critical data unless you accept durability trade-offs; not for datasets much larger than RAM or heavy analytical scans.

## Related

- `databases/in-memory/databases.md` — in-memory databases in active use.
- `databases/key-value/README.md` — overlap for Redis/Valkey-style stores.
- `databases/time-series/README.md` — some TSDBs keep recent data in memory.
