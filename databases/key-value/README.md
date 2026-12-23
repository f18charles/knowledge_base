# Key-Value Databases

Data exists as **key → value pairs**, where keys are unique identifiers and values can be simple scalars or opaque/complex structures. Essentially a distributed hash table with a very small query surface.

## Typical scenarios

- Session storage and shopping carts
- Caching layers in front of slower stores
- Device state, feature flags, counters
- Real-time recommendations and user state
- Service discovery/coordination (e.g. etcd)

## Types of records

Key-value stores hold **hot, small, keyed records** — they are the fastest layer, not the system of record:

- **Hot state** — sessions, carts, tokens, counters, device state, feature flags, rate-limit keys, control-plane config (etcd). Tiny values with TTLs, accessed by key on nearly every request.
- **Cache/derived data** — copies of data owned by a slower store (PostgreSQL/MySQL); disposable and rebuildable, typically warm at most.
- **Embedded local state** — RocksDB/LevelDB/LMDB hold a process's hot/warm local sorted KV state; Aerospike holds hot keyed operational records on RAM index + SSD; DynamoDB holds hot operational records at AWS scale.
- **Cold or analytical history is not their job** — long-retention records belong in a columnar store/warehouse or object storage, with the authoritative transactional rows in a relational database.
- **Durability caveat** — most KV stores (Redis/Valkey, caches) trade durability for latency; losing the store must not lose the business truth.

Detailed per-database notes live in the `key-value/<db>.md` files listed in [`databases.md`](./databases.md).

## Strengths

- **Extremely low latency** — single-digit millisecond or even microsecond reads/writes.
- **Simple and easy to scale** — horizontal scaling is natural; can serve millions of requests per second.
- **Simple model** — no query planner or join overhead; easy to reason about partitions and throughput.

## Weaknesses

- **No join capability** — complex queries must be handled in the application layer.
- **Limited query capability** — mostly get/put/delete by key; range queries and conditional filtering are weak or limited to key ordering.
- **Data modeling around access patterns** — you must know how you'll read data up front; changing access patterns often means duplicating data.
- **Value opacity** — most stores don't index inside values; whole value is read/written.

## Unique characteristics

**Extreme speed and simplicity.** It doesn't care what the data means, only that "you give me a key and I'll return the value." Ideal when lookup-by-ID is the only access pattern, or as a cache/hot-state layer in front of another database.

## When to use / avoid

- **Use** for caches, sessions, counters, high-throughput ID lookups, and ephemeral state.
- **Avoid** when you need ad-hoc queries, joins, aggregations, or rich secondary indexes over values.

## Related

- `databases/key-value/databases.md` — key-value stores in active use.
- `databases/in-memory/README.md` — memory-resident stores (many key-value products overlap).
- `databases/document/README.md` — stores that index inside the value.
