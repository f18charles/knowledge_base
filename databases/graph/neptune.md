---
title: Amazon Neptune Database
type: database
status: draft
confidence: medium
sources:
  - https://docs.aws.amazon.com/neptune/latest/userguide/intro.html
  - https://docs.aws.amazon.com/neptune-analytics/latest/userguide/what-is-neptune-analytics.html
  - https://aws.amazon.com/neptune/
tags: [databases, graph, neptune]
created: 2026-12-23
updated: 2026-12-23
---

# Amazon Neptune

Amazon Neptune is AWS's fully managed graph database. It supports both the **property graph** model (queried with Gremlin or openCypher) and the **RDF** model (queried with SPARQL) in one service, and is offered alongside **Neptune Analytics** for in-memory graph analytics.

## Types of records it stores

- **Property-graph records** — vertices and edges with properties (labels, IDs, key-value attributes).
- **RDF triples** — subject–predicate–object statements, optionally with named graphs for context.
- **Role:** hot/warm operational relationship data traversed in real time (identity graphs, fraud, recommendations, knowledge graphs). Suits workloads already on AWS that need managed graph storage; Neptune Analytics adds in-memory analytical graphs built from those records or from data lake files.

## Main reason to choose it

**A managed graph service inside AWS.** Teams pick Neptune when they want graph workloads operated by AWS — VPC/IAM/KMS integration, Multi-AZ storage, backups, and no cluster to run — and when they need **both RDF/SPARQL and property-graph APIs**, or a managed path to graph analytics via Neptune Analytics. It is rarely chosen for raw traversal performance; it is chosen for operational fit.

**Typical pairing:** alongside RDS/Aurora or DynamoDB as the system of record, with Neptune holding relationship data for traversal and analytics; feeds come from S3 bulk loads, Lambda, or CDC pipelines.

## Use cases

- Identity graphs and fraud rings on AWS.
- Knowledge graphs and RDF/SPARQL semantic data (life sciences, publishing, government).
- Recommendations and customer 360.
- Network and security topology.
- Cloud/data-center dependency and lineage graphs.
- Graph analytics jobs over data-lake exports (Neptune Analytics).

## How it works

- **Storage and compute:** compute instances are separated from a distributed, replicated storage layer; storage keeps six copies across three Availability Zones and scales automatically.
- **Query languages/API:** Gremlin (Apache TinkerPop) and openCypher for property graphs; SPARQL 1.1 for RDF. Drivers connect over WebSocket/HTTP; bulk loader reads CSV/RDF from S3; IAM auth and SigV4 signing.
- **Indexing:** Neptune manages indexes internally, including optional full-text search indexes for property graphs; SPARQL queries use RDF indexes. Neptune Analytics adds vector similarity indexes.
- **Transactions/consistency:** ACID transactions; read replicas serve eventually consistent reads; primary handles writes.
- **Replication and scaling:** one writer plus up to 15 read replicas; Neptune Serverless scales compute by workload; Neptune Analytics is a separate serverless in-memory engine; Global Database supports cross-region reads (and controlled failover). No application-level sharding — scale up or add replicas.
- **Operations:** automated snapshots and point-in-time recovery, encryption at rest with KMS, auditing, CloudWatch metrics, CloudFormation/CDK support.

## Strengths

- Fully managed: patching, backups, failover, encryption, and monitoring handled by AWS.
- Both property-graph and RDF/SPARQL models in one engine.
- Storage replication across three AZs and read-replica scaling.
- Tight integration with IAM, VPC, S3, Glue, and Athena.
- Neptune Analytics provides a managed in-memory analytics/vector layer.

## Weaknesses

- openCypher support is a subset of Neo4j's Cypher; Gremlin has a steeper learning curve.
- Query performance and tuning options are less transparent than self-managed engines; you cannot pick the storage engine.
- Write scaling is limited (single writer per cluster); very large or write-heavy graphs hit limits.
- Cost can be high for always-on instances; vendor lock-in to AWS.
- No self-hosted option; feature availability varies by region.

## Key facts

| Aspect | Detail |
|---|---|
| License / hosting | Commercial, AWS-managed only (Neptune Database, Serverless, Analytics) |
| Query language / API | Gremlin, openCypher, SPARQL 1.1; WebSocket/HTTP; S3 bulk loader |
| Consistency / transactions | ACID on primary; eventually consistent reads on replicas |
| Scaling model | One writer + up to 15 read replicas; serverless compute; no write sharding |
| Typical records | Property-graph vertices/edges; RDF triples and named graphs |
| Maturity | Established AWS service (GA since 2018); Analytics newer |

## When to choose it — and what to pair with it

- **Choose** when the stack is on AWS, operations must be managed, or RDF/SPARQL plus property graphs are both needed.
- **Avoid** when you need full Cypher semantics, self-hosting, multi-cloud portability, or very high write throughput on a single graph.
- **Pair with** Aurora/RDS or DynamoDB as the durable system of record; use S3 + Glue for bulk graph loading, and Neptune Analytics for analytical/algorithmic queries instead of running long traversals on the OLTP cluster.

## Related notes

- [Graph Databases README](./README.md) — type overview and when to use a graph.
- [Graph databases index](./databases.md) — all graph databases in use.
- [Neo4j](./neo4j.md) — self-hosted/Aura property graph with full Cypher.
- [JanusGraph](./janusgraph.md) — open-source distributed graph on external storage.
