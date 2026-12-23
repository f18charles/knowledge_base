# Document Databases

Data is stored as **JSON-like documents** (BSON/JSON/XML variants), each document a self-contained unit that can nest arrays and sub-objects. Schemas are flexible: different documents in the same collection can have different fields.

## Types of records

- **Mutable operational documents** — self-contained, schema-flexible entities updated in place: user profiles, catalogs, content items, orders, app state, configuration.
- **Hot/warm role:** document stores hold the **live, current operational records** (the hot/warm working set) that the application reads and writes. They are not the historical/statistical analytics store.
- **Pairing:** keep relational/transactional source-of-truth rows in a relational database and historical/statistical records (events, logs, telemetry history, aggregates) in a columnar engine; copy data out of the document store via CDC/export for analytics.
- **Detailed per-database notes** live in `<db>.md` files (e.g. `mongodb.md`, `couchbase.md`, `couchdb.md`, `firestore.md`, `documentdb.md`, `ravendb.md`, `ferretdb.md`) linked from `databases.md`.

## Typical scenarios

- Content management systems and catalogs
- Product catalogs with variable attributes
- User profiles and personalization
- Mobile applications and offline-first sync
- Rapidly evolving schemas/prototypes

## Strengths

- **Flexible schema** — add/change fields on the fly, good for rapid iteration and heterogeneous data.
- **Natural nested representation** — hierarchical data lives in one document rather than being split across tables.
- **Rich query capabilities** — query across document fields with indexes, aggregation pipelines, and often full-text/geospatial search.
- **Horizontal scaling** — sharding and replication are built into most document stores.

## Weaknesses

- **Weaker transaction guarantees** — multi-document ACID transactions arrived late (e.g. MongoDB 4.0+, 2018) and are more limited/scoped than in RDBMS.
- **Data redundancy and inconsistency** — denormalized nested data can be duplicated and drift without discipline.
- **Schema drift** — "schemaless" is a myth in production; without validation, documents diverge and queries break.
- **Joins are weak** — lookups across collections are costly; data must be modeled around access patterns.

## Unique characteristics

**Self-contained document model.** A user profile with all preferences, tags, and history can live in one document, eliminating joins. Querying inside nested structures and evolving fields independently make it the opposite trade-off from relational normalization.

## When to use / avoid

- **Use** when entities are naturally hierarchical, read as a unit, and change shape frequently, or when you need built-in sharding and flexible indexing.
- **Avoid** for heavily relational data with cross-entity integrity/transactions and complex analytical joins (relational/columnar are better).

## Related

- `databases/document/databases.md` — document databases in active use.
- `databases/relational/README.md` — when transactions and joins dominate.
- `databases/column-oriented/README.md` — analytics over documents.
