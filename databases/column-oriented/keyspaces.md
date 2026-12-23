---
title: Amazon Keyspaces Database
type: database
status: draft
confidence: medium
sources:
  - https://docs.aws.amazon.com/keyspaces/
  - https://docs.aws.amazon.com/keyspaces/latest/devguide/what-is-keyspaces.html
  - https://docs.aws.amazon.com/keyspaces/latest/devguide/cql.html
tags: [databases, column-oriented, keyspaces]
created: 2026-12-23
updated: 2026-12-23
---

# Amazon Keyspaces

Amazon Keyspaces (for Apache Cassandra) is an AWS-managed, Cassandra-compatible wide-column database. It exposes the CQL API and Cassandra drivers, runs serverless with on-demand or provisioned capacity, and removes the need to operate Cassandra clusters.

## Types of records it stores

- **High-volume append/write operational records** — timelines, messages, notifications, device/IoT readings, activity and event history keyed by partition and clustering columns.
- **Large sparse entity data** — wide rows with sparse columns, modeled as Cassandra tables.
- **Warm operational history:** the AWS-managed scale-out operational event/history store. Hot/warm transactional rows remain in Aurora/RDS/PostgreSQL; historical/statistical analytics go to Redshift/Athena/S3, fed from Keyspaces via streams/export patterns.

## Main reason to choose it

One primary reason: **Cassandra's CQL data model and drivers as an AWS-managed, serverless service — no clusters, nodes, or repairs to operate.** Teams choose it when they want Cassandra-style scale and access patterns while staying inside AWS IAM/VPC/KMS operations and paying for usage. Pair with Aurora PostgreSQL for hot/warm transactional records and S3/Redshift/Athena for historical/statistical analytics.

## Use cases

- Running Cassandra-compatible applications without managing infrastructure.
- IoT/telemetry and time-series-style operational records on AWS.
- Messaging, feeds, notifications, and activity history.
- Click/event history stored for key-based lookup rather than analytics.
- Replacing self-managed Cassandra clusters with a managed AWS service.
- Applications needing multi-region active-active reads/writes (multi-region replication).
- Serverless/event-driven apps needing a managed wide-column store.

## How it works

- **Data model:** Cassandra-compatible keyspaces → tables with partition keys and clustering columns; sparse rows; TTL supported; CQL types.
- **Storage/architecture:** fully managed and serverless from the user's view; data is replicated across multiple Availability Zones within a Region for durability; AWS operates the underlying storage and capacity.
- **Query API:** CQL (Cassandra Query Language) via `cqlsh`, Cassandra drivers (Java, Python, Node, Go, etc.), and AWS SDK/CLI control plane; AWS Signature V4/IAM authentication (service-specific credentials or IAM roles) instead of Cassandra's default auth.
- **Indexing:** primary key (partition + clustering) is the access path; secondary indexes and materialized views have limited/partial support compared with open-source Cassandra — verify current capability before migrating.
- **Consistency/transactions:** tunable CQL consistency levels such as `LOCAL_ONE`/`LOCAL_QUORUM` (per Region); single-partition atomicity; lightweight transactions (CAS) support is limited/absent — confirm against current docs; multi-region replication is eventually consistent (last-writer-wins conflict resolution).
- **Scaling:** automatic, serverless; choose on-demand or provisioned capacity with auto-scaling; no nodes to size; multi-region replication for global access.
- **Operations:** AWS-managed backups/PITR, encryption at rest with KMS, CloudWatch metrics, CloudTrail, VPC endpoints; no SSH, no compaction tuning, limited feature knobs.

## Strengths

- No cluster operations: no repair, compaction, or node management.
- Cassandra driver/CQL compatibility eases migration of query code.
- Serverless/on-demand capacity and automatic scaling.
- Multi-AZ durability, PITR, KMS encryption, IAM-based access control.
- Multi-region replication for active-active access patterns.

## Weaknesses

- **Feature subset** of open-source Cassandra and of other Cassandra-compatible products (LWT/CAS, triggers, UDFs, custom compaction/index behavior vary); test compatibility carefully.
- Commercial pricing; can be expensive for steady high-throughput workloads versus self-managed or ScyllaDB.
- Limited operational knobs (no topology/compaction tuning).
- No joins, no ad-hoc queries, no multi-row ACID transactions (same modeling constraints as Cassandra).
- AWS lock-in; no on-premises option.

## Key facts

| Aspect | Detail |
|---|---|
| License / hosting | Commercial, Amazon Web Services (managed, serverless) |
| Query language/API | CQL via Cassandra drivers and `cqlsh`; AWS API/IAM control plane |
| Consistency/transactions | Tunable CQL consistency (LOCAL_ONE/LOCAL_QUORUM etc.); single-partition atomic; no general ACID transactions |
| Scaling model | Automatic serverless capacity (on-demand/provisioned); multi-region replication |
| Typical records | High-volume append operational/event history, sparse wide rows |
| Maturity | Active (GA 2020); subset of Cassandra features |

## When to choose it — and what to pair with it

- **Choose when** you want Cassandra-style workloads fully managed on AWS with serverless capacity and IAM/KMS integration.
- **Validate the CQL/feature subset** (LWT, secondary indexes, TTL, change streams, compaction assumptions) before migrating an existing Cassandra app.
- **Avoid** if you depend on open-source Cassandra features AWS does not expose, need on-prem/multi-cloud, or need predictable low-cost high throughput (ScyllaDB/self-managed/Cosmos DB Cassandra API may fit better).
- **Pair** with Aurora PostgreSQL for hot/warm transactional records and Redshift/Athena/S3 for historical/statistical analytics.

## Related notes

- [Column-oriented / wide-column README](./README.md)
- [Column-oriented databases index](./databases.md)
- [Cassandra](./cassandra.md) · [ScyllaDB](./scylladb.md)
- [Relational README](../relational/README.md) — hot/warm transactional counterpart
