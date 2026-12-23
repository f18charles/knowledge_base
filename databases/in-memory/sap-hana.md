---
title: SAP HANA Database
type: database
status: draft
confidence: medium
sources:
  - https://help.sap.com/docs/SAP_HANA_PLATFORM
  - https://www.sap.com/products/data-cloud/hana.html
  - https://help.sap.com/docs/SAP_HANA_CLOUD
tags: [databases, in-memory, sap-hana]
created: 2026-12-23
updated: 2026-12-23
---

# SAP HANA

SAP HANA is SAP's commercial **in-memory relational database** with both columnar and row storage engines, ACID transactions, and built-in analytics, spatial, text, graph, and predictive processing. It is the database under SAP S/4HANA and the center of SAP's real-time ERP and data platform offerings, delivered as on-premise appliance/software or as the managed SAP HANA Cloud.

## Types of records it stores

- **Relational tables** — column-store tables (default; compressed, optimized for scans and aggregation) and row-store tables (optimized for point access and small OLTP sets).
- **ERP and business records** — S/4HANA's entire operational dataset: accounting documents, orders, inventory, master data, and planning data, plus analytical views and calculation models.
- **Hot and warm operational/analytical data** — the primary store for live ERP transactions with real-time analytics on the same data. Data aging and tiering move colder historical data to disk/NLS tiers; the in-memory column store is the hot working set. HANA is designed as a system of record, not merely a cache.

## Main reason to choose it

**In-memory ERP and real-time analytics tightly tied to SAP.** Organizations pick HANA because S/4HANA and SAP's Business Technology Platform require it, and because it lets transactional ERP data and analytical aggregations run in one in-memory columnar engine without a separate data warehouse copy. Outside SAP-centric estates it is rarely chosen.

**Typical pairing:** it *is* the system of record for ERP/analytics in SAP landscapes (S/4HANA, BW/4HANA on HANA). It is paired with SAP DataSphere/SLT for integration, and with non-SAP sources through Smart Data Integration; external applications read it via SQL/JDBC/ODBC or OData/CDS views.

## Use cases

- SAP S/4HANA ERP (finance, supply chain, manufacturing, sales) as the primary database.
- Real-time operational reporting and planning without extracting to a separate warehouse.
- SAP BW/4HANA data warehousing and mixed OLTP/OLAP workloads.
- Advanced analytics: predictive (APL/PAL), text search, spatial, graph (HANA Graph), and vector search in HANA Cloud.
- Multi-tenant SaaS on HANA Cloud with tenant databases.
- Real-time replication and virtualization of external data (SDL/SDI).
- Enterprise applications needing ACID SQL plus in-memory aggregation at scale.

## How it works

- **Storage model:** in-memory row and column stores; column store with dictionary encoding and compression (main, delta, and LOB storage); persistence via savepoints, redo logs, and data/log backups on disk or storage; data aging/tiering for cold data. Hybrid memory/disk handling keeps hot data in RAM.
- **Query language/API:** SQL plus SQLScript (procedural SQL with pushdown), CDS views; JDBC/ODBC, OData, REST; application server integration via SAP ABAP/Java; calculation views and modeling in the web-based development tools (BASIS/Datasphere).
- **Indexing and optimization:** column-store scans, inverted indexes, JSON/document store (HANA JSON Document Store), full-text and spatial indexes, graph engine, vector engine (HANA Cloud); parallel multi-core query execution and query planning aware of column vs row storage.
- **Transactions/consistency:** full ACID with MVCC, savepoints, crash recovery, and statement-level consistency; distributed scale-out transactions with two-phase commit.
- **Scaling:** scale-up on large symmetric multiprocessor hosts is the norm; scale-out clusters with data partitioning (shared-nothing) and standby nodes for capacity/HA, plus read-enabled secondaries for some workloads. Multi-tenant database containers (MDC) isolate tenants.
- **High availability/DR:** host auto-failover, system replication (sync/async) to a secondary site, backups; SAP HANA Cloud is managed by SAP with elastic compute/storage tiers.

## Strengths

- Column store in memory delivers fast aggregation and real-time analytics on operational data.
- Deep integration with SAP applications, data models, and tools (S/4HANA, BW/4HANA, BTP).
- Full ACID SQL with enterprise features (MDC, HA/DR, security, auditing, encryption).
- Broad multi-engine capabilities (graph, spatial, text, predictive, vector) inside one database.
- Removes ETL latency for SAP reporting by eliminating data copies.

## Weaknesses

- Very expensive (hardware, memory, licensing); costs grow steeply with data volume.
- Strong vendor lock-in to SAP; skills scarce and SAP-specific.
- Operational complexity and rigidity; appliance-like sizing and change control are heavy.
- In-memory capacity is costly, requiring data aging/tiering and careful modeling.
- For non-SAP workloads, other databases are usually cheaper and simpler.

## Key facts

| Aspect | Detail |
|---|---|
| License / hosting | Commercial/proprietary (SAP); on-premise, SAP-managed HANA Cloud, and HANA Express (free limited developer edition) |
| Query language / API | SQL, SQLScript, CDS views; JDBC/ODBC, OData/REST; SAP ABAP/Java integration |
| Consistency / transactions | Full ACID, MVCC, savepoints, distributed 2PC in scale-out |
| Scaling model | Scale-up (primary) and scale-out with data partitioning/standby nodes; MDC multi-tenancy; cloud elastic tiers |
| Typical records | Column-store and row-store relational tables, ERP business documents, analytical views |
| Maturity | Mature (GA 2011); dominant in SAP landscapes, niche elsewhere |

## When to choose it — and what to pair with it

- **Choose** when running SAP S/4HANA or BW/4HANA, when ERP transactions and real-time analytics must share one in-memory engine, or when European/enterprise SAP compliance requirements dictate it.
- **Avoid** for greenfield non-SAP applications, cost-sensitive workloads, or teams without SAP expertise; a mainstream RDBMS plus a cache/warehouse is usually a better fit.
- **Pair with** SAP DataSphere/SLT and non-SAP sources via SDI for data integration; use HANA Cloud for elastic or cloud-native SAP scenarios, and keep cold historical data in tiering/NLS rather than expensive memory.

## Related notes

- [In-Memory Databases README](./README.md) — type overview and when to use memory-first storage.
- [In-memory databases index](./databases.md) — all in-memory stores in use.
- [Oracle TimesTen](./timesten.md) — another commercial in-memory RDBMS for ultra-low-latency OLTP.
- [Apache Ignite](./ignite.md) — open-source memory-first data grid with SQL.
