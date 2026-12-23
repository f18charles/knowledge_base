---
title: FerretDB Database
type: database
status: draft
confidence: medium
sources:
  - https://docs.ferretdb.io/
  - https://github.com/FerretDB/FerretDB
  - https://docs.ferretdb.io/diff/
tags: [databases, document, ferretdb]
created: 2026-12-23
updated: 2026-12-23
---

# FerretDB

FerretDB is an open-source MongoDB wire-protocol proxy that translates MongoDB commands into SQL executed on PostgreSQL. It lets MongoDB-compatible applications keep using MongoDB drivers while PostgreSQL remains the actual system of record.

## Types of records it stores

- **Mutable operational documents** — the same JSON/BSON application documents a MongoDB app would store (profiles, catalogs, content, app state), persisted inside PostgreSQL tables.
- **PostgreSQL-resident data** — documents are stored in Postgres collections using JSONB/BSON-compatible storage and can coexist with relational tables in the same database.
- **Hot/warm role:** live operational document store. Historical/statistical analytics belongs in a columnar warehouse or in Postgres read replicas/analytics tooling, not in FerretDB itself.

## Main reason to choose it

One primary reason: **the MongoDB API on top of open-source PostgreSQL, avoiding a second operational database and SSPL licensing.** Teams pick it when they have MongoDB-style apps or tooling but want Postgres as the single system of record (existing backups, HA, compliance, SQL access to the same data). Pair with PostgreSQL's relational tables for transactional/relational records and ClickHouse/BigQuery for historical/statistical records.

## Use cases

- Running MongoDB-driver applications on an existing PostgreSQL estate.
- Consolidating operational data on Postgres while supporting MongoDB tooling.
- Internal tools/prototypes that want MongoDB API without operating MongoDB.
- Applications needing SQL joins between document collections and relational tables in the same Postgres database.
- Organizations with SSPL concerns that still want a MongoDB-compatible interface.
- Managed/cloud deployments where Postgres is the approved database platform.

## How it works

- **Architecture:** FerretDB is a stateless proxy speaking the MongoDB wire protocol; it authenticates clients and translates commands into SQL against a PostgreSQL backend (backend connection configured via URL/credentials).
- **Storage model:** documents are stored in PostgreSQL collections (backed by tables) per database; FerretDB 2.x uses the MongoDB-compatible DocumentDB PostgreSQL extension for broader BSON/query compatibility, while earlier versions relied on plain JSONB storage.
- **Query API:** MongoDB drivers, `mongosh`, and MongoDB CRUD/aggregation commands supported to the extent documented in FerretDB's compatibility matrix; `explain`, indexes, and aggregation stages are progressively implemented.
- **Indexing:** MongoDB-style indexes (single, compound, unique, TTL, partial, etc. depending on support) map to PostgreSQL indexes; query plans are ultimately PostgreSQL plans.
- **Consistency/transactions:** inherits PostgreSQL ACID guarantees; supports MongoDB sessions/transactions where implemented; single-writer PostgreSQL primary; read scaling through Postgres replicas is not transparently handled by FerretDB.
- **Scaling:** no built-in sharding; scale vertically or with PostgreSQL partitioning/replication; run multiple stateless FerretDB instances behind a load balancer against one highly available Postgres cluster.
- **Operations:** Docker images, Kubernetes Helm charts, Debian/RPM packages; managed FerretDB offerings and self-hosting.

## Strengths

- Reuses PostgreSQL operations: backups, PITR, HA, encryption, IAM/roles (depending on deployment).
- Open source under Apache 2.0; no SSPL obligations.
- MongoDB wire protocol means many existing drivers and tools work unchanged.
- SQL access to document data in the same database enables joins with relational tables.
- Stateless proxy scales horizontally for connection handling.

## Weaknesses

- Younger project with an incomplete MongoDB feature/aggregation compatibility surface; some commands and index types unsupported.
- Performance characteristics differ from MongoDB and depend heavily on PostgreSQL query plans.
- No native sharding or MongoDB-style replication topology; scaling relies on PostgreSQL.
- Smaller community and fewer integrations than MongoDB.
- PostgreSQL becomes a hard dependency and a scaling bottleneck for very write-heavy document workloads.

## Key facts

| Aspect | Detail |
|---|---|
| License / hosting | Apache 2.0 (open source); self-hosted, Docker/Kubernetes, managed options |
| Query language/API | MongoDB wire protocol and drivers, translated to SQL on PostgreSQL |
| Consistency/transactions | Inherits PostgreSQL ACID; MongoDB sessions/transactions partially supported |
| Scaling model | Stateless proxy plus PostgreSQL (vertical, replicas, partitioning); no native sharding |
| Typical records | Mutable operational documents stored in Postgres (hot/warm) |
| Maturity | Emerging (first release 2021); production use growing |

## When to choose it — and what to pair with it

- **Choose when** PostgreSQL is already your standard and you want MongoDB API compatibility without adding a second database or SSPL obligations.
- **Validate against the compatibility matrix** before committing; test aggregations, indexes, and drivers used by the app.
- **Avoid** for write-heavy, sharded MongoDB workloads or apps depending on advanced MongoDB features (Atlas Search, change streams, latest transactions semantics).
- **Pair** with PostgreSQL relational tables for transactional records and ClickHouse/BigQuery for historical/statistical records; FerretDB fronts the document API.

## Related notes

- [Document databases README](./README.md)
- [Document databases index](./databases.md)
- [MongoDB](./mongodb.md) · [DocumentDB](./documentdb.md)
- [Relational README](../relational/README.md) — PostgreSQL hot/warm transactional layer
- [Column-oriented README](../column-oriented/README.md) — analytics history layer
