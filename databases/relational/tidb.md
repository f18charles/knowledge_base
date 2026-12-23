---
title: TiDB Database
type: database
status: draft
confidence: medium
sources:
  - https://docs.pingcap.com/tidb/stable/overview
  - https://docs.pingcap.com/tidb/stable/tidb-architecture
  - https://github.com/pingcap/tidb
tags: [databases, relational, tidb]
created: 2026-12-23
updated: 2026-12-23
---

# TiDB

TiDB is an open-source (Apache 2.0), MySQL-compatible distributed SQL database from PingCAP, designed for horizontal scale-out OLTP and HTAP. It separates stateless SQL compute (TiDB), a sharded transactional KV layer (TiKV, Raft + RocksDB), and a columnar replica (TiFlash) for real-time analytics. It is especially popular in China/APAC and for MySQL estates that outgrow a single primary.

## Types of records it stores

- **MySQL-compatible authoritative OLTP rows** — orders, accounts, payments, inventory, user data at high write volume. **Hot/warm transactional records** requiring multi-row ACID transactions.
- **Operational history and recent analytical data** — transactional data that is also queried for real-time stats via TiFlash (HTAP), kept fresh by Raft learners.
- **Large-scale sharded business tables** — billions of rows that exceed a single MySQL instance's capacity.
- **Not its role** — sub-millisecond cache lookups (use Redis) or long-retention raw event lake storage (use object storage/lakehouse/ClickHouse).

## Main reason to choose it

**One primary reason:** it scales MySQL workloads horizontally — transparent sharding with MySQL protocol compatibility — while keeping distributed ACID transactions and adding a columnar replica for real-time analytics on the same data.

Typical pairing contrast: **TiDB is the scale-out hot/warm transactional store for MySQL-centric teams; pair it with a warehouse/lakehouse for long-term analytics and Redis for caching.** If a single MySQL/PostgreSQL instance handles your load, don't pay the distributed-systems tax; if you need PostgreSQL compatibility, CockroachDB/PostgreSQL are better; if you need global active-active with tight latency SLOs, compare Spanner/CockroachDB.

## Use cases

- MySQL applications outgrowing a single primary (e-commerce, SaaS, gaming, fintech in APAC).
- Real-time analytics on transactional data via TiFlash (HTAP dashboards, risk checks).
- Large multi-tenant SaaS with billions of rows needing online schema changes.
- Financial/order systems needing distributed transactions with high availability across AZs.
- Migrations from MySQL sharding middleware (Vitess/ShardingSphere/MyCAT) to a unified distributed database.
- Managed deployments via TiDB Cloud.

## How it works

- **Storage/engine:** TiKV — a distributed ordered KV store of Raft groups (Regions, default 3 replicas) backed by RocksDB; TiDB stateless SQL layer; Placement Driver (PD) for metadata, timestamp oracle (TSO), and scheduling; TiFlash columnar replica using Raft learner replication; TiCDC for change data capture.
- **Query language:** MySQL protocol and dialect (drivers/ORMs work); supports CTEs, window functions, transactions; `EXPLAIN`/`EXPLAIN ANALYZE`; HTAP routing between TiKV and TiFlash.
- **Indexing:** secondary indexes stored as KV entries in TiKV; clustered primary keys (integer or `AUTO_RANDOM` to avoid hotspots); expression/prefix indexes; TiFlash columnar indexes for analytics.
- **Replication/consistency:** Raft for TiKV and TiFlash replicas; distributed transactions via Percolator-style 2PC with TSO (pessimistic and optimistic modes); snapshot isolation by default; placement rules for geo-distribution and DR.
- **Scaling model:** add TiDB nodes (SQL), TiKV nodes (storage/compute), or TiFlash nodes independently; Regions split/rebalance automatically; no manual sharding; supports multi-region/DR via placement rules and TiCDC.

## Strengths

- Horizontal scale-out with MySQL compatibility and transparent sharding.
- HTAP: TiFlash columnar replica supports real-time analytics without a separate ETL pipeline.
- Apache 2.0 open source with strong community (especially APAC) and managed TiDB Cloud.
- Online DDL, distributed backups (BR), TiCDC changefeeds, and placement rules for DR.
- Avoids MySQL tip-over point and sharding middleware complexity.

## Weaknesses

- Multi-component architecture (TiDB, TiKV, PD, TiFlash, TiCDC) is operationally complex; self-hosting needs expertise or TiDB Operator.
- Write latency can be higher than a single MySQL instance due to distributed 2PC/TSO (though TiDB optimizes with async commit/1PC).
- Some MySQL syntax/features/edge behaviors differ; not 100% MySQL drop-in for all apps.
- TiFlash adds storage/compute cost; analytics performance trails dedicated warehouses on large scans.
- Ecosystem and English-language docs/hiring are smaller than MySQL/PostgreSQL outside APAC.

## Key facts

| Fact | Detail |
|---|---|
| License / hosting | Apache 2.0 (TiDB/TiKV/TiFlash); TiDB Cloud (managed); self-hosted via TiDB Operator on Kubernetes |
| Query language / API | MySQL protocol/dialect; drivers/ORMs; TiCDC, BR backup; TiUP deployment |
| Consistency / transactions | Distributed ACID (Percolator 2PC + TSO); snapshot isolation default; Raft replication |
| Scaling model | Independent scale-out of SQL (TiDB), KV (TiKV), columnar (TiFlash) nodes; automatic Region splitting |
| Typical records | Hot/warm MySQL-compatible OLTP rows at large scale, plus HTAP-queryable operational data |
| Maturity | Founded 2015 (PingCAP); production-grade distributed SQL, active development |

## When to choose it — and what to pair with it

- **Choose** when you have a MySQL workload that needs horizontal scale, distributed transactions, and possibly real-time analytics via TiFlash.
- **Choose** when you want open-source (Apache 2.0) distributed SQL with MySQL compatibility and DR/placement rules.
- **Do not choose** for small single-node workloads, for PostgreSQL-specific feature needs (use CockroachDB/PostgreSQL), or for cache/lakehouse roles.
- **Pair with:** Redis/Valkey for cache; TiCDC → Kafka/warehouse or a lakehouse for long-term analytics; object storage for backups/blobs.

## Related notes

- [Relational databases README](./README.md)
- [Relational databases index](./databases.md)
- [MySQL](./mysql.md) · [CockroachDB](./cockroachdb.md) · [Google Cloud Spanner](./google-cloud-spanner.md)
- [Key-value overview](../key-value/README.md)
