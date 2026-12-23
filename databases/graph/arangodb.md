---
title: ArangoDB Database
type: database
status: draft
confidence: medium
sources:
  - https://docs.arangodb.com/stable/
  - https://docs.arangodb.com/stable/concepts/data-models/
  - https://docs.arangodb.com/stable/release-notes/version-3.12/incompatible-changes-in-3-12/
tags: [databases, graph, arangodb]
created: 2026-12-23
updated: 2026-12-23
---

# ArangoDB

ArangoDB is a **multi-model** database that stores documents, key-value pairs, and graph edges in one engine and queries them with **AQL** (ArangoDB Query Language). A graph is modeled as document collections for vertices plus edge collections for relationships.

## Types of records it stores

- **Documents** — JSON objects in collections, addressable by `_key` (key-value access).
- **Edges** — documents in edge collections containing `_from` and `_to` references between vertex documents.
- **Role:** hot/warm operational data that is both entity-shaped and relationship-heavy. It stores the primary application data (documents) and the graph in the same place, so it fits access-pattern mixes where a product needs entity CRUD plus traversal without syncing two databases. Not aimed at cold archival or pure analytics.

## Main reason to choose it

**Documents and relationships in one engine.** Teams choose ArangoDB when an application needs flexible document storage and multi-hop graph traversal over the same data, and they want to avoid running (and synchronizing) a document store plus a separate graph database. One query language, one transaction scope, one cluster.

**Typical pairing:** can itself be the system of record for document+graph applications; paired with a relational warehouse for reporting, and with search/vector stacks only when those are needed at larger scale. Distributed graph locality features (SmartGraphs) are relevant for sharded clusters.

## Use cases

- Product catalogs with category hierarchies and cross-sell relationships.
- Identity and access management (users, groups, permissions).
- Fraud and network analysis combined with transaction documents.
- Knowledge graphs and content management with linked documents.
- 360-degree customer views mixing profiles and relationships.
- Multi-tenant applications needing both documents and joins/traversals.
- Graph analytics via built-in Pregel-style algorithms.

## How it works

- **Storage model:** RocksDB engine per server; documents and edges are stored as JSON; graph traversals follow edge indexes on `_from`/`_to` within the same engine.
- **Query languages/API:** AQL (declarative, supports joins, traversals, graph functions, faceted search via ArangoSearch); HTTP REST API; official drivers for JS, Python, Java, Go, .NET, PHP, Rust and others; GraphQL integration via providers.
- **Indexing:** primary, edge, persistent (hash/skiptlist), geo, full-text, TTL, and ArangoSearch inverted indexes (including vector and hybrid search).
- **Transactions/consistency:** multi-document ACID transactions on a single server; in clusters, transactions can span shards with documented restrictions (and are strongest with single-shard/SmartGraph layouts). Configurable write concern and synchronous replication.
- **Replication and scaling:** single server, Active Failover, Cluster (sharded with coordinators/DB servers/agents), and datacenter-to-datacenter replication; SmartGraphs/EnterpriseGraphs (and SatelliteGraphs) keep related vertices on the same shard to preserve traversal locality. Pregel runs distributed graph algorithms.
- **Deployment:** self-managed binaries, Kubernetes operator (Kube-Arango), Docker; managed ArangoDB Cloud/ArangoGraph.

## Strengths

- One engine for documents, key-value, graph, and full-text/vector search.
- AQL unifies document queries and graph traversals; single transaction across models.
- SmartGraphs address the hard problem of sharded traversal locality.
- Rich indexing including ArangoSearch.
- ACID transactions on a single server, well-defined cluster modes.

## Weaknesses

- Licensing shifted after 3.12: source is BUSL 1.1 and Community binaries use the ArangoDB Community License (non-commercial, 100 GiB cap); commercial Enterprise needed for commercial production use. Older 3.11/3.10 are Apache 2.0 but end-of-life.
- Traversal performance below native graph engines for deep traversals on large graphs; sharding a graph still needs careful data modeling.
- Smaller talent pool and ecosystem than MongoDB or Neo4j.
- Cluster operations (coordinators, agents, DB servers, SmartGraph planning) are non-trivial.
- Some distributed features are license-gated or constrained by shard layout.

## Key facts

| Aspect | Detail |
|---|---|
| License / hosting | Source BUSL 1.1 (converts to Apache 2.0 after 4 years); Community binaries non-commercial (100 GiB cap); Enterprise commercial; ArangoDB Cloud managed. Pre-3.12 Apache 2.0 |
| Query language / API | AQL; HTTP REST; official drivers; ArangoSearch for search |
| Consistency / transactions | Multi-document ACID (single server); cluster transactions with shard-layout restrictions; configurable replication |
| Scaling model | Single server → Active Failover → sharded Cluster; SmartGraphs for graph locality; DC-to-DC replication |
| Typical records | JSON documents, key-value entries, edge documents (`_from`/`_to`) |
| Maturity | Established (since 2011); 3.x/4.x line; ecosystem smaller than leaders |

## When to choose it — and what to pair with it

- **Choose** when a single application genuinely needs document flexibility and relationship traversal in the same transaction scope, or when SmartGraphs fit a sharded graph use case.
- **Avoid** when licensing/cost of commercial use is a blocker, when traversals are the dominant workload at very large graph scale, or when the team wants the deepest graph-specific tooling.
- **Pair with** a relational warehouse/lakehouse for reporting and analytics; keep ArangoDB as the application system of record or as the unified document+graph store, not as a secondary index synced from elsewhere.

## Related notes

- [Graph Databases README](./README.md) — type overview and when to use a graph.
- [Graph databases index](./databases.md) — all graph databases in use.
- [Neo4j](./neo4j.md) — native property graph with Cypher for traversal-first workloads.
- [SurrealDB](./surrealdb.md) — another multi-model engine combining documents and graph.
