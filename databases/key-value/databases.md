# Key-Value Databases in Use

Index of key-value stores covered in this knowledge base. Many products overlap with in-memory or wide-column categories; each database has a detailed profile in its own file.

## Index

| Database | Records stored | Main reason to choose it | License / hosting | Status |
|---|---|---|---|---|
| [Redis](./redis.md) | Hot cache/session/counter/queue state with TTL | Sub-ms latency with rich in-memory data structures and TTL | Source-available (RSALv2/SSPLv1 since 7.4; AGPLv3 option in Redis 8) + managed | Extremely widely used |
| [Valkey](./valkey.md) | Hot cache/session/counter/queue state with TTL | BSD-3, Linux Foundation drop-in Redis replacement | Open source (BSD-3) + managed (ElastiCache/Memorystore) | Growing fast |
| [Amazon DynamoDB](./dynamodb.md) | Hot operational keyed records (sessions, carts, device/player state) | Serverless, fully managed key-value at any scale with predictable latency | Commercial AWS managed service | Very widely used |
| [etcd](./etcd.md) | Hot small strongly-consistent control-plane config/state, locks/leases | Linearizable Raft KV with watches for cluster coordination | Open source (Apache 2.0), CNCF graduated | Critical infrastructure |
| [RocksDB](./rocksdb.md) | Embedded hot/warm local on-disk sorted KV state | Tunable embedded LSM engine for high write throughput inside other systems | Open source (Apache 2.0 / GPLv2); embedded library | Widely embedded |
| [LevelDB](./leveldb.md) | Embedded hot/warm local sorted KV state (small single-process apps) | Tiny, simple embedded LSM library for lightweight local storage | Open source (BSD-3); embedded library | Stable / legacy-ish |
| [LMDB](./lmdb.md) | Embedded hot local read-heavy sorted KV state | Memory-mapped zero-copy reads with ACID MVCC and no WAL/compaction | Open source (OpenLDAP Public License); embedded library | Niche but respected |
| [Aerospike](./aerospike.md) | Hot large-scale keyed operational records (profiles, device state, counters) | RAM index + SSD data for predictable low latency at TB scale | AGPLv3 Community Edition + commercial; Aerospike Cloud | Niche, high performance |
| [FoundationDB](./foundationdb.md) | Hot transactional ordered KV substrate behind higher-level layers | Strict serializable ACID distributed KV as a foundation for layers | Open source (Apache 2.0); self-hosted | Niche / infrastructure-level |

## How to choose (short)

- Cache/session/hot state: **Redis** (or **Valkey** for BSD/open licensing).
- Serverless AWS key-value at scale: **DynamoDB**.
- Kubernetes/control-plane coordination: **etcd**.
- Embedded inside an app or storage engine: **RocksDB** (write-heavy, production engine), **LevelDB** (minimal/lightweight), **LMDB** (read-heavy, mmap), **FoundationDB** (transactional distributed substrate for layers).
- Huge keyed datasets with predictable low latency: **Aerospike**.
- Key-value stores are hot layers, not systems of record: pair them with a relational database for authoritative data and a columnar store for analytics.
