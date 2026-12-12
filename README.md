# architect-kb

Personal massive cheat sheet for becoming a software architect. Stores system design notes, language/framework comparisons, database deep-dives, UX principles, ADRs, book summaries, and experiments that test claims I read about.

Research flow: capture raw notes → research with AIs (Claude, Gemini, DeepSeek) → read and verify myself → rewrite key takeaways in my own words → mark `verified` → link from the index.

## Folder map

| Folder | Contents |
|--------|----------|
| `00-inbox/` | Raw messy captures, sorted weekly |
| `fundamentals/` | Networking, OS, concurrency, caching, security basics |
| `system-design/concepts/` | Load balancing, sharding, CAP, queues, consistency |
| `system-design/case-studies/` | Classic design problems (URL shortener, chat, feed, payments) |
| `system-design/my-designs/` | My own designs with diagrams |
| `languages/` | Language notes and comparisons |
| `frameworks/` | Framework notes and comparisons |
| `databases/` | Database notes and comparisons |
| `ux/` | UX principles, patterns, accessibility |
| `decisions/` | Architecture decision records (numbered ADRs) |
| `experiments/` | Small code projects that test claims |
| `books/` | One subfolder per book |
| `comparisons/` | Side-by-side tables |
| `diagrams/` | Exported images (Excalidraw, Mermaid, etc.) |
| `templates/` | Entry templates |
| `prompts/` | Reusable AI research prompts |
| `scripts/` | `new.sh` (create entries), `index.py` (regenerate INDEX.md) |

## How to use

1. **Capture** — dump anything into `00-inbox/` with `templates/inbox-note.md`.
2. **Research** — use prompts in `prompts/` with at least two AIs; cross-check answers with `cross-check.md`.
3. **Verify** — read the sources yourself; test strengths/weaknesses claims with a small experiment where possible.
4. **Record** — create an entry from the matching template, set `status: verified` only after personal checking, write the key takeaway in your own words.
5. **Link** — add the entry to the relevant folder's `README.md` index table.
6. **Weekly** — sort the inbox, run `python scripts/index.py`, review the tracker below.

All entries carry honest metadata: `status` (draft | verified | needs-review) and `confidence` (low | medium | high).

## Learning tracker

Configurable — edit the dates. Target end date: **`YYYY-MM-DD`** (set when you start).

### Phase 1 — Foundations
Target end: **`YYYY-MM-DD`**
- [ ] Networking: TCP, HTTP/1.1 vs 2 vs 3, DNS, TLS
- [ ] Databases: SQL vs document, indexing, transactions, replication
- [ ] Caching: cache-aside, write-through, TTL, invalidation
- [ ] Queues: at-least-once vs at-most-once, poison pills, DLQ
- [ ] APIs: REST vs gRPC vs GraphQL, versioning, auth
- [ ] Work through *Designing Data-Intensive Applications* (Kleppmann)
- [ ] Write 5+ `fundamentals/` concept entries, all `verified`

### Phase 2 — Design practice
Cadence: one case study per week
- [ ] Draw each design myself first, then have AI critique it (`prompts/critique-my-design.md`)
- [ ] URL shortener
- [ ] Chat app
- [ ] News / social feed
- [ ] Payments
- [ ] Each design lives in `system-design/my-designs/` with a Mermaid diagram
- [ ] Each design linked from `system-design/case-studies/`

### Phase 3 — Breadth
- [ ] Compare 3 languages on real code, each backed by an experiment
- [ ] Compare 2–3 web frameworks with a benchmark or timing experiment
- [ ] Compare 2 databases (PostgreSQL vs something else) on a real workload
- [ ] Fill `comparisons/` with at least one criteria table per category

### Phase 4 — Portfolio
- [ ] Polish my 3 best designs into public write-ups
- [ ] Add one `decision-record.md` per major choice in each write-up
- [ ] Cross-link every portfolio piece to supporting `experiments/` and `comparisons/`

### Progress

| Phase | Status | Start | End | Notes |
|-------|--------|-------|-----|-------|
| 1 Foundations | not-started | | | |
| 2 Design practice | not-started | | | |
| 3 Breadth | not-started | | | |
| 4 Portfolio | not-started | | | |

Status values: `not-started` | `in-progress` | `done`.

### Entries by status

| Status | Count | Last updated |
|--------|-------|--------------|
| draft | | |
| verified | | |
| needs-review | | |

Update this manually each weekly review, or check the generated `INDEX.md` for live counts.