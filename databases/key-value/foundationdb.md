---
title: FoundationDB Database
type: database
status: draft
confidence: medium
sources:
  - https://apple.github.io/foundationdb/
  - https://apple.github.io/foundationdb/layer-concept.html
  - https://github.com/apple/foundationdb
tags: [databases, key-value, foundationdb]
created: 2026-12-23
updated: 2026-12-23
---

# FoundationDB

FoundationDB is a distributed, ordered, transactional key-value store from Apple (open-sourced in 2018, Apache 2.0). It provides strict serializable ACID transactions across a sharded, replicated cluster, with no query language or secondary indexes — its design is as a "foundation" layer on which other databases and data models (document, relational, graph, record layers) are built.

## Types of records it stores

- **Hot transactional ordered key-value state** — the low-level key → value rows backing higher-level layers (e.g., document records, tables, indexes, metadata, queues). Keys are ordered byte strings; values are opaque bytes.
- **Infrastructure/substrate data for databases and platforms** — a cluster's internal storage for layers like the Record Layer or Document Layer, index entries, task queues, and coordination state; all **hot/warm transactional records** accessed by key/range inside 5-second transactions.
- **Not its role** — direct ad-hoc user queries, SQL/joins/aggregations, large blobs (>100 KB values recommended max; 10 MB hard transaction limit), long-running analytical scans, or single-node embedded use (it is a distributed cluster).

## Main reason to choose it

**One primary reason:** it offers the strongest correctness model — external/serializable ACID transactions across arbitrarily distributed data — as a clean, scalable ordered key-value substrate that other databases can be built on without reimplementing consensus, sharding, and recovery.

Typical pairing contrast: **FoundationDB is the transactional substrate under a database layer; the developer-facing query model comes from a layer on top (Record Layer, Document Layer, or a custom model), while application data in an ordinary app belongs in PostgreSQL/MySQL or a KV like DynamoDB/Redis.** Choose it only if you are building a database/layer or need distributed multi-key transactions over ordered KV at infrastructure level; otherwise use a finished database.

## Use cases

- Building new databases/data models on a proven transactional distributed KV core (Apple's Record Layer, Document Layer, and internal services).
- Metadata stores and catalogs for large-scale storage/object systems needing multi-key transactions.
- Distributed queues, task state, and locking primitives with strict ordering.
- Multi-tenant platform state requiring strong consistency and horizontal scale-out.
- Research/experimentation with database layers (relational, graph, time-series) on a common substrate.
- Workloads needing linearizable reads and serializable transactions on commodity hardware across data centers.

## How it works

- **Storage/engine:** ordered key-value API; data split into shards managed by storage servers; transaction system uses a resolver for conflict detection (optimistic concurrency), log servers for durability, proxies for commit, and coordinators for cluster metadata (typically 5); Redwood storage engine is the default (a B-tree variant optimized for SSDs), with memory engine for testing; replication factor with `double`/`triple` redundancy modes; transactions limited to 5 seconds duration and 10 MB total.
- **Query language/API:** client libraries (C, C++, Java, Python, Go, Ruby, Node, Rust via bindings) exposing `get`, `set`, `clear`, `getRange`, atomic operations (`ADD`, `MAX`, etc.), and transaction retry loops; directory/subspace/tuple layers for key namespacing; higher-level layers add models (Document Layer = MongoDB-compatible; Record Layer = protocol buffers records).
- **Indexing:** data is ordered by key (lexicographic byte order); range reads and prefix scans via subspaces/directories; no built-in secondary indexes — layers maintain index keys as ordinary KV entries.
- **Replication/consistency:** serializable (strict serializable) ACID transactions with optimistic concurrency control and conflict detection; synchronous replication to storage replicas; automatic failover of roles when servers fail; linearizable reads; no cross-region active-active writes (asynchronous DR via backup/restore or external replication tools).
- **Scaling model:** horizontal scale-out by adding storage servers/processes; shards (key ranges) automatically split and migrate; roles (storage, log, proxy, resolver, coordinator) assigned per process; scales reads and writes with cluster size, though single-key transaction latency has budget constraints (5 s limit, resolver round trips).

## Strengths

- Strict serializable ACID transactions at distributed scale with a simple KV API.
- Automatic sharding, replication, and failover; no manual resharding.
- Clean layering architecture enables multiple data models and database products on one substrate.
- Open source (Apache 2.0), Apple-backed, and proven in Apple's production cloud services.
- Predictable behavior under failures, with strong consistency guarantees.

## Weaknesses

- Infrastructure-level product: requires a layer to be usable as an application database; no native SQL/secondary indexes/queries.
- Operational complexity: cluster roles, coordinators, process classes, maintenance modes; tuning and monitoring require expertise.
- 5-second transaction limit and 10 MB transaction size limit constrain long-running or bulk operations.
- No built-in multi-region synchronous replication/active-active writes; DR via backups/async tooling.
- Smaller community, documentation, and talent pool than mainstream databases; Apple-centric ecosystem.

## Key facts

| Fact | Detail |
|---|---|
| License / hosting | Apache 2.0 (Apple); self-hosted/distributed cluster; no first-party managed cloud service |
| Query language / API | Ordered KV client API (get/set/getRange/atomic ops/transactions) in multiple languages; layers add models (Document Layer, Record Layer) |
| Consistency / transactions | Strict serializable ACID; optimistic concurrency with resolver; 5-second and 10 MB transaction limits |
| Scaling model | Horizontal scale-out of storage/log/proxy/resolver processes; automatic sharding and rebalancing |
| Typical records | Hot transactional low-level ordered KV state/substrate rows behind higher-level layers |
| Maturity | Developed at Apple from 2009; open-sourced 2018; runs Apple production infrastructure |

## When to choose it — and what to pair with it

- **Choose** when you are building a database/data layer and need a proven strongly consistent distributed transactional KV substrate.
- **Choose** for infrastructure metadata/state needing serializable multi-key transactions and ordered ranges at scale.
- **Do not choose** as an out-of-the-box application database (no SQL/secondary indexes), for single-node/embedded use, for cross-region active-active writes, or for analytics/large blobs.
- **Pair with:** a layer (Record Layer, Document Layer, or custom) for the data model; a separate analytics store (ClickHouse/warehouse); object storage for blobs; Kafka for streams.

## Related notes

- [Key-value databases README](./README.md)
- [Key-value databases index](./databases.md)
- [RocksDB](./rocksdb.md) · [etcd](./etcd.md) · [Amazon DynamoDB](./dynamodb.md)
- [Relational databases README](../relational/README.md)
