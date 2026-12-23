# Column-Oriented / Wide-Column Databases in Use — Index

Two families share this type. **Wide-column** = distributed sparse column-family stores for high-volume write/operational history at scale. **Columnar analytics** = engines/warehouses optimized for scans and aggregation over **historical/statistical records**. This page is an **index**: detailed per-database notes live in the linked `<db>.md` files.

**Records mental model:** relational systems (PostgreSQL/MySQL) own hot/warm transactional records; wide-column stores own high-volume append operational/event history; columnar analytics engines own historical/statistical/analytical records (events, logs, telemetry history, aggregates). Typically they are paired, not substituted.

## Quick table

| Database | Family | Records stored | Main reason to choose it | License / hosting | Status |
|---|---|---|---|---|---|
| [Apache Cassandra](./cassandra.md) | Wide-column | High-volume append operational/event history, sparse wide rows | Linear write scaling, no primary node, multi-DC replication, Apache 2.0 | Open source (Apache 2.0) | Widely used |
| [ScyllaDB](./scylladb.md) | Wide-column (C++ shard-per-core, Cassandra-compatible) | High-volume append operational/event history, sparse wide rows | Cassandra-compatible with higher throughput and lower tail latency, no JVM | Open source (AGPL v3) + commercial; Cloud | Growing |
| [Apache HBase](./hbase.md) | Wide-column (Hadoop/HDFS) | High-volume operational history, huge sparse entity tables | Bigtable-style random access at scale on existing Hadoop/HDFS estates | Open source (Apache 2.0) | Established / declining share |
| [Google Bigtable](./bigtable.md) | Wide-column managed | Time-series, IoT, feature-store and large sparse entity records | Fully managed Bigtable design with low-latency scale on GCP | Commercial (GCP) | Widely used on GCP |
| [Amazon Keyspaces](./keyspaces.md) | Wide-column managed (Cassandra-compatible) | High-volume append operational/event history | Cassandra CQL as a serverless AWS-managed service, no clusters to operate | Commercial (AWS) | Active |
| [Azure Cosmos DB](./cosmos-db.md) | Multi-model (wide-column, document, graph, KV) | Operational/event records + documents/graph entities (hot/warm) | Global multi-region distribution with five consistency levels and multiple APIs on Azure | Commercial (Azure) | Very widely used on Azure |
| [ClickHouse](./clickhouse.md) | Columnar analytics (real-time OLAP) | Historical/statistical records: events, logs, telemetry history, aggregates | Extremely fast SQL analytics over billions of historical rows, Apache 2.0 | Open source (Apache 2.0) + ClickHouse Cloud | Very popular, fast growth |
| [Apache Druid](./druid.md) | Columnar analytics (real-time, indexed) | Historical/statistical event records, rolled-up metrics | Sub-second slice-and-dice on continuously streaming events | Open source (Apache 2.0) | Established |
| [Amazon Redshift](./redshift.md) | Columnar warehouse (MPP) | Historical/statistical facts, events, data marts | Managed AWS petabyte warehouse deeply integrated with S3/AWS | Commercial (AWS) | Widely used |
| [Google BigQuery](./bigquery.md) | Serverless columnar warehouse | Historical/statistical records, logs, events, aggregates | Serverless SQL analytics at petabyte scale with no infrastructure | Commercial (GCP) | Very widely used |
| [Snowflake](./snowflake.md) | Columnar cloud warehouse (SaaS) | Historical/statistical records, semi-structured history, marts | Multi-cloud warehouse with separated compute/storage and data sharing | Commercial (SaaS) | Very widely used |
| [DuckDB](./duckdb.md) | Embedded columnar analytics (in-process) | Local historical/statistical data and Parquet/CSV/JSON files | Full analytical SQL over local files with zero setup, single node | Open source (MIT) | Rapidly growing |

## How to choose (short)

- **Massive write scale, multi-DC, known access patterns:** Cassandra or ScyllaDB; cloud-managed: Bigtable (GCP), Keyspaces (AWS), Cosmos DB Cassandra API (Azure).
- **Hadoop/HDFS estate already in place:** HBase.
- **Real-time analytics/observability over historical events/logs/telemetry:** ClickHouse or Druid.
- **Cloud data warehouse/BI over historical data:** Snowflake, BigQuery, or Redshift.
- **Local/embedded analytics on files:** DuckDB.
- **Pair with PostgreSQL (or MySQL/Aurora) for hot/warm transactional records:** all of these hold derived operational history or historical/statistical analytics — not the transactional source of truth. Feed them from OLTP via CDC (Debezium/Kafka) or batch exports.
- **Cosmos DB is multi-model** but is canonical under this type in this index.
