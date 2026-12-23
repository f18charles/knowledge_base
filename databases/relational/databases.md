# Relational Databases in Use

Index of relational databases covered in this knowledge base. Tables and SQL with ACID transactions; each database has a detailed profile in its own file. This list focuses on systems actively used in production today; it is not exhaustive of every SQL engine.

## Index

| Database | Records stored | Main reason to choose it | License / hosting | Status |
|---|---|---|---|---|
| [PostgreSQL](./postgresql.md) | Hot/warm transactional business rows; recent operational history; JSONB metadata | Full ACID + SQL + extensions with no license cost; default open-source OLTP | Open source (PostgreSQL License); managed everywhere | Dominant / very active |
| [MySQL](./mysql.md) | Hot/warm web OLTP rows (users, orders, catalogs, sessions) | Default RDBMS for LAMP/web/PHP/Java ecosystems; simple replication | Open source (GPLv2) + Oracle commercial editions; managed everywhere | Very widely used |
| [MariaDB](./mariadb.md) | Hot/warm MySQL-style transactional rows | Drop-in, foundation-governed MySQL alternative; Galera multi-primary HA | Open source (GPLv2) + commercial; fewer managed clouds | Widely used |
| [SQLite](./sqlite.md) | Hot local/embedded app state; small edge-service datasets; test fixtures | In-process, zero-admin single-file database | Public domain; embedded library (no server) | Ubiquitous (most deployed DB) |
| [Oracle Database](./oracle.md) | Hot/warm mission-critical enterprise rows + long-retention operational history | Most complete commercial enterprise RDBMS (RAC, Data Guard, Exadata) | Commercial; OCI/Autonomous, Oracle Database@Azure/AWS, on-prem | Long-lived, high cost |
| [Microsoft SQL Server](./sql-server.md) | Hot/warm enterprise rows + operational reporting data | Best integration with Microsoft/.NET/Windows/BI stack | Commercial + free Express/Developer; Azure SQL; on-prem/Linux | Widely used in enterprises |
| [Amazon Aurora](./amazon-aurora.md) | Hot/warm transactional rows and recent history on AWS | Managed MySQL/PostgreSQL-compatible OLTP with shared-storage HA and read replicas | Commercial AWS managed service | Very common on AWS |
| [CockroachDB](./cockroachdb.md) | Distributed hot/warm transactional rows; geo-partitioned tenant data | Serializable distributed SQL with multi-region survival and horizontal write scale | CockroachDB Software License (source-available); CockroachDB Cloud | Active |
| [TiDB](./tidb.md) | Large-scale MySQL-compatible OLTP rows + HTAP-queryable data | Horizontal scale-out for MySQL workloads with TiFlash HTAP | Apache 2.0 + TiDB Cloud; TiDB Operator | Active, popular in APAC |
| [Google Cloud Spanner](./google-cloud-spanner.md) | Globally distributed transactional rows; interleaved parent/child entities | Globally consistent (linearizable) managed SQL with 99.999% multi-region SLA | Proprietary, Google Cloud only | Active |

## How to choose (short)

- Default new open-source project: **PostgreSQL**.
- Existing PHP/Java/web stack or LAMP hosting: **MySQL**; open-governance drop-in: **MariaDB**.
- Embedded/mobile/local/edge single-writer: **SQLite**.
- Enterprise Windows/.NET: **SQL Server**; legacy enterprise/mission-critical: **Oracle**.
- Managed on AWS: **Aurora**.
- Horizontal write scale or global distribution: **CockroachDB** (PostgreSQL-compatible), **TiDB** (MySQL-compatible), or **Spanner** (GCP-only, global consistency).
- Pair whichever you pick with Redis/Valkey for cache, a columnar store (ClickHouse/warehouse) for historical analytics, and object storage for blobs.
