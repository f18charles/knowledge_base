# In-Memory Databases

Primary data resides in **RAM**, with optional persistence (snapshots/AOF) to disk. Access latency is microsecond-level and throughput is measured in hundreds of thousands to millions of operations per second.

## Types of records

- **Cache entries** — key → value/blob or serialized object with a TTL, evictable under LRU/LFU policies.
- **Sessions and ephemeral app state** — user sessions, auth tokens, carts, feature flags, rate-limit counters.
- **Rich data-structure records** — hashes, sets, sorted sets (leaderboards), streams, queues, pub/sub messages, locks/atomic counters (Redis, Valkey, Dragonfly, Hazelcast, Ignite).
- **Data-grid entries and SQL rows** — distributed maps/caches and, in grids like Ignite or in-memory RDBMSs like HANA/TimesTen, relational tables held for fast transactional access.
- **Hot/warm/cold role:** in-memory stores are the **hot tier** — volatile, recomputable or reloadable records kept for microsecond access. RAM is the primary store; disk persistence (RDB/AOF snapshots, WAL, checkpoints, native persistence) is a recovery aid, not the normal access path. **Warm** data appears only in hybrid designs (e.g., native persistence where the dataset exceeds RAM, or HANA data tiering); **cold** data belongs in the durable database, warehouse, or object storage in front of which the in-memory store sits.

Detailed per-database notes live in `<db>.md` files listed in `databases.md` (Redis and Valkey are documented in `../key-value/`).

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
