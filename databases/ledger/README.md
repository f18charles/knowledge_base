# Ledger Databases

Data is stored as an **immutable, append-only, cryptographically verifiable transaction log**. Records cannot be altered or deleted; each entry is chained to the previous one by a hash, so history is fully traceable and tamper-evident.

## Typical scenarios

- Financial ledgers and double-entry accounting
- Supply chain traceability
- Insurance claims and audit trails
- HR payroll and compliance records
- Any system where "who changed what, when, and proof it wasn't altered" is required

## Strengths

- **Immutable and verifiable** — each transaction's cryptographic hash links to the previous one, making tampering detectable.
- **Complete history** — the entire change process of data can be replayed and audited; built-in auditability.
- **Strong integrity guarantees** — append-only semantics prevent silent updates/deletes; some systems add verifiable client-side proofs.
- **Real-time audit** — verifiable history is available as the primary data, not a bolted-on audit log.

## Weaknesses

- **Not for decentralized trustless scenarios** — usually requires a central trusted authority (unlike public blockchains); permissioned variants exist.
- **Write performance limited** — immutability means updates are appends; chains, hashing, and replication add latency and storage grows over time.
- **Niche ecosystem** — few products, limited talent and tooling compared to relational/document stores; some offerings have been discontinued.
- **Query flexibility** — optimized for ledger/history queries; not a general-purpose analytical or ad-hoc query store.

## Unique characteristics

**"Trust is built into the database."** It isn't just storing data; it's storing evidence that cannot be denied. Cryptographically chained history gives non-repudiation and tamper detection without relying solely on database access controls and backups.

## When to use / avoid

- **Use** when auditability, tamper evidence, and complete history are regulatory or business requirements (finance, supply chain, compliance).
- **Avoid** as a general-purpose database or when you don't need tamper-evident history — an RDBMS with an append-only audit table or event sourcing is cheaper and simpler.

## Related

- `databases/ledger/databases.md` — ledger databases in active use.
- `databases/relational/README.md` — audit tables/event sourcing alternatives.
