# Document Databases in Use — Index

Stores whose primary unit is a self-contained, schema-flexible document. This page is an **index**: detailed per-database notes live in the linked `<db>.md` files. Multi-model databases are included only where document storage is a core offering.

## Quick table

| Database | Family | Records stored | Main reason to choose it | License / hosting | Status |
|---|---|---|---|---|---|
| [MongoDB](./mongodb.md) | Native document (BSON) | Mutable operational documents/entities (hot/warm) | Flexible document model with indexes, transactions, sharding, huge ecosystem | SSPL (server) + commercial Atlas | Dominant document DB |
| [Couchbase](./couchbase.md) | Document + integrated KV cache, N1QL/SQL++ | Mutable operational documents + hot KV cache entries | Low-latency KV + document queries + built-in cache + mobile sync in one cluster | Source-available (BSL) + commercial; Capella | Established |
| [Apache CouchDB](./couchdb.md) | Document, multi-master sync (HTTP/JSON) | Operational documents + attachments, offline-synced records | Multi-master replication with conflict handling and plain HTTP/JSON API | Open source (Apache 2.0) | Niche/stable |
| [Google Firestore](./firestore.md) | Serverless document (realtime sync) | Mutable client-facing documents (hot/warm) | Serverless realtime sync and offline SDKs for mobile/web on GCP/Firebase | Commercial (GCP) | Very widely used |
| [Amazon DocumentDB](./documentdb.md) | MongoDB-compatible managed document | Mutable operational documents (hot/warm) | MongoDB API with zero-ops AWS management and AWS-native durability/security | Commercial (AWS) | Common on AWS |
| [RavenDB](./ravendb.md) | Document + ACID + automatic indexes | Mutable operational documents needing ACID | ACID transactions + automatic indexing with first-class .NET tooling | Source-available (AGPL) + commercial | Niche |
| [FerretDB](./ferretdb.md) | MongoDB wire protocol over PostgreSQL | Operational documents stored in Postgres (hot/warm) | MongoDB API on open-source PostgreSQL without a second database or SSPL | Open source (Apache 2.0) | Emerging |

## How to choose (short)

- **Default/self-hosted or multi-cloud:** MongoDB (mind SSPL if you redistribute).
- **KV latency + document queries + built-in cache, or mobile sync:** Couchbase.
- **Offline-first / multi-master sync:** CouchDB (with PouchDB on devices); on GCP: Firestore.
- **AWS-managed Mongo-compatible:** DocumentDB.
- **.NET shop wanting ACID documents and automatic indexes:** RavenDB.
- **MongoDB API on open-source PostgreSQL:** FerretDB.
- **Common pairing for all of them:** PostgreSQL for hot/warm relational transactional records and ClickHouse/BigQuery/Snowflake for historical/statistical records; document databases stay the hot/warm operational document store.
