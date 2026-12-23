# Ledger Databases in Use

A small and specialized category: append-only, cryptographically verifiable ledgers, plus ledger-oriented transactional systems. Some well-known products here have been deprecated — status is called out explicitly.

## Quick table

| Database | Type | Primary use | License / hosting | Status |
|---|---|---|---|---|
| immudb | Immutable, cryptographically verifiable database | Audit trails, compliance, tamper-evident records | Open source (Apache 2.0/BSD) + commercial | Active, leading OSS option |
| Hyperledger Fabric | Permissioned blockchain ledger | Enterprise consortium ledgers, supply chain, finance | Open source (Apache 2.0, Linux Foundation) | Established enterprise blockchain |
| TigerBeetle | Financial accounting/ledger DB (not hash-chained) | High-throughput double-entry financial ledgers | Open source (Apache 2.0) | Growing, fintech |
| Corda | Permissioned DLT ledger | Fintech/insurance contracts, regulated markets | Open source (Apache 2.0) + commercial (R3) | Niche/established |
| Ethereum (private/permissioned) | Blockchain ledger | Tokenization, smart-contract consortia | Open source + commercial providers | Niche outside public chains |
| Amazon QLDB | Ledger database (hash-chained journal) | Audit/ledger apps on AWS | Commercial (AWS) | **Deprecated** — end of support July 31, 2025; no new accounts since July 2024 |
| Datomic | Immutable, time-travel database (not crypto-ledger) | Auditable history, temporal queries (Clojure/JVM) | Commercial + free editions | Niche, active |

## Profiles

**immudb** — the most established open-source immutable database: every entry is hashed and indexed in a Merkle tree, giving cryptographic proof of integrity and tamper detection. Supports SQL and key-value APIs, client-side verification, and managed/cloud options. Used for audit logs, compliance, and tamper-evident records where a full blockchain is overkill.

**Hyperledger Fabric** — a permissioned blockchain framework (not a single database) for enterprise consortia: channels, ordering service, smart contracts (chaincode), and pluggable ledgers. Used in supply chain, trade finance, and enterprise blockchain pilots; operational complexity is high and adoption has cooled outside specific consortium use cases.

**TigerBeetle** — a purpose-built financial accounting database: double-entry ledger primitives (accounts, transfers, two-phase commits), very high throughput and low latency, deterministic simulation testing. It is not cryptographically hash-chained like a ledger DB; it's a ledger specialized OLTP engine for fintech. Apache 2.0.

**Corda** — R3's permissioned distributed ledger platform focused on regulated financial agreements and privacy between parties; used in some banking/insurance projects, with a smaller ecosystem today.

**Ethereum (private/permissioned deployments)** — public Ethereum is not a database product, but permissioned/private EVM chains (e.g. Hyperledger Besu, Quorum lineage) show up when tokenization or smart contracts are required. Usually considered blockchain infrastructure rather than a ledger DB replacement.

**Amazon QLDB** — AWS's original managed ledger database with a hash-chained journal and verifiable history. **No longer viable for new work**: AWS stopped accepting new customers in July 2024 and ended support July 31, 2025, recommending Aurora PostgreSQL or other alternatives (with an immutable/audit pattern). Listed here because it still appears in architectures and migration discussions.

**Datomic** — an immutable, append-only database with a transaction log and time-travel queries (the "database as a value" model). It provides full history and auditability but not cryptographic tamper-evidence; included as a ledger-adjacent option for temporal/auditable systems.

## How to choose (short)

- Open-source tamper-evident records/audit: **immudb**.
- Financial double-entry ledger at high throughput: **TigerBeetle**.
- Multi-party enterprise consortium with smart contracts: **Hyperledger Fabric** (or **Corda** in regulated finance).
- Temporal/immutable history without crypto proofs: **Datomic**.
- Do **not** start new QLDB projects — use **immudb**, a Postgres/Aurora audit-table pattern, or another active ledger option.
