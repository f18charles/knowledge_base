# Document Databases in Use

Stores whose primary unit is a self-contained, schema-flexible document. Search engines and multi-model databases are included only where document storage is a core offering.

## Quick table

| Database | Type | Primary use | License / hosting | Status |
|---|---|---|---|---|
| MongoDB | Native document (BSON) | General-purpose apps, CMS, catalogs, profiles | SSPL (server) + commercial Atlas | Dominant document DB |
| Couchbase | Document + KV cache, SQL-like N1QL | Mobile sync, caching+database, high-throughput apps | Source-available + commercial | Established |
| Apache CouchDB | Document, multi-master sync (HTTP/JSON) | Offline-first/mobile sync, replication ecosystems | Open source (Apache 2.0) | Niche/stable |
| Google Firestore | Ledger-based document (realtime sync) | Mobile/web apps, realtime sync, serverless | Commercial (GCP) | Very widely used |
| Amazon DocumentDB | MongoDB-compatible managed document | AWS-managed document workloads | Commercial (AWS) | Common on AWS |
| RavenDB | Document + ACID, indexes | .NET-centric apps, offline/OLTP documents | Source-available + commercial | Niche |
| FerretDB | MongoDB wire protocol over PostgreSQL | MongoDB-compatible on open-source Postgres | Open source (Apache 2.0) | Emerging |

## Profiles

**MongoDB** — the default document database and one of the most used NoSQL stores overall. BSON documents, flexible schemas with optional JSON Schema validation, a rich query/aggregation pipeline, secondary/compound/text/geospatial indexes, replica sets, sharding, and multi-document transactions (4.0+). Atlas is the managed multi-cloud offering. Server license is SSPL — a key consideration for self-hosting product vendors.

**Couchbase** — combines a document store with an integrated key-value cache and N1QL (SQL-for-JSON) query language, plus Couchbase Lite for mobile/offline sync. Used for customer-facing apps needing low latency and sync.

**Apache CouchDB** — document store with a REST/HTTP API, multi-master replication, and conflict handling; designed around offline-first sync (PouchDB on devices). Primarily chosen for its replication model, not general OLTP.

**Google Firestore** — GCP's serverless document database with realtime listeners/subscriptions, strong consistency within a region, automatic scaling, and offline-capable client SDKs. Default for mobile/web apps on GCP and Firebase.

**Amazon DocumentDB** — an AWS-managed, MongoDB-compatible document database (wire-protocol compatible, storage built on Aurora-like architecture). Stable on AWS but lags MongoDB features; common in AWS-native stacks.

**RavenDB** — a .NET-oriented document database with ACID transactions, automatic indexing, and built-in Studio tooling. Chosen by some .NET teams for document modeling without Mongo's SSPL/licensing.

**FerretDB** — an open-source MongoDB wire-protocol proxy that stores documents in PostgreSQL. Useful for MongoDB-compatible apps that want Postgres as the underlying system of record; younger ecosystem.

## How to choose (short)

- Default/self-hosted or multi-cloud: **MongoDB** (mind SSPL if you redistribute).
- Mobile/offline sync: **CouchDB** or **Couchbase Lite**; on GCP: **Firestore**.
- AWS-managed Mongo-compatible: **DocumentDB**.
- MongoDB API on open-source Postgres: **FerretDB**.
