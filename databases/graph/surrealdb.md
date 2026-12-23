---
title: SurrealDB Database
type: database
status: draft
confidence: medium
sources:
  - https://surrealdb.com/docs
  - https://surrealdb.com/docs/surrealql
  - https://surrealdb.com/license
tags: [databases, graph, surrealdb]
created: 2026-12-23
updated: 2026-12-23
---

# SurrealDB

SurrealDB is a multi-model database written in Rust that combines document, graph, key-value, relational, time-series, and vector features under one engine and one SQL-like query language, **SurrealQL**. Relationships are expressed as record links and edge records, making graph traversal a native operation rather than an afterthought.

## Types of records it stores

- **Documents/records** — JSON-like objects stored in tables with a unique record ID (`table:id`); schemaless or schemafull (`DEFINE TABLE`).
- **Graph edges** — records with `in` and `out` fields linking two record IDs (or `RELATE` statements), with optional edge properties.
- **Other shapes** — arrays/objects as nested values, geospatial points, vectors, and time-series-like event records.
- **Role:** hot operational application data where the same record participates in entity, relationship, and real-time query patterns. Embedded/in-memory, single-node disk, and distributed deployments exist, so it can serve as an application's primary database as well as a real-time backend; not positioned for cold archival or large-scale analytics.

## Main reason to choose it

**A single unified backend for real-time, connected applications.** Teams choose SurrealDB when they want documents, graph traversal, relational-style constraints, and live query subscriptions in one database and one query language, avoiding a stack of document store + graph store + realtime layer. The embedded mode and Rust single binary also lower the barrier for small services and edge deployments.

**Typical pairing:** can be the primary application system of record for new apps; in larger estates it sits alongside a relational warehouse/analytics stack and external systems for cold data. Live queries push changes to frontends without a separate pub/sub layer.

## Use cases

- Real-time collaborative and chat/social applications with live queries.
- Graph-backed product features (follow graphs, permissions, recommendations).
- Serverless/edge apps using the embedded engine (WASM, in-process).
- Knowledge graphs and content apps mixing documents and links.
- Multi-tenant SaaS backends with row/field-level permissions.
- Event-like and time-series-ish application data with geospatial/vector search.
- Rapid prototyping where one database replaces several.

## How it works

- **Storage engines:** in-memory (volatile), embedded disk engines (RocksDB, SurrealKV), and distributed deployments via TiKV or the commercial distributed engine (SurrealDS in Cloud/Enterprise). Single-node and embedded are the common production paths.
- **Query language/API:** SurrealQL (SQL-like, supports graph traversal and record links, transactions, functions, permissions); HTTP REST, WebSocket (live queries), GraphQL and GQL support (evolving); SDKs for JavaScript, Python, Rust, Go, Java, .NET, and more.
- **Indexing:** schemafull indexes (unique, search analyzers, full-text, vector), plus schemaless tables without indexes; calculated indexes/views in recent releases.
- **Transactions/consistency:** multi-statement ACID transactions on a single node; distributed consistency depends on the storage backend (TiKV/SurrealDS); MVCC-style versioning.
- **Authorization:** first-class row- and field-level permissions defined on tables (`DEFINE TABLE ... PERMISSIONS`), plus scopes/authentication and bearer tokens — a notable differentiator.
- **Scaling:** vertical on single node; distributed storage scales horizontally (Cloud/Enterprise for SurrealDS; TiKV as an open backend), with feature and maturity constraints compared to single-node.

## Strengths

- Multi-model breadth: document + graph + relational + vector + time-series in one query language.
- Live query subscriptions over WebSocket work out of the box.
- Powerful built-in row/field-level permissions and auth.
- Embedded mode and single binary make local/edge development simple.
- Active development pace and modern Rust implementation.

## Weaknesses

- Young product with fast-moving releases and breaking changes between major versions (2.x → 3.x → 4.x); APIs and best practices still settling.
- Distributed mode is newer and less battle-tested than single-node; some scaling features are Cloud/Enterprise only.
- BSL 1.1 license (not OSI open source; converts to Apache 2.0 per version after up to four years; cannot offer as a DBaaS).
- Smaller ecosystem, fewer third-party integrations and practitioners; limited independent operational literature.
- Multi-model generality can mean less depth in each model than specialized engines (e.g., advanced graph algorithms).

## Key facts

| Aspect | Detail |
|---|---|
| License / hosting | Core BSL 1.1 (free to self-host; DBaaS restricted; converts to Apache 2.0 on change dates); SDKs Apache 2.0/MIT; Surreal Cloud managed; self-hosted/embedded |
| Query language / API | SurrealQL; HTTP, WebSocket live queries; GraphQL/GQL; multi-language SDKs |
| Consistency / transactions | Multi-statement ACID transactions; distributed semantics depend on backend |
| Scaling model | Embedded → single node → distributed (TiKV/SurrealDS); horizontal scaling mainly Cloud/Enterprise |
| Typical records | Record-ID documents, `RELATE` edge records (`in`/`out`), geo/vector/time-series values |
| Maturity | Emerging (first release 2022); rapid versioning, not yet conservative |

## When to choose it — and what to pair with it

- **Choose** for new real-time applications that benefit from documents + graph + live queries + fine-grained permissions in one engine, and when the team accepts a fast-evolving product.
- **Avoid** when you need long-term stability, deep graph algorithms, a large hiring pool, OSI open-source licensing, or proven distributed scale.
- **Pair with** a mature relational warehouse for analytics/reporting and durable backups; if graph is the dominant, highest-scale workload, pair SurrealDB with (or choose) a dedicated graph engine instead.

## Related notes

- [Graph Databases README](./README.md) — type overview and when to use a graph.
- [Graph databases index](./databases.md) — all graph databases in use.
- [ArangoDB](./arangodb.md) — more mature multi-model document + graph database.
- [Neo4j](./neo4j.md) — dedicated property graph engine for traversal-first workloads.
