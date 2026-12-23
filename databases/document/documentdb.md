---
title: Amazon DocumentDB Database
type: database
status: draft
confidence: medium
sources:
  - https://docs.aws.amazon.com/documentdb/
  - https://docs.aws.amazon.com/documentdb/latest/developerguide/what-is.html
  - https://docs.aws.amazon.com/documentdb/latest/developerguide/mongo-apis.html
tags: [databases, document, documentdb]
created: 2026-12-23
updated: 2026-12-23
---

# Amazon DocumentDB

Amazon DocumentDB (with MongoDB compatibility) is an AWS-managed document database that speaks the MongoDB wire protocol and APIs. It is a commercial service built on a purpose-built, Aurora-like distributed storage architecture, not an open-source MongoDB distribution.

## Types of records it stores

- **Mutable operational documents** — JSON-like documents accessed with MongoDB drivers: user profiles, catalogs, content, orders, and app state.
- **MongoDB-style collections** — documents are stored in databases and collections with compatible CRUD, indexes, and aggregation behavior (with feature differences).
- **Hot/warm role:** the live operational store for the application. Historical/analytical data is exported to S3 and a columnar warehouse rather than kept for analytics in DocumentDB.

## Main reason to choose it

One primary reason: **MongoDB-compatible workloads with zero-ops AWS management and AWS-native storage, backup, and security.** Teams pick it when they already use MongoDB APIs and want a managed AWS service integrated with VPC, IAM, KMS, CloudWatch, and AWS Backup rather than operating MongoDB themselves. Pair with PostgreSQL/Aurora for relational transactional records and Redshift/Athena/S3 for historical/statistical records.

## Use cases

- Lifting MongoDB-compatible applications onto a managed AWS service.
- AWS-native applications needing document storage inside a VPC with IAM/KMS controls.
- Catalogs, content, user profiles, and mobile/web backends on AWS.
- Workloads requiring managed backups, PITR, and multi-AZ durability without DB operations staff.
- Teams standardizing on AWS services and wanting minimal operational surface.

## How it works

- **Storage architecture:** compute and storage separated; storage replicated six ways across three Availability Zones and largely self-healing, with a distributed, log-structured volume behind the database instances.
- **Query API:** MongoDB-compatible wire protocol and drivers; supported MongoDB 4.0 and 5.0 API versions (with an evolving compatibility matrix); CRUD, indexes, aggregation, and change streams with partial support.
- **Indexing:** B-tree indexes compatible with MongoDB index types (single, compound, unique, sparse, partial, TTL, geospatial, text with caveats); index builds consume instance resources.
- **Replication/consistency:** one primary writer plus up to 15 read replicas; writes are acknowledged by the distributed storage layer (strongly consistent on primary); replica reads are eventually consistent with replication lag; failover promotes a replica.
- **Transactions:** ACID multi-document transactions across collections (MongoDB-compatible sessions); isolation/behavior tied to the compatible API version.
- **Scaling:** change instance class (scale up/down takes minutes); add replicas for reads; elastic clusters (sharding-compatible) for horizontal scale-out; storage autoscales up to 128 TiB.
- **Operations:** managed via AWS console/CLI/CDK; snapshots, PITR, auditing, encryption at rest with KMS, Secrets Manager integration.

## Strengths

- Compatible with MongoDB drivers, tools, and many application patterns.
- Fully managed on AWS with multi-AZ durability, backups, PITR, and KMS encryption.
- Decoupled storage scales automatically; read replicas and elastic clusters give scale-out paths.
- Deep AWS integration (VPC, IAM, CloudWatch, CloudFormation, AWS Backup).

## Weaknesses

- **Not** open-source MongoDB: it trails MongoDB versions and lacks some features (compatibility matrix is partial).
- Commercial pricing can be high compared with self-hosted PostgreSQL or FerretDB for modest workloads.
- Instance scaling is not instant; storage/compute choices need planning.
- Vendor lock-in to AWS; no on-premises or other-cloud deployment.
- Not an analytics engine; export to S3/Redshift/Athena for analytical history.

## Key facts

| Aspect | Detail |
|---|---|
| License / hosting | Commercial, Amazon Web Services (managed only) |
| Query language/API | MongoDB-compatible wire protocol/drivers; supported API versions 4.0/5.0 |
| Consistency/transactions | Strong consistency on primary; replica reads eventual; ACID multi-document transactions |
| Scaling model | Vertical instance scaling, up to 15 replicas, elastic clusters for sharding |
| Typical records | Mutable operational documents (hot/warm) |
| Maturity | GA since 2019; common in AWS-native stacks |

## When to choose it — and what to pair with it

- **Choose when** you want a managed, MongoDB-compatible document store inside AWS and value AWS-native durability and IAM/KMS integration.
- **Verify compatibility first** against the feature matrix if the app uses newer MongoDB features (e.g., recent aggregation operators, change stream options, Atlas Search).
- **Avoid** if you need the latest MongoDB features, multi-cloud deployment, or self-hosting.
- **Pair** with Aurora PostgreSQL for relational/transactional records and S3 + Athena or Redshift for historical/statistical records exported from DocumentDB.

## Related notes

- [Document databases README](./README.md)
- [Document databases index](./databases.md)
- [MongoDB](./mongodb.md) · [FerretDB](./ferretdb.md)
- [Relational README](../relational/README.md) — transactional counterpart
- [Column-oriented README](../column-oriented/README.md) — analytics history layer
