# Relational Databases in Use

Databases that store data as tables and speak SQL, with notes on where each is common. This list focuses on systems actively used in production today; it is not exhaustive of every SQL engine.

## Quick table

| Database | Model / family | Primary use | License / hosting | Status |
|---|---|---|---|---|
| PostgreSQL | Relational, extensible | Default open-source OLTP, JSONB, PostGIS | Open source (PostgreSQL License) | Dominant / very active |
| MySQL | Relational | Web OLTP, LAMP stacks | Open source (GPL) + commercial Oracle editions | Very widely used |
| MariaDB | Relational (MySQL fork) | Web OLTP, drop-in MySQL alternative | Open source (GPL) | Widely used |
| SQLite | Embedded relational (file) | Local/app/mobile, edge, tests, small services | Public domain | Ubiquitous (most deployed DB) |
| Oracle Database | Relational, enterprise | Large enterprise ERP/finance, legacy estates | Commercial | Long-lived, high cost |
| Microsoft SQL Server | Relational, enterprise | Windows/.NET enterprises, BI, T-SQL shops | Commercial + free editions | Widely used in enterprises |
| Amazon Aurora | Cloud relational (MySQL/PostgreSQL-compatible) | AWS-managed OLTP at scale | Commercial (AWS) | Very common on AWS |
| CockroachDB | Distributed SQL / NewSQL | Globally distributed OLTP, geo-partitioning | Commercial + open-core | Active |
| TiDB | Distributed SQL / NewSQL (MySQL-compatible) | HTAP, scale-out MySQL workloads | Open source (Apache 2.0) + managed | Active, popular in Asia |
| Google Cloud Spanner | Distributed SQL / NewSQL | Global strongly consistent OLTP | Commercial (GCP) | Active |

## Profiles

**PostgreSQL** — the default choice for new open-source relational projects. ACID, MVCC, rich types, JSONB, full-text search, PostGIS, extensions (TimescaleDB, pgvector, Citus). Extremely active community and managed everywhere (RDS/Aurora, Cloud SQL, Azure, Supabase, Neon). Handles both OLTP and moderate analytics.

**MySQL / MariaDB** — the classic LAMP/web OLTP database. Huge installed base, simple replication and clustering (InnoDB, Group Replication; MariaDB Galera). MySQL is owned by Oracle; MariaDB is the community-governed fork and drop-in for most workloads. Both dominate shared hosting and legacy PHP/Java apps.

**SQLite** — an embedded library, not a server: a single file, zero administration. The most widely deployed database engine (phones, browsers, desktops, IoT). Increasingly used server-side for small/read-heavy services and edge (LiteFS, Turso/libSQL). Excellent for development and tests; weak for high-write concurrent multi-node workloads.

**Oracle Database** — the traditional enterprise giant: RAC clustering, PL/SQL, Exadata, strong partitioning and tuning. Still everywhere in banking, telecom, ERP; expensive and complex, with steady migration pressure toward PostgreSQL/cloud databases.

**Microsoft SQL Server** — the default for Windows-centric/.NET enterprises. T-SQL, strong BI/SSRS/SSIS integration, Always On availability groups, Azure SQL. Also runs on Linux and containers.

**Amazon Aurora** — AWS-managed MySQL/PostgreSQL-compatible engine with separated compute/storage, read replicas, global databases, and serverless mode. Common default for OLTP on AWS when you want managed scale without sharding.

**CockroachDB** — distributed SQL: serializable transactions, Raft replication, multi-region survival, geo-partitioning; PostgreSQL wire compatibility. Used when global consistency and regional failover are requirements.

**TiDB** — MySQL-compatible distributed SQL with HTAP (TiFlash columnar replica). Popular for horizontal scale-out of MySQL workloads, especially in China/APAC and for real-time analytics on transactional data.

**Google Cloud Spanner** — Google's globally distributed, externally consistent SQL database (TrueTime); strong consistency at global scale. Used by Google and GCP customers needing multi-region OLTP without giving up SQL.

## How to choose (short)

- Default new project: **PostgreSQL**.
- Existing PHP/Java/web stack: **MySQL/MariaDB**.
- Embedded/mobile/local: **SQLite**.
- Enterprise Windows/.NET: **SQL Server**; legacy enterprise: **Oracle**.
- Managed on AWS: **Aurora**; global distribution: **CockroachDB**, **Spanner**, or **TiDB**.
