---
title: SQLite Database
type: database
status: draft
confidence: medium
sources:
  - https://www.sqlite.org/docs.html
  - https://www.sqlite.org/about.html
  - https://www.sqlite.org/wal.html
tags: [databases, relational, sqlite]
created: 2026-12-23
updated: 2026-12-23
---

# SQLite

SQLite is an embedded relational database library, not a client/server system: the entire database is a single file (or a few files) accessed in-process through a C library. It is the most widely deployed database engine — present in phones, browsers, desktops, and embedded devices — and is increasingly used for local/edge server workloads.

## Types of records it stores

- **Local device/application state** — user settings, message history, offline caches, draft data, app metadata. **Hot local records** read and written in-process with microsecond latency.
- **Small service datasets at the edge** — a single-node service's users, sessions, content, or queue state that fits on one filesystem and is read-heavy.
- **Test and development databases** — disposable fixtures, integration test state, local replicas of production schemas.
- **Analytical-lite local data** — app analytics or log tables queried locally; not a warehouse.
- **Not its role** — concurrent multi-node write-heavy shared storage or multi-terabyte datasets; a network filesystem is not a substitute for a DB server.

## Main reason to choose it

**One primary reason:** zero administration and in-process simplicity — no server, no network hop, no configuration; the database is a file you can back up by copying.

Typical pairing contrast: **SQLite is the hot local/embedded store; pair it with a server RDBMS (PostgreSQL/MySQL) in the cloud for shared authoritative records, and with object storage for large blobs.** If multiple application nodes must write concurrently over a network, you need PostgreSQL/MySQL (or a replication layer like LiteFS/libSQL); SQLite is not that.

## Use cases

- Mobile apps (iOS/Android system and app storage) and desktop apps (browsers, note apps, IDEs, email clients).
- IoT/edge devices and embedded systems where no server can run.
- Local-first applications and sync engines (e.g. Turso/libSQL, LiteFS, ElectricSQL-style setups).
- Development, CI, and unit/integration tests needing fast isolated databases.
- Small read-heavy websites or internal tools with a single writer (with WAL mode).
- Browser-based apps via WebAssembly (sql.js, SQLite WASM), including offline PWAs.
- Application file formats/catalogs (e.g. many desktop tools).

## How it works

- **Storage/engine:** a single cross-platform database file with B-tree pages; optional rollback journal or WAL (write-ahead log) for durability and concurrency. Page cache in-process; `PRAGMA` settings control journal mode, synchronous level, and cache.
- **Query language:** SQL (SQLite dialect) with CTEs, window functions, JSON (JSON1 built-in), FTS5 full-text search, R-Tree spatial index, and `STRICT` tables for type enforcement; optional extensions (e.g. vector search via sqlite-vec).
- **Indexing:** B-tree tables (rowid or `WITHOUT ROWID`), B-tree indexes, partial/expression indexes, FTS5 and R-Tree virtual tables.
- **Replication/consistency:** ACID with serializable transactions; WAL allows concurrent readers with one writer at a time. No built-in network replication — LiteFS, Turso/libSQL, rqlite, or Litestream (backup streaming) add replication/backup.
- **Scaling model:** vertical only, within a single process/machine; concurrency limited by the single-writer lock. Scaling is achieved by sharding at the application layer (one DB per user/tenant) or using a distributed SQLite product.

## Strengths

- Zero-config, no server, single-file portability; public-domain license.
- Extremely reliable and heavily tested (billions of deployments).
- Very fast for local reads and small writes; no network latency.
- Excellent for tests and embedded use; tiny footprint.
- Rich enough SQL and extensions (JSON, FTS5, R-Tree) for local apps.

## Weaknesses

- Single-writer concurrency; high write contention from many threads/processes serializes.
- No built-in user management, network access, or replication (must add tooling).
- Not suitable for multi-node or large-scale concurrent OLTP.
- Limited ALTER TABLE and type affinity quirks (though STRICT tables help).
- Network/multi-process access to the same file (NFS) can corrupt or block; avoid.

## Key facts

| Fact | Detail |
|---|---|
| License / hosting | Public domain; embedded library; no managed server (Turso/libSQL and LiteFS are separate products) |
| Query language / API | SQL (SQLite dialect) via C API and language bindings; CLI shell |
| Consistency / transactions | ACID, serializable; WAL gives concurrent readers + one writer |
| Scaling model | Single node/process; vertical only; sharding by separate DB files |
| Typical records | Hot local/embedded app state, small edge-service datasets, test fixtures |
| Maturity | Released 2000; the most widely deployed database engine |

## When to choose it — and what to pair with it

- **Choose** for mobile/desktop/embedded apps, local-first software, edge caches, and tests.
- **Choose** for small services with a single writer and read-heavy traffic where a database server is overkill.
- **Do not choose** for multi-node concurrent writes, large multi-TB data, or workloads needing network access and server-side user management.
- **Pair with:** a server RDBMS for shared/authoritative data in the cloud; Litestream/LiteFS/Turso for backup and replication; object storage for files.

## Related notes

- [Relational databases README](./README.md)
- [Relational databases index](./databases.md)
- [PostgreSQL](./postgresql.md) · [MySQL](./mysql.md)
- [Key-value overview](../key-value/README.md)
