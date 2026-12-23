---
title: Microsoft SQL Server Database
type: database
status: draft
confidence: medium
sources:
  - https://learn.microsoft.com/en-us/sql/sql-server/
  - https://learn.microsoft.com/en-us/sql/database-engine/availability-groups/windows/overview-of-always-on-availability-groups-sql-server
  - https://www.microsoft.com/en-us/sql-server/
tags: [databases, relational, sql-server]
created: 2026-12-23
updated: 2026-12-23
---

# Microsoft SQL Server

Microsoft SQL Server is the default relational database for Windows- and .NET-centric enterprises, with strong built-in BI/data-integration tooling (SSRS/SSIS, Power BI) and T-SQL. It also runs on Linux and in containers, and is available as Azure SQL (PaaS), Managed Instance, and SQL Server on Azure VMs.

## Types of records it stores

- **Enterprise operational business rows** — ERP/CRM records, finance, HR, inventory, customer data. **Hot/warm transactional rows** read/written via T-SQL and ORMs (Entity Framework, Dapper).
- **Operational reporting data** — recent history and aggregates for dashboards and SSRS/Excel/Power BI reports (warm).
- **Semi-structured data** — JSON stored in `NVARCHAR` with JSON functions, XML columns, and spatial types alongside relational tables.
- **Not its role** — very large append-only event history or warehouse-scale analytics; offload to a dedicated warehouse/columnar store, though columnstore indexes cover moderate analytics.

## Main reason to choose it

**One primary reason:** it is the natural, best-integrated database for Microsoft/.NET/Windows enterprises — T-SQL, Active Directory/Entra auth, Visual Studio/Entity Framework, Power BI/SSIS, and Azure operations as one vendor stack.

Typical pairing contrast: **SQL Server stores the hot/warm transactional source of truth for Microsoft-centric shops; pair it with Power BI/Fabric or a dedicated warehouse for large analytical reporting, and with Redis for cache.** For Linux-first polyglot stacks, PostgreSQL or MySQL is usually the better fit; choose SQL Server because of the Microsoft ecosystem and skills, not because of raw capability.

## Use cases

- .NET/ASP.NET Core line-of-business applications (ERP, CRM, HR, finance).
- Enterprises standardized on Windows Server, Active Directory, and Microsoft tooling.
- Internal reporting and BI with SSRS, Power BI, and Excel integration.
- Mixed transactional + moderate analytical workloads using columnstore indexes.
- Azure-hosted applications (Azure SQL Database, Azure SQL Managed Instance).
- Legacy T-SQL applications and third-party vendor products (many ISVs ship on SQL Server).

## How it works

- **Storage/engine:** data stored in 8 KB pages in data files grouped in filegroups, transaction log with recovery models (full/bulk-logged/simple); buffer pool; MVCC via row versioning when `READ_COMMITTED_SNAPSHOT` is enabled. In-memory OLTP (Hekaton) for memory-optimized tables. Columnstore indexes (clustered/nonclustered) for analytics.
- **Query language:** T-SQL (transactions, stored procedures, functions, triggers); SQL Server Integration Services (SSIS) and Analysis Services (SSAS); PolyBase for external data.
- **Indexing:** clustered (one per table) and nonclustered B-tree indexes, included columns, filtered indexes, columnstore, spatial, XML, full-text, hash indexes (memory-optimized).
- **Replication/consistency:** Always On Availability Groups (synchronous/async replicas, automatic failover), Failover Cluster Instances, database mirroring (legacy), transactional/merge replication, log shipping, Azure SQL geo-replication. Snapshot isolation and read committed snapshot available.
- **Scaling model:** scale-up; read-scale via readable secondary replicas in AGs; sharding via Azure SQL elastic pools/elastic query or app-level; SQL Server 2025 adds tighter Azure integration.

## Strengths

- Deep integration with the Microsoft stack (Entra ID, .NET, Visual Studio, Power BI, SSIS, Azure).
- Excellent tooling: SSMS, Query Store, Extended Events, Data Tools.
- Strong built-in HA/DR (Always On) and BI/ETL capabilities.
- Columnstore and in-memory OLTP handle moderate analytics and hot OLTP in one engine.
- Mature T-SQL ecosystem and enormous enterprise installed base.

## Weaknesses

- Licensing is costly (core-based; Express has 10 GB limit; Developer is free for dev/test only).
- Primarily tied to the Microsoft ecosystem; Linux support exists but the tooling/ecosystem skews Windows.
- Historically weaker cross-platform/cloud-neutral image than PostgreSQL/MySQL.
- Scale-out across regions requires additional cloud services; SQL Server itself is primarily scale-up + read replicas.
- Some quirks (recovery model, log growth, AG complexity) require skilled DBAs.

## Key facts

| Fact | Detail |
|---|---|
| License / hosting | Commercial (Standard/Enterprise, core-based); free Express and Developer editions; Azure SQL (DB, Managed Instance, VM) and on-prem/Linux containers |
| Query language / API | T-SQL; drivers (ADO.NET, ODBC, JDBC); SSIS/SSAS/SSRS tooling |
| Consistency / transactions | Full ACID; Read Committed default; RCSI/snapshot isolation; AG synchronous/async replicas |
| Scaling model | Scale-up; readable secondaries via Always On; Azure elastic pools/sharding; app-level sharding |
| Typical records | Hot/warm enterprise transactional rows, operational reporting data, JSON/XML attributes |
| Maturity | Since 1989; mature enterprise platform, SQL Server 2022/2025 generation |

## When to choose it — and what to pair with it

- **Choose** for .NET/Windows enterprises, ISV products based on SQL Server, and teams using Microsoft BI/ETL tooling.
- **Choose** when Azure SQL (DB or Managed Instance) fits your cloud strategy.
- **Do not choose** on Linux-first/cost-sensitive polyglot stacks where PostgreSQL/MySQL covers the need; avoid for very large analytics workloads.
- **Pair with:** Power BI/Fabric or a warehouse for large analytics; Redis for cache; Azure Service Bus/Event Hubs or Kafka for messaging; Azure Blob/ADLS for files.

## Related notes

- [Relational databases README](./README.md)
- [Relational databases index](./databases.md)
- [Oracle Database](./oracle.md) · [PostgreSQL](./postgresql.md) · [Amazon Aurora](./amazon-aurora.md)
- [Key-value overview](../key-value/README.md)
