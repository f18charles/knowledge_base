# DeepSeek — Bulk Digest

Copy this prompt. Replace `[TOPIC]` and paste the material.

---

Digest the material below into structured notes that map onto my knowledge-base templates. I maintain a personal architecture cheat sheet with these templates:

- **concept**: What it is → Why it exists → How it works → Trade-offs → When to use → When NOT to use → Related → My own summary → Open questions
- **language/framework**: What it is → Best for → Bad for → Syntax cheat → Ecosystem/performance/hiring → Strengths → Weaknesses → One-sentence verdict
- **database**: Data model → Consistency/availability → Scaling model → Best for → Bad for → Operational pain → Query cheat sheet → Verdict

For `[TOPIC]`, pick the closest template structure and produce:

1. **Frontmatter block** — fill in `type`, `status: draft`, `confidence`, `sources` (list URLs in the material), `researched-with: [deepseek]`, `tags`.
2. **Body** — following that template's section order, filling every section with content from the material.
3. **Unresolved** — list questions the material does not answer.
4. **Verify list** — 3–5 specific claims from the material I should cross-check against a second source.

Do not add material I did not provide. If the material contradicts itself, flag it explicitly.

Material:

```
[paste book chapter / docs / article here]
```