# Relational Databases (RDBMS)

Data is organized into **tables of rows and columns** with a fixed, declared schema. Tables are linked through common attributes (primary/foreign keys), and queries use **SQL** for joins, aggregation, and constraints.

## Typical scenarios

- Financial transactions, payments, ledgers
- Order management, inventory, billing
- ERP/CRM and any business system with strict integrity rules
- Any workload where multiple rows must change atomically

## Strengths

- **Strong ACID guarantees** — atomicity, consistency, isolation, durability; the default when "all or nothing" matters.
- **Powerful declarative queries** — complex multi-table joins, aggregation, subqueries, window functions.
- **Mature ecosystem** — standardized SQL, broad tooling, reporting/BI integration, backup/PITR, governance, and a huge talent pool.
- **Constraints and integrity** — primary/foreign keys, `UNIQUE`, `CHECK`, `NOT NULL` enforce rules in the database, not just the app.

## Weaknesses

- **Limited horizontal scalability** — classic single-primary RDBMS scales mostly vertically; horizontal scaling needs sharding or distributed-SQL variants, which add complexity and may relax cross-shard joins/transactions.
- **Rigid schema** — adding fields means migrations; less comfortable for rapidly changing, semi-structured data.
- **Impedance with nested data** — hierarchical documents often need multiple tables and joins.

## Unique characteristics

**ACID transactions + declarative SQL** are the core differentiators. If the business requires "either all succeed or all fail" multi-row operations, relational is the default choice. Distributed SQL / NewSQL (CockroachDB, TiDB, Spanner, Aurora) and Postgres extensions (JSONB, PostGIS, TimescaleDB) blur the boundaries, but the table-and-SQL model remains the foundation.

## When to use / avoid

- **Use** for transactions, relational integrity, reporting/joins, and long-lived business data.
- **Avoid** (or pair with another store) for extreme write-throughput key-value access, huge sparse event/analytics tables, or free-form hierarchical documents.

## Related

- `databases/relational/databases.md` — relational databases in active use.
- `databases/column-oriented/README.md` — columnar analytics and wide-column stores (a different storage model).
