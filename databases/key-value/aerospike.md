---
title: Aerospike Database
type: database
status: draft
confidence: medium
sources:
  - https://aerospike.com/docs/
  - https://aerospike.com/products/features-and-editions/
  - https://github.com/aerospike/aerospike-server
tags: [databases, key-value, aerospike]
created: 2026-12-23
updated: 2026-12-23
---

# Aerospike

Aerospike is a distributed, shared-nothing key-value database engineered for very large datasets with predictable low latency: its primary index lives in RAM, while data resides on SSD/flash (or RAM). It targets ad-tech/real-time bidding, fraud, recommendation, and user-state workloads with hundreds of thousands to millions of operations per second. It is a commercial product with an AGPLv3 Community Edition.

## Types of records it stores

- **Hot operational keyed records at very large scale** — user profiles, device state, session/campaign data, counters, bid/auction state, fraud features. Keyed by (namespace, set, key) with TTL support, read/written at massive rates.
- **Large-volume mixed RAM+SSD state** — datasets far larger than RAM where only the index (and optionally hot data) stays in memory and records live on flash; the **hot working set** sits on SSDs with predictable latency.
- **Warm per-user feature/state stores for personalization and real-time decisions** — records updated frequently and read by key (and optionally secondary indexes).
- **Not its role** — ad-hoc SQL/joins, analytical scans/warehouse aggregations, cold archival data (use object storage/lakehouse), or small simple caches where Redis suffices.

## Main reason to choose it

**One primary reason:** it delivers Redis-like key-value latency at huge data volumes (terabytes per cluster) by keeping the index in RAM and data on SSDs, with a shared-nothing cluster that scales linearly and spreads across data centers.

Typical pairing contrast: **Aerospike is the hot ultra-high-throughput keyed operational store (ad-tech, fraud, personalization); pair it with a data lake/warehouse (S3 + Spark/ClickHouse) for analytics and with Kafka for ingestion.** If your dataset fits in RAM and you mainly need cache/sessions, Redis/Valkey is cheaper and simpler; if you need SQL/transactions across entities, use PostgreSQL. Aerospike's value is predictable low latency at large keyed scale.

## Use cases

- Real-time bidding / ad-tech: user profiles, campaign pacing, frequency capping, auction state.
- Fraud detection and risk scoring features at decision time (sub-10-ms lookups).
- Recommendation/personalization user-state stores at internet scale.
- Telecom and 5G subscriber/device state with high write rates.
- Gaming leaderboards, player profiles, and session state at large scale.
- Identity/account feature stores and real-time counters.
- Cache-tier replacement where data volume exceeds RAM economics (SSD-backed KV).

## How it works

- **Storage/engine:** shared-nothing cluster of nodes; namespaces define storage (RAM or SSD/flash); records are keyed by (namespace, set, user key) and contain bins (named fields, typed); primary index is a distributed hash table mostly held in RAM (index memory grows with record count); data persisted on SSD with write-block/read-block sizing, or in RAM; optional secondary indexes; TTL with background eviction/defragmentation.
- **Query language/API:** language clients (Java, C, C#, Go, Python, Node, Rust, etc.) with key-value ops (`get`, `put`, `operate` multi-bin ops, `scan`, `query` by secondary index), atomic multi-bin ops and user-defined Lua functions; AQL command-line tool; no SQL by default (Aerospike SQL/connectors exist).
- **Indexing:** primary hash index on key; optional secondary indexes (in-memory, on string/int/geo/collection fields) for equality/range queries and aggregations; indexes stored in RAM.
- **Replication/consistency:** synchronous replication within a cluster for strong consistency (SC mode) or AP mode with tunable replica counts; rack awareness; Cross-Datacenter Replication (XDR, Enterprise) for async multi-site replication; single-record operations are atomic; multi-record transactions and strong consistency are Enterprise features.
- **Scaling model:** horizontal scale-out with automatic data distribution (partitioning via hashing, cluster rebalancing on node add/remove); each node handles its own reads/writes; secondary indexes distributed; typically scales linearly in throughput and capacity.

## Strengths

- Predictable sub-millisecond to low-ms latency at very high request rates and large datasets.
- Hybrid RAM+SSD model: large capacity per node with index-in-RAM speed.
- Shared-nothing horizontal scale-out with automatic rebalancing and rack awareness.
- Rich record operations (bins, atomic multi-bin ops, Lua UDFs, secondary indexes, TTL).
- Proven in extreme-scale ad-tech, fraud, and telecom workloads.

## Weaknesses

- Complex operational model: cluster sizing, namespace/storage configuration, defragmentation, XDR, index RAM planning.
- RAM requirement scales with record count for the primary index (and all secondary indexes), which drives cost.
- Licensing: Community Edition is AGPLv3 with scale/feature limits (e.g., node/data/namespace caps, no strong consistency/XDR); Enterprise is commercial.
- No SQL/joins, limited ad-hoc query and aggregation; secondary-index queries are not as flexible as SQL.
- Smaller talent pool and ecosystem than Redis, MongoDB, or SQL databases; vendor dependency.

## Key facts

| Fact | Detail |
|---|---|
| License / hosting | Community Edition AGPLv3 (scale/feature limits); Enterprise/Standard commercial; client libs Apache 2.0; Aerospike Cloud managed |
| Query language / API | Language clients (key-value ops, secondary-index queries, scans, Lua UDFs), AQL CLI; optional SQL connectors |
| Consistency / transactions | Single-record atomicity everywhere; strong consistency and multi-record transactions in Enterprise; XDR for CDC/multi-site |
| Scaling model | Shared-nothing horizontal scale-out with automatic partitioning/rebalancing; RAM index + SSD/RAM data |
| Typical records | Hot large-scale keyed operational records: profiles, device/session state, counters, fraud features |
| Maturity | Founded 2012; mature, niche, high-performance distributed KV |

## When to choose it — and what to pair with it

- **Choose** when you need key-value latency at very large scale (TB+ datasets, high ops/sec) and RAM economics rule out pure in-memory stores.
- **Choose** for ad-tech, fraud, real-time personalization, telecom state, and similar predictable-latency keyed workloads.
- **Do not choose** for small caches/sessions (Redis/Valkey), relational/SQL workloads (PostgreSQL/MySQL), analytics/warehouse, or teams without the operational capacity to run a specialized cluster.
- **Pair with:** Kafka for ingestion; S3/ClickHouse/lakehouse for analytics; Redis/Valkey for simpler caching; PostgreSQL for relational records.

## Related notes

- [Key-value databases README](./README.md)
- [Key-value databases index](./databases.md)
- [Redis](./redis.md) · [Amazon DynamoDB](./dynamodb.md) · [FoundationDB](./foundationdb.md)
- [In-memory databases overview](../in-memory/README.md)
