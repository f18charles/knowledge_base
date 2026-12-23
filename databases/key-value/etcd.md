---
title: etcd Database
type: database
status: draft
confidence: medium
sources:
  - https://etcd.io/docs/latest/
  - https://etcd.io/docs/latest/learning/api/
  - https://github.com/etcd-io/etcd
tags: [databases, key-value, etcd]
created: 2026-12-23
updated: 2026-12-23
---

# etcd

etcd is a distributed, strongly consistent key-value store built on Raft, best known as the control-plane backing store for Kubernetes. It stores small, critical coordination data — cluster membership, configuration, leader election, feature flags — with watch support and linearizable reads/writes, not general application data.

## Types of records it stores

- **Hot small strongly-consistent control-plane state** — Kubernetes objects (Pods, Services, ConfigMaps, Secrets, Deployments, leases), service registry entries, leader-election keys. Small keys/values, read and watched constantly, must survive node failures.
- **Configuration and coordination metadata** — dynamic config, feature gates, distributed locks, leases with TTL for liveness (hot/warm).
- **Cluster membership and routing state** — node registration, shard mapping (e.g. Vitess, Patroni, API gateways).
- **Not its role** — application business data, large blobs/values (default request limit ~1.5 MB), high-write-volume or large datasets (recommended limit ~8 GB backend); not an analytics or cache store.

## Main reason to choose it

**One primary reason:** it gives you a small, linearizable, Raft-replicated key-value store with reliable change watches and leases — the correctness substrate for cluster coordination and control planes.

Typical pairing contrast: **etcd holds hot small strongly-consistent control-plane config/state; application business data lives in PostgreSQL/MySQL/DynamoDB, and caches in Redis.** Do not use etcd as a general-purpose application database: its data volume limits and consensus latency per write make it unsuitable for high-volume user data, and it is not designed for large values or scan-heavy workloads.

## Use cases

- Kubernetes cluster state (the canonical use; every kube-apiserver persists objects to etcd).
- Service discovery and configuration for distributed systems (APISIX, CoreDNS integrations, Envoy xDS control planes).
- Leader election and distributed locking/leases (e.g. Patroni for PostgreSQL HA, Vitess topology).
- Storing routing/topology metadata for sharded databases and proxies.
- Cluster membership and coordination for custom control planes.
- Configuration management for fleets where watch notifications are needed.

## How it works

- **Storage/engine:** keyspace stored in an MVCC B-tree (in-memory index) backed by bbolt (BoltDB) on disk; every mutation increments a global revision; WAL + periodic snapshots; Raft consensus log replicated across members (typically 3 or 5 nodes).
- **Query language/API:** gRPC API (v3) with JSON gRPC-gateway; operations: `Put`, `Get`, `Delete`, `Range`, `Txn` (compare-and-swap/if-then-else), `Watch`, `Lease`, `Compact`; clients for Go, Java, Python, etc.; `etcdctl` CLI.
- **Indexing:** keys are ordered lexicographically; range queries by key prefix (`WithPrefix`, `WithRange`); historical revisions and watch streams; no secondary indexes on values.
- **Replication/consistency:** Raft replication; linearizable reads by default (ReadIndex mechanism), serializable/stale reads optional for lower latency; transactions provide atomic compare-and-swap across keys; MVCC with compaction to reclaim history; authentication (RBAC, TLS/mTLS) and quotas.
- **Scaling model:** horizontal read/write scaling is limited — members form a single Raft group, so write throughput is bounded by consensus (one leader handles writes); add members for fault tolerance rather than throughput; scaling is vertical (faster disks, more memory) and by splitting into multiple independent clusters; defragmentation and compaction maintenance required.

## Strengths

- Strong consistency (linearizable) via Raft; battle-tested in Kubernetes-scale control planes.
- Reliable watches for change notification; leases for TTL/liveness; transactions for CAS.
- Simple data model and well-defined gRPC API; mature Go implementation and clients.
- Secure with mTLS and RBAC; widely operated by platform teams/SREs.
- Small footprint and predictable operation for its niche.

## Weaknesses

- Not for general application data: small database size (~2–8 GB recommended), 1.5 MB default request limit, no secondary indexes.
- Write throughput bounded by Raft consensus; per-write latency includes consensus round trip and fsync.
- Single cluster is one Raft group; multi-region latency is prohibitive for writes; clients in other regions must read with staleness/locally.
- Operational care needed: defragmentation, compaction, snapshot/restore, disk latency sensitivity.
- Value opacity: reads/writes retrieve whole values; no value-level queries.

## Key facts

| Fact | Detail |
|---|---|
| License / hosting | Apache 2.0, CNCF graduated project; self-hosted; managed control planes (EKS/GKE/AKS) hide it |
| Query language / API | gRPC v3 API (Put/Get/Txn/Watch/Lease), JSON gateway, etcdctl CLI |
| Consistency / transactions | Linearizable (Raft) reads/writes; serializable reads optional; atomic compare-and-swap transactions; MVCC |
| Scaling model | Single Raft group (3–5 members for fault tolerance); vertical scaling; limited horizontal write scale |
| Typical records | Hot small control-plane config/state, Kubernetes objects, locks/leases, service discovery entries |
| Maturity | First release 2013; CNCF graduated 2020; critical Kubernetes infrastructure |

## When to choose it — and what to pair with it

- **Choose** for control-plane state, service discovery, leader election, distributed locks/leases, and configuration needing linearizable consistency and watches at small data size.
- **Choose** when you are building or operating Kubernetes-adjacent infrastructure.
- **Do not choose** for application business data, large values, high write throughput, scan/analytics workloads, or cache/session storage (use Redis).
- **Pair with:** Kubernetes/control-plane software; PostgreSQL/MySQL/DynamoDB for application records; Redis for cache; Prometheus for metrics; Consul/ZooKeeper as alternatives in the same niche.

## Related notes

- [Key-value databases README](./README.md)
- [Key-value databases index](./databases.md)
- [Redis](./redis.md) · [Amazon DynamoDB](./dynamodb.md) · [FoundationDB](./foundationdb.md)
- [Relational: PostgreSQL](../relational/postgresql.md)
