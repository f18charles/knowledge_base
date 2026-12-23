# Column-Oriented / Wide-Column Databases

Data is stored **by column** (or by column family) rather than by row. Two related but different families share this heading:

- **Wide-column (column-family) stores** — sparse, distributed maps of `row key → column family → columns`; built for massive write throughput and scale-out. Examples: Cassandra, HBase, Bigtable, ScyllaDB.
- **Columnar analytics warehouses/engines** — store each column contiguously for compression and vectorized scans; built for aggregation over billions of rows. Examples: ClickHouse, Redshift, BigQuery, Snowflake, DuckDB, Druid.

## Types of records

- **Wide-column stores** — high-volume append/write **operational/event records** (timelines, messages, notifications, sensor readings, large sparse entity data) at scale. They are the scale-out operational history layer, not the hot transactional source of truth.
- **Columnar analytics engines/warehouses** — **historical/statistical/analytical records**: events, logs, telemetry history, clickstream, and aggregates. Warm/cold historical data, append-heavy, never the hot OLTP rows. The mental model is: **ClickHouse-style columnar engines store what happened (history/statistics); PostgreSQL/relational stores the hot/warm current transactional records.** They are paired, not substituted.
- **Hot/warm/cold roles:** relational OLTP = hot/warm current records; wide-column = warm operational history at write scale; columnar analytics = warm/cold historical/statistical records.
- **Detailed per-database notes** live in `<db>.md` files (wide-column: `cassandra.md`, `scylladb.md`, `hbase.md`, `bigtable.md`, `keyspaces.md`, `cosmos-db.md`; columnar: `clickhouse.md`, `druid.md`, `redshift.md`, `bigquery.md`, `snowflake.md`, `duckdb.md`) linked from `databases.md`.

## Typical scenarios

- IoT telemetry and device data
- Personalization, feeds, timelines, messaging logs
- Analytics pre-aggregation and OLAP
- Event/clickstream storage and reporting over large datasets

## Strengths

- **High write throughput** — column/column-family storage is friendly to batch writes and append-heavy ingestion.
- **Efficient analytical queries** — scans only needed columns, columnar compression, vectorized execution; orders of magnitude faster for aggregations.
- **Linear scalability** — natively distributed; handles very large datasets and many nodes.

## Weaknesses

- **Weak query flexibility** — secondary index support varies; joins and point-updates are limited (wide-column) or absent/expensive (columnar).
- **Complex design** — wide-column row-key and partition design must anticipate access patterns; bad keys cause hotspots.
- **Not OLTP** — analytics engines favor bulk loads and reads over single-row transactions; wide-column stores trade consistency/transactions for scale.

## Unique characteristics

**"Column-first" storage paradigm.** When you aggregate over billions of rows while touching only a few columns, columnar stores outperform row stores by orders of magnitude. Wide-column stores push the same idea to distributed sparse tables: design the row/partition key and the rest follows.

## When to use / avoid

- **Use** for append-heavy scale-out (wide-column) or large-scale analytical aggregation (columnar).
- **Avoid** when you need frequent single-row updates, multi-row ACID transactions, or flexible ad-hoc joins — use RDBMS or pair with one.

## Related

- `databases/column-oriented/databases.md` — databases in active use.
- `databases/relational/README.md` — OLTP counterpart.
- `databases/time-series/README.md` — specialized columnar-adjacent time storage.
