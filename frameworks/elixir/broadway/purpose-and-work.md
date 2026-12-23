---
title: Broadway Purpose and Work
type: framework
status: draft
confidence: medium
sources:
  - https://hexdocs.pm/broadway/Broadway.html
  - https://github.com/dashbitco/broadway
  - https://dashbit.co/blog/announcing-broadway
tags: [frameworks, elixir, broadway, purpose]
created: 2026-12-23
updated: 2026-12-23
---

# Broadway — purpose and work

## What it is / purpose

Broadway is an Elixir framework for building concurrent, fault-tolerant data ingestion and processing pipelines. Its purpose is to let a team consume a stream of events from an external source — SQS, RabbitMQ, Kafka, Google Cloud Pub/Sub, Redis, or a custom producer — and process it with configurable concurrency, batching, rate limiting, back-pressure, and acknowledgements, without hand-building a GenStage topology. It is used for order/event ingestion, ETL and CDC-style feeds, clickstream processing, file batch jobs, notifications fan-out, and any workload that is "many messages, process them reliably and efficiently." It complements Oban: Broadway handles streams, Oban handles discrete scheduled/background jobs.

## How it works

Broadway compiles a pipeline description into a supervision tree of GenStage processes. A **producer** stage pulls events from the source and wraps them as `%Broadway.Message{}`. **Processors** receive messages one at a time and run your `handle_message/3` callback; if they route a message to a **batcher**, the batcher groups messages by size/time (and optional batch key) and hands each batch to a batch processor running `handle_batch/4`. Demand flows upstream: downstream stages ask for only as many events as they can handle, so a slow database slows the producer instead of building an unbounded queue.

**Message lifecycle**

1. The producer pulls events from the source (SQS poll, Kafka fetch, Pub/Sub pull) and emits `Broadway.Message` structs.
2. A processor picks a message and calls `handle_message/3` to transform data (`update_data`), attach metadata/batch keys, and optionally `put_batcher`.
3. If no batcher is set, the message is complete and acknowledged; exceptions or `Message.failed` mark it failed.
4. If a batcher is set, the message is buffered until `batch_size` is reached or `batch_timeout` expires (grouped by `batch_key`), then a batch processor calls `handle_batch/4` with the list and `BatchInfo`.
5. Returned messages are acknowledged with the producer (SQS delete, Kafka offset commit, RabbitMQ ack); messages marked failed are passed to `handle_failed/2` and acknowledged as failed/retried per producer.
6. Processors/batchers that crash are restarted by the pipeline supervisor; unacknowledged messages are redelivered by the source (at-least-once).

**Core building blocks**

| Block | Role |
|---|---|
| `use Broadway` module | Pipeline definition, `start_link/1`, callbacks |
| Producer | Source integration (official or custom GenStage producer) |
| Processor group | `handle_message/3` workers with `concurrency`, rate limits, partitioning |
| Batcher group | Groups messages by `batch_size`/`batch_timeout`/`batch_key` |
| `Broadway.Message` | Data + metadata + batcher/batch key + failed/acknowledgement state |
| `handle_failed/2` | Hook for messages that failed processing (dead-letter, logging) |
| `Broadway.Topology` | Runtime-defined pipelines, e.g. per-tenant batchers |
| Telemetry events | Throughput, latency, and failures per stage |

## Key concepts

- **Producer / processor / batcher** — the three-stage model; each layer scales independently via `concurrency`.
- **Back-pressure by demand** — GenStage demand means producers only fetch what downstream can process; no unbounded mailbox.
- **At-least-once delivery** — acknowledgements happen only after successful processing; redelivery on failure is expected, so handlers must be idempotent.
- **Stateless callbacks** — processor callbacks keep no state; all state lives in the message or external stores, which keeps restarts simple.
- **Batching is for I/O** — group DB inserts, S3 uploads, and API calls in `handle_batch/4`; keep `handle_message/3` fast and pure where possible.
- **Ordering is opt-in per key** — `put_batch_key` groups related messages in one batch; `partition_by` pins messages to a processor.
- **Rate limiting** — `rate_limiting: [allowed:, interval:]` throttles calls to fragile downstreams or third-party APIs.
- **Failure isolation** — producers are isolated and resubscribe on crash; processors/batchers restart and messages are redelivered.

## Typical stack and ecosystem

Elixir/OTP, Broadway 1.3+, a producer package (`broadway_sqs`, `broadway_rabbitmq`, `broadway_kafka`, `broadway_cloud_pub_sub`, community Redis producers), Ecto/Postgres (or S3, ClickHouse, etc.) for the sink, Oban for scheduled/individual jobs, Telemetry + LiveDashboard for pipeline metrics, ExUnit with `Broadway.DummyProducer` and `Broadway.test_messages/2`, and Jason/Protobuf for decoding. Production deployments run pipelines as children in the app supervision tree inside a `mix release`; multiple nodes can share a queue for horizontal scale.

## Deployment/runtime model

A Broadway pipeline is part of the application's OTP release and supervision tree — no separate service or scheduler. It starts when the app boots and runs as long-lived GenStage processes inside the BEAM node. Scaling means increasing `concurrency` per layer (bounded by cores for CPU work, by DB pool for writes) and running more nodes consuming the same queue; partition-aware sources like Kafka distribute partitions across producers/nodes. Failures restart locally; unacked messages return via the source's visibility timeout. Observability comes from Telemetry events, LiveDashboard, and producer metrics; there is no built-in persistence or scheduler, so Oban or the source's retry/dead-letter features complete the operational picture.

## How it compares to siblings

Broadway is the streaming/batch sibling of Oban: Oban runs individual jobs with scheduling, retries, and unique constraints on a database queue; Broadway pulls streams from message brokers and processes them with batching and back-pressure. Compared with raw GenStage or Flow, Broadway is a much smaller amount of code for the same topology and adds acknowledgements, batching, and producer integrations. It is built on the same BEAM runtime as Phoenix, Ecto, and Nerves, and typically uses Ecto for its sink and Telemetry for monitoring; it is not a web framework and has no HTTP or UI layer of its own.

## Dependencies and machine requirements

- **Runtime and toolchain:** Elixir 1.7+ per Broadway 1.3's mix.exs (in practice Elixir 1.14+ with a current OTP 25+ for modern producer packages), Mix, Hex, Git. Individual producer packages may impose higher Elixir/OTP floors.
- **Framework dependencies:** `broadway` pulls `gen_stage` (~> 1.0), `nimble_options`, and `telemetry`. A producer module is required at runtime: `broadway_sqs` (with an AWS client such as `ex_aws`), `broadway_rabbitmq` (`amqp_client`), `broadway_kafka` (`brod`), `broadway_cloud_pub_sub` (`goth`), a community Redis producer, or `Broadway.DummyProducer`/a custom GenStage producer. Ecto + `postgrex`/`ecto_sqlite3` are typical for the sink but optional.
- **External services:** a message broker or queue is required in production for real producers — RabbitMQ, Kafka, AWS SQS, Google Cloud Pub/Sub, or Redis Streams (pick one); none is needed for tests using `Broadway.DummyProducer`. A database is typical for batch writes. Oban (on the same Postgres database) covers scheduled or individual jobs if needed.
- **Native build prerequisites:** none beyond broker client libraries; most Kafka/AMQP clients are pure Erlang/Elixir. No Node.js or frontend toolchain.
- **Machine requirements (practical, workload-dependent):** a pipeline runs inside a BEAM node (~150–500 MB RSS at typical throughput); size `concurrency` to cores plus I/O wait and keep `batch_size` × message size bounded so memory stays predictable under back-pressure. An 8 GB / 4-core laptop is comfortable for development; production starts around 2 vCPU / 2 GB per node plus the broker (Kafka is the heavy one: several GB RAM/disk) and the database.
- **Operating system and architecture:** Elixir runs on macOS/Linux/Windows; production is a `mix release` in Linux containers (amd64/arm64) next to the broker. Only broker and database client ports need to be open; Erlang distribution ports (4369, 9100–9109) only when clustering nodes.

## Related notes

- `frameworks/elixir/broadway/syntax.md`
- `frameworks/elixir/broadway/strengths-and-weaknesses.md`
- `frameworks/elixir/ecto/purpose-and-work.md`
- `frameworks/elixir/phoenix/purpose-and-work.md`
- `languages/elixir/syntax.md`
- `languages/elixir/strengths-and-weaknesses.md`
