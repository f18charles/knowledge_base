---
title: RocksDB Database
type: database
status: draft
confidence: medium
sources:
  - https://github.com/facebook/rocksdb/wiki
  - https://rocksdb.org/
  - https://github.com/facebook/rocksdb
tags: [databases, key-value, rocksdb]
created: 2026-12-23
updated: 2026-12-23
---

# RocksDB

RocksDB is an embeddable, LSM-tree key-value storage engine from Meta (forked from LevelDB), optimized for fast storage (SSDs/NVMe) and high write throughput. It is a library linked into a process — not a server — and is widely used as the storage engine inside other databases and stream processors (MyRocks, TiKV, Kafka Streams, Flink, MongoRocks historically, and many others).

## Types of records it stores

- **Embedded hot local KV state** — an application's or database's on-disk sorted key → value state: indexes, metadata, state stores, queues, time-series blocks, replicated log segments. In the hosting system it is usually the **hot/warm on-disk working set** behind caches and query layers.
- **Sorted key-value data with range scans** — keys stored in byte order, enabling prefix/range iteration (the basis for higher-level table/index structures in distributed DBs).
- **Write-heavy buffered state** — LSM memtable + WAL absorbs high write rates, compacted into SST files; value blobs can be separated (BlobDB) for large values.
- **Not its role** — network-accessible shared database (no server, no SQL, no multi-node replication), ad-hoc queries, or direct multi-process access to one database directory (single process owns it).

## Main reason to choose it

**One primary reason:** it is a highly tunable, production-hardened embedded LSM engine that gives storage-layer builders high write throughput, compaction control, and predictable point/range reads on SSDs without writing a storage engine.

Typical pairing contrast: **RocksDB is the embedded local KV engine beneath a database (TiKV, MyRocks, CockroachDB's Pebble sibling) or stream processor; the SQL/query layer, consensus, and network access come from the system built on top (e.g., TiDB or MySQL).** Application teams that just want a key-value store should use Redis/DynamoDB/a database, not embed RocksDB directly unless they are building storage infrastructure or a local state store.

## Use cases

- Storage engine for LSM-backed databases: MyRocks (MySQL), TiKV (TiDB), CockroachDB's Pebble is a Go fork, YugabyteDB's DocDB uses a related LSM.
- Stream processing state stores: Kafka Streams, Apache Flink, Samza checkpoints/state.
- Embedded local storage in C++/Rust/Java applications needing sorted keys, range scans, and crash recovery (via wrappers like rocksdbjni, rust-rocksdb).
- Write-ahead log / metadata / index storage in distributed systems (e.g., block/object storage metadata, message brokers).
- Caching/index layers where data exceeds RAM but must persist locally.
- Testing/benchmarking custom storage designs (db_bench).

## How it works

- **Storage/engine:** LSM-tree: writes go to a WAL and in-memory memtable (skiplist or hash variants), flushed to immutable sorted SST files; background compaction (leveled, universal, or FIFO) merges/drops obsolete versions; block-based SST format with prefix compression, bloom filters, and block cache. Column families provide independent key spaces within one DB. Optimistic/pessimistic transactions available via `TransactionDB`/`OptimisticTransactionDB`; atomic flush, checkpoints, backups.
- **Query language/API:** C++ library API (Put/Get/Delete/Merge/WriteBatch/Iterator/Transaction), plus Java (RocksDB JNI), Rust, Python, Go wrappers; no query language; iterators support seek/next/prev with prefix seeking; compaction filters and merge operators for custom semantics.
- **Indexing:** sparse index per SST block (binary-search within block); bloom filters for point lookups; no secondary indexes — key ordering is the only access path (higher layers build indexes on top).
- **Replication/consistency:** none built in — single-node embedded engine; durability via WAL (sync configurable) and atomic batches/transactions; replication/consensus is the host system's responsibility; snapshots/checkpoints for backups.
- **Scaling model:** vertical per process; scales with dataset size up to disk capacity on one node; horizontal scaling achieved by the system embedding it (sharding ranges across nodes, e.g., TiKV Regions). Tuning write amplification, compaction threads, block cache, and bloom filters is the main lever.

## Strengths

- High write throughput and good SSD/NVMe utilization via LSM design.
- Extremely tunable for diverse workloads (compaction styles, block cache, bloom filters, prefix seek, BlobDB).
- Mature, widely deployed, actively maintained by Meta with broad language bindings.
- Supports atomic batches, transactions (optimistic/pessimistic), column families, checkpoints/backups, and custom merge/compaction logic.
- Foundation for many production databases and stream processors, so its behavior is well understood at scale.

## Weaknesses

- No server, network protocol, replication, SQL, or secondary indexes — you build everything above it.
- LSM compaction causes write/space/read amplification and tail-latency spikes; tuning is complex and workload-dependent.
- Single-process ownership of a database directory; not safe for multiple processes to open the same DB concurrently.
- Key/iterator semantics are low-level (byte ordering, snapshots, manual prefix handling); upgrades can change file formats (with migration paths).
- Not a fit for teams without storage-engineering expertise.

## Key facts

| Fact | Detail |
|---|---|
| License / hosting | Apache 2.0 or GPLv2 (dual); embedded library, no hosted service |
| Query language / API | C++ API (plus Java/Rust/Python/Go wrappers); Put/Get/Delete/Iterator/WriteBatch/Transaction; no query language |
| Consistency / transactions | Atomic WriteBatch, optimistic/pessimistic transactions, snapshots; durability via WAL (configurable fsync); no replication |
| Scaling model | Single-process embedded; vertical/disk-bound; horizontal only via host system (sharding/replication above) |
| Typical records | Embedded hot/warm on-disk sorted KV state, indexes, stream-processor state, storage-engine internals |
| Maturity | Started at Facebook in 2012; industrial standard LSM engine |

## When to choose it — and what to pair with it

- **Choose** when you are building a database, storage layer, or stateful stream processor and need a battle-tested embedded LSM engine.
- **Choose** for local embedded state needing sorted keys, range scans, high write throughput, and crash recovery within one process.
- **Do not choose** as a standalone application database, when you need network access/SQL/secondary indexes/replication out of the box (use PostgreSQL/MySQL/TiDB/Redis), or without the ability to tune and operate compaction.
- **Pair with:** a consensus/query layer (TiKV/TiDB, MyRocks/MySQL, Kafka Streams/Flink); a cache in front (RocksDB block cache, Redis); blob storage for large values; monitoring for compaction and read/write amplification.

## Related notes

- [Key-value databases README](./README.md)
- [Key-value databases index](./databases.md)
- [LevelDB](./leveldb.md) · [FoundationDB](./foundationdb.md) · [LMDB](./lmdb.md)
- [Relational: TiDB](../relational/tidb.md) · [Relational: CockroachDB](../relational/cockroachdb.md)
