---
title: Dgraph Database
type: database
status: draft
confidence: medium
sources:
  - https://docs.dgraph.io/
  - https://docs.dgraph.io/query-language/overview/
  - https://github.com/dgraph-io/dgraph
tags: [databases, graph, dgraph]
created: 2026-12-23
updated: 2026-12-23
---

# Dgraph

Dgraph is a horizontally distributed graph database built in Go, designed for high write throughput and low-latency queries over sharded graphs. It provides a GraphQL-like query language called **DQL** (Dgraph Query Language, formerly GraphQL+-) and a GraphQL API, with data stored in a custom LSM-based key-value store (Badger).

## Types of records it stores

- **Nodes and predicates** — RDF-style triples (`subject–predicate–object`) with typed literals; nodes are identified by UID and may have a type (or `dgraph.type`) and language-tagged text.
- **Relationships** — predicates linking UIDs to UIDs (edges) or to literal values.
- **Role:** hot/warm operational graph data that is written continuously and queried by graph patterns — knowledge graphs, entity graphs, and event/relationship graphs. It is not a cold archive; storage is disk-based (Badger) so capacity exceeds RAM, but the design target is real-time query and ingest traffic.

## Main reason to choose it

**A distributed graph that scales writes horizontally.** Teams pick Dgraph when a single-server graph engine cannot absorb the ingest rate or graph size, and they want a native graph with automatic sharding, Raft replication, and ACID transactions rather than a graph layer bolted onto a big-data store. It is also chosen for its GraphQL integration for app-facing knowledge graphs.

**Typical pairing:** alongside a relational/document system of record that owns master data; Dgraph holds the connected view loaded through bulk imports or streaming, or serves as the graph backend for an application whose primary model is already graph/GraphQL.

## Use cases

- Large, high-write knowledge graphs.
- Entity resolution and identity graphs.
- Fraud and network analysis with continuous ingest.
- Product/search graphs with GraphQL APIs.
- Semantic data platforms and linked-data applications.
- Real-time recommendations over large graphs.

## How it works

- **Storage model:** triples/nodes stored as key-value entries in Badger (LSM tree) across groups; predicates are sharded into groups by the Zero node, and each group is replicated with Raft.
- **Architecture:** Zero nodes manage cluster membership, sharding, and timestamps; Alpha nodes serve queries, mutate data, and run Raft groups; data is indexed with posting lists and predicate indexes.
- **Query languages/API:** DQL for graph queries (including recursive `@recurse`, fuzzy/full-text, geo, and vector similarity in newer releases); GraphQL API (auto-generated schema and custom resolvers); gRPC/HTTP endpoints; official clients (Go, Java, Python, JavaScript, etc.).
- **Indexing:** schema-defined indexes: exact/hash, term, full-text, trigram, geo, date-time, and vector indexes.
- **Transactions/consistency:** distributed ACID transactions with MVCC and snapshot isolation; linearizable reads using timestamps obtained from Zero; upserts and conditional mutations.
- **Replication and scaling:** automatic sharding by predicate group; Raft replication per group (configure replication factor); add Alpha nodes to scale queries and writes; Zero nodes for cluster control (odd number for quorum).
- **Operations:** backup/restore, bulk loader (Dgraph Bulk Loader), CDC, ACL and audit logging; Kubernetes deployments via Helm. Since v25 the server is fully Apache 2.0.

## Strengths

- Horizontal scale for both data size and write throughput via sharding + Raft groups.
- Distributed ACID transactions with MVCC and linearizable reads.
- GraphQL-native API plus a powerful graph query language with recursion and full-text search.
- Simplified licensing: Apache 2.0 since v25.0 (all formerly enterprise features included).
- GraphQL schema/type system integration reduces boilerplate for app backends.

## Weaknesses

- Query language and tooling are Dgraph-specific; smaller ecosystem and talent pool than Neo4j/Cypher.
- Operational complexity: Zero/Alpha groups, sharding by predicate, replication factors, and rebalancing need expertise.
- Sharding is by predicate group, so hot predicates can concentrate load; schema design matters.
- Governance/ownership changed hands (Dgraph Labs → Hypermode → Istari Digital), adding roadmap uncertainty.
- Less mature analytics/algorithm tooling than Neo4j GDS or TigerGraph.

## Key facts

| Aspect | Detail |
|---|---|
| License / hosting | Apache 2.0 since v25.0 (v24 had Apache 2.0 + Dgraph Community License split); self-hosted (Helm/Kubernetes); formerly Dgraph Cloud |
| Query language / API | DQL (GraphQL-like), GraphQL API, gRPC/HTTP, official clients |
| Consistency / transactions | Distributed ACID with MVCC; linearizable reads via Zero timestamps |
| Scaling model | Sharded predicates across Raft groups; scale Alpha (query/write) and Zero (control) nodes horizontally |
| Typical records | UID-addressed nodes and RDF-style predicates/triples |
| Maturity | Production-ready v25; niche adoption, community smaller than leaders |

## When to choose it — and what to pair with it

- **Choose** when the graph needs horizontal write scaling and large data volume, the team wants GraphQL integration, and permissive licensing matters.
- **Avoid** when Cypher compatibility, rich graph analytics libraries, or a large talent pool are priorities; also avoid for simple small graphs.
- **Pair with** a relational/document system of record for source-of-truth entities; Dgraph serves the connected, queryable graph. Use the bulk loader for initial ingestion and CDC/streams for ongoing updates.

## Related notes

- [Graph Databases README](./README.md) — type overview and when to use a graph.
- [Graph databases index](./databases.md) — all graph databases in use.
- [Neo4j](./neo4j.md) — Cypher-based property graph, vertical write scaling.
- [JanusGraph](./janusgraph.md) — alternative distributed graph layered on external storage.
