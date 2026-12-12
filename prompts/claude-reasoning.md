# Claude — Reasoning & Design

Copy this prompt. Replace `[TOPIC]`.

---

You are a senior software architect. Explain `[TOPIC]` with depth, not surface summaries.

Structure your answer as:

1. **Plain-language definition** — one paragraph, no jargon.
2. **Problem it solves** — what breaks without it?
3. **How it works** — the mechanism, not the marketing.
4. **Trade-offs** — list each cost explicitly.
5. **Failure modes** — what goes wrong in production?
6. **When this is the right choice** — specific conditions.
7. **When this is the WRONG choice** — specific conditions where another approach wins.
8. **Concrete example** — a real system or toy scenario.

For each trade-off, say what would change your recommendation. If the topic has multiple variants, compare them in a table.

I will verify your claims — cite where you're uncertain.