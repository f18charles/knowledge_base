---
title: Hyperledger Fabric Database
type: database
status: draft
confidence: medium
sources:
  - https://hyperledger-fabric.readthedocs.io/en/latest/
  - https://github.com/hyperledger/fabric
  - https://hlf.readthedocs.io/en/latest/whatsnew.html
tags: [databases, ledger, hyperledger-fabric]
created: 2026-12-23
updated: 2026-12-23
---

# Hyperledger Fabric

A permissioned blockchain framework (not a single database product) for enterprise consortia, hosted by LF Decentralized Trust. Each peer keeps a ledger — an append-only blockchain plus a world-state database — and executes chaincode (smart contracts) with membership, privacy, and pluggable consensus.

## Types of records it stores

- **Ledger blocks** — ordered, hash-chained blocks of endorsed and validated transactions (read/write sets), forming the immutable history; the chain is the evidence.
- **World state** — current values of ledger keys in LevelDB or CouchDB, derived from committed transactions and used for queries; it is a mutable projection of the chain, rebuildable by replay.
- **Chaincode records** — arbitrary key-value/document state written by chaincode (assets, contracts, provenance events); CouchDB enables rich JSON queries.
- **Private data** — private data collections store sensitive values off-chain on authorized peers, with only hashes committed to the ledger.
- **Hot role** — world state and recent blocks serve transaction simulation/validation and queries.
- **Warm/cold role** — the full blockchain is retained as historical evidence (all blocks are kept for audit/replay); pruning is not a standard feature, so archive/cold storage is an operational concern.

## Main reason to choose it

Permissioned multi-party consortium ledger: teams choose Fabric when several known organizations need a shared, auditable transaction history with fine-grained privacy and smart contracts, without a public or token-based chain.

## Use cases

- Trade finance and supply chain provenance across organizations.
- Multi-party consortium data sharing in regulated industries.
- Asset/tokenization consortia with permissioned participants.
- Provenance and compliance auditing across partner networks.
- Inter-organizational contract and document tracking.
- Enterprise blockchain pilots and production consortia (banking, logistics, healthcare).
- Central-bank/wholesale settlement pilots using permissioned ledgers.

## How it works

- **Architecture** — peers (endorsers/committers), ordering service (Raft since 2.x; SmartBFT-based BFT ordering introduced in Fabric 3.0), certificate authorities/MSP for identity, channels for isolation, gossip for block dissemination.
- **Transaction flow** — client sends proposal to endorsing peers → chaincode simulates against world state and produces read/write sets → client submits to ordering service → ordered blocks delivered to peers → validation (endorsement policy, MVCC version checks) → commit to ledger and world state.
- **Chaincode** — Go, JavaScript/TypeScript, or Java; runs in Docker/containers or external chaincode services; lifecycle managed via channel policies.
- **Query** — chaincode APIs for key range/JSON queries; CouchDB rich queries on JSON state; events via block/chaincode event listeners; no SQL.
- **Privacy** — channels isolate ledgers between subsets of members; private data collections share only data hashes on-chain with authorized peers.
- **Consistency** — no forks; transactions become final when committed to a block; MVCC validation rejects conflicting concurrent reads (optimistic concurrency).
- **Deployment / scaling** — Kubernetes or VMs; each organization runs its own peers/orderers; throughput scales with ordering service and peer resources, not with public-chain style mining.
- **License / governance** — Apache 2.0, LF Decentralized Trust project (formerly Hyperledger/Linux Foundation).

## Strengths

- Permissioned membership and strong identity/PKI built in.
- Channels and private data collections give transaction-level privacy between competitors.
- Smart contracts with deterministic endorsement policies and pluggable state DB.
- No token/cryptocurrency overhead; finality and auditability suited to enterprise consortia.
- Mature documentation and enterprise tooling; BFT ordering now available (3.0).

## Weaknesses

- High operational complexity: CAs, ordering service, peers, channels, chaincode lifecycle, upgrades.
- No SQL/joins; queries are chaincode/CouchDB-limited; world state is not a general analytics store.
- Governance and consortium onboarding are organizational bottlenecks as much as technical ones.
- Adoption outside targeted consortia has cooled; fewer production networks than earlier hype suggested.
- Throughput and latency depend heavily on endorsement/consensus configuration and network topology.

## Key facts

| Attribute | Detail |
|---|---|
| License / hosting | Apache 2.0 (LF Decentralized Trust); self-hosted/self-managed or vendor-managed Kubernetes platforms |
| Query language / API | Chaincode (Go/JS/Java) APIs, CouchDB rich JSON queries, event APIs; no SQL |
| Consistency / transactions | Immediate finality on block commit; MVCC validation rejects conflicting writes; no forks |
| Scaling model | Scale peers/orderers horizontally per organization; channels partition the network; Raft or SmartBFT ordering |
| Typical records | Hash-chained transaction blocks, key-value/JSON world state, private data hashes |
| Maturity | Established enterprise blockchain (1.0 in 2017; 2.5 LTS, 3.0 in 2025 with SmartBFT) |

## When to choose it — and what to pair with it

- **Choose** when multiple known organizations need a shared, permissioned, auditable ledger with contractual rules and privacy between parties.
- **Choose** when you need smart contracts but not public token economics.
- **Avoid** for single-organization audit trails (immudb or an append-only SQL table is far simpler) or public trustless use cases (Ethereum).
- **Avoid** if your team lacks blockchain ops experience and ongoing governance commitment.
- **Pair with** relational databases and analytics warehouses for reporting, since world state is not suited for ad-hoc analytics; pair with Kafka/object storage for off-chain documents and events.
- **Pair with** HSMs/secrets managers for key management and external identity providers (LDAP/OIDC) for user auth.

## Related notes

- [Ledger Databases](README.md)
- [Ledger index](databases.md)
- [Corda](corda.md), [Ethereum](ethereum.md)
- [Relational Databases](../relational/README.md) — reporting/metadata pairing
