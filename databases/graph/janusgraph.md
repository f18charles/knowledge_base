---
title: JanusGraph Database
type: database
status: draft
confidence: medium
sources:
  - https://docs.janusgraph.org/
  - https://janusgraph.org/
  - https://docs.janusgraph.org/changelog
tags: [databases, graph, janusgraph]
created: 2026-12-23
updated: 2026-12-23
---

# JanusGraph

JanusGraph is an open-source, distributed graph database for very large property graphs. It provides the graph layer (schema, indexes, TinkerPop/Gremlin) and delegates storage to a pluggable backend such as Apache Cassandra, HBase, ScyllaDB, Google Cloud Bigtable, or embedded BerkeleyDB JE.

## Types of records it stores

- **Vertices and edges** — property-graph elements with labels and key-value properties; edges are directed and can be multi-edges between the same pair.
- **Composite metadata** — schema definitions (labels, property keys, indexes) stored alongside the graph in the backend.
- **Role:** warm operational relationship data and large-scale/historical graphs. Because storage is unbounded by RAM, it fits graphs too large for a single node — web-scale relationship stores, lineage, and analytical graphs — though real-time latency depends on the backing store and index backend.

## Main reason to choose it

**Distributed, open-source graph on storage you already operate.** Teams choose JanusGraph when the graph is too large for a single-server engine and they want to reuse an existing Cassandra/HBase/ScyllaDB cluster (and Elasticsearch, Solr, or Lucene for indexes) instead of adding a proprietary graph database. It is the pragmatic path to horizontally scalable graph storage at the cost of running several systems.

**Typical pairing:** on top of an existing big-data storage cluster; often paired with a relational/document system of record for entities, with JanusGraph holding the full relationship graph for traversal and Spark-based batch analytics.

## Use cases

- Very large graphs that outgrow single-node graph engines.
- Relationship data already living in a Cassandra/HBase estate.
- Data lineage and provenance graphs.
- Identity and fraud graphs at scale.
- Knowledge graphs built from batch ETL pipelines.
- Graph analytics via TinkerPop OLAP and Apache Spark.

## How it works

- **Storage model:** property graph persisted as adjacency lists and index entries in the chosen storage backend; indexes for full-text, numeric range, and geo search live in Elasticsearch, Solr, or Lucene.
- **Query languages/API:** Apache TinkerPop **Gremlin** (OLTP traversal); TinkerPop GraphComputer/Spark integrations for OLAP. No native Cypher (translation layers exist but are partial).
- **Indexing:** composite and mixed indexes; the storage backend provides vertex/edge lookup by ID, while external index backends handle property predicates and full-text.
- **Transactions/consistency:** transactions are supported, with isolation and ACID properties depending on the storage backend's guarantees (Cassandra/HBase are not full ACID databases). There is no global transaction manager across shards.
- **Replication and scaling:** stateless JanusGraph instances plus a distributed storage backend; scale writes and capacity by scaling Cassandra/HBase; no single point of failure if the backend is configured redundantly.
- **Schema and management:** explicit schema (optional but recommended) managed via the management API; configuration-heavy deployment with multi-service dependencies.

## Strengths

- Scales horizontally to very large graphs using proven distributed storage.
- Open source (Apache 2.0) with no license restrictions or vendor lock-in.
- Reuses existing operational expertise for Cassandra/HBase and Elasticsearch.
- Flexible index backends, including full-text and geo.
- TinkerPop/Gremlin is a standard API with broad language support.

## Weaknesses

- Operationally heavy: JanusGraph + storage cluster + index cluster must all be run and tuned.
- Traversal performance is much slower than native single-node graph engines for small subgraphs.
- No native Cypher; Gremlin is less accessible.
- No global ACID guarantees; consistency follows the storage backend.
- Smaller community, slower release cadence, and fewer managed offerings than Neo4j.

## Key facts

| Aspect | Detail |
|---|---|
| License / hosting | Apache 2.0; self-managed (cloud marketplace images/community charts) |
| Query language / API | Gremlin (TinkerPop 3.x); OLAP via Spark/GraphComputer |
| Consistency / transactions | Transactional per backend capabilities; no distributed ACID |
| Scaling model | Horizontally scalable stateless graph layer over Cassandra/HBase/ScyllaDB/Bigtable |
| Typical records | Property-graph vertices and edges stored as adjacency lists in a wide-column/KV backend |
| Maturity | Established open-source project (forked from Titan in 2017); niche, big-data oriented |

## When to choose it — and what to pair with it

- **Choose** when the graph exceeds single-server scale, the organization already runs Cassandra/HBase, and open source plus self-hosting is required.
- **Avoid** when you need low-latency traversals on a modest graph (use Neo4j or Memgraph), strong global transactions, or a small operational footprint.
- **Pair with** a relational/document system of record; Elasticsearch/OpenSearch for property indexes; Spark for bulk graph algorithms and loading.

## Related notes

- [Graph Databases README](./README.md) — type overview and when to use a graph.
- [Graph databases index](./databases.md) — all graph databases in use.
- [Neo4j](./neo4j.md) — native single-cluster property graph with Cypher.
- [TigerGraph](./tigergraph.md) — commercial distributed graph with its own query engine.
