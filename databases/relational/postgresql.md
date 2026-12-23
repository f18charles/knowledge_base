---
title: PostgreSQL Database
type: database
status: draft
confidence: medium
sources:
  - https://www.postgresql.org/docs/current/
  - https://www.postgresql.org/about/
  - https://www.postgresql.org/docs/current/high-availability.html
tags: [databases, relational, postgresql]
created: 2026-12-23
updated: 2026-12-23
---

# PostgreSQL

PostgreSQL is the default open-source relational database: a single-primary, MVCC, SQL database with a permissive license, a huge extension ecosystem, and managed offerings from every major cloud. It is the reference choice for new transactional systems that need integrity, joins, and room to grow.

## Types of records it stores

- **Authoritative current business records** — orders, balances, users, inventory, invoices, permissions. These are the **hot/warm transactional rows**: written on every request, read by operational queries, updated in place.
- **Recent history still queried transactionally** — last N months of orders, audit/event tables, outbox rows, workflow state. **Warm** data that must stay joinable and consistent with the current state.
- **Semi-structured attributes alongside relational rows** — JSONB columns for per-tenant settings, webhook payloads, flexible metadata.
- **Not its role** — long-retention raw event history or warehouse-scale analytical aggregates (that is ClickHouse/columnar territory); it holds the source of truth, not the historical statistical archive.

## Main reason to choose it

**One primary reason:** it gives you full ACID transactions, foreign keys/constraints, and arbitrary SQL joins on ordinary commodity hardware with no vendor lock-in and no license cost.

Typical pairing contrast: **PostgreSQL stores the hot/warm transactional source of truth; pair it with ClickHouse (or another columnar store) for historical statistical records, and with Redis for cache/session hot state.** Choose a distributed SQL engine (CockroachDB, Spanner) instead only when multi-region active-active or write throughput beyond one primary is a hard requirement.

## Use cases

- SaaS/Web application backends (e.g. Supabase, most Rails/Django/Node products) needing users, billing, and multi-tenant relational data.
- Financial and commerce systems: payments, ledgers, order management, inventory with strict constraints.
- Geospatial applications via PostGIS (routing, delivery zones, asset tracking).
- Vector search / RAG via pgvector alongside relational metadata.
- Event-sourced systems and transactional outboxes where events are published from the same transaction.
- Internal tools, admin dashboards, and reporting on a read replica.
- Time-series-lite workloads via TimescaleDB when the data must join operational tables.

## How it works

- **Storage/engine:** heap tables plus MVCC row versions; WAL for durability and crash recovery; VACUUM/autovacuum reclaims dead tuples. Pluggable table access methods (e.g. columnar extensions) exist but heap is default.
- **Query language:** SQL (PostgreSQL dialect) with CTEs, window functions, `MERGE`, JSON path, full-text search, and procedural languages (PL/pgSQL). Extensions add types and index methods.
- **Indexing:** B-tree (default), Hash, GIN (JSONB/arrays/full text), GiST (geometry/ranges), SP-GiST, BRIN (large append-only tables); partial and expression indexes.
- **Replication/consistency:** single primary with synchronous or asynchronous streaming replication to standbys; logical replication for selective/ cross-version replication; failover via Patroni or managed services. Serializable Snapshot Isolation is available, Read Committed is default.
- **Scaling model:** vertical scaling first; read replicas for read scale; partitioning and sharding extensions (Citus) or application-level sharding for write scale. No built-in multi-node sharding.

## Strengths

- Rock-solid ACID with mature MVCC and a well-understood isolation model.
- Extensible: JSONB, PostGIS, pgvector, TimescaleDB, Citus, logical replication, FDWs.
- Rich SQL (window functions, CTEs, lateral joins) and strong constraint support.
- Permissive license and portability across RDS/Aurora, Cloud SQL, Azure, Supabase, Neon, self-hosted.
- Excellent observability, backup/PITR, and tooling ecosystem.

## Weaknesses

- Single-primary write path limits write throughput; horizontal write scaling requires sharding or extensions.
- Autovacuum tuning, bloat, and index maintenance are real operational skills.
- Connection-per-backend model needs a pooler (PgBouncer) at scale.
- Not designed for warehouse-scale analytics or billions of rows of append-only events.
- Default configuration is conservative and must be tuned for production.

## Key facts

| Fact | Detail |
|---|---|
| License / hosting | PostgreSQL License (permissive, BSD-like); self-hosted or managed everywhere (RDS/Aurora, Cloud SQL, Azure, Supabase, Neon) |
| Query language / API | SQL (PostgreSQL dialect), wire protocol drivers, PL/pgSQL; extensions |
| Consistency / transactions | Full ACID, MVCC; Read Committed default, Serializable available |
| Scaling model | Vertical + read replicas; partitioning; sharding via Citus or app-level |
| Typical records | Hot/warm transactional business rows, recent operational history, JSONB metadata |
| Maturity | Since 1996 (Postgres95 lineage); extremely active, dominant open-source RDBMS |

## When to choose it — and what to pair with it

- **Choose** when you need relational integrity, joins, transactions, and optional rich types, and a single primary handles your write volume.
- **Choose** when portability and avoiding vendor lock-in matter.
- **Do not choose** for multi-region active-active writes or >single-primary write throughput — use CockroachDB, TiDB, or Spanner; or for historical analytics — use ClickHouse/columnar.
- **Pair with:** Redis/Valkey for caches and sessions; ClickHouse or a warehouse for historical analytics; object storage for blobs; Kafka for event streaming.

## Related notes

- [Relational databases README](./README.md)
- [Relational databases index](./databases.md)
- [MySQL](./mysql.md) · [CockroachDB](./cockroachdb.md)
- [Distributed SQL overview](./README.md#unique-characteristics)
