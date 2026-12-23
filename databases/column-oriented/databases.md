# Column-Oriented / Wide-Column Databases in Use

Two families share this type. **Wide-column** = distributed sparse column-family stores for heavy writes and scale. **Columnar analytics** = engines/warehouses optimized for scans/aggregation. They are listed with the family marked.

## Quick table

| Database | Family | Primary use | License / hosting | Status |
|---|---|---|---|---|
| Apache Cassandra | Wide-column | Huge write volume, timelines, IoT, multi-DC | Open source (Apache 2.0) | Widely used |
| ScyllaDB | Wide-column (C++ Cassandra-compatible) | Low-latency high-throughput Cassandra workloads | Source-available/commercial + open versions | Growing |
| Apache HBase | Wide-column (Hadoop) | Massive sparse tables on HDFS, big-data estates | Open source (Apache 2.0) | Established/declining share |
| Google Bigtable | Wide-column managed | IoT, time series, ML feature store, large KV | Commercial (GCP) | Widely used on GCP |
| Amazon Keyspaces | Wide-column managed (Cassandra-compatible) | AWS-managed Cassandra workloads | Commercial (AWS) | Active |
| Azure Cosmos DB | Multi-model (wide-column, doc, graph, KV) | Globally distributed apps needing multiple APIs | Commercial (Azure) | Very widely used on Azure |
| ClickHouse | Columnar analytics (real-time OLAP) | Real-time analytics, logs, metrics, telemetry | Open source (Apache 2.0) + Cloud | Very popular, fast growth |
| Apache Druid | Columnar analytics (real-time) | Interactive analytics on event streams | Open source (Apache 2.0) | Established |
| Amazon Redshift | Columnar warehouse | AWS data warehousing/BI | Commercial (AWS) | Widely used |
| Google BigQuery | Serverless columnar warehouse | Serverless SQL analytics on GCP | Commercial (GCP) | Very widely used |
| Snowflake | Columnar cloud warehouse | Multi-cloud data warehousing, data sharing | Commercial | Very widely used |
| DuckDB | Embedded columnar analytics | Local/analytical files, notebooks, edge | Open source (MIT) | Rapidly growing |

## Profiles

**Apache Cassandra** — peer-to-peer wide-column store with tunable consistency, no primary node, multi-datacenter replication, and linear write scaling. Data modeling is query-driven (partition key + clustering columns). Used for timelines, messaging, IoT, and huge write volumes; operations are non-trivial.

**ScyllaDB** — a C++ rewrite/reimplementation of Cassandra's API with a shard-per-core architecture, delivering higher throughput and lower tail latency. Compatible with Cassandra drivers/CQL.

**Apache HBase** — Google Bigtable-style wide-column store on HDFS, part of Hadoop ecosystems. Strong consistency per row, huge sparse tables; common in legacy big-data platforms, increasingly displaced by cloud-native warehouses/lakes.

**Google Bigtable** — GCP's fully managed wide-column store (the original Bigtable design). Low-latency at scale for time series, IoT, feature stores, and large key-value workloads.

**Amazon Keyspaces** — AWS-managed, Cassandra-compatible wide-column database (CQL API, serverless capacity). Useful when you want Cassandra APIs without operating clusters.

**Azure Cosmos DB** — Azure's globally distributed multi-model database: document (SQL API), key-value, wide-column (Cassandra API), graph (Gremlin), and table APIs with configurable consistency levels. Chosen for global distribution and multi-model needs on Azure.

**ClickHouse** — the leading open-source real-time analytical database: columnar MergeTree storage, vectorized execution, SQL, materialized views; extremely fast for aggregations over billions of rows. Used for observability, product analytics, logs, and telemetry. Managed ClickHouse Cloud.

**Apache Druid** — real-time analytical database designed for event ingestion and sub-second slice-and-dice queries; common in user-activity analytics with an indexed columnar store.

**Amazon Redshift** — AWS's columnar MPP data warehouse (RA3, serverless, Spectrum queries over S3). Standard choice for AWS BI/reporting at scale.

**Google BigQuery** — serverless, multi-tenant columnar warehouse with separation of storage/compute, SQL, BI Engine, and BigQuery ML. Very common for GCP analytics and data lakes (Iceberg support).

**Snowflake** — cloud-agnostic (AWS/Azure/GCP) columnar warehouse with separated storage/compute, virtual warehouses, and data sharing/marketplace; a default enterprise analytics platform.

**DuckDB** — an in-process analytical database (the "SQLite for OLAP"): reads Parquet/CSV/JSON, vectorized columnar execution, zero administration. Popular for local analytics, notebooks, embedded analytics, and small data pipelines.

## How to choose (short)

- Massive write scale, multi-DC, known access patterns: **Cassandra** or **ScyllaDB**; cloud-managed: **Bigtable**, **Keyspaces**, **Cosmos DB**.
- Real-time analytics/observability: **ClickHouse** or **Druid**.
- Cloud data warehouse/BI: **Snowflake**, **BigQuery**, or **Redshift**.
- Local/embedded analytics on files: **DuckDB**.
