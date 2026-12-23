---
title: Datomic Database
type: database
status: draft
confidence: medium
sources:
  - https://docs.datomic.com/
  - https://docs.datomic.com/datomic-overview.html
  - https://github.com/cognitect-labs/datomic-free
tags: [databases, ledger, datomic]
created: 2026-12-23
updated: 2026-12-23
---

# Datomic

An immutable, time-travel database from Nubank (originally Cognitect) with a transaction log and Datalog queries — the "database as a value" model. It is ledger-adjacent: it provides complete, auditable history and temporal queries, but not cryptographic tamper evidence or a hash chain.

## Types of records it stores

- **Datoms** — the atomic fact `[entity attribute value transaction added?]`; the database is an append-only set of datoms, and "updates" are new datoms (retractions/assertions) rather than in-place mutations.
- **Transactions** — each transaction is a set of datoms associated with a transaction entity and an increasing transaction number (`basis-t`); the transaction log is the ordered history.
- **Entities** — flexible, schema-defined EAV entities (attributes with value types, cardinality, uniqueness, component semantics) — more like a graph of facts than relational rows.
- **Historical scope** — as-of, since, and full history queries reconstruct any past database value; nothing is deleted (retraction hides a fact from "now" but keeps it in history).
- **Hot role** — the current database value and indexes serve live queries through peers or the client API.
- **Warm/cold role** — the full history lives in the storage backend (transaction log + indexed segments), retained indefinitely rather than downsampled; older storage segments can be archived by the backing store, and time-travel queries read historical basis values.
- **Not hash-chained** — integrity is by immutable storage and transaction log, not cryptographic proofs; trust relies on the operator and storage.

## Main reason to choose it

Immutable, queryable history for Clojure/JVM applications: teams choose Datomic when they want every change retained automatically with time-travel queries, a single consistent database value, and Datalog/rules-based querying — without building event sourcing and audit tables themselves.

## Use cases

- Clojure/JVM applications needing full audit history by default.
- Temporal and "as-of" reporting (what did the data look like at a given time?).
- Compliance and data-lineage systems where history must be retained and queryable.
- Rules-based data processing (Datalog with logic rules) and graph-like traversals.
- Collaborative applications with versioned data and optimistic concurrency.
- Financial reference data and configuration history (ledger-adjacent, not financial ledger primitives).
- Systems replacing hand-rolled event sourcing/audit pipelines with a database-native model.

## How it works

- **Storage model** — datoms are append-only; storage backend holds the transaction log and sorted index segments; indexes include EAVT, AEVT, AVET, and VAET (entity/attribute/value/transaction orderings); the transactor applies transactions and creates new index segments.
- **Query language** — Datalog (EDN) with rules and aggregates; Pull API for tree-shaped entity results; entity API and transaction functions; Java and Clojure APIs, Client API, REST/HTTP; no SQL.
- **Transactions** — ACID; a single transactor per database serializes writes; readers see an immutable consistent snapshot at a basis `t`; transaction functions (`:db.fn/cas`, custom functions) run inside the transactor; speculative transactions (`with`) let you query a proposed change without persisting it.
- **Consistency** — serializable writes through the transactor, snapshot isolation for reads; no eventual consistency for the primary database.
- **Scaling** — reads scale horizontally across peer processes/query groups; writes are bounded by the single transactor per database; storage scales via the backing store.
- **Deployment** — Datomic Pro (self-hosted; storage in SQL databases such as PostgreSQL/MySQL/Oracle/SQL Server or DynamoDB, with peers and transactor) and Datomic Cloud (AWS-managed architecture with DynamoDB/S3/ECS-like compute); binaries are available for single-process dev use.
- **License / cost** — Nubank has made all Datomic editions free of licensing fees, with binaries released under Apache 2.0; Datomic Cloud costs only the AWS infrastructure you run.

## Strengths

- Complete history is inherent, not bolted on; time-travel and as-of queries are first-class.
- Datalog + rules + Pull API is expressive for graph-like and rule-heavy data.
- Immutability gives consistent reads ("database as a value") and simplifies concurrency reasoning.
- Now free of licensing fees with Apache 2.0 binaries; active maintenance by Nubank.

## Weaknesses

- Clojure/JVM-centric: best experience is from Clojure; Java API is usable but less idiomatic for other stacks.
- Single transactor limits write throughput; architecture is unusual to operate for teams used to mainstream DBs.
- No cryptographic tamper evidence — history is trustworthy only as far as the operator/storage is.
- Smaller talent pool and ecosystem; nontrivial indexing/query mindset shift (Datalog, schema attributes).
- Not a replacement for SQL analytics/reporting; export to a warehouse for BI.

## Key facts

| Attribute | Detail |
|---|---|
| License / hosting | Apache 2.0 binaries, free of licensing fees (Datomic Pro self-hosted; Datomic Cloud on AWS); infrastructure costs only |
| Query language / API | Datalog query (EDN), Pull API, Entity API, transaction functions; Java/Clojure/Client APIs; no SQL |
| Consistency / transactions | ACID, serializable writes via single transactor; immutable snapshot reads at a basis-t |
| Scaling model | Read scaling across peers/query groups; single transactor per database; storage in SQL/DynamoDB/S3 |
| Typical records | Datoms (EAVT facts), transactions, entities, complete history |
| Maturity | Niche but active (since 2012); maintained by Nubank; free licensing since 2023 |

## When to choose it — and what to pair with it

- **Choose** for Clojure/JVM systems where full history, temporal queries, and Datalog/rules are central.
- **Choose** when you want event-sourcing-like auditability without building it yourself and don't need cryptographic proofs.
- **Avoid** for high-write-throughput OLTP, non-JVM standard stacks, or when you need SQL/BI directly on the data.
- **Avoid** when external auditors require tamper-evidence — pair immudb/hash-chaining instead.
- **Pair with** a relational/analytics warehouse for reporting and BI exports; pair with a relational database if a subset of data needs conventional SQL access for other teams.
- **Pair with** immudb when you need cryptographic evidence anchored alongside Datomic's history.

## Related notes

- [Ledger Databases](README.md)
- [Ledger index](databases.md)
- [immudb](immudb.md), [TigerBeetle](tigerbeetle.md)
- [Relational Databases](../relational/README.md) — SQL/BI pairing
