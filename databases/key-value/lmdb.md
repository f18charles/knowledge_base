---
title: LMDB Database
type: database
status: draft
confidence: medium
sources:
  - https://www.symas.com/lmdb
  - https://lmdb.tech/doc/
  - https://github.com/LMDB/lmdb
tags: [databases, key-value, lmdb]
created: 2026-12-23
updated: 2026-12-23
---

# LMDB

LMDB (Lightning Memory-Mapped Database) is an embedded key/value store from Symas using a memory-mapped, copy-on-write B+tree. It is known for very fast reads, full ACID transactions with MVCC, and a single-writer/many-reader concurrency model with no WAL or compaction. It is used inside OpenLDAP and in read-heavy/embedded workloads.

## Types of records it stores

- **Embedded hot local KV state** — read-mostly sorted key → value data owned by one process: directory/catalog indexes, configuration databases, security/identity data (OpenLDAP), static lookup tables. The working set is the process's **hot local read data**, mapped directly from the file into memory.
- **Small-to-medium persistent datasets on one machine** — data fitting within the configured map size, with keys up to 511 bytes.
- **Not its role** — network/shared multi-writer database, write-heavy high-concurrency workloads (single writer serializes), large blob/blob-store workloads, datasets that outgrow the map size, or ad-hoc queries/analytics.

## Main reason to choose it

**One primary reason:** it gives microsecond-level reads via zero-copy memory mapping with full ACID transactions and MVCC, without WAL, compaction, or a server — ideal for embedded read-heavy lookup stores.

Typical pairing contrast: **LMDB is an embedded hot local read-oriented KV store; pair it with a real database server (PostgreSQL/MySQL) for shared multi-writer business records and with RocksDB/LevelDB when write-heavy LSM behavior is needed.** Choose LMDB for read-dominated embedded indexes; choose RocksDB for high write throughput; choose SQLite when you want SQL in an embedded file database.

## Use cases

- Backing store for OpenLDAP (its canonical user), plus identity/directory-style lookup stores.
- Embedded read-heavy lookup indexes in applications (e.g., local catalogs, knowledge indexes, config stores).
- Read-mostly edge/local stores needing ACID snapshot consistency.
- Small transactions with many concurrent readers (each reader sees a stable snapshot).
- Tools and daemons needing crash-safe local state without a WAL.
- Projects using language bindings (Python `lmdb`, Go, Rust, Node, Java) for high-performance local key-value indexing.

## How it works

- **Storage/engine:** single memory-mapped file with a copy-on-write B+tree; two alternating meta pages hold root pointers and transaction IDs; writes copy modified pages to free space (copy-on-write) and fsync meta pages on commit; old pages are reused by later transactions; no WAL and no compaction. Readers access snapshot pages lock-free.
- **Query language/API:** C API (`mdb_env_*`, `mdb_txn_*`, `mdb_get`, `mdb_put`, `mdb_cursor_*`), with bindings for many languages; named (sub-)databases; supports multiple sorted key-value entries per key via `MDB_DUPSORT`; `MDB_INTEGERKEY`/`MDB_INTEGERDUP` for integer keys.
- **Indexing:** one B+tree per database (ordered keys, bytewise or custom comparator); cursor range scans; duplicate values sorted; no secondary indexes beyond named databases/dupsort.
- **Replication/consistency:** full ACID transactions with MVCC snapshots; single writer at a time (other writers wait), many concurrent readers; durability via `mdb_env_sync`/`MDB_NOSYNC` options; only one process may open the environment for writing (read-only processes may share with `MDB_RDONLY`/locking caveats).
- **Scaling model:** single machine/single file; map size fixed at environment open (sparse file, must be sized up front) and file size can only grow by re-opening with a larger map size; no network access or built-in replication; scales reads across threads/processes, writes serialize at one writer.

## Strengths

- Extremely fast reads: memory-mapped pages, no copies, no WAL lookup.
- Full ACID with MVCC snapshots; readers never block writers and writers never block readers (except reader table slot limits).
- No WAL, no compaction, no background threads; simple crash-safe copy-on-write design.
- Compact codebase and tiny footprint; OpenLDAP Public License (permissive).
- Stable file format and predictable behavior; good for embedded directories/indexes.

## Weaknesses

- Single writer at a time; write throughput limited and long-running write transactions block all other writers.
- Map size must be configured up front; resizing requires reopening the environment; sparse-file behavior differs across filesystems (Windows/network FS caveats).
- Max key size 511 bytes by default; no built-in replication/network server; no secondary indexes or query language.
- Filesystem-dependent semantics (mmap, fsync, locking) can surprise on NFS or exotic filesystems.
- Smaller ecosystem and fewer production users than RocksDB/SQLite; niche.

## Key facts

| Fact | Detail |
|---|---|
| License / hosting | OpenLDAP Public License (BSD-like, permissive), maintained by Symas; embedded library, no hosted service |
| Query language / API | C API (`mdb_*`) with many language bindings; cursors, transactions, named databases |
| Consistency / transactions | Full ACID; MVCC snapshots; single writer + many concurrent readers; no replication |
| Scaling model | Single process/machine; read scaling via mmap; serialized writes; fixed map size |
| Typical records | Embedded hot local read-heavy sorted KV state, directory/index data, config lookups |
| Maturity | Created 2011 at Symas/OpenLDAP; stable, niche, respected for performance |

## When to choose it — and what to pair with it

- **Choose** for embedded read-heavy lookup stores, directory/identity indexes (OpenLDAP), and local caches needing ACID snapshots without WAL/compaction.
- **Choose** when memory-mapped zero-copy reads and simple crash-safe operation matter more than write concurrency.
- **Do not choose** for write-heavy or high-concurrency writer workloads (use RocksDB), relational/SQL needs (use SQLite/PostgreSQL), shared network access, or datasets that cannot fit the map size.
- **Pair with:** the host application (LDAP server, local indexer); PostgreSQL/MySQL for shared authoritative data; RocksDB/LevelDB for write-heavy embedded storage; SQLite for embedded SQL.

## Related notes

- [Key-value databases README](./README.md)
- [Key-value databases index](./databases.md)
- [RocksDB](./rocksdb.md) · [LevelDB](./leveldb.md)
- [Relational: SQLite](../relational/sqlite.md)
