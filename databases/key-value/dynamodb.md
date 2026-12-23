---
title: Amazon DynamoDB Database
type: database
status: draft
confidence: medium
sources:
  - https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/Introduction.html
  - https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/best-practices.html
  - https://aws.amazon.com/dynamodb/
tags: [databases, key-value, dynamodb]
created: 2026-12-23
updated: 2026-12-23
---

# Amazon DynamoDB

Amazon DynamoDB is AWS's fully managed, serverless key-value/document database: a partitioned, replicated store with single-digit-millisecond latency at any scale, accessed via AWS SDKs/HTTP APIs using partition keys (and optional sort keys). It adds secondary indexes, streams, global tables, TTL, and transactions.

## Types of records it stores

- **Hot operational keyed records** — user sessions, shopping carts, device state, player profiles, game state, IoT readings, order status, auth tokens (when a managed AWS-native KV is desired). Accessed by key on every request.
- **High-volume event/state rows with TTL** — ephemeral items that expire automatically (sessions, presence, idempotency keys).
- **Recently written operational data also queried by alternate access paths** — via GSIs for lookups by email/status/tenant (warm).
- **Not its role** — complex ad-hoc joins/aggregations, large analytical scans (use Athena/Redshift/OpenSearch), or durable archives (S3). It is not the relational system of record for multi-entity integrity-heavy business data.

## Main reason to choose it

**One primary reason:** serverless, fully managed, horizontally unlimited key-value performance — you pay per request, never provision servers, and it scales from zero to millions of requests per second with predictable single-digit-ms latency.

Typical pairing contrast: **DynamoDB holds hot operational keyed records (sessions, carts, device state) in AWS; pair it with Aurora/PostgreSQL for relational transactional records, Redshift/Athena for analytics, S3 for blobs/lakes, and ElastiCache/DAX for microsecond caching.** Its query model is key-based (plus indexes), so ad-hoc relational queries belong in another store.

## Use cases

- Session stores, shopping carts, and user state for serverless/mobile backends (e.g. AWS Amplify apps).
- Gaming: player state, leaderboards (with GSI/Streams), matchmaking queues, inventory.
- IoT device state/telemetry latest-value store and device shadow-like data.
- High-scale web APIs needing predictable latency with unpredictable traffic (on-demand capacity).
- Event-driven architectures using DynamoDB Streams → Lambda for CDC/outbox patterns.
- Multi-region active-active applications via Global Tables.
- Idempotency keys and locks with TTL; feature flags and configuration lookups.

## How it works

- **Storage/engine:** fully managed B-tree/LSM-backed partitioned storage (internally uses a variant of Amazon's Dynamo/Log-structured storage); data partitioned by partition key hash across storage partitions, replicated synchronously across multiple AZs. Items up to 400 KB; schema-less except key schema.
- **Query language/API:** AWS SDK / HTTP APIs: `GetItem`, `PutItem`, `UpdateItem`, `Query`, `Scan`, batch/transaction APIs, PartiQL (SQL-like); DynamoDB Streams, TTL, global tables.
- **Indexing:** primary key = partition key or composite (partition + sort key); Local Secondary Indexes (up to 5, same partition key, strongly consistent reads possible) and Global Secondary Indexes (eventually consistent, separate partition key); no arbitrary secondary indexes beyond these.
- **Replication/consistency:** synchronous multi-AZ replication; eventually consistent reads by default, strongly consistent reads optional on base table/LSIs; global tables provide multi-region active-active with last-writer-wins conflict resolution; `TransactWriteItems`/`TransactGetItems` for ACID transactions across up to 100 items (same region/account).
- **Scaling model:** automatic horizontal partitioning; on-demand capacity (pay-per-request) or provisioned RCU/WCU with auto-scaling; no servers; throttling on hot partitions is the main limit (partition key design critical); DAX in-memory cache for read-heavy workloads.

## Strengths

- Fully managed/serverless: no servers, no patching, automatic scaling and multi-AZ durability.
- Predictable single-digit-ms latency at high scale; 99.999% availability SLA.
- Global Tables for multi-region active-active; Streams for event-driven integration.
- Flexible schema per item and TTL for ephemeral data.
- Integrates deeply with AWS IAM, Lambda, EventBridge, AppSync, and the AWS analytics stack.

## Weaknesses

- Rigid access-pattern-driven modeling: you must design keys/indexes for known queries; new access patterns may require GSIs or data duplication.
- No joins, limited aggregations, expensive/limited `Scan`; relational reporting needs export to Athena/Redshift.
- Cost surprises at scale (on-demand pricing, GSIs, streams, backups, cross-region replication); hot partition throttling.
- GSI eventual consistency; no cross-region multi-item transactions; 100-item transaction limit and 400 KB item limit.
- AWS lock-in and local emulator (DynamoDB Local) differs from cloud behavior in some respects.

## Key facts

| Fact | Detail |
|---|---|
| License / hosting | Proprietary, fully managed AWS service; pay-per-request or provisioned capacity; DynamoDB Local for dev/testing |
| Query language / API | AWS SDK/HTTP API (GetItem/PutItem/Query/Scan), PartiQL, transactions, Streams; no SQL server |
| Consistency / transactions | Eventual by default, strong reads optional on base table/LSIs; TransactWriteItems up to 100 items; global tables LWW |
| Scaling model | Automatic horizontal partitioning; on-demand or provisioned capacity; DAX read cache |
| Typical records | Hot operational keyed records: sessions, carts, device/player state; TTL-expiring ephemeral items |
| Maturity | Launched 2012; AWS's flagship NoSQL service, very widely used |

## When to choose it — and what to pair with it

- **Choose** when you are on AWS and need serverless, predictable-latency key-value access at high or spiky scale with minimal operations.
- **Choose** when access patterns are known and key-based, and when Global Tables' active-active multi-region is valuable.
- **Do not choose** for relational integrity/joins, ad-hoc querying/analytics, small datasets where cost/simplicity favors RDS, or when multi-cloud portability is required.
- **Pair with:** Aurora/PostgreSQL for relational records; Redshift/Athena/S3 for analytics; ElastiCache/Redis for sub-ms hot cache; SQS/EventBridge/Kinesis for messaging; Lambda for streams processing.

## Related notes

- [Key-value databases README](./README.md)
- [Key-value databases index](./databases.md)
- [Redis](./redis.md) · [etcd](./etcd.md) · [Aerospike](./aerospike.md)
- [Relational: Amazon Aurora](../relational/amazon-aurora.md) · [Relational: PostgreSQL](../relational/postgresql.md)
