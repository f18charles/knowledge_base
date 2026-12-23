---
title: RavenDB Database
type: database
status: draft
confidence: medium
sources:
  - https://docs.ravendb.net/
  - https://docs.ravendb.net/6.2/indexing/
  - https://ravendb.net/
tags: [databases, document, ravendb]
created: 2026-12-23
updated: 2026-12-23
---

# RavenDB

RavenDB is a .NET-oriented document database with full ACID transactions, automatic indexing, built-in Studio tooling, and a native C# client. It stores JSON documents and exposes a REST API, with an emphasis on developer ergonomics for .NET teams.

## Types of records it stores

- **Mutable operational documents** — JSON entity documents (customers, orders, invoices, profiles), often modeled as aggregates with strong consistency needs.
- **Attachments and revisions** — binary attachments and stored document revisions for audit/history of individual records.
- **Hot/warm role:** live transactional document store for business applications. It keeps document revisions and ETL pipelines but is not the historical/analytical warehouse; analytics are exported to a columnar store or data lake.

## Main reason to choose it

One primary reason: **ACID transactions and automatic indexing with a first-class .NET developer experience, under a license many vendors find friendlier than SSPL.** Teams pick it when they want document modeling but need stronger per-database ACID guarantees and .NET-native tooling (LINQ, C# records) without MongoDB's license. Pair with SQL Server/PostgreSQL for heavily relational data and a columnar warehouse for historical/statistical records.

## Use cases

- .NET line-of-business applications needing document storage with transactions.
- Order management, invoicing, and inventory systems with rich object graphs.
- Applications wanting LINQ-based querying from C# against a document store.
- Multi-tenant SaaS with per-database isolation and embedded/self-hosted options.
- Data aggregation via ETL to SQL/warehouse targets and subscriptions.
- On-premises or air-gapped deployments requiring a licensed, support-backed database.

## How it works

- **Storage model:** JSON documents in a database (multi-database server; one database can be sharded across nodes); transactional storage engine with ACID guarantees per database; documents can carry attachments and metadata.
- **Query API:** RQL (Raven Query Language) over HTTP/REST; native C# client with LINQ and session API; clients for Node, Java, Python, Go; Studio web UI.
- **Indexing:** indexes are first-class and always updated; auto-indexes are created from query shapes, static indexes are defined with map/reduce (including multi-map and reduce for aggregations); indexes are eventually consistent with write acknowledgements until indexed (WaitForNonStaleResults configurable).
- **Transactions/consistency:** ACID transactions across multiple documents within a database; optimistic concurrency with change vectors/ETags; cluster replication is Raft-based with leader/follower writes; multi-node clusters provide high availability.
- **Scaling:** vertical scaling, read replicas for scale-out reads, sharding for horizontal scale; embedded/community editions for single-node deployment; multi-tenant via separate databases.
- **Ecosystem:** ETL RavenDB→SQL/warehouse, data subscriptions, compare-exchange, revisions, backup/restore, Snapshot backups; on-premises, Docker, and cloud images.

## Strengths

- True multi-document ACID transactions in a document database.
- Automatic indexing reduces manual index design for common queries; map/reduce supports aggregations.
- Excellent .NET/C# integration (LINQ, Studio, strong typing, session patterns).
- ETL and subscription features make it a source for external warehouse/lake pipelines.
- License (AGPL for community, commercial for enterprise) avoids SSPL concerns for many vendors.

## Weaknesses

- Smaller ecosystem and community than MongoDB or PostgreSQL; mostly .NET-centric.
- Operational knowledge (indexes, cluster, sharding) is niche; fewer third-party tools.
- Auto-indexes can proliferate; index staleness must be reasoned about.
- Not designed for massive write throughput or petabyte analytics.
- Commercial support/enterprise features require paid licensing.

## Key facts

| Aspect | Detail |
|---|---|
| License / hosting | Source-available (AGPL v3) community edition + commercial editions; self-hosted, Docker, cloud |
| Query language/API | RQL over HTTP/REST; C#/LINQ client, Java/Node/Python/Go clients; Studio UI |
| Consistency/transactions | ACID transactions per database; optimistic concurrency; asynchronous index updates |
| Scaling model | Vertical scale, read replicas, sharding; Raft-based cluster |
| Typical records | Mutable operational documents with ACID requirements (hot/warm) |
| Maturity | Established niche (since 2010); strong in .NET shops |

## When to choose it — and what to pair with it

- **Choose when** you are a .NET-heavy team wanting a document store with ACID transactions, LINQ, and low operational friction.
- **Avoid** if you need a huge community, polyglot ecosystem breadth, or massive write-scale fan-out.
- **Pair** with PostgreSQL/SQL Server for relational and reporting workloads and ClickHouse/BigQuery/Snowflake for historical/statistical records via RavenDB ETL.
- **License check:** AGPL community edition obligations differ from commercial editions; confirm before embedding in distributed products.

## Related notes

- [Document databases README](./README.md)
- [Document databases index](./databases.md)
- [MongoDB](./mongodb.md) · [Couchbase](./couchbase.md)
- [Relational README](../relational/README.md) — transactional/relational counterpart
- [Column-oriented README](../column-oriented/README.md) — analytics history layer
