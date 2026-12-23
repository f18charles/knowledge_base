---
title: Azure Cosmos DB Database
type: database
status: draft
confidence: medium
sources:
  - https://learn.microsoft.com/en-us/azure/cosmos-db/introduction
  - https://learn.microsoft.com/en-us/azure/cosmos-db/consistency-levels
  - https://learn.microsoft.com/en-us/azure/cosmos-db/cassandra/introduction
tags: [databases, column-oriented, cosmos-db]
created: 2026-12-23
updated: 2026-12-23
---

# Azure Cosmos DB

Azure Cosmos DB is Microsoft's globally distributed, multi-model database service. It offers several APIs over one engine — NoSQL (document), MongoDB, Cassandra (wide-column), Gremlin (graph), Table (key-value), and PostgreSQL — with configurable consistency levels and turnkey multi-region replication. It is listed under column-oriented here because it is the canonical wide-column/Cassandra option in this index, while remaining multi-model.

## Types of records it stores

- **High-volume append/write operational records** (Cassandra API) — timelines, messages, device/IoT readings, activity logs, keyed by partition and clustering keys.
- **Mutable operational documents** (NoSQL/MongoDB APIs) — profiles, catalogs, orders, app state; **graph entities** via Gremlin API.
- **Hot/warm operational role:** the live globally distributed operational store. Historical/statistical analytics are pushed to Synapse/Azure Data Lake/BigQuery-class systems; Cosmos DB is not the analytics history warehouse.

## Main reason to choose it

One primary reason: **globally distributed, multi-region writes with five well-defined consistency levels and a multi-model API surface on Azure.** Teams choose it when an application must be served from multiple Azure regions with predictable low latency and a choice of consistency, and when they want document, wide-column, graph, and key-value APIs managed together. Pair with Azure SQL/PostgreSQL for strongly relational transactional records and Synapse/Fabric/Databricks for historical/statistical records.

## Use cases

- Globally distributed web/mobile apps needing local reads and writes in several regions.
- Multi-tenant SaaS with per-tenant partition keys and elastic throughput (RU/s).
- IoT/device state and telemetry with the Cassandra API.
- Personalization, session, and profile stores.
- Catalogs and content with the NoSQL API (JSON documents).
- Graph traversal workloads with the Gremlin API.
- Event-sourced operational history via the change feed.

## How it works

- **Multi-model APIs:** NoSQL (JSON documents, SQL-like query), MongoDB (wire-compatible document), Cassandra (CQL wide-column), Gremlin (graph), Table (key-value), and PostgreSQL (managed Postgres-compatible). All sit on the same globally distributed engine and consistency framework.
- **Partitioning:** containers/tables are partitioned by a partition key into logical partitions; a logical partition has a 20 GB limit; queries without a partition key fan out across partitions.
- **Consistency levels:** Strong, Bounded Staleness, Session (default), Consistent Prefix, and Eventual — chosen per account, trading latency/availability against consistency.
- **Transactions:** ACID transactions within a single logical partition (e.g., transactional batch / stored procedures for the NoSQL API); no general cross-partition transactions. Cassandra API uses per-partition atomicity and a subset of CQL (LWT support is limited — verify).
- **Throughput:** Request Units (RU/s) — provisioned (manual or autoscale), serverless, or free tier; RU cost is driven by operation type and document size.
- **Indexing:** automatic indexing of all JSON properties by default (NoSQL API), customizable via indexing policy (included/excluded paths, composite/range/spatial indexes); Cassandra API exposes primary key access patterns with secondary indexes where supported.
- **Global distribution:** turnkey replication to any number of Azure regions; multi-region writes; conflict resolution via last-writer-wins or custom merge procedures (NoSQL API, depending on mode).
- **Other features:** change feed, TTL, hierarchical partition keys, vector search, backups (PITR + periodic), Azure AD/RBAC, private endpoints, emulator.

## Strengths

- Turnkey global distribution and multi-region writes with configurable consistency.
- Multi-model APIs (document, wide-column, graph, KV) all on one managed engine.
- Comprehensive SLAs (availability, latency, throughput, consistency) backed by Azure.
- Change feed, TTL, automatic indexing, and rich server-side features.
- Deep Azure integration (Synapse link, Azure Functions, AAD, Private Link).

## Weaknesses

- RU/s cost model is hard to predict and can become expensive at scale.
- No cross-partition transactions; partition key design is critical for performance and cost.
- Cassandra API is a subset of open-source Cassandra — feature gaps (e.g., certain CQL/LWT/compaction behaviors) and different operational semantics.
- Vendor lock-in to Azure; no self-hosted deployment (emulator is dev-only).
- Queries that scan across partitions are slow; analytics requires export to analytical stores.

## Key facts

| Aspect | Detail |
|---|---|
| License / hosting | Commercial, Microsoft Azure (managed only) |
| Query language/API | NoSQL SQL-like API, MongoDB, Cassandra CQL, Gremlin, Table, PostgreSQL APIs |
| Consistency/transactions | Five consistency levels (strong → eventual); ACID within a logical partition |
| Scaling model | Global multi-region replication; partition key + RU/s throughput (autoscale/serverless) |
| Typical records | High-volume operational/event records, documents, graph entities (hot/warm) |
| Maturity | Very high usage on Azure (database service since 2017, DocumentDB lineage from 2015) |

## When to choose it — and what to pair with it

- **Choose when** you are on Azure and need global distribution, multi-region writes, predictable latency, and a consistency choice — especially with the NoSQL document or Cassandra API.
- **Choose the Cassandra API** when migrating Cassandra apps to Azure-managed without operating clusters; validate CQL feature support first.
- **Avoid** when you need cross-partition transactions, pure relational integrity, cheap petabyte analytics, or multi-cloud portability.
- **Pair** with Azure SQL/PostgreSQL for relational transactional records and Synapse/Fabric/Databricks or a columnar warehouse for historical/statistical analytics (Synapse Link can export Cosmos DB data).

## Related notes

- [Column-oriented / wide-column README](./README.md)
- [Column-oriented databases index](./databases.md)
- [Cassandra](./cassandra.md) · [Keyspaces](./keyspaces.md)
- [Relational README](../relational/README.md) — hot/warm transactional counterpart
