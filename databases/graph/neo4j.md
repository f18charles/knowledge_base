---
title: Neo4j Database
type: database
status: draft
confidence: medium
sources:
  - https://neo4j.com/docs/
  - https://neo4j.com/docs/operations-manual/current/clustering/introduction/
  - https://neo4j.com/docs/cypher-manual/current/introduction/
tags: [databases, graph, neo4j]
created: 2026-12-23
updated: 2026-12-23
---

# Neo4j

Neo4j is the most widely adopted graph database. It stores data as a **property graph** — nodes with labels and properties, connected by typed, directed relationships that can carry their own properties — and exposes it through the **Cypher** query language. Managed hosting is available as Neo4j AuraDB.

## Types of records it stores

- **Nodes** — labelled entities (Person, Account, Product, Service) with key-value properties.
- **Relationships** — typed, directed edges with properties (since, amount, role); traversed in either direction at the same cost.
- **Paths** — the results of multi-hop traversals across relationships.
- **Role:** hot/warm operational relationship data traversed in real time (fraud checks, recommendations, authorization). Also used for knowledge graphs, master data, and historical lineage graphs where the connections matter more than the raw volume.

## Main reason to choose it

**Multi-hop relationship traversal is the access pattern.** When the core query is "find entities connected via N hops matching a pattern", Neo4j's native graph storage (index-free adjacency) turns traversal into pointer chasing rather than repeated joins, and Cypher makes that pattern readable. Teams pick it as the default graph engine with the broadest tooling and skills base.

**Typical pairing:** alongside a relational or document database that stays the system of record; Neo4j holds the connected subset and is kept in sync by batch/CDC jobs or used as the query layer over relationships.

## Use cases

- Fraud and financial-crime rings (shared devices, accounts, addresses).
- Recommendation engines ("customers who bought X also bought Y" via shared paths).
- Identity and access graphs (who can reach what, through which roles).
- Knowledge graphs and retrieval-augmented generation over linked entities.
- Master data management and customer 360 views.
- Network, IT topology, and dependency analysis.
- Data lineage across pipelines and datasets.

## How it works

- **Storage model:** native property-graph store; each node keeps direct references to its relationship records, so hops follow pointers instead of joining indexes.
- **Query languages/API:** Cypher (openCypher lineage, aligned with the GQL standard); official drivers over the Bolt protocol for Java, Python, JavaScript, Go, .NET and others; HTTP transactional API; GraphQL library.
- **Indexing:** range, composite, full-text (Lucene), point/spatial, and vector indexes for embeddings; uniqueness and existence constraints.
- **Transactions/consistency:** fully ACID transactions on a single database; read-your-own-writes via bookmarks; causal consistency across cluster members.
- **Replication and scaling:** Raft-based cluster with one primary and read replicas (secondaries) per database; writes scale vertically, reads scale horizontally; Fabric composes multiple databases into a sharded/graph-of-graphs view. No general-purpose automatic write sharding.
- **Ecosystem:** APOC utility procedures, Graph Data Science library (centrality, community, similarity, embeddings), Bloom visualization.

## Strengths

- Mature, well-documented, large community and the deepest graph tooling ecosystem.
- Expressive Cypher and broad multi-language driver support.
- True ACID transactions and constraints on graph data.
- Built-in vector index and Graph Data Science for combined graph + AI workloads.
- AuraDB removes operational overhead.

## Weaknesses

- Not suited to large-scale tabular aggregation or bulk analytics; scans and non-relational workloads belong elsewhere.
- Write scaling is primarily vertical; very large graphs need Fabric or a different engine.
- Supernodes (very high-degree nodes) and unbounded traversals can dominate query cost.
- Licensing differs by edition (GPLv3 Community vs commercial Enterprise); some Enterprise features are paid.

## Key facts

| Aspect | Detail |
|---|---|
| License / hosting | Community GPLv3; Enterprise commercial; AuraDB managed (free tier available) |
| Query language / API | Cypher; Bolt drivers; HTTP; GraphQL library |
| Consistency / transactions | ACID, Raft-replicated cluster, bookmarks |
| Scaling model | Single primary + read replicas per database; Fabric for sharding; vertical writes |
| Typical records | Labelled nodes, typed property relationships, paths |
| Maturity | Long-established; market leader for property graphs |

## When to choose it — and what to pair with it

- **Choose** when multi-hop relationship questions are central, the team wants a mature Cypher ecosystem, or managed hosting is required.
- **Avoid** for simple CRUD, heavy tabular reporting, or datasets that need write throughput beyond a vertical primary.
- **Pair with** a relational/document system of record for entities and transactions; load graph edges from it and keep Neo4j as the relationship/traversal store. Add GDS for batch analytics rather than running analytics in the OLTP store.

## Related notes

- [Graph Databases README](./README.md) — type overview and when to use a graph.
- [Graph databases index](./databases.md) — all graph databases in use.
- [Amazon Neptune](./neptune.md) — AWS-managed alternative with RDF and openCypher.
- [Memgraph](./memgraph.md) — in-memory Cypher-compatible engine for streaming graphs.
