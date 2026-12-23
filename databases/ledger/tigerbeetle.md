---
title: TigerBeetle Database
type: database
status: draft
confidence: medium
sources:
  - https://docs.tigerbeetle.com/
  - https://github.com/tigerbeetle/tigerbeetle
  - https://docs.tigerbeetle.com/concepts/safety/
tags: [databases, ledger, tigerbeetle]
created: 2026-12-23
updated: 2026-12-23
---

# TigerBeetle

A purpose-built financial accounting database written in Zig, designed around double-entry ledger primitives: accounts, transfers, and two-phase commits. It is a ledger-specialized OLTP engine for high-throughput fintech, not a general-purpose database and not cryptographically hash-chained.

## Types of records it stores

- **Accounts** — an immutable account record with a 128-bit ID, a ledger number, a code, flags, and running debits/credits balances; balances change only through transfers.
- **Transfers** — immutable two-entry movements between a debit account and a credit account (amount, ledger, code, flags, optional user data); the fundamental record of the ledger.
- **Pending transfers** — two-phase transfers that reserve funds and later post or void; timeouts auto-void expired pending transfers.
- **Hot role** — the LSM-tree storage and in-memory index serve current balances and recent transfers at low latency.
- **Warm/cold role** — the append-only data file keeps the full immutable history; there is no TTL or downsampling. Historical records are queried by ID or by account history (`get_account_transfers`, `get_account_balances`, secondary-index queries) rather than archived to a cold tier.
- **No hash chain** — integrity comes from consensus, checksums, and immutability; there is no cryptographic proof chain or external verifiability like immudb.

## Main reason to choose it

High-throughput double-entry accounting: teams pick TigerBeetle when they need a fast, deterministic, safety-focused ledger engine for financial balances and transfers — separate from their general application database — with strict correctness under failure.

## Use cases

- Payment processing and wallet balances.
- Core banking ledgers and settlement/clearing.
- Loyalty points, rewards, and prepaid balances.
- Marketplace payouts and merchant accounting.
- Crypto/exchange asset ledgers and internal bookkeeping.
- Interchange and fee accounting at high volume.
- Any fintech service needing atomic, balanced transfers with two-phase commit semantics.

## How it works

- **Data model** — binary records for accounts and transfers, fixed schema designed to fit in cache lines; amounts are `u128` (very large range), IDs are 128-bit; idempotency via unique client-supplied IDs (duplicate transfers are rejected).
- **Storage engine** — custom LSM-tree (log-structured merge) storage with a single data file per replica; checksummed, crash-safe, no external dependencies (no OS page cache reliance, O_DIRECT).
- **Consensus / replication** — Viewstamped Replication (VSR) consensus; a production cluster is typically 6 replicas (max 6) across availability zones/providers, tolerating up to 2 Byzantine/faulty replicas; linearizable operations.
- **API** — client libraries in several languages (Go, Java, .NET, Node.js, Python, Rust, etc.) speaking the binary protocol; operations are batched (`create_accounts`, `create_transfers`, `lookup_accounts`, `lookup_transfers`, `get_account_transfers`, `get_account_balances`, plus query APIs); no SQL, no arbitrary joins.
- **Transactions** — each batch is atomic; transfers enforce conservation (debits equal credits) and per-account constraints; two-phase pending → post/void gives reservation semantics.
- **Scaling** — vertical scaling (single binary, one data file, designed for high throughput per cluster); scale out by partitioning accounts across independent clusters in the application layer. Single-node clusters are possible for dev/small deployments.
- **Operations** — single static binary, explicit data-file sizing, deterministic simulation testing as a core engineering practice; no separate storage services to run.
- **License** — Apache 2.0.

## Strengths

- Purpose-built double-entry semantics (pending/post/void, balanced transfers) with strong correctness guarantees.
- Very high throughput and low latency per cluster; deterministic simulation testing reduces rare bugs.
- Simple deployment: one binary, one data file, no dependencies; VSR cluster across providers.
- Strict immutability and idempotency reduce reconciliation bugs.

## Weaknesses

- Not general-purpose: only accounts/transfers; no SQL, no arbitrary documents, no joins, no ad-hoc reporting.
- No cryptographic hash chain or client-verifiable proofs; trust is in the replicas and consensus.
- Query model is limited (lookup by ID, account history/balances, limited queries); analytics must be exported to another store.
- Small ecosystem and operational novelty compared with relational databases; cluster size capped at 6 replicas.
- Schema is fixed; new business fields require planning (user_data fields are limited).

## Key facts

| Attribute | Detail |
|---|---|
| License / hosting | Apache 2.0; self-hosted single binary; managed offerings via partners/cloud (no first-party hosted service required) |
| Query language / API | Binary client API with account/transfer operations (batched); no SQL; official clients in multiple languages |
| Consistency / transactions | Linearizable via VSR consensus; atomic batches; balanced double-entry transfers; idempotent IDs |
| Scaling model | Vertical per cluster (6-replica VSR cluster); application-level partitioning into multiple clusters |
| Typical records | Accounts, transfers, pending/post/void transfers, balances |
| Maturity | Active and growing; production use in fintech/payments |

## When to choose it — and what to pair with it

- **Choose** when you need a dedicated, high-throughput double-entry ledger and can keep general business data elsewhere.
- **Choose** for strict correctness and low operational surface (single binary, fixed consensus cluster).
- **Avoid** when you need SQL/reporting, arbitrary entity storage, or flexible schemas — use a relational/general ledger pattern.
- **Avoid** when you need cryptographic tamper-evidence for external auditors — use immudb or a blockchain.
- **Pair with** a relational/OLTP database for accounts-holder metadata, KYC, and business entities, keyed by TigerBeetle account IDs.
- **Pair with** an event stream (Kafka) and analytics warehouse for reporting; pair with your ledger reconciliation jobs for period-end.

## Related notes

- [Ledger Databases](README.md)
- [Ledger index](databases.md)
- [immudb](immudb.md), [Datomic](datomic.md)
- [Relational Databases](../relational/README.md) — system of record pairing
