---
title: MongoDB Database
type: database
status: draft
confidence: medium
sources:
  - https://www.mongodb.com/docs/manual/
  - https://www.mongodb.com/docs/manual/transactions/
  - https://www.mongodb.com/legal/licensing/server-side-public-license
tags: [databases, document, mongodb]
created: 2026-12-23
updated: 2026-12-23
---

# MongoDB

MongoDB is the default general-purpose document database. It stores JSON-like BSON documents in collections, with flexible per-document fields backed by secondary indexes, an aggregation pipeline, multi-document transactions, replica sets, and built-in sharding.

## Types of records it stores

- **Current, mutable operational entities** — user profiles, product catalogs, CMS content, customer accounts, orders, app configuration, and session/state objects.
- **Self-contained aggregates** — each document carries its sub-objects and arrays (addresses, line items, preferences, tags), so an entity is usually read and updated as a unit.
- **Hot/warm role:** the live system of record for application state (OLTP-style document workload). It is not a historical/statistical store; analytics history is normally copied to a columnar engine or warehouse.

## Main reason to choose it

One primary reason: **a flexible document model with database-grade indexing, transactions, and horizontal scaling out of the box.** Teams pick it when entities are hierarchical, read as a unit, and evolve faster than a relational migration cadence, while still wanting secondary indexes, aggregation, and ACID transactions. Typical pairing: PostgreSQL for strongly relational or ledger data, ClickHouse/BigQuery for historical/statistical records; MongoDB stays the hot operational store.

## Use cases

- Content management and product catalogs with variable attributes.
- User profiles, personalization, and preferences stored as one document.
- General-purpose web/mobile application backends and internal tools.
- Event/activity documents and operational logs with TTL expiry.
- Storing third-party or scraped JSON payloads whose shape varies per source.
- Real-time operational reporting via the aggregation pipeline or `$lookup`.
- Vector/semantic search next to operational data (Atlas Vector Search).

## How it works

- **Storage engine:** WiredTiger (B-tree, not LSM), document-level concurrency with MVCC snapshot isolation, compression (snappy/zstd), write-ahead journal and periodic checkpoints.
- **Query language/API:** MongoDB Query Language (`find`, update operators, aggregation pipeline with `$match`, `$group`, `$lookup`, `$merge`), `mongosh`, and official drivers for most languages.
- **Indexing:** B-tree secondary indexes on fields; compound, multikey (array) indexes, unique, TTL, partial, sparse, wildcard, text, and geospatial (`2dsphere`); Atlas Search (Lucene-based) on Atlas.
- **Replication/consistency:** replica sets with a single primary and Raft-derived consensus; tunable write concern (`w: majority`) and read concern (`local`, `majority`, `snapshot`), causal consistency via sessions.
- **Transactions:** multi-document ACID transactions since 4.0 (replica sets) and 4.2 (sharded clusters) with snapshot isolation; transactions have a default 60-second limit.
- **Scaling:** sharding through `mongos` routers, config servers, and a shard key (ranged, hashed, or zoned) with automatic balancing; vertical scaling and replica-set read scaling first.
- **Operations:** managed MongoDB Atlas (AWS/Azure/GCP) or self-hosted; backup, monitoring, and encryption at rest/in transit in both.

## Strengths

- Flexible schema with optional JSON Schema validation for guardrails.
- Natural mapping of nested/hierarchical entities; no joins needed for one-aggregate reads.
- Rich index and query surface: secondary, text, geospatial, TTL, aggregation, change streams.
- Mature multi-document transactions, sharding, and multi-region managed deployment.
- Largest document-DB ecosystem, tooling, documentation, and talent pool.

## Weaknesses

- Server is under the **SSPL**, which is not OSI-approved; a concern for vendors offering it as a service.
- Multi-document transactions are more limited and slower than RDBMS transactions; document model must respect the 16 MB document limit.
- Joins (`$lookup`) are weak compared with SQL; schema drift is real without validation discipline.
- Denormalization duplicates data and requires application-level consistency.
- Analytics over large historical datasets is not its job.

## Key facts

| Aspect | Detail |
|---|---|
| License / hosting | SSPL for community server; commercial Atlas (multi-cloud) and Enterprise Advanced |
| Query language/API | MQL + aggregation pipeline; drivers, `mongosh`, REST/Data API on Atlas |
| Consistency/transactions | Majority write concern, tunable read concern; multi-document ACID since 4.0 |
| Scaling model | Replica sets + sharding (mongos, shard key, balancer) |
| Typical records | Mutable operational documents/entities (hot/warm) |
| Maturity | Very high; dominant document DB, first released 2009 |

## When to choose it — and what to pair with it

- **Choose when** entities are document-shaped, schemas change often, and you need a proven general-purpose operational store with sharding and transactions.
- **Choose Atlas when** you want managed multi-cloud operations and built-in search/vector search.
- **Avoid or pair** for cross-entity relational integrity and multi-row accounting (PostgreSQL), and for heavy historical analytics (ClickHouse, BigQuery, Snowflake) fed from MongoDB via CDC or the aggregation pipeline.
- **Mind the license** if you plan to redistribute or offer MongoDB itself as a service; SSPL obligations differ from Apache 2.0.

## Related notes

- [Document databases README](./README.md)
- [Document databases index](./databases.md)
- [Couchbase](./couchbase.md) · [FerretDB](./ferretdb.md)
- [Relational README](../relational/README.md) — hot/warm transactional counterpart
- [Column-oriented README](../column-oriented/README.md) — historical/statistical analytics layer
