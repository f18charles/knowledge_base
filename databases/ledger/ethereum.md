---
title: Ethereum Database
type: database
status: draft
confidence: medium
sources:
  - https://ethereum.org/en/developers/docs/
  - https://ethereum.org/en/developers/docs/evm/
  - https://ethereum.org/en/developers/docs/consensus-mechanisms/
tags: [databases, ledger, ethereum]
created: 2026-12-23
updated: 2026-12-23
---

# Ethereum

A public, permissionless smart-contract blockchain, and the EVM ecosystem built around it. It is not a database product in the traditional sense: state is replicated across thousands of nodes, transactions are ordered by proof-of-stake consensus, and records are queried through smart contracts, event logs, and archive/indexing services. Permissioned/private EVM chains (e.g., Hyperledger Besu) are a separate, related deployment mode.

## Types of records it stores

- **Transactions** — signed messages from accounts that change state, transfer ETH, or call contracts; each pays gas and is included in a block.
- **Blocks and state** — blocks reference parent hashes (hash chain) and contain the state root of a Merkle-Patricia state trie; account balances, nonces, code, and storage slots are the canonical state.
- **Event logs** — contract-emitted logs keyed by address and topics; the main way off-chain applications index on-chain activity.
- **Contract storage** — arbitrary contract-defined data (mappings, structs) in the contract's storage slots; not directly SQL-queryable.
- **Hot role** — recent blocks/state (roughly the last ~2 epochs plus the latest state) are what full nodes keep close for execution and queries.
- **Warm/cold role** — full nodes prune old state; archive nodes retain all historical state; pruned/full nodes keep blocks and receipts for historical event queries. There is no downsampling: history is the chain and is kept forever by the network; rollups post compressed data/blobs to L1 and keep detailed history on L2.

## Main reason to choose it

Public, permissionless, credibly neutral smart-contract settlement: teams choose Ethereum when they need an open network where anyone can transact and anyone can verify state, with smart contracts enforcing rules without an operator. For private/consortium use it is chosen mainly for EVM tooling and tokenization compatibility.

## Use cases

- Stablecoins, tokens, DeFi protocols, and NFT markets on public mainnet.
- Tokenization and regulated digital assets on permissioned EVM chains (Besu, etc.).
- Anchoring hashes of off-chain audit records/data for public timestamping and proof of existence.
- Smart-contract escrow, marketplaces, and DAO governance.
- Layer-2 rollups (Optimism, Arbitrum, Base, zkSync, Starknet) for lower-cost transactions.
- Cross-chain bridges and interoperability protocols (with higher risk).
- Supply-chain or identity attestations in consortia running EVM chains.

## How it works

- **State machine / EVM** — a deterministic virtual machine executes bytecode; transactions specify gas limits and fees (EIP-1559 base fee + priority fee; blob gas for L2 data since EIP-4844); failed transactions still cost gas.
- **Consensus** — proof of stake since the Merge (Sept 2022): LMD-GHOST fork choice + Casper FFG finality; slots of 12 seconds, epochs of 32 slots; finality after two justified epochs (~12.8 minutes) under normal conditions, with probabilistic confirmation before that.
- **Query / development** — Solidity/Vyper contracts compiled to EVM bytecode; JSON-RPC API (`eth_call`, `eth_getLogs`, `eth_getBalance`, etc.) via nodes/providers (Alchemy, Infura, QuickNode); indexing via The Graph/subgraphs, custom indexers, and block explorers; no SQL, no joins against off-chain data.
- **State and indexing** — Merkle-Patricia tries for state and receipts; bloom filters in block headers help log queries; archive nodes and indexers serve historical reads.
- **Consistency / finality** — global total order via blocks; reorganizations (reorgs) possible before finality; L2s settle to L1 through rollup proofs/validity or fraud proofs with challenge periods.
- **Scaling** — L1 throughput is limited; scaling is via L2 rollups (optimistic and ZK), which batch transactions and post data/blobs to Ethereum; sharding is not yet deployed for execution.
- **Permissioned variants** — Hyperledger Besu (Apache 2.0) supports private/consortium networks with QBFT/IBFT consensus and privacy features; tooling overlaps with public EVM.
- **Clients / license** — open-source clients (Geth LGPL-3.0, Nethermind, Besu Apache 2.0, Erigon, Reth); protocol/spec open; hosting via public nodes, cloud providers, or own validators.

## Strengths

- Public verifiability and credible neutrality; anyone can audit state and transactions.
- Large developer ecosystem: Solidity tooling, wallets, indexers, L2s, standards (ERC-20/721/1155).
- Smart contracts enable programmable value and composable applications.
- Strong institutional interest via stablecoins, tokenization, and L2s; active research and upgrades.

## Weaknesses

- Public data by default: privacy requires zero-knowledge techniques, L2s, or permissioned chains.
- Gas costs and congestion make cost/latency unpredictable; smart-contract bugs are exploitable and irreversible.
- Finality takes minutes (~12.8 min) and reorgs can occur before finality; L2 withdrawal delays (challenge periods).
- Not a relational/analytical store: no SQL/joins, expensive storage, event-log indexing required.
- Complexity and security risk stack: bridges, key management, upgrade governance, MEV.

## Key facts

| Attribute | Detail |
|---|---|
| License / hosting | Open-source clients/specs (Geth LGPL-3.0, Besu Apache 2.0, etc.); public network, node providers, own nodes/validators; permissioned EVM chains via Besu/etc. |
| Query language / API | Solidity/Vyper contracts + EVM; JSON-RPC (eth_call, eth_getLogs); indexers (The Graph, custom); no SQL |
| Consistency / transactions | Global block order; proof-of-stake finality (~12.8 min); reorgs possible before finality; atomic contract calls with gas |
| Scaling model | L1 limited throughput; L2 rollups (optimistic/ZK) for scale; archive/indexer nodes for history |
| Typical records | Transactions, blocks, account/contract state, event logs, contract storage |
| Maturity | Public mainnet since 2015; proof of stake since 2022; active protocol upgrades and large ecosystem |

## When to choose it — and what to pair with it

- **Choose public Ethereum** when you need permissionless, publicly verifiable settlement and composable smart contracts.
- **Choose a permissioned EVM chain** only when you need EVM tooling/token compatibility inside a known consortium but don't need public verification.
- **Avoid** for private business data, high-volume low-latency transactions, or relational analytics — use a relational database, an L2, or a permissioned ledger (Fabric/Corda).
- **Avoid** if you cannot manage smart-contract security, key custody, and gas economics.
- **Pair with** a relational database/warehouse for off-chain metadata and analytics indexed from events; pair with an indexer/subgraph and archive node for queries.
- **Pair with** L2s for user-facing low-cost transactions; pair with HSMs/multisig custody for keys.

## Related notes

- [Ledger Databases](README.md)
- [Ledger index](databases.md)
- [Hyperledger Fabric](hyperledger-fabric.md), [Corda](corda.md)
- [Relational Databases](../relational/README.md) — off-chain metadata and analytics pairing
