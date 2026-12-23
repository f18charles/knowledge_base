# Ledger Databases in Use

Index of ledger and ledger-adjacent databases: append-only, cryptographically verifiable ledgers, permissioned/public blockchain platforms, and ledger-oriented transactional systems. Some well-known products are deprecated — status is called out explicitly. Detailed per-database notes (record shape, engine, API, strengths/weaknesses, when to choose and what to pair) live in the linked `<db>.md` files.

## Index

| Database | Type | Records stored | Main reason to choose it | License / hosting | Status |
|---|---|---|---|---|---|
| [immudb](immudb.md) | Immutable, cryptographically verifiable DB (Merkle tree) | Key-value/SQL records, tx log, inclusion/consistency proofs | Tamper-evident audit records without a blockchain | BUSL-1.1 recent releases (Apache 2.0 after 4 years), older Apache 2.0; Codenotary commercial/cloud | Active; leading OSS ledger DB |
| [Hyperledger Fabric](hyperledger-fabric.md) | Permissioned blockchain framework | Hash-chained transaction blocks + world state | Permissioned multi-party consortium ledger with smart contracts | Apache 2.0 (LF Decentralized Trust); self/vendor-managed | Established (2.5 LTS; 3.0 adds SmartBFT ordering) |
| [TigerBeetle](tigerbeetle.md) | Financial double-entry ledger DB (not hash-chained) | Accounts, transfers, pending/post/void, balances | High-throughput double-entry accounting | Apache 2.0; self-hosted | Growing; fintech/payments |
| [Corda](corda.md) | Permissioned DLT (UTXO states, notaries; not hash-chained) | Notarized transactions, input/output states, contracts | Privacy-preserving regulated financial agreements | Apache 2.0 (Corda 4 and 5 runtime); R3 commercial support | Niche/established; regulated finance |
| [Ethereum](ethereum.md) | Public permissionless blockchain + EVM | Transactions, blocks, account/contract state, event logs | Public verifiable smart-contract settlement | OSS clients; public network/node providers; Besu etc. for permissioned EVM | Public mainnet since 2015; PoS since 2022 |
| [Amazon QLDB](qldb.md) | Managed ledger DB (hash-chained journal + Merkle tree) | Ion documents/revisions + hash-chained journal | **Deprecated — do not pick for new work** | Commercial, AWS only | Deprecated: closed to new customers 2024; end of support 31 Jul 2025, data deleted |
| [Datomic](datomic.md) | Immutable temporal DB (not hash-chained) | Datoms, transactions, complete history | Queryable immutable history/time-travel (Clojure/JVM) | Apache 2.0 binaries, free of licensing fees; infrastructure costs only | Niche, active (Nubank) |

## How to choose (short)

- Open-source tamper-evident records/audit: **immudb**.
- Financial double-entry ledger at high throughput: **TigerBeetle**.
- Multi-party enterprise consortium with smart contracts: **Hyperledger Fabric** (or **Corda** in regulated finance with transaction-level privacy).
- Public permissionless smart contracts/tokens: **Ethereum** (permissioned EVM chains via Besu for consortia).
- Temporal/immutable history without crypto proofs: **Datomic**.
- Do **not** start new QLDB projects — use **immudb**, a Postgres/Aurora append-only audit-table pattern, or another active ledger option.
- Single-organization audit needs usually do not justify a blockchain — an append-only audit table or immudb is cheaper and simpler.
