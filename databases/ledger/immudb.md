---
title: immudb Database
type: database
status: draft
confidence: medium
sources:
  - https://docs.immudb.io/
  - https://github.com/codenotary/immudb
  - https://docs.immudb.io/master/develop/sql/
tags: [databases, ledger, immudb]
created: 2026-12-23
updated: 2026-12-23
---

# immudb

An open-source immutable database from Codenotary where every write is cryptographically verifiable. It is the most established open-source "ledger database" option: a tamper-evident, append-only store with key-value and SQL APIs, client-side verification, and Merkle-tree proofs.

## Types of records it stores

- **Immutable transactions** — every `Set`/SQL write creates a transaction containing one or more key-value entries; transactions are sequenced and never modified or deleted.
- **Key-value records** — keys map to values with full revision history; `Get` returns the latest value, historical values are addressable by transaction/index.
- **SQL records** — typed tables with rows, indexes, and time-travel queries (`HISTORY`, `SINCE`, `BEFORE`); rows are stored as versioned entries, not updated in place.
- **Hot role** — active transaction log, in-memory index, and latest-value storage serve normal reads and writes.
- **Warm/cold role** — the append-only transaction log is the historical evidence: all past revisions and proofs remain readable; backups and replication retain the full log rather than downsampling it.
- **Proofs** — each transaction's digest is inserted into an append-only Merkle tree; clients receive inclusion and consistency proofs to verify records offline against a trusted root.

## Main reason to choose it

Tamper-evident audit records without a blockchain: teams need cryptographic proof that records weren't altered, and immudb delivers it with a normal database API (key-value/SQL) instead of a distributed ledger network.

## Use cases

- Audit trails and compliance/regulatory evidence (finance, healthcare, legal).
- Software supply chain and build artifact integrity.
- Tamper-evident configuration and access logs.
- Document/record notarization and e-signature evidence.
- Financial or billing event logs that must be provably unaltered.
- Zero-trust application data where clients verify responses end-to-end.
- Internal ledgers where a full blockchain's consensus/network overhead is unnecessary.

## How it works

- **Storage model** — append-only transaction log plus an index; each transaction header is linked/chained into an authenticated data structure and its entries are hashed into a Merkle tree; a database root/digest identifies the state at a given transaction.
- **API / query** — gRPC key-value API (`Set`, `Get`, `GetAll`, `History`, `VerifiableSet`, `VerifiableGet`, `TxScan`), SQL over PostgreSQL wire protocol (tables, indexes, `HISTORY`/`SINCE`/`BEFORE`), REST gateway (immugw); official clients for Go, Java, Python, Node.js, .NET, and others.
- **Verification** — clients keep a trusted state (root/digest) and verify inclusion proofs returned with verified reads, or use consistency proofs/`CurrentState` to detect tampering or rollback; server-side audit tooling can verify the whole log.
- **Indexing** — key index and SQL indexes for query; history is indexed by transaction sequence; Merkle tree enables logarithmic-size proofs.
- **Consistency** — ACID single-node transactions with serializable snapshot isolation; replication (primary/replica, sync or async) with replication of the transaction log.
- **Scaling / retention** — single-node vertical scaling plus read replicas; immutable log grows indefinitely (no TTL/downsampling by design; archival/compaction strategies are external).
- **Deployment** — standalone server, embedded library mode, Docker/Kubernetes; managed/cloud and enterprise offerings from Codenotary.
- **License** — recent releases under BUSL-1.1 (production use allowed but not offering immudb as a hosted database-as-a-service; converts to Apache 2.0 four years after each release); older releases are Apache 2.0.

## Strengths

- Cryptographic tamper evidence with client-side verification; no blockchain network needed.
- Both key-value and SQL APIs with full history queries in one database.
- Simple deployment (single binary/library) and a straightforward verification model.
- Active open-source project with commercial backing and managed options.

## Weaknesses

- Immutability means no deletes/updates in place; the log grows forever, so storage planning and archival are required.
- Not a distributed consensus ledger: relies on the server/operator being honest (verification detects tampering, it does not prevent it on the server).
- License changed to BUSL-1.1 for recent versions — check terms for hosted/commercial use.
- Smaller ecosystem and SQL surface than general-purpose databases; limited joins/analytics.
- Replication and HA are simpler than in mainstream distributed DBs.

## Key facts

| Attribute | Detail |
|---|---|
| License / hosting | BUSL-1.1 for recent releases (converts to Apache 2.0 after 4 years); older releases Apache 2.0; self-hosted, embedded, Codenotary commercial/cloud |
| Query language / API | Key-value gRPC API, SQL (PostgreSQL wire), REST gateway; verifiable clients |
| Consistency / transactions | ACID transactions with serializable snapshot isolation; primary/replica replication (sync/async) |
| Scaling model | Vertical single node + read replicas; log grows append-only |
| Typical records | Immutable key-value entries and versioned SQL rows; audit/transaction records |
| Maturity | Established OSS immutable DB (v1.0 in 2020); leading open-source ledger database option |

## When to choose it — and what to pair with it

- **Choose** when you need tamper-evident audit records or verifiable history without running a blockchain.
- **Choose** when clients must verify data integrity independently (zero-trust/audit scenarios).
- **Avoid** when you need mutable business data, frequent deletes/GDPR erasure, or huge analytical scans.
- **Avoid** when you need multi-party consensus among mutually distrusting organizations — use a permissioned blockchain (Hyperledger Fabric, Corda).
- **Pair with** a relational/OLTP database as the system of record, writing hashes or audit events into immudb; pair with object storage for large documents referenced by immudb keys.
- **Pair with** a SIEM/log pipeline for operational monitoring of audit events.

## Related notes

- [Ledger Databases](README.md)
- [Ledger index](databases.md)
- [Hyperledger Fabric](hyperledger-fabric.md), [Amazon QLDB](qldb.md)
- [Relational Databases](../relational/README.md) — system-of-record and audit-table pairing
