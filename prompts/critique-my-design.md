# Critique My Design

Copy this prompt. Replace `[TOPIC]` and paste your design.

---

Act as a skeptical senior architect reviewing my design for `[TOPIC]`.

Find:

1. **Bottlenecks** — what breaks first at 10x, 100x, and 1000x the stated scale?
2. **Failure modes** — what happens when each component in my diagram goes down?
3. **Data flow issues** — where does data get lost, duplicated, or become stale?
4. **Scaling assumptions** — where did I assume "it will scale" without justification?
5. **Missing pieces** — observability, backpressure, rate limiting, data consistency, deployment, disaster recovery — what did I skip?
6. **Simpler alternatives** — is there a less complex design that meets the requirements?

Be specific. Quote my diagram or bullet points when you point at something. End with: "The three most dangerous assumptions in this design are: …"

My design:

```
[paste your system-design.md entry here]
```