# Databases

SQL, NoSQL, NewSQL. Data model, consistency, scaling, operational reality.

**Core conclusion:** there is no universally "best" database. The type is determined by the **shape of the data** (structured / semi-structured / relational / time-series) and **access patterns** (transactional / analytical / real-time). Organize decisions around data shape → access pattern → consistency requirements, not product names.

## Types of records — the core mental model

Record "temperature" means how current and mutable the data is: **hot** = actively read/written right now, **warm** = recent/reference data still queried regularly, **cold** = historical/archival data rarely updated and mostly scanned for analysis.

| Type | Data model | Types of records stored | Temperature | Typical role in a stack |
|---|---|---|---|---|
| [Relational](relational/README.md) | Tables + rows/columns, SQL | Authoritative business entities and transactions (orders, balances, users, inventory) | **Hot/warm** | System of record; ACID source of truth |
| [Key-Value](key-value/README.md) | Key → value | ID-addressed state: sessions, carts, device state, config, counters | **Hot** (ephemeral or durable KV) | Fast lookup layer / cache / coordination |
| [Document](document/README.md) | JSON-like documents | Self-contained operational entities: profiles, catalogs, content, app state | **Hot/warm** | Flexible application database / system of record for document-shaped data |
| [Column-Oriented / Wide-Column](column-oriented/README.md) | Column families / columnar storage | Wide-column: append-heavy event/timeline/telemetry records; Columnar: events, logs, metrics history, aggregates | **Historical/statistical (warm/cold)** (wide-column mostly recent operational append) | Analytics/OLAP history, paired with relational hot/warm source of truth (e.g. Postgres hot/warm ↔ ClickHouse statistical historical) |
| [Graph](graph/README.md) | Nodes + edges | Connected entities and relationships (social, fraud rings, lineage, knowledge graphs) | **Hot/warm** operational relationship records | Relationship-first system of record or companion store |
| [In-Memory](in-memory/README.md) | RAM-resident KV/data grid | Recomputed/ephemeral hot state: caches, sessions, leaderboards, rate-limit counters, hot working sets | **Hot** (volatile unless persisted) | Speed layer in front of a durable database |
| [Time-Series](time-series/README.md) | Time-ordered observations | Append-only timestamped metrics/telemetry/sensor observations | **Recent hot/warm, downsampled cold** | Metrics/monitoring/telemetry store, paired with relational metadata |
| [Ledger](ledger/README.md) | Immutable verifiable log | Append-only financial/audit/transaction evidence, cryptographically chained | **Immutable history** (current balances derived) | Tamper-evident audit/financial history alongside OLTP |

## Types

| Type | Core strength | Core weakness | One-sentence uniqueness | Notes |
|---|---|---|---|---|
| [Relational](relational/README.md) | ACID + SQL | Horizontal scaling is hard | "Transactions are everything" | `relational/databases.md` |
| [Key-Value](key-value/README.md) | Extreme speed, simple | No complex queries | "Lookup by ID only" | `key-value/databases.md` |
| [Document](document/README.md) | Flexible schema, nested data | Weaker transactions | "One document holds all" | `document/databases.md` |
| [Column-Oriented / Wide-Column](column-oriented/README.md) | Analytical aggregation, write scale | Poor query flexibility | "Column-first for analytics" | `column-oriented/databases.md` |
| [Graph](graph/README.md) | Relationship traversal | Weak on non-relational workloads | "Relationships are first-class" | `graph/databases.md` |
| [In-Memory](in-memory/README.md) | Microsecond latency | Expensive, durability risk | "Trade memory for speed" | `in-memory/databases.md` |
| [Time-Series](time-series/README.md) | Append + time-window queries | Weak for non-time-series data | "Time is the primary key" | `time-series/databases.md` |
| [Ledger](ledger/README.md) | Tamper-proof, traceable | Centralized, write-limited | "Trust built into the database" | `ledger/databases.md` |

Each type folder contains:
- `README.md` — what the type is, the types of records it stores, how data is stored, typical scenarios, strengths/weaknesses, unique characteristics, when to use/avoid.
- `databases.md` — an index of the databases of that type currently in use (records stored, main reason to choose, license/status).
- `<database>.md` — one detailed file per database: records stored, main reason to choose it, use cases, how it works, strengths/weaknesses, key facts, when to choose/pair.

## How to decide (short)

- Multi-row transactions + joins/integrity → **Relational**.
- Cache/session/hot lookup by ID → **Key-Value** or **In-Memory**.
- Hierarchical, schema-flexible entities read as a unit → **Document**.
- Append-heavy scale-out or large analytical aggregation → **Wide-Column / Columnar**.
- Multi-hop relationships (fraud, social, lineage) → **Graph**.
- Timestamped metrics/telemetry → **Time-Series**.
- Tamper-evident audit/financial history → **Ledger**.
