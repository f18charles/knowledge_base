---
title: Amazon QLDB Database
type: database
status: draft
confidence: medium
sources:
  - https://docs.aws.amazon.com/qldb/latest/developerguide/what-is.html
  - https://docs.aws.amazon.com/qldb/latest/developerguide/ledger-structure.html
  - https://docs.aws.amazon.com/qldb/latest/developerguide/what-is.overview.html
tags: [databases, ledger, qldb]
created: 2026-12-23
updated: 2026-12-23
---

# Amazon QLDB

Amazon Quantum Ledger Database was a fully managed AWS ledger database with a hash-chained, append-only journal and verifiable history. **It is deprecated and out of support**: AWS closed it to new customers in 2024, ended support on 31 July 2025, and ledger data was deleted after end of support. It remains relevant only for understanding legacy architectures and migration planning.

## Types of records it stores

- **Documents** — tables held Amazon Ion documents (JSON-like with typed values) that were updated in place from the application's perspective, while every revision was retained in the journal.
- **Journal entries** — the authoritative, append-only record of every change: data entries (revisions) and metadata entries, each with a sequence number and hash.
- **Hash chain** — each journal block contained entries and chained to the previous block by SHA-256 hash, with a Merkle tree digest over entries so history could be verified cryptographically.
- **Indexes** — index history and current index state stored in the journal as well, so index changes were also auditable.
- **Hot role** — current tables and indexes served PartiQL queries and transactions.
- **Warm/cold role** — the journal retained the full revision history as the evidence log (no downsampling); the service managed storage and compaction internally. After end of support, all ledger data was deleted by AWS.

## Main reason to choose it

Managed hash-chained ledger on AWS — and explicitly **not** a choice for new work. Previously teams chose it for a serverless, verifiable audit/ledger app integrated with IAM and AWS services; today the only reason to engage with QLDB is migrating away from it.

## Use cases

- **Historical only** — existing applications built on QLDB before its deprecation.
- Migration source to Amazon Aurora PostgreSQL (AWS's documented migration path) with an append-only/audit pattern.
- Legacy audit/compliance applications needing replacement before data deletion.
- Reference for designing hash-chained audit journals in other systems.
- Evaluating alternatives (immudb, Aurora audit tables) for former QLDB requirements.
- Do **not** start new projects on QLDB; new ledgers cannot be created.

## How it works

- **Model** — ledgers contained tables of Ion documents; applications used PartiQL (SQL-compatible query language) for `SELECT`, `INSERT`, `UPDATE`, `DELETE`; `history()` and `metadata` functions exposed revision chains; no joins across ledgers.
- **Journal / verifiability** — every transaction committed atomically appended entries to the journal; journal blocks were hash-chained and Merkle-tree structured; `GetDigest` + `GetRevision` + `GetBlock` APIs let clients verify document revisions against the digest.
- **Transactions** — ACID transactions with optimistic concurrency control (OCC); conflicting concurrent updates caused `OccConflictException` and application retries; serializable isolation within a ledger.
- **Indexing** — user-defined indexes on table fields; index creation/updates were themselves journaled; query performance depended on indexed fields.
- **Scaling / availability** — fully serverless, managed by AWS per region; on-demand capacity with IAM-based access; no self-hosted option.
- **Deprecation timeline** — AWS announced discontinuation in 2024 and closed new customer access; end of support was 31 July 2025; existing customers were able to use the service until then, and AWS recommended migrating to Aurora PostgreSQL (with immutable/audit patterns) or other AWS services. Ledger data was deleted after end of support.
- **License** — commercial, AWS-managed only (never open source).

## Strengths

- Fully managed, serverless, no infrastructure to operate.
- Built-in cryptographic verification of document revision history (hash-chained journal + Merkle tree digest).
- PartiQL and AWS IAM integration made it approachable for AWS-native teams.
- ACID transactions with clear OCC semantics.

## Weaknesses

- **Deprecated and out of support** — data deleted after 31 July 2025; unusable for new projects.
- Service-specific API and query language (PartiQL) with limited joins/analytics; no SQL ecosystem tooling.
- Vendor lock-in to AWS with no self-hosted or multi-cloud option.
- Limited query flexibility and scalability for high-throughput or large analytical workloads.

## Key facts

| Attribute | Detail |
|---|---|
| License / hosting | Commercial, AWS-managed only; **deprecated** — closed to new customers 2024, end of support 31 July 2025 |
| Query language / API | PartiQL (SQL-compatible over Ion documents); QLDB API (journal/verification APIs) |
| Consistency / transactions | ACID with optimistic concurrency control (OCC); serializable isolation per ledger |
| Scaling model | Serverless managed per region; no self-hosting; per-ledger limits |
| Typical records | Ion documents and revisions, hash-chained journal blocks, index entries |
| Maturity | Deprecated/discontinued; not viable for new work |

## When to choose it — and what to pair with it

- **Do not choose QLDB** for new projects; it is out of support and data is gone.
- **If migrating** — move to Amazon Aurora PostgreSQL with an append-only/audit-table and hash-chain pattern for audit evidence, and pair with S3/Object Lock for immutable archival.
- **If you need an active ledger DB** — use immudb (tamper-evident audit), TigerBeetle (double-entry financial ledger), or Hyperledger Fabric/Corda (multi-party consortium).
- **Pair** the replacement relational store with an audit/event pipeline (Kafka, CloudTrail) and a verifiable log if cryptographic evidence is required.
- **Avoid** re-implementing QLDB's OCC/PartiQL specifics unless migrating existing code; model new systems directly on relational tables + immutable history.

## Related notes

- [Ledger Databases](README.md)
- [Ledger index](databases.md)
- [immudb](immudb.md), [TigerBeetle](tigerbeetle.md)
- [Relational Databases](../relational/README.md) — Aurora PostgreSQL migration target and audit-table pattern
