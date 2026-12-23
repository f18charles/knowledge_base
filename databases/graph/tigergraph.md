---
title: TigerGraph Database
type: database
status: draft
confidence: medium
sources:
  - https://docs.tigergraph.com/
  - https://www.tigergraph.com/
  - https://docs.tigergraph.com/gsql-ref/current/intro/
tags: [databases, graph, tigergraph]
created: 2026-12-23
updated: 2026-12-23
---

# TigerGraph

TigerGraph is a commercial, distributed **native graph** platform built for deep-link analytics and large-scale parallel traversal. Queries are written in **GSQL**, a procedural, SQL-like graph query language designed for multi-hop patterns, and the product ships with graph studio tooling, an algorithm library, and data connectors.

## Types of records it stores

- **Vertices and edges** — property-graph records with typed schemas, directed edges, and user-defined attributes.
- **GSQL queries and accumulators** — stored query logic and graph algorithms deployed alongside the data (not records in the business sense, but first-class catalog objects).
- **Role:** warm analytical/operational graph data — the connected subsets used for fraud rings, customer 360, supply-chain and network analytics. Graphs are loaded from operational systems and refreshed in batches or streams; TigerGraph is typically the analytics/traversal layer rather than the sole system of record.

## Main reason to choose it

**Deep multi-hop analytics on a distributed graph at enterprise scale.** TigerGraph is picked when queries routinely traverse many hops over a very large graph (billions of vertices/edges) and need the traversal to run in parallel across a cluster, with a purpose-built query language (GSQL) that expresses iterative/accumulator-based algorithms natively. It sells on parallel deep-link performance and enterprise support.

**Typical pairing:** downstream of relational/ERP/CRM systems and data lakes as the analytical graph layer; loaded via ETL/streaming (Kafka, Spark, S3) from the system of record, which remains the authoritative store.

## Use cases

- Fraud detection and financial crime (rings, mule accounts, collusion).
- Customer 360 and hyper-personalization in telecom/banking.
- Supply-chain visibility, dependency tracing, and disruption impact.
- Anti-money laundering and entity resolution.
- Network/IT and cyber threat analysis.
- Industrial/IoT and equipment dependency graphs.
- Recommendation and influence analytics at scale.

## How it works

- **Storage model:** native, distributed property graph; vertices are hash-partitioned across nodes while edges are stored locally with their source vertices so traversals are executed in parallel where the data lives (query-driven computation).
- **Query languages/API:** GSQL for stored procedural queries and multi-hop traversals with accumulators; built-in graph algorithm library; REST endpoints for installed queries; GraphQL-like and REST APIs; drivers for Java, Python, C++, and others; GraphStudio/GUI and visualization tools.
- **Indexing:** schema-based; attributes can be indexed; full-text search support; no separate index server required.
- **Transactions/consistency:** ACID support for loading/query operations (depending on edition and loading mode); typically a read-mostly analytical graph with batch or streaming loading rather than high-frequency OLTP writes.
- **Replication and scaling:** MPP shared-nothing cluster scales horizontally across nodes; configurable replication factor for vertex/edge partitions; backup and restore; HA/DR options in enterprise deployments.
- **Deployment:** self-managed on-prem/cloud VMs or Kubernetes, plus TigerGraph Cloud (managed). Proprietary commercial license with a free Community Edition for evaluation and smaller deployments.

## Strengths

- Strong deep-hop traversal performance through parallel, partition-local execution.
- GSQL expresses complex iterative graph algorithms that are awkward in declarative Cypher.
- Horizontal scale for very large graphs; built-in algorithm library and visualization.
- Enterprise support and integrations for streaming/batch ingestion.

## Weaknesses

- Expensive commercial licensing; the free edition has resource/data limits.
- GSQL is proprietary and has a learning curve; ecosystem and talent pool are small.
- Not a general-purpose OLTP database — not for transaction-heavy CRUD or flexible schemaless data.
- Operational complexity for clusters; smaller community than Neo4j.
- Less portable than a Cypher/Gremlin-based stack; proprietary tooling.

## Key facts

| Aspect | Detail |
|---|---|
| License / hosting | Commercial/proprietary; free Community Edition with limits; TigerGraph Cloud managed; self-managed clusters |
| Query language / API | GSQL; REST endpoints; graph algorithm library; client SDKs |
| Consistency / transactions | ACID loading/query semantics; typically read-mostly graph with batch/stream loads |
| Scaling model | MPP shared-nothing cluster, hash-partitioned vertices with replication factor |
| Typical records | Schema-typed vertices and edges; stored GSQL queries |
| Maturity | Established in large enterprises (founded 2012); niche/enterprise footprint |

## When to choose it — and what to pair with it

- **Choose** when the workload is deep-link analytics over a very large graph, parallel traversal performance is the priority, and the organization can afford commercial licensing and dedicated operations.
- **Avoid** when you need an OLTP system of record, open-source licensing, or a broad developer community; for moderate graphs a Cypher engine is simpler.
- **Pair with** relational/ERP/CRM sources and Kafka/Spark pipelines that feed the graph; keep the authoritative entities and transactions in the system of record and treat TigerGraph as the analytical graph layer.

## Related notes

- [Graph Databases README](./README.md) — type overview and when to use a graph.
- [Graph databases index](./databases.md) — all graph databases in use.
- [Neo4j](./neo4j.md) — general-purpose property graph with Cypher.
- [JanusGraph](./janusgraph.md) — open-source distributed graph over big-data storage.
