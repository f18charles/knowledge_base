---
title: Broadway Strengths and Weaknesses
type: framework
status: draft
confidence: medium
sources:
  - https://hexdocs.pm/broadway/Broadway.html
  - https://github.com/dashbitco/broadway
  - https://dashbit.co/blog/announcing-broadway
tags: [frameworks, elixir, broadway, strengths, weaknesses]
created: 2026-12-23
updated: 2026-12-23
---

# Broadway — strengths and weaknesses

One file, both sides. TL;DR: choose Broadway when you are on Elixir and need to ingest high-volume streams from queues/brokers with concurrency, batching, back-pressure, and reliable acknowledgements — without writing GenStage plumbing. Avoid it for single scheduled jobs (Oban), simple request/response web work (Phoenix), strict exactly-once/global-ordering requirements, or non-Elixir stacks where Kafka Streams/Flink or a managed connector already fits.

## Quick verdict table

| | Good fit | Poor fit |
|---|---|---|
| Domain | Event/order ingestion, ETL/CDC feeds, clickstreams, notification fan-out, batch file processing | Web request handling, cron-like single jobs, transactional workflows with business state machines |
| Team | Elixir teams comfortable with OTP and message brokers; data/platform teams on the BEAM | Teams without Elixir/OTP experience; teams expecting a full ETL suite with connectors and scheduling |
| Runtime | Long-lived processes in an OTP release; scales with concurrency and nodes sharing a queue | Exactly-once systems, globally ordered logs, sub-millisecond per-message latency at extreme scale |
| Syntax | `use Broadway` + `handle_message/3` / `handle_batch/4`; keyword-list topology config | Teams wanting SQL/visual pipeline builders or declarative config languages |

## One overall reason to choose Broadway

If you can only remember one thing: **Broadway turns a message broker plus Elixir into a production-grade concurrent pipeline with about fifty lines of code — automatic back-pressure, batching, acknowledgements, retries, and per-stage concurrency included.** It is the shortest path from "events are piling up in a queue" to "they are processed reliably and in bulk."

## Reasons to use Broadway (the why, not the where)

1. **No GenStage plumbing.** Producers, processors, batchers, and supervisors are generated from one keyword config.
2. **Back-pressure for free.** Demand-driven consumption keeps memory bounded when the sink is slow.
3. **Batching for I/O efficiency.** `handle_batch/4` writes hundreds of rows or uploads files in one round trip.
4. **Producer integrations.** Official packages for SQS, RabbitMQ, Kafka, Google Cloud Pub/Sub; custom producers are a small behaviour.
5. **Per-stage tuning.** Concurrency, rate limits, batch size/timeout, partitioning, and max restarts are independent knobs.
6. **Fault isolation.** Crashed processors/batchers restart; producers resubscribe; messages are redelivered rather than lost.
7. **Observability.** Telemetry events per stage plug into LiveDashboard and metrics without custom instrumentation.
8. **Testable pipelines.** `Broadway.DummyProducer` and `Broadway.test_messages/2` exercise the whole pipeline without a broker.

## Strengths

1. **Productive concurrency.** Each message is processed in its own task-like process; thousands of in-flight messages are normal.
2. **Simple programming model.** Stateless callbacks over message structs; no shared mutable state to reason about.
3. **Reliable delivery semantics.** Acknowledgements are tied to completion; failures route to `handle_failed/2` for dead-lettering.
4. **Natural fit with Ecto.** Batched `insert_all`/upserts make database sinks fast and idempotent.
5. **Dynamic topologies.** `Broadway.Topology` builds pipeline shapes at runtime (e.g., per-tenant batchers).
6. **Non-intrusive.** A pipeline is just a supervised process; it coexists with Phoenix, Oban, and the rest of the app in one release.
7. **Excellent failure story on the BEAM.** Supervisors, links, and isolated processes handle crashes without whole-pipeline restarts.
8. **Growing ecosystem.** Producer packages, Telemetry integrations, and community examples cover common brokers.

## Weaknesses

1. **At-least-once only.** Duplicates happen on crashes/redelivery; idempotent writes or dedupe keys are mandatory, not optional.
2. **No global ordering.** Concurrent processors reorder messages; only per-key grouping/partitioning gives partial ordering.
3. **No scheduling or cron.** Broadway is event-driven; periodic pulls need Oban or an external trigger.
4. **No built-in dead-letter store or retry policy UI.** `handle_failed/2` is a hook; retries depend on the producer's redelivery semantics.
5. **Operational knowledge of the broker still needed.** Visibility timeouts, prefetch, offsets, and partition counts are not hidden and cause most production issues.
6. **Batch failure blast radius.** A bad row or a failed bulk write can fail a whole batch unless messages are validated per item first.
7. **Smaller ecosystem than Kafka Streams/Flink.** Fewer built-in connectors, exactly-once features, and managed tooling; windowing/joins/stateful stream processing must be hand-built.
8. **Elixir-only.** Not usable from other runtimes; teams must adopt the BEAM to use it.
9. **Tuning requires measurement.** Concurrency, batch size, and DB pool size interact; misconfiguration shows up as timeouts or idle capacity.

## When to use Broadway

- Consuming high-volume queues or topics (SQS, RabbitMQ, Kafka, Pub/Sub) into a database or object store.
- ETL/CDC-style ingestion where batching and idempotent upserts matter.
- Notification/email/push fan-out with rate-limited downstream APIs.
- File or event batch processing with retries and dead-letter handling.
- Elixir services that already have Oban/Ecto and need stream processing in the same release.

## When NOT to use Broadway

- Scheduled or one-off background jobs (Oban is the right tool).
- Web request/response work or user-facing realtime features (Phoenix, LiveView).
- Workflows needing exactly-once semantics or global ordering across all events.
- Complex stateful stream processing (windowing, joins, event-time watermarks) where Flink/Kafka Streams fit better.
- Teams without Elixir/OTP or broker experience and no time to learn both.

## Related notes

- `frameworks/elixir/broadway/syntax.md` — pipeline topology, callbacks, batching, tests.
- `frameworks/elixir/broadway/purpose-and-work.md` — message lifecycle and back-pressure.
- `frameworks/elixir/ecto/strengths-and-weaknesses.md` — the typical sink for batched writes.
- `frameworks/elixir/phoenix/strengths-and-weaknesses.md` — web and realtime side of the same runtime.
- `languages/elixir/strengths-and-weaknesses.md`

## Open questions

- Where is the line between a Broadway pipeline and a fleet of Oban jobs for event-driven ingestion?
- How do teams typically implement deduplication/idempotency for at-least-once Broadway sinks — database constraints, Redis, or broker features?
- Will Broadway add richer stateful stream features, or deliberately stay a thin GenStage framework?
- What is the practical throughput ceiling per node with a Postgres sink before partitioning the database becomes necessary?
