---
title: Google Cloud Spanner Database
type: database
status: draft
confidence: medium
sources:
  - https://cloud.google.com/spanner/docs
  - https://cloud.google.com/spanner/docs/whitepapers/life-of-reads-and-writes-in-spanner
  - https://cloud.google.com/spanner/docs/transactions
tags: [databases, relational, google-cloud-spanner]
created: 2026-12-23
updated: 2026-12-23
---

# Google Cloud Spanner

Google Cloud Spanner is Google's fully managed, globally distributed relational database: SQL (GoogleSQL or PostgreSQL dialect), externally consistent reads and writes, and horizontal scale across regions. It is built on Google's internal infrastructure and TrueTime (bounded-uncertainty clocks) to provide strong consistency at global scale.

## Types of records it stores

- **Globally distributed authoritative OLTP rows** — accounts, orders, payments, inventory, user profiles across continents. **Hot/warm transactional records** with external consistency and multi-row transactions.
- **Interleaved parent/child rows** — user + orders + order items stored physically close via interleaving for local joins and low-latency reads.
- **Regional/global inventory or catalog data** — large relational datasets with strong consistency and managed replicas.
- **Not its role** — sub-millisecond cache/session lookups (use Memorystore/Redis) or petabyte-scale analytical scans (use BigQuery).

## Main reason to choose it

**One primary reason:** it offers global, externally consistent (linearizable) SQL transactions with five-nines multi-region availability and automatic horizontal scaling — without operating replication or sharding yourself.

Typical pairing contrast: **Spanner is the globally consistent hot/warm system of record on GCP; pair it with BigQuery for analytics (via change streams/Dataflow), Memorystore/Redis for caching, and Cloud Storage for blobs.** If you are not on GCP or do not need global external consistency, CockroachDB/TiDB/PostgreSQL/Aurora are typically cheaper and more portable; Spanner's value is the managed global consistency guarantee.

## Use cases

- Global financial systems, payments, and identity platforms needing strong consistency across regions.
- Multi-region SaaS on GCP with active-active read/write and low-latency local reads.
- Gaming/e-commerce inventory and player state requiring horizontal scale with transactions.
- Migrations from sharded MySQL/PostgreSQL to a managed distributed SQL database (Spanner PostgreSQL dialect).
- Analytics-adjacent operational workloads using change streams into BigQuery.
- Google-internal and GCP-native applications with strict SLOs (multi-region 99.999% availability SLA).

## How it works

- **Storage/engine:** data split into key-range shards ("splits") on Colossus (Google's distributed filesystem); each split replicated via Paxos (typically 3 or 5 replicas) across zones/regions; TrueTime provides bounded clock uncertainty, enabling externally consistent timestamps without a central lock; no vacuum.
- **Query language:** GoogleSQL (formerly Cloud Spanner SQL, ANSI-ish with extensions) or PostgreSQL-dialect databases; client libraries (gRPC), REST, and ecosystem drivers (JDBC, Hibernate, etc. via PG dialect).
- **Indexing:** primary key defines physical ordering (no separate clustered index choice); secondary indexes (including storing clauses, NULL-filtered indexes); interleaved tables for parent-child locality; full-text/search via integration (not native); vector search via Spanner vector indexes (recent).
- **Replication/consistency:** synchronous Paxos replication; strong (linearizable) reads and serializable transactions by default (read-write) / snapshot reads (read-only with timestamps); stale reads for lower latency; multi-region configs; change streams for CDC.
- **Scaling model:** automatic sharding and rebalancing; compute capacity in processing units/nodes; storage scales automatically; add replicas/regions via instance configuration; no manual sharding. Recent "Spanner editions" bundle features.

## Strengths

- Strong external consistency (linearizability) at global scale, managed by Google.
- 99.999% availability SLA for multi-region instances.
- Transparent horizontal scaling and automatic sharding/rebalancing.
- Both GoogleSQL and PostgreSQL dialects; familiar relational modeling.
- Rich features: change streams, stale/snapshot reads, backups/PITR, vector search, managed ops.

## Weaknesses

- GCP-only managed service; no self-hosted option; vendor lock-in and portability concerns.
- Cost can be high, especially multi-region and cross-region egress; pricing via processing units/nodes + storage.
- Latency: cross-region writes pay consensus round-trips; single-row reads are slower than cache/KV.
- Still-tight limits in places (e.g. per-row size, mutation limits, some SQL features/schemas) and fewer third-party tools than PostgreSQL/MySQL.
- Operational model requires understanding splits, hotspots, and key design (monotonic keys like timestamps cause hotspots; use UUIDs/hash prefixes or bit-reversed sequences).

## Key facts

| Fact | Detail |
|---|---|
| License / hosting | Proprietary, fully managed on Google Cloud (proprietary Google infrastructure) |
| Query language / API | GoogleSQL or PostgreSQL dialect; gRPC/REST client libraries, JDBC |
| Consistency / transactions | Externally consistent (linearizable) reads; serializable read-write transactions; snapshot/stale reads |
| Scaling model | Automatic sharding/rebalancing; compute in nodes/processing units; multi-region instance configs |
| Typical records | Hot/warm globally distributed transactional rows, interleaved parent/child entities |
| Maturity | Generally available since 2017 (announced 2012); runs Google-internal systems (e.g. ads) |

## When to choose it — and what to pair with it

- **Choose** when you are on GCP and need globally consistent SQL transactions with managed multi-region availability and elastic scale.
- **Choose** when multi-region active-active writes and strict consistency SLOs outweigh cost and lock-in.
- **Do not choose** for single-region workloads where Cloud SQL/PostgreSQL, Aurora, or CockroachDB suffice; for analytics (BigQuery); or for cache/low-latency KV (Memorystore/Redis).
- **Pair with:** BigQuery (analytics via change streams/Dataflow); Memorystore/Redis for cache; Cloud Storage for objects; Pub/Sub for streaming.

## Related notes

- [Relational databases README](./README.md)
- [Relational databases index](./databases.md)
- [CockroachDB](./cockroachdb.md) · [TiDB](./tidb.md) · [PostgreSQL](./postgresql.md)
- [Key-value overview](../key-value/README.md)
