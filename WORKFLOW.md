# Workflow

## The loop

1. **Capture** — anything interesting goes to `00-inbox/` using `templates/inbox-note.md`. No polish, no sorting yet.
2. **Research with AI** — use the prompts in `prompts/`:
   - `claude-reasoning.md` — trade-offs, design reasoning, failure modes.
   - `gemini-current.md` — current state, versions, adoption, deprecations.
   - `deepseek-bulk.md` — digest long material into structured notes.
   - `experiment-ideas.md` — design a small test for a claim you care about.
3. **Verify yourself** — read the sources, cross-check claims across at least two models with `cross-check.md`. AI answers are inputs, not facts.
4. **Rewrite the key takeaway in my own words** — this is the gate. If I can't explain it without the AI's text in front of me, it's not `verified`.
5. **Set status** —
   - `draft`: captured but not checked.
   - `needs-review`: was verified but now outdated or a source changed.
   - `verified`: I personally checked the claims; `verified-on` date set.
6. **Link** — add the entry to its folder's `README.md` index and regenerate `INDEX.md` with `python scripts/index.py`.

## Rule of thumb for experiments

Every strengths/weaknesses claim I care about gets a small test when possible. A claim that matters for a decision (performance, scalability, ergonomics) earns an entry in `experiments/` with numbers, not adjectives.

## Weekly review checklist

- [ ] Sort the entire `00-inbox/` — every note moved, templated, and deleted from inbox.
- [ ] Research any inbox notes left as `draft` that I want to keep.
- [ ] Cross-check at least one entry with a second model (`cross-check.md`).
- [ ] Update `status` fields to match reality (things rot fast).
- [ ] Run `python scripts/index.py` to regenerate `INDEX.md`.
- [ ] Update the README progress table and "Entries by status" counts.
- [ ] Plan next week's Phase 1/2/3 item (one design case study, one comparison, one experiment).
- [ ] Run one small experiment for a claim I care about.