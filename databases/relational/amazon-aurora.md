---
title: Amazon Aurora Database
type: database
status: draft
confidence: medium
sources:
  - https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/CHAP_AuroraOverview.html
  - https://aws.amazon.com/rds/aurora/
  - https://docs.aws.amazon.com/aurora-dsql/latest/userguide/what-is-aurora-dsql.html
tags: [databases, relational, amazon-aurora]
created: 2026-12-23
updated: 2026-12-23
---

# Amazon Aurora

Amazon Aurora is AWS's managed relational engine, wire-compatible with MySQL and PostgreSQL, with compute decoupled from a purpose-built distributed storage layer. It is the common default for OLTP on AWS when a team wants MySQL/PostgreSQL semantics with managed scale, HA, and read replicas without manual sharding. (Aurora DSQL is a separate serverless, distributed SQL variant.)

## Types of records it stores

- **AWS-hosted operational business rows** — orders, users, payments, inventory, sessions, tenant config. **Hot/warm transactional records** written by application fleets and read via the writer or read replicas.
- **Recent operational history** — last months of orders/audits kept transactionally consistent and joinable.
- **Read-heavy replica-served data** — catalogs, leaderboards, profile data, and reporting queries served by up to 15 read replicas (warm).
- **Not its role** — warehouse-scale historical analytics (use Redshift/Athena/ClickHouse) or ultra-high-write key-value access at lower cost (use DynamoDB).

## Main reason to choose it

**One primary reason:** it gives AWS customers PostgreSQL/MySQL-compatible OLTP with managed HA and read scaling — storage automatically replicates across three Availability Zones, and replicas share the same storage — with far less operational work than running a database yourself.

Typical pairing contrast: **Aurora is the hot/warm transactional store in AWS; pair it with DynamoDB for massive key-value/session access, Redshift/Athena/ClickHouse for historical analytics, S3 for blobs, and ElastiCache/Valkey for caching.** Choose plain RDS for smaller budgets or less common engines (MariaDB, SQL Server, Oracle); choose Aurora DSQL or DynamoDB when multi-region active-active or serverless scaling is essential.

## Use cases

- SaaS and web applications on AWS needing managed MySQL/PostgreSQL with HA and read replicas.
- E-commerce, fintech, and internal business systems with strict transactional requirements.
- Read-heavy applications scaled with Aurora Replicas and Global Database for cross-region reads/disaster recovery.
- Variable workloads via Aurora Serverless v2 (capacity auto-scales in ACUs).
- Microservices needing many small, isolated managed databases (Aurora Serverless v2 scales to zero-ish capacity at 0.5 ACU).
- PostgreSQL-specific features via Aurora PostgreSQL (pgvector, PostGIS, Babelfish for T-SQL compatibility).

## How it works

- **Storage/engine:** a distributed, log-structured storage service with six copies of write-ahead log across three AZs; the database computes pages from the log ("the log is the database"); storage auto-grows up to 128 TiB and is replicated independently of compute. MySQL-compatible and PostgreSQL-compatible variants run modified engines.
- **Query language:** SQL — MySQL dialect (Aurora MySQL, based on MySQL 5.7/8.0) or PostgreSQL dialect (Aurora PostgreSQL, based on recent PG versions); drivers and tools work as with MySQL/PostgreSQL.
- **Indexing:** standard InnoDB/PostgreSQL indexes, full-text, JSON (MySQL) or JSONB/PostGIS/pgvector (PostgreSQL).
- **Replication/consistency:** writer instance plus up to 15 Aurora Replicas sharing storage (replica lag is typically low, commit latency dependent); Global Database replicates to secondary regions; backtrack (MySQL) and PITR via continuous backup to S3.
- **Scaling model:** scale compute vertically by instance class, read horizontally with replicas; serverless v2 auto-scaling; storage scales automatically. No built-in multi-region multi-writer (except Aurora DSQL / Aurora Global Database write forwarding in limited form).

## Strengths

- Managed HA across AZs with automatic failover and continuous backup/PITR.
- Compatible with MySQL/PostgreSQL clients and tools; easy migration path.
- Fast read scaling with shared-storage replicas and low replica lag.
- Serverless v2 auto-scaling for spiky/variable workloads.
- Global Database for cross-region reads and DR; strong AWS integration (IAM, KMS, CloudWatch, Performance Insights).

## Weaknesses

- AWS-only; effectively source-available/closed (Aurora MySQL/PostgreSQL are modified engines, not open source).
- Cost can exceed self-managed or RDS at steady, low-to-moderate load; I/O and storage billed separately.
- Write scaling is still single-writer per cluster (Aurora DSQL aside); no horizontal multi-region writes in standard Aurora.
- Some lag behind upstream MySQL/PostgreSQL features and extensions; Aurora MySQL 5.7/8.0 lineage constraints.
- Operational caveats around failover time, replica lag, and endpoint routing.

## Key facts

| Fact | Detail |
|---|---|
| License / hosting | Commercial AWS managed service; engines based on MySQL/PostgreSQL; Aurora DSQL separately serverless distributed SQL |
| Query language / API | SQL (MySQL or PostgreSQL dialect); standard drivers, RDS Data API |
| Consistency / transactions | ACID; writer + shared-storage replicas; low-lag asynchronous replication; Global Database |
| Scaling model | Scale-up instances, up to 15 read replicas, storage auto-grows to 128 TiB, Serverless v2 autoscaling |
| Typical records | Hot/warm transactional business rows and recent operational history on AWS |
| Maturity | Launched 2014 (GA 2015); widely used AWS default OLTP |

## When to choose it — and what to pair with it

- **Choose** when you are on AWS and want PostgreSQL/MySQL compatibility with managed HA, backups, and read scaling, without operating a database cluster.
- **Choose** when workloads are variable (Serverless v2) or need cross-region read replicas/DR.
- **Do not choose** when you are multi-cloud/on-prem, cost-sensitive at small scale (RDS or self-managed PostgreSQL may be cheaper), or need multi-region active-active writes (use DynamoDB global tables, Aurora DSQL, or CockroachDB).
- **Pair with:** DynamoDB for hot key-value; ElastiCache/Valkey for cache; Redshift/Athena for analytics; S3 for objects; SQS/Kinesis/Kafka for streams.

## Related notes

- [Relational databases README](./README.md)
- [Relational databases index](./databases.md)
- [PostgreSQL](./postgresql.md) · [MySQL](./mysql.md) · [Microsoft SQL Server](./sql-server.md)
- [Key-value: DynamoDB](../key-value/dynamodb.md) · [Key-value: Redis](../key-value/redis.md)
