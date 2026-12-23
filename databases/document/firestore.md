---
title: Google Cloud Firestore Database
type: database
status: draft
confidence: medium
sources:
  - https://firebase.google.com/docs/firestore
  - https://cloud.google.com/firestore/docs
  - https://firebase.google.com/docs/firestore/transaction-data
tags: [databases, document, firestore]
created: 2026-12-23
updated: 2026-12-23
---

# Google Cloud Firestore

Firestore is Google Cloud's serverless document database (the successor to the Realtime Database), offering realtime listeners, offline-capable client SDKs, automatic scaling, and strong consistency. It runs in Native mode (the default document API) or Datastore mode (the older App Engine-oriented API).

## Types of records it stores

- **Mutable operational documents** — user profiles, app settings, chat messages, posts, orders, and content organized as collections → documents → subcollections.
- **Client-synced state** — documents cached and mutated on mobile/web clients (including offline) and rolled up into the backend.
- **Hot/warm role:** live application state read directly by clients. Not a historical/analytics store; exports to BigQuery (or the Firestore bundle/export) cover analytical history.

## Main reason to choose it

One primary reason: **serverless realtime synchronization for mobile/web clients.** Firestore pushes live changes to subscribed clients, works offline, scales automatically with no servers to manage, and integrates directly with Firebase Auth and Cloud Functions. Typical pairing: BigQuery for historical/statistical records and PostgreSQL/Cloud SQL for relational transactional data; Firestore is the hot client-facing document layer.

## Use cases

- Real-time chat, collaboration, and presence features.
- Mobile and web app backends built with Firebase client SDKs.
- Offline-capable apps that sync when connectivity returns.
- User profiles, feeds, notifications, and lightweight catalogs.
- Serverless event-driven apps triggering Cloud Functions on document writes.
- Multi-tenant SaaS prototypes that need fast time-to-market.

## How it works

- **Data model:** collections contain documents; documents can contain subcollections; documents are JSON-like maps with typed values (strings, numbers, booleans, timestamps, geopoints, arrays, maps, bytes, references); document size limit 1 MiB.
- **Storage/query API:** managed, serverless backend with SDKs for web, Android, iOS, Flutter, Node, Python, Go, Java, C#, PHP, and REST/gRPC APIs; queries are structured filters/orderings on collection fields.
- **Indexing:** single-field indexes are automatic; composite indexes are declared in config (or surfaced by error messages); queries require indexes for multi-field filters/sorts. Aggregation queries (`count`, `sum`, `avg`) and some query features are newer additions.
- **Consistency:** strong consistency for reads and transactions (multi-region locations replicate synchronously for strong consistency); realtime listeners deliver ordered document snapshots.
- **Transactions:** ACID transactions and batched writes across up to 500 documents; optimistic concurrency via version checks; security rules enforced server-side.
- **Scaling:** fully managed, automatic; pricing is per document read/write/delete plus storage and network egress, so query design directly controls cost.
- **Ecosystem:** Firebase Auth, Cloud Functions/Cloud Run triggers, BigQuery export extension, Emulator Suite for local development.

## Strengths

- Realtime subscriptions and offline SDKs are first-class, not bolted on.
- Serverless: no capacity planning, automatic scaling, high availability SLA.
- Strong consistency and multi-document transactions across mobile and server SDKs.
- Tight integration with Firebase Auth, security rules, and GCP services.
- Very fast path from prototype to production for mobile/web apps.

## Weaknesses

- Vendor lock-in to Google Cloud/Firebase; no self-hosted or other-cloud equivalent.
- Cost model (per document operation) punishes poorly designed client reads and chatty queries.
- Query limitations: no server-side joins, limited aggregation compared with SQL, composite index management.
- Not suitable for large analytical scans or heavy backend OLTP.
- Native mode vs Datastore mode API split confuses historical designs.

## Key facts

| Aspect | Detail |
|---|---|
| License / hosting | Commercial, Google Cloud (Firebase); managed only |
| Query language/API | Firestore SDKs/REST/gRPC with structured queries; Firestore Native mode; Datastore mode uses GQL |
| Consistency/transactions | Strong consistency; ACID transactions and batches up to 500 documents |
| Scaling model | Serverless automatic scaling; multi-region replication |
| Typical records | Mutable operational documents synced to clients (hot/warm) |
| Maturity | Very high usage; Firestore GA 2017 (Datastore lineage from 2008) |

## When to choose it — and what to pair with it

- **Choose when** you are building mobile/web apps on GCP/Firebase and need realtime sync, offline support, and zero server operations.
- **Choose Datastore mode** only for App Engine-style server workloads that do not need realtime listeners.
- **Avoid** for analytics, cross-entity joins, or cost-sensitive high-volume backend writes without careful modeling.
- **Pair** with BigQuery for historical/statistical records (via the official export extension) and Cloud SQL/AlloyDB/PostgreSQL for relational transactional data; Firestore stays the hot client data layer.

## Related notes

- [Document databases README](./README.md)
- [Document databases index](./databases.md)
- [MongoDB](./mongodb.md) · [DocumentDB](./documentdb.md)
- [Relational README](../relational/README.md) — transactional counterpart
- [Column-oriented README](../column-oriented/README.md) — analytics history layer
