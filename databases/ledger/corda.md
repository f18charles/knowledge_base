---
title: Corda Database
type: database
status: draft
confidence: medium
sources:
  - https://docs.corda.net/
  - https://github.com/corda/corda
  - https://github.com/corda/corda-runtime-os
tags: [databases, ledger, corda]
created: 2026-12-23
updated: 2026-12-23
---

# Corda

R3's open-source permissioned distributed ledger platform focused on regulated financial agreements. Corda differs from blockchain-style ledgers by sharing transaction data only with the parties involved, using a UTXO-like state model and notaries to prevent double-spending, with privacy as a first-class design goal.

## Types of records it stores

- **States (UTXO records)** — immutable, versioned facts (e.g., an agreement, obligation, or asset) that are consumed as inputs and produced as outputs by transactions; state data is shared only with counterparties and authorized observers.
- **Transactions** — proposed state updates containing inputs, outputs, commands, attachments, signers, and a time window; signed by required parties and notarized for uniqueness.
- **Contracts** — code (Kotlin/Java JVM classes) that verifies each transaction against business rules; the contract is attached to and referenced by transactions.
- **Transaction storage** — each node keeps a vault (its states) plus a transaction store; Corda 4 nodes back this with a relational database (H2 dev, PostgreSQL/Oracle/SQL Server for production), so the ledger history lives in SQL tables.
- **Hot role** — the node's vault stores current unconsumed states for flows and queries.
- **Warm/cold role** — the transaction storage keeps the full notarized history needed for audit and future spending proofs; it is retained rather than downsampled (Corda 4 vault/transaction storage grows with history; archival is operational).

## Main reason to choose it

Privacy-preserving permissioned agreements in regulated finance: teams choose Corda when counterparties need a shared, notarized record of contractual state that is only disclosed to the parties involved — something channel-based ledgers expose more broadly.

## Use cases

- Regulated financial agreements and bilateral contract automation.
- Trade finance and syndicated lending workflows.
- Insurance contracts and claims between specific parties.
- Tokenized assets and digital securities in permissioned networks.
- Post-trade processing and settlement between institutions.
- Central-bank/wholesale CBDC and payment pilots (Corda-based).
- Business networks requiring strong identity (X.509 certificates) and selective disclosure.

## How it works

- **Ledger model** — UTXO-style states consumed/produced by transactions; contracts verify transitions; flows orchestrate multi-party transaction building and signing; notaries (validating or non-validating) prevent double-spends and provide finality.
- **Privacy** — transaction data is sent peer-to-peer only to participants and observers; the network notary sees only input-state references (non-validating) or transaction hashes, not full data; each node stores only what it is entitled to see.
- **Identity** — node and legal-entity identities use X.509 certificates issued by network doorman/identity managers; Corda networks are permissioned by construction (not a hash-chained global blockchain; transaction uniqueness is notarized).
- **Query / API** — flows in Kotlin/Java; vault queries through the node's query API (Hibernate-based `QueryCriteria`, and SQL access to the node's relational vault schema); RPC clients; Corda 5 exposes REST APIs and runs on Kubernetes.
- **Consistency** — each transaction is validated by contracts and notarized before being recorded; participants reach finality per transaction; notaries guarantee uniqueness; no global chain total ordering.
- **Scaling** — Corda 4 nodes scale via the backing relational database and node resources; Corda 5 (Corda runtime OS, Kubernetes-native) separates flow/worker/state components and adds horizontal scaling architecture.
- **Versions** — Corda 4.x is the established open-source line (Apache 2.0); Corda 5 (runtime OS, Apache 2.0 source) is the newer Kubernetes-native platform, with commercial support/platform offerings from R3.

## Strengths

- Transaction-level privacy: only counterparties see full transaction data.
- Java/Kotlin JVM stack and contracts/flows are approachable for enterprise teams.
- Notaries give finality and double-spend prevention without a global chain.
- Uses a relational database for node storage — familiar operational tooling.
- Strong identity model and regulatory/finance focus.

## Weaknesses

- Small ecosystem and vendor concentration (R3); adoption outside banking/insurance pilots has been limited.
- Corda 4 and Corda 5 architectures differ substantially; migration and platform choices are complex.
- Not a general-purpose database; queries are limited to the vault/state model.
- Network setup (doorman, notaries, CAs) and governance overhead; less tooling than Ethereum/Hyperledger Fabric.
- Privacy via point-to-point sharing complicates global auditing compared with a fully replicated ledger.

## Key facts

| Attribute | Detail |
|---|---|
| License / hosting | Apache 2.0 (Corda 4 and Corda 5 runtime source); commercial support/enterprise and managed offerings from R3 |
| Query language / API | Flows and contracts in Kotlin/Java; vault QueryCriteria API and node relational DB access; Corda 5 REST APIs |
| Consistency / transactions | Per-transaction contract verification + notary finality; no global chain; notary prevents double-spends |
| Scaling model | Node per participant backed by RDBMS (Corda 4); Kubernetes-native distributed runtime (Corda 5) |
| Typical records | Notarized transactions, input/output states, contracts, attachments, vault state |
| Maturity | Niche/established (Corda 4 since 2017); Corda 5 newer; focused on regulated finance |

## When to choose it — and what to pair with it

- **Choose** when a small set of identified regulated parties must share contractual state with strong privacy and notarized finality.
- **Choose** when the team is JVM/Kotlin-centric and wants transactions verified by code contracts.
- **Avoid** for single-organization audit trails (immudb/SQL), public permissionless networks (Ethereum), or broad consortium workflows needing many participants and rich chaincode tooling (Hyperledger Fabric).
- **Avoid** if you cannot commit to R3's platform direction and network governance.
- **Pair with** relational databases for reporting, and existing core banking/ERP systems as the system of record; pair with HSMs/KMS for signing keys.
- **Pair with** an analytics warehouse for off-chain reporting since vault queries are node-local.

## Related notes

- [Ledger Databases](README.md)
- [Ledger index](databases.md)
- [Hyperledger Fabric](hyperledger-fabric.md), [Ethereum](ethereum.md)
- [Relational Databases](../relational/README.md) — node backing store and reporting pairing
