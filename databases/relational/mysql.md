---
title: MySQL Database
type: database
status: draft
confidence: medium
sources:
  - https://dev.mysql.com/doc/refman/8.4/en/
  - https://www.mysql.com/products/
  - https://dev.mysql.com/doc/mysql-cluster-manager/8.4/en/
tags: [databases, relational, mysql]
created: 2026-12-23
updated: 2026-12-23
---

# MySQL

MySQL is the classic open-source OLTP database behind most of the LAMP/web stack. Owned by Oracle, it is InnoDB-based, SQL-speaking, and widely replicated and managed; it remains one of the most deployed relational engines in the world.

## Types of records it stores

- **Current operational business rows** — accounts, orders, catalog products, sessions, cart state. **Hot/warm transactional records** written and updated on every request.
- **Recent operational history** — the last weeks/months of orders, payments, logs, and audit rows kept in the same schema for transactional lookups.
- **High-volume simple keyed rows** — user settings, counters, lookup tables, feature flags that fit naturally in indexed InnoDB tables.
- **Not its role** — long-retention raw events or aggregate analytics (move to ClickHouse/columnar); binary blobs and huge documents are better in object storage/document stores.

## Main reason to choose it

**One primary reason:** it is the default, best-supported relational database for the web-hosting/PHP/Java ecosystem — mature tooling, enormous talent pool, simple asynchronous replication, and cheap shared hosting everywhere.

Typical pairing contrast: **MySQL stores hot/warm operational rows for web workloads; pair it with Redis for cache/session storage and ClickHouse for historical analytics.** Pick PostgreSQL instead when you need richer extensibility (PostGIS, pgvector, JSONB-heavy modeling) or stronger SQL standard features; pick TiDB when you must scale writes horizontally.

## Use cases

- LAMP/WordPress, e-commerce (e.g. Magento-style stacks), and SaaS web applications.
- Shared hosting and budget managed databases where MySQL is the default offering.
- Java/PHP/Perl legacy estates and enterprise apps already built on MySQL.
- Read-heavy web workloads scaled with asynchronous replicas.
- Simple high-throughput OLTP: user accounts, product catalogs, sessions.
- Source of truth for smaller applications in a MySQL-compatible managed service (RDS, Aurora MySQL, Cloud SQL).

## How it works

- **Storage/engine:** InnoDB is the default (and effectively required) engine: clustered primary-key B-tree, secondary indexes, row-level locking, MVCC via undo logs, redo log and doublewrite buffer. Other engines (MyISAM, MEMORY) are legacy/special-purpose. NDB is used only in MySQL Cluster.
- **Query language:** SQL (MySQL dialect) with stored procedures, triggers, CTEs, window functions (8.0+), and a large JSON function set; `EXPLAIN ANALYZE`.
- **Indexing:** B-tree (clustered primary key + secondary indexes), full-text, spatial (R-tree), multi-valued and functional indexes. InnoDB secondary indexes store the primary key, so PK choice matters.
- **Replication/consistency:** binary-log based asynchronous replication (statement/row/mixed), semi-synchronous option, Group Replication for multi-primary/automatic failover (InnoDB Cluster), MySQL Clone. Default isolation REPEATABLE READ; READ COMMITTED configurable.
- **Scaling model:** primary + read replicas (async); sharding at the application layer or via middleware (Vitess, ProxySQL); Group Replication for HA. MySQL NDB Cluster for in-memory shared-nothing.

## Strengths

- Huge ecosystem, documentation, hosting, and hiring pool; very mature replication.
- Simple to operate for standard OLTP; great read-replica model.
- InnoDB performance is excellent for primary-key and simple indexed access.
- MySQL-compatible cloud services and forks (Aurora MySQL, MariaDB, TiDB, Vitess) reduce lock-in.
- Strong JSON and full-text capability for basic semi-structured use.

## Weaknesses

- Weaker advanced SQL and extension story than PostgreSQL (no PostGIS-class built-ins, fewer index types).
- Historically tricky replication semantics (async failover can lose data; GTID/semi-sync help).
- Clustered PK design and secondary-index PK embedding can surprise developers; schema migrations online are limited.
- Oracle ownership and GPL licensing drive some teams to MariaDB or PostgreSQL.
- Scaling writes horizontally requires app-level sharding or Vitess/TiDB.

## Key facts

| Fact | Detail |
|---|---|
| License / hosting | GPLv2 (with FOSS exception) from Oracle; commercial Oracle editions; managed on RDS/Aurora, Cloud SQL, Azure, PlanetScale, etc. |
| Query language / API | SQL (MySQL dialect), stored programs, JSON functions, drivers for most languages |
| Consistency / transactions | ACID via InnoDB; REPEATABLE READ default; XA/2PC available |
| Scaling model | Vertical + async read replicas; Group Replication HA; app/middleware sharding (Vitess) |
| Typical records | Hot/warm web OLTP rows: users, orders, catalogs, sessions; recent operational history |
| Maturity | First release 1995; extremely widely deployed |

## When to choose it — and what to pair with it

- **Choose** for web/LAMP stacks, existing MySQL estates, and teams needing a cheap, well-known RDBMS with easy read replicas.
- **Choose** when a MySQL-compatible cloud (Aurora MySQL) or sharding layer (Vitess) is the path to scale.
- **Do not choose** when you need rich geospatial/vector/extension support or advanced SQL — use PostgreSQL; when you need horizontal write scale — TiDB, CockroachDB, or ShardingSphere/Vitess.
- **Pair with:** Redis/Valkey for cache and sessions; ClickHouse for historical analytics; S3/object storage for media.

## Related notes

- [Relational databases README](./README.md)
- [Relational databases index](./databases.md)
- [MariaDB](./mariadb.md) · [TiDB](./tidb.md) · [PostgreSQL](./postgresql.md)
- [Key-value overview](../key-value/README.md)
