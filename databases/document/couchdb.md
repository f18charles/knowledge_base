---
title: Apache CouchDB Database
type: database
status: draft
confidence: medium
sources:
  - https://docs.couchdb.org/en/stable/
  - https://docs.couchdb.org/en/stable/replication/intro.html
  - https://docs.couchdb.org/en/stable/api/basics.html
tags: [databases, document, couchdb]
created: 2026-12-23
updated: 2026-12-23
---

# Apache CouchDB

Apache CouchDB is a document database with a REST/HTTP JSON API and a multi-master replication protocol designed around offline-first synchronization. It is an Apache Software Foundation project under Apache 2.0.

## Types of records it stores

- **Mutable operational documents** — JSON application records such as user data, notes, contacts, forms, and content items, updated through REST.
- **Offline/replicated device records** — documents on phones or edge devices (often via PouchDB) that sync to a central CouchDB and may be edited concurrently.
- **Attachments** — binary files attached to documents and replicated with them.
- **Hot/warm role:** current operational documents in live sync; not a historical analytics store, and not designed for very high single-node write throughput.

## Main reason to choose it

One primary reason: **multi-master replication with conflict handling and a plain HTTP/JSON API**, making it the pragmatic choice for offline-first apps and distributed sync topologies. Pair it with PostgreSQL for transactional/relational records and a columnar store for analytics; CouchDB handles synced operational documents.

## Use cases

- Offline-first mobile and desktop apps syncing via PouchDB/CouchDB replication.
- Multi-site or edge deployments that accept writes in several locations and reconcile later.
- Content management and publishing with document attachments.
- Field data collection apps that work disconnected and sync opportunistically.
- Small-to-medium applications wanting an HTTP-native, schema-flexible store.
- Personal data stores and local-first apps.

## How it works

- **Storage model:** append-only B-tree files; every update creates a new document revision with a `_rev` token and MVCC snapshot reads; compaction reclaims old revision bodies.
- **Query API:** REST over HTTP with JSON; documents addressed by `/{db}/{doc_id}`; bulk operations (`_bulk_docs`), changes feed (`_changes`), attachments API.
- **Indexing:** MapReduce views (JavaScript design documents, incrementally updated on read/update) and Mango indexes for declarative JSON queries (`_find`); no generic ad-hoc query without an index.
- **Replication:** replicator pulls/pushes between any two databases (one-shot or continuous), tracks checkpointed sequence IDs, and replicates documents, attachments, and design documents; multi-master writes can diverge.
- **Consistency:** per-document atomicity only (no multi-document transactions); replication is eventually consistent; deterministic conflict winner by revision order, losers retained as `_conflicts` for application resolution.
- **Scaling:** clustered since 2.0 with sharded databases (`q` shards, `n` replicas) and a cluster coordinator; scale-out is modest compared with Cassandra-class systems; one logical database is spread across cluster nodes.
- **Operations:** single package on Linux/Windows/Docker; Fauxton web admin UI; replication to/from compatible endpoints.

## Strengths

- Best-in-class built-in multi-master replication and conflict visibility.
- Simple, uniform HTTP/JSON API accessible from any language.
- Offline-first heritage with PouchDB on devices.
- Append-only MVCC design gives consistent snapshots and crash safety.
- Apache 2.0 license and straightforward single-binary deployment.

## Weaknesses

- Conflict resolution is manual application work; no automatic merge.
- No multi-document ACID transactions.
- Query flexibility depends on pre-defined views/Mango indexes; ad-hoc aggregations are weak.
- Write throughput and cluster scale are far below wide-column stores.
- Smaller ecosystem and fewer managed offerings than MongoDB.
- GETs of views can be expensive on large datasets; compaction and revision handling need attention.

## Key facts

| Aspect | Detail |
|---|---|
| License / hosting | Apache 2.0 (Apache Software Foundation); self-hosted, some hosted providers |
| Query language/API | REST/HTTP JSON API; Mango `_find`; MapReduce views; `_changes` feed |
| Consistency/transactions | Per-document atomic; MVCC; multi-master eventual consistency with explicit conflicts |
| Scaling model | Sharded/replicated cluster since 2.0; multi-master replication across databases |
| Typical records | Mutable operational JSON documents + attachments; offline-synced records |
| Maturity | Stable, long-lived project (since 2005; Apache top-level since 2008); niche |

## When to choose it — and what to pair with it

- **Choose when** offline-first sync, multi-master replication, or a pure HTTP/JSON API is the deciding requirement.
- **Avoid** for high write throughput, multi-document transactions, or rich ad-hoc analytics.
- **Pair** with PostgreSQL as the transactional/relational system of record and ClickHouse/BigQuery for historical/statistical records; CouchDB handles synced operational documents and edge/mobile state.

## Related notes

- [Document databases README](./README.md)
- [Document databases index](./databases.md)
- [MongoDB](./mongodb.md) · [Couchbase](./couchbase.md)
- [Relational README](../relational/README.md) — transactional counterpart
- [Column-oriented README](../column-oriented/README.md) — analytics history layer
