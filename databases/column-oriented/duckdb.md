---
title: DuckDB Database
type: database
status: draft
confidence: medium
sources:
  - https://duckdb.org/docs/stable/
  - https://duckdb.org/why_duckdb
  - https://duckdb.org/docs/stable/connect/concurrency
tags: [databases, column-oriented, duckdb]
created: 2026-12-23
updated: 2026-12-23
---

# DuckDB

DuckDB is an in-process analytical database — often described as "SQLite for OLAP." It runs inside the application process with a columnar, vectorized engine, reads Parquet/CSV/JSON/Arrow directly, requires no server, and is licensed under MIT.

## Types of records it stores

- **Historical/statistical/analytical records, locally** — analytical extracts, event/log samples, aggregated facts, and reporting datasets stored in `.duckdb` files or queried in place from Parquet/CSV/JSON on disk or object storage.
- **Statistically queried file data** — data lake files and exports; DuckDB often acts as the local analytical query engine over historical files rather than a persistent OLTP store.
- **Warm/cold historical analysis on one node:** it is not the hot source of truth for live application transactions. Hot/warm transactional rows live in PostgreSQL/MySQL/SQLite; DuckDB queries and analyzes historical/statistical extracts locally, in notebooks, pipelines, and embedded analytics.

## Main reason to choose it

One primary reason: **full analytical SQL over local files and embedded data with zero setup and no server to operate — extremely fast on a single machine.** Teams choose it when analysts, notebooks, CLI pipelines, or applications need to query Parquet/CSV/JSON or local analytical tables without loading a warehouse. Pair with PostgreSQL for hot/warm transactional records (attach/scan Postgres data via extensions) and keep historical/statistical analysis on DuckDB for local/laptop/edge workloads; central multi-user warehouses (Snowflake/BigQuery/ClickHouse) remain for shared scale.

## Use cases

- Local analytics and Ad-hoc SQL on Parquet/CSV/JSON files.
- Notebooks (Jupyter, Python, R) and data-science exploration.
- Embedded analytics inside applications and desktop tools.
- Lightweight ETL/ELT transformations in pipelines (dbt-duckdb, Python scripts).
- Querying remote/cloud object storage via the httpfs/S3 extensions.
- Testing SQL transformations locally before running in a warehouse.
- Reading operational Postgres/SQLite/MySQL data directly via scanner extensions.

## How it works

- **Engine:** in-process C++ library; columnar storage with a vectorized, push-based execution engine and parallel processing across CPU cores; larger-than-memory operations spill to disk.
- **Storage:** single-file database format (`.duckdb`) with a write-ahead log; ACID transactions via MVCC; one writer process at a time per database file, with multiple concurrent readers in read-only mode or across processes (read-only attachments). DuckDB can also operate purely in-memory or query external files without a database file.
- **Query language:** SQL with a PostgreSQL-inspired dialect, rich functions (lists, structs, maps, JSON), `COPY ... TO/FROM`, `PIVOT`, `QUALIFY`, `ASOF` joins; CLI, Python/R/Java/Node/C clients; no server/network protocol by default.
- **Indexing/optimization:** no traditional secondary indexes; zone maps (min/max per row group) and compression give scan pruning; optional ART indexes for primary-key/unique constraints; query optimizer, join reordering, filter pushdown into Parquet/CSV readers, parquet row-group pruning and predicate pushdown.
- **Extensions:** httpfs (S3/GCS/HTTP), iceberg, delta, spatial (GEOS), postgres_scanner, sqlite_scanner, mysql_scanner, json, parquet, excel, plus community extensions; installed/loaded via SQL.
- **Concurrency/scaling:** single-node only; vertical scaling (more cores/memory) and parallel intra-query execution; not a distributed system; one writer at a time limits multi-writer OLTP and multi-user concurrent write workloads.
- **Ecosystem:** open source MIT; DuckDB Labs provides support and the separate commercial MotherDuck cloud service for shared/hybrid DuckDB analytics; integrations with Python, R, pandas, Arrow, dbt, and notebook tools.

## Strengths

- Zero administration: one binary/embedded library, no server, no cluster.
- Excellent single-machine performance on analytical scans/aggregations with vectorized execution.
- Direct, fast querying of Parquet/CSV/JSON/Arrow and data-lake files.
- Full SQL with rich types and functions; easy Python/R integration.
- MIT license and very active development; frequent releases.
- Spills to disk for larger-than-memory workloads and parallelizes across cores.

## Weaknesses

- **Single-node only** — no distributed scale-out, replication, or built-in high availability.
- **One writer at a time** per database file; not built for high-concurrency multi-user writes or OLTP.
- No server/network service model by default (no multi-client concurrent writer access); shared use needs MotherDuck or a serving database.
- No fine-grained users/roles/row-level security comparable to server databases (file-level security only).
- Not a substitute for a central warehouse when many users/concurrent queries or petabyte shared data are required.
- Ecosystem/tooling younger than PostgreSQL/SQLite in some areas.

## Key facts

| Aspect | Detail |
|---|---|
| License / hosting | MIT open source; embedded library, CLI, local files; MotherDuck (separate commercial cloud) |
| Query language/API | SQL (PostgreSQL-inspired); CLI, Python/R/Java/Node/C clients; no default server protocol |
| Consistency/transactions | ACID with MVCC; single writer, multiple readers; no distributed transactions |
| Scaling model | Single node, vertical scaling and intra-query parallelism; no sharding/replication |
| Typical records | Historical/statistical analytical data and local files (Parquet/CSV/JSON), aggregates (warm/cold, local) |
| Maturity | Rapidly growing; 1.0 released June 2024; very active development |

## When to choose it — and what to pair with it

- **Choose when** you need fast analytical SQL over local or file-based data, embedded analytics, notebook exploration, or lightweight pipeline transforms with zero operational overhead.
- **Avoid** for multi-user concurrent writes, OLTP application backends, distributed petabyte shared warehouses, or HA requirements.
- **Pair** with PostgreSQL for hot/warm transactional records (use the `postgres_scanner` extension or export extracts) and with Snowflake/BigQuery/ClickHouse/Redshift for central historical/statistical records at shared scale; DuckDB handles local/laptop/edge analytics.
- **Consider MotherDuck** if you want a managed shared DuckDB experience — it is a separate commercial service, not part of the MIT DuckDB project.

## Related notes

- [Column-oriented / wide-column README](./README.md)
- [Column-oriented databases index](./databases.md)
- [ClickHouse](./clickhouse.md) · [Druid](./druid.md)
- [Relational README](../relational/README.md) — hot/warm transactional counterpart (SQLite is the embedded OLTP analogue)
