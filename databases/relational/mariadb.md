---
title: MariaDB Database
type: database
status: draft
confidence: medium
sources:
  - https://mariadb.org/docs/
  - https://mariadb.com/kb/en/
  - https://mariadb.org/about/
tags: [databases, relational, mariadb]
created: 2026-12-23
updated: 2026-12-23
---

# MariaDB

MariaDB is the community-governed fork of MySQL, maintained by the MariaDB Foundation with commercial support from MariaDB plc. It keeps MySQL compatibility and the InnoDB default while adding its own storage engines and clustering options (Galera). It is the usual choice when a team wants a MySQL-compatible database without Oracle's licensing.

## Types of records it stores

- **Current operational business rows** — users, orders, catalogs, subscriptions, billing state. **Hot/warm transactional rows** accessed by primary key and indexed lookups.
- **Recent operational history** — recent orders/audit events kept joinable with current state.
- **Mixed relational + semi-structured rows** — JSON stored as `LONGTEXT` with `JSON_VALID` checks and virtual columns, or dynamic columns.
- **Not its role** — historical analytics at scale (pair with a columnar store) or huge document-style values.

## Main reason to choose it

**One primary reason:** it is a drop-in, GPL-licensed MySQL replacement that avoids Oracle stewardship while keeping the MySQL wire protocol, SQL dialect, and tooling — and it adds Galera-based synchronous multi-primary clustering.

Typical pairing contrast: **MariaDB replaces MySQL as the hot/warm transactional store; pair it with Redis/Valkey for cache and ClickHouse for historical analytics.** If you want the richest SQL/extensions, choose PostgreSQL; if you already run MySQL and do not need Galera, staying on MySQL may be lower-friction.

## Use cases

- MySQL migrations driven by licensing or governance concerns (web hosting, public sector, open-source-first companies).
- Debian/Ubuntu-based web stacks where MariaDB is the default package (e.g. many LAMP hosts).
- High-availability web/OLTP clusters using Galera synchronous replication.
- Internal business apps, CMS/WordPress sites, and SaaS backends on a MySQL-compatible engine.
- Analytics-on-transactional data via the ColumnStore engine for moderate OLAP.
- Legacy MySQL applications that need a compatible engine with newer features (sequences, temporal tables, Oracle-compatible mode).

## How it works

- **Storage/engine:** InnoDB default; Aria (crash-safe MyISAM replacement for internal tables), MyISAM (legacy), ColumnStore (columnar for analytics), MEMORY, S3 (S3-backed tables in recent versions), Spider (sharding).
- **Query language:** SQL (MySQL-compatible) with stored procedures, triggers, CTEs, window functions, JSON functions, dynamic columns; `sql_mode=ORACLE` compatibility mode.
- **Indexing:** B-tree clustered InnoDB indexes, full-text, spatial, virtual-column indexes; hash indexes for MEMORY.
- **Replication/consistency:** binary-log async replication; Galera Cluster provides synchronous, multi-primary replication with certification-based conflict detection (InnoDB-only); semi-synchronous replication; MaxScale proxy for routing/failover. Default isolation REPEATABLE READ.
- **Scaling model:** vertical + async read replicas + Galera for HA; sharding via Spider, MaxScale, or app-level; ColumnStore for analytical scale-out.

## Strengths

- Very high MySQL compatibility: drivers, ORMs, and tools mostly work unchanged.
- GPLv2 open source governed by a foundation, not a single vendor.
- Galera gives synchronous multi-primary HA with automatic node joining.
- Extra engines and features: ColumnStore, sequences, temporal tables, system-versioned tables, Oracle mode.
- Mature replication and a large installed base via distro packaging.

## Weaknesses

- Smaller ecosystem/momentum than MySQL and PostgreSQL; some tools and cloud services target MySQL first.
- Feature drift from MySQL: some MySQL 8/9 features arrive later or differ; replication between MySQL and MariaDB is not always seamless.
- Galera is complex under write contention (certification failures) and multi-primary conflicts must be designed for.
- Fewer managed cloud options than MySQL/PostgreSQL.
- Same single-primary write-scaling limits as MySQL outside Galera/ColumnStore.

## Key facts

| Fact | Detail |
|---|---|
| License / hosting | GPLv2; MariaDB Foundation + MariaDB plc; managed via SkySQL, RDS/Cloud SQL (compatibility), and many hosts |
| Query language / API | SQL (MySQL-compatible), stored programs, JSON, dynamic columns, Oracle mode |
| Consistency / transactions | ACID via InnoDB; Galera synchronous certification-based cluster; REPEATABLE READ default |
| Scaling model | Primary + replicas; Galera multi-primary; Spider/app sharding; ColumnStore for OLAP |
| Typical records | Hot/warm MySQL-style transactional rows and recent operational history |
| Maturity | Forked from MySQL in 2009; mature, widely packaged |

## When to choose it — and what to pair with it

- **Choose** when you are running MySQL and want an open-governance, drop-in alternative, especially on Linux distros where it is default.
- **Choose** when you need synchronous multi-primary HA with Galera.
- **Do not choose** when your cloud vendor only supports MySQL/PostgreSQL engines (Aurora has no MariaDB engine) or when you need PostgreSQL-specific extensions.
- **Pair with:** Redis/Valkey for caching; ClickHouse/ColumnStore for analytics; MaxScale for routing and failover.

## Related notes

- [Relational databases README](./README.md)
- [Relational databases index](./databases.md)
- [MySQL](./mysql.md) · [TiDB](./tidb.md) · [PostgreSQL](./postgresql.md)
- [Key-value overview](../key-value/README.md)
