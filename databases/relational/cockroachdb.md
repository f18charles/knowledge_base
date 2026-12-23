---
title: CockroachDB Database
type: database
status: draft
confidence: medium
sources:
  - https://www.cockroachlabs.com/docs/stable/
  - https://www.cockroachlabs.com/docs/stable/architecture/overview
  - https://www.cockroachlabs.com/docs/stable/licensing-faqs
tags: [databases, relational, cockroachdb]
created: 2026-12-23
updated: 2026-12-23
---

# CockroachDB

CockroachDB is a distributed SQL (NewSQL) database: PostgreSQL wire-compatible, horizontally scalable, and defaulting to serializable transactions with Raft-replicated ranges. It targets globally distributed OLTP that must survive region failures and place data near users. Since late 2024 it is source-available under the CockroachDB Software License (CSL), with managed CockroachDB Cloud.

## Types of records it stores

- **Globally distributed authoritative OLTP rows** — accounts, orders, payments, user profiles, inventory across regions. **Hot/warm transactional records** with strong consistency and multi-row transactions.
- **Geo-partitioned customer/tenant data** — rows pinned to a region to meet data-residency and latency requirements while staying in one logical database.
- **Recent operational history and ledgers** — transactional audit/financial rows requiring serializable correctness at multi-region scale.
- **Not its role** — large-scale analytical scans/aggregations (use a columnar warehouse; CDC to it) or sub-millisecond cache lookups.

## Main reason to choose it

**One primary reason:** it delivers PostgreSQL-style SQL and ACID (serializable) transactions with native horizontal scale-out and multi-region survival — no manual sharding and no single-primary write bottleneck.

Typical pairing contrast: **CockroachDB is the distributed hot/warm transactional system of record for multi-region or high-write-growth applications; pair it with ClickHouse/a warehouse for analytics (often via changefeeds) and Redis for caching.** If a single-region PostgreSQL primary is enough, plain PostgreSQL is cheaper and simpler; CockroachDB pays off when geo-distribution, automatic failover, and write scale are actual requirements.

## Use cases

- Multi-region SaaS platforms needing low-latency reads/writes near users with data-residency controls.
- Global payments, fintech, and ledger systems requiring serializable transactions and regional survival.
- High-write OLTP applications outgrowing a single PostgreSQL/MySQL primary.
- Retail/inventory and identity systems that cannot tolerate regional downtime.
- Applications wanting PostgreSQL compatibility (drivers, ORMs, most SQL) without shard middleware.
- On-prem/self-hosted enterprise deployments or CockroachDB Cloud (serverless/advanced).

## How it works

- **Storage/engine:** data split into contiguous key ranges, each replicated via Raft (default 3 or 5 replicas) across nodes/AZs/regions; a SQL layer above a distributed ordered key-value layer; MVCC; storage engine is Pebble (an LSM-tree store); intent-based distributed transactions.
- **Query language:** SQL with PostgreSQL wire protocol and most PostgreSQL syntax/types (PG extensions partly supported); drivers/ORMs compatible; `IMPORT`, `BACKUP`, CDC changefeeds.
- **Indexing:** B-tree secondary indexes stored as distributed key ranges; inverted indexes for JSONB/arrays; partial and expression indexes; covering indexes.
- **Replication/consistency:** serializable isolation by default (strong consistency via Raft consensus); configurable survival goals (`ZONE`/`REGION`), geo-partitioning and `REGIONAL BY ROW` table locality; leaseholder-based reads (follower reads for stale lower-latency reads).
- **Scaling model:** horizontal scale-out by adding nodes; ranges automatically split and rebalance; read/write scaling without manual sharding; multi-region with per-table locality and partition placement.

## Strengths

- Serializable transactions by default with distributed correctness guarantees.
- Native multi-region survival and geo-partitioning/data residency controls.
- PostgreSQL compatibility eases driver/ORM adoption and migration.
- Horizontal write and read scale without sharding middleware.
- Managed Cloud offering plus self-hosted enterprise; online schema changes, backup/restore, CDC.

## Weaknesses

- Higher per-operation latency than single-node databases due to Raft consensus (especially cross-region writes).
- Not fully PostgreSQL-compatible: some extensions/features differ; query performance tuning is distributed-systems tuning.
- Source-available CSL since v24.3 (not OSI open source); free self-hosted tier limited by revenue eligibility; newer releases no longer public source as of late 2026.
- Operational/maintenance cost and resource footprint (replication factor ≥3); transactions can retry under contention.
- Analytics on large scans is not its strength; joins across geo-partitioned regions can be slow.

## Key facts

| Fact | Detail |
|---|---|
| License / hosting | CockroachDB Software License (source-available; free self-hosted for orgs under $10M revenue); CockroachDB Cloud (managed); formerly BSL/Apache |
| Query language / API | SQL (PostgreSQL wire-compatible), drivers/ORMs, changefeeds |
| Consistency / transactions | Serializable ACID by default; Raft consensus; multi-region survival goals |
| Scaling model | Horizontal scale-out by adding nodes; automatic range splits/rebalancing; geo-partitioning |
| Typical records | Distributed hot/warm transactional rows, geo-partitioned tenant data, ledgers |
| Maturity | Started 2015; production-ready distributed SQL, active commercial development |

## When to choose it — and what to pair with it

- **Choose** when you need strong consistency, automatic multi-region failover, and write scale beyond a single primary, while keeping SQL/PostgreSQL compatibility.
- **Choose** when data residency or regional latency requires rows near specific geographies.
- **Do not choose** for single-region workloads a normal PostgreSQL handles, latency-sensitive single-digit-ms key lookups (cache/KV), or large analytical scans.
- **Pair with:** ClickHouse/warehouse for analytics (CDC via changefeeds); Redis/Valkey for cache; Kafka for streaming; object storage for blobs.

## Related notes

- [Relational databases README](./README.md)
- [Relational databases index](./databases.md)
- [PostgreSQL](./postgresql.md) · [TiDB](./tidb.md) · [Google Cloud Spanner](./google-cloud-spanner.md)
- [Key-value overview](../key-value/README.md)
