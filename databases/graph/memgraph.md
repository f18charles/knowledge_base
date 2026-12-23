---
title: Memgraph Database
type: database
status: draft
confidence: medium
sources:
  - https://memgraph.com/docs
  - https://memgraph.com/docs/database/getting-started/community-and-enterprise
  - https://memgraph.com/docs/database/fundamentals/data-durability
tags: [databases, graph, memgraph]
created: 2026-12-23
updated: 2026-12-23
---

# Memgraph

Memgraph is an **in-memory, Cypher-compatible** graph database written in C++. It keeps the property graph in RAM for fast traversal and real-time querying, with durability via snapshots and a write-ahead log, and it is designed to consume streaming data from Kafka, Pulsar, or Redpanda.

## Types of records it stores

- **Nodes and relationships** — property-graph records with labels, types, and properties; edges are directed and can carry properties.
- **Streamed updates** — changes ingested continuously from message streams, plus query results and graph algorithms outputs served to downstream systems.
- **Role:** hot operational graph data — the graph is resident in memory for sub-millisecond traversals and is continuously updated from live events. Not intended for cold storage or very large graphs that cannot fit in RAM; durability files allow restart, but capacity is memory-bound.

## Main reason to choose it

**Real-time graph analytics over streaming data, in memory.** Teams choose Memgraph when the graph must reflect live events (transactions, network telemetry, user activity) and queries must run immediately with in-memory speed, using a Cypher-compatible language and the existing Neo4j driver ecosystem. Its typical fit is cybersecurity, fraud, network analysis, and operational dashboards on a graph that changes continuously.

**Typical pairing:** in front of or fed by a durable system of record (relational/document/Kafka topics) as a hot, continuously updated graph layer; results are written back or cached for operational applications. Not a replacement for a durable system of record for critical data.

## Use cases

- Real-time fraud detection and transaction monitoring.
- Cybersecurity and network-topology analysis over live telemetry.
- Recommendation and personalization on fresh behavior.
- Supply-chain and logistics event graphs.
- Identity and access graphs with streaming updates.
- Graph feature computation for online ML.
- Interactive graph exploration with Memgraph Lab.

## How it works

- **Storage model:** custom in-memory transactional storage engine; different storage modes (in-memory transactional, in-memory analytical, and on-disk transactional in Enterprise) trade speed for size. Each query runs on its own CPU core, and queries execute in parallel across cores.
- **Query languages/API:** Cypher (with extensions); Bolt protocol and Neo4j-compatible drivers; mgconsole CLI; Memgraph Lab GUI; HTTP API. MAGE algorithm library and Python/C++ query modules for custom procedures.
- **Indexing:** label and label-property indexes; full-text and vector indexes.
- **Transactions/consistency:** ACID transactions in the in-memory transactional mode; durability through periodic snapshots plus a write-ahead log replayed on startup.
- **Replication and scaling:** MAIN/REPLICA replication in SYNC, ASYNC, or STRICT_SYNC modes; Community replication uses manual promotion of a replica. Automated high availability with coordinator nodes (Raft-based leader election) and automatic failover is an Enterprise feature. Scaling is vertical (bigger machine = more RAM/cores); no native sharding.
- **Streaming:** built-in stream connectors (Kafka, Pulsar, Redpanda) for continuous ingestion, plus vector search and multi-tenancy in Enterprise.

## Strengths

- In-memory speed with Cypher compatibility and existing Neo4j drivers/tools.
- First-class streaming ingestion for continuously updated graphs.
- Snapshot + WAL durability keeps it recoverable despite being memory-first.
- Multi-core parallel query execution.
- MAGE algorithm library, vector search, and visualization tools.
- Source-available Community edition with production use allowed for internal purposes.

## Weaknesses

- Memory-bound: graph size and cost are limited by RAM; no horizontal write sharding.
- High availability with automatic failover and multi-tenancy are commercial Enterprise features.
- Smaller ecosystem and community than Neo4j.
- In-memory analytical mode blocks writes; durability adds disk I/O in transactional mode.
- BSL 1.1 license (not OSI open source) for Community; converts to Apache 2.0 in 2030.

## Key facts

| Aspect | Detail |
|---|---|
| License / hosting | Community BSL 1.1 (internal production use allowed; converts to Apache 2.0 in 2030); Enterprise commercial; self-managed/cloud VMs/Kubernetes |
| Query language / API | Cypher; Bolt (Neo4j drivers); HTTP; MAGE/query modules |
| Consistency / transactions | ACID in-memory transactions; WAL + snapshots; sync/async/strict-sync replication |
| Scaling model | Vertical (memory + cores); MAIN/REPLICA replication; no sharding; Enterprise HA coordinators |
| Typical records | In-memory property-graph nodes and relationships, continuously streamed updates |
| Maturity | Growing (founded 2016); smaller than Neo4j but active |

## When to choose it — and what to pair with it

- **Choose** when the graph is hot and continuously updated, latency requirements are tight, the graph fits in memory, and Cypher compatibility matters.
- **Avoid** when the graph exceeds RAM, requires write sharding, needs a fully open-source license, or is mostly cold analytical data.
- **Pair with** Kafka/Pulsar topics as the event source and a durable relational/document database as the system of record; use Memgraph as the real-time traversal layer and push computed features/scores downstream.

## Related notes

- [Graph Databases README](./README.md) — type overview and when to use a graph.
- [Graph databases index](./databases.md) — all graph databases in use.
- [Neo4j](./neo4j.md) — disk-based property graph with the broadest Cypher ecosystem.
- [Dgraph](./dgraph.md) — distributed graph for high write throughput.
