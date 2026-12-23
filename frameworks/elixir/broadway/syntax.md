---
title: Broadway Syntax
type: framework
status: draft
confidence: medium
sources:
  - https://hexdocs.pm/broadway/Broadway.html
  - https://github.com/dashbitco/broadway
  - https://hexdocs.pm/broadway/
tags: [frameworks, elixir, broadway, syntax]
created: 2026-12-23
updated: 2026-12-23
---

# Broadway syntax

Broadway is Elixir's framework for concurrent, multi-stage data ingestion and processing pipelines. A Broadway pipeline is a supervised GenStage topology with three layers: **producers** that pull events from an external source (SQS, RabbitMQ, Kafka, Google Cloud Pub/Sub, Redis, or a custom module), **processors** that run `handle_message/3` per message to transform and route it, and optional **batchers** that group messages and run `handle_batch/4` for bulk work. Broadway handles demand, back-pressure, acknowledgements, retries on failures, and restarts, so the user code is mostly stateless callbacks. A pipeline is a module using `Broadway` and started in the OTP supervision tree; configuration is keyword lists for each layer plus optional rate limiting, partitioning, and dynamic topology.

## Brief history and versions

- **2019** — Dashbit (José Valim, Marlus Saraiva, Wojtek Mach) announces Broadway at ElixirConf; it packages GenStage topologies into a declarative pipeline API. First producers: SQS, RabbitMQ, Google Cloud Pub/Sub, custom.
- **2020–2021** — 0.6/0.7/0.8 mature batching, `handle_failed/2`, and `Broadway.Message` helpers; official producers expand (Kafka via `BroadwayKafka`, Redis, and others join the ecosystem).
- **2022** — Broadway 1.0 stabilizes the API: `handle_message/3`, `handle_batch/4`, `handle_failed/2`, `Broadway.Topology` for dynamic pipelines, `Broadway.DummyProducer` and `Broadway.test_messages/2` for testing.
- **2023–2025** — Broadway 1.1–1.3 refine telemetry, acknowledgers, dynamic topologies, and producer integrations; it remains the standard Elixir pipeline framework alongside Oban (which handles jobs rather than streams).

## Feature overview

**Pipeline definition**
- `use Broadway` + `start_link/1` calling `Broadway.start_link(__MODULE__, name:, producer:, processors:, batchers:)`
- Producers: `{BroadwaySQS.Producer, ...}`, `{BroadwayRabbitMQ.Producer, ...}`, `{BroadwayKafka.Producer, ...}`, `{BroadwayCloudPubSub.Producer, ...}`, `Broadway.DummyProducer`
- Processors: named groups with `concurrency:`, optional `partition_by`, `rate_limiting: [allowed:, interval:]`, `max_restarts:`
- Batchers: named groups with `batch_size:`, `batch_timeout:`, `concurrency:`

**Callbacks and messages**
- `handle_message(processor_name, %Broadway.Message{}, context)` — transform with `Message.update_data/2`, route with `Message.put_batcher/2`, group with `Message.put_batch_key/2`
- `handle_batch(batcher_name, messages, %Broadway.BatchInfo{}, context)` — bulk operations
- `handle_failed(messages, context)` — called for failed messages before acknowledgement
- `Broadway.Message.new/3`, `Message.put_data/2`, `Message.put_metadata/2`, `Message.failed/2`, `Message.put_acknowledger/2`
- `Broadway.Topology` for runtime-defined pipelines; `Broadway.topology/1` to inspect a running pipeline

**Operations and testing**
- Automatic acknowledgements after processors/batchers succeed; failed messages acknowledged after retries/`handle_failed`
- Telemetry events (`[:broadway, :processor, :message, :start|stop]`, `[:broadway, :batch_processor, :batch, :start|stop]`)
- `Broadway.DummyProducer` + `Broadway.test_messages/2` for tests; `Broadway.Message` ack tuples `{:ack, ref, successful, failed}`

## Outline

- Pipeline module and topology
- Processors and message handling
- Configuration, rate limiting, and partitioning
- Producers and the ingestion boundary
- Persistence and batch writes
- Error handling and failed messages
- Concurrency, back-pressure, and dynamic topology
- Testing
- Unique-syntax / API cheat sheet
- Deliberately missing
- Pitfalls worth internalizing

## Pipeline module and topology

```elixir
# lib/my_app/order_pipeline.ex — a Broadway module is an OTP child spec
defmodule MyApp.OrderPipeline do
  use Broadway
  alias Broadway.Message

  def start_link(_opts) do
    Broadway.start_link(__MODULE__,
      name: __MODULE__,
      producer: [
        module: {BroadwaySQS.Producer, queue_name: "orders"},
        concurrency: 2
      ],
      processors: [
        default: [concurrency: 10]
      ],
      batchers: [
        db: [batch_size: 100, batch_timeout: 5_000, concurrency: 5]
      ]
    )
  end

  @impl true
  def handle_message(_processor, %Message{data: raw} = message, _context) do
    message
    |> Message.update_data(&decode_order!/1)
    |> Message.put_batcher(:db)                  # send to the :db batcher
  end

  @impl true
  def handle_batch(:db, messages, _batch_info, _context) do
    messages
    |> Enum.map(& &1.data)
    |> MyApp.Sales.bulk_insert_orders()          # one DB round trip per batch
    messages                                       # return messages to acknowledge them
  end
end

# lib/my_app/application.ex — started under the supervision tree
children = [
  MyApp.Repo,
  MyApp.OrderPipeline
]
```

## Processors and message handling

```elixir
@impl true
def handle_message(:default, %Message{data: %{"type" => "refund"}} = message, _ctx) do
  message |> Message.put_batcher(:refunds)       # route by content
end

def handle_message(:default, %Message{} = message, _ctx) do
  message |> Message.update_data(&normalize/1) |> Message.put_batcher(:db)
end

# Metadata and batch keys control grouping and ordering
def handle_message(_processor, %Message{} = message, _ctx) do
  message
  |> Message.put_metadata(:received_at, DateTime.utc_now())
  |> Message.put_batch_key(message.data["account_id"])   # same key -> same batch
  |> Message.put_batcher(:db)
end

# Batch info exposes the batcher name and batch size
def handle_batch(:db, messages, %Broadway.BatchInfo{batcher: :db, size: size}, _ctx) do
  Logger.info("writing batch of #{size}")
  messages
end
```

## Configuration, rate limiting, and partitioning

```elixir
Broadway.start_link(__MODULE__,
  name: __MODULE__,
  producer: [
    module: {BroadwaySQS.Producer, queue_name: "orders", sqs: [wait_time_seconds: 20]},
    concurrency: 2,
    rate_limiting: [allowed: 100, interval: 1_000]   # 100 events/sec from producer
  ],
  processors: [
    default: [concurrency: 20, max_restarts: 3]
  ],
  batchers: [
    db: [batch_size: 500, batch_timeout: 2_000, concurrency: 4]
  ]
)

# Compile-time and runtime config live in config.exs / runtime.exs as usual
config :my_app, MyApp.OrderPipeline, queue_name: System.get_env("ORDERS_QUEUE", "orders")

# Partitioning pins messages by key to a processor group (ordering per partition)
processors: [
  by_account: [concurrency: 10, partition_by: & &1.metadata.account_id]
]
```

## Producers and the ingestion boundary

```elixir
# Producers pull from the source and emit %Broadway.Message{} structs.
# Official/integration producers:
#   BroadwaySQS.Producer, BroadwayRabbitMQ.Producer, BroadwayKafka.Producer,
#   BroadwayCloudPubSub.Producer, BroadwayRedis.Producer (community)
# They handle connection setup, receive/ack semantics, and reconnect logic.

# Custom producer: implement GenStage producer behaviour and emit Broadway messages
defmodule MyApp.CounterProducer do
  use GenStage
  alias Broadway.Message

  def init(_), do: {:producer, 0}

  def handle_demand(demand, counter) when demand > 0 do
    events = for n <- (counter + 1)..(counter + demand), do: Message.new(n)
    {:noreply, events, counter + demand}
  end
end

producer: [module: {MyApp.CounterProducer, []}, concurrency: 1], processors: [default: [concurrency: 4]]
```

## Persistence and batch writes

```elixir
# The batcher layer is where bulk DB writes make sense: insert_all, multi-row upserts, etc.
def handle_batch(:db, messages, _info, _ctx) do
  rows =
    Enum.map(messages, fn %Message{data: order} ->
      %{id: order["id"], total: order["total"], status: "pending", inserted_at: now()}
    end)

  MyApp.Repo.insert_all("orders", rows, on_conflict: :replace_all, conflict_target: :id)
  messages                                         # return all to acknowledge
rescue
  e ->
    # Failing the whole batch is usually preferable to partial writes;
    # mark messages failed so the producer can redeliver.
    Enum.map(messages, &Message.failed(&1, Exception.message(e)))
end

# For per-message persistence, do it in handle_message and return the message;
# acknowledgements happen only after the batcher (or processor, if no batcher) returns.
```

## Error handling and failed messages

```elixir
# Exceptions in callbacks are caught per message; failed messages can be retried
# by the producer (at-least-once delivery) or handled explicitly:
@impl true
def handle_failed(messages, _context) do
  Enum.each(messages, fn %Message{data: data, metadata: meta} ->
    MyApp.DeadLetter.record(data, meta)
  end)

  messages
end

# Mark a specific message failed without raising
def handle_message(_processor, %Message{data: data} = message, _ctx) do
  case validate(data) do
    :ok -> message
    {:error, reason} -> Message.failed(message, reason)
  end
end
```

## Concurrency, back-pressure, and dynamic topology

```elixir
# Broadway pulls only as many events as downstream demand allows — no flooding.
# Tune concurrency per layer; producers consume, processors work, batchers bulk-write.
# Ordering is not global: use partition_by or batch_key to keep related messages together.

# Dynamic pipelines: build topology at runtime (e.g. one batcher per tenant)
topology = %{
  producer: [module: {Broadway.DummyProducer, []}, concurrency: 1],
  processors: [default: [concurrency: 2]],
  batchers: [tenant_a: [batch_size: 10, batch_timeout: 1_000], tenant_b: [batch_size: 10]]
}

{:ok, _pid} = Broadway.start_link(MyApp.DynamicPipeline, name: MyApp.DynamicPipeline, topology: topology)
Broadway.topology(MyApp.DynamicPipeline)          # inspect running topology

# Telemetry: attach to [:broadway, :processor, :message, :stop] for throughput/latency
```

## Testing

```elixir
# Broadway.DummyProducer lets tests push messages without a real queue
defmodule MyApp.OrderPipelineTest do
  use ExUnit.Case, async: false
  alias MyApp.OrderPipeline

  setup do
    start_supervised!({OrderPipeline,
      name: :test_pipeline,
      producer: [module: {Broadway.DummyProducer, []}, concurrency: 1],
      processors: [default: [concurrency: 2]],
      batchers: [db: [batch_size: 2, batch_timeout: 100, concurrency: 1]]})
    :ok
  end

  test "decodes and stores orders" do
    ref = Broadway.test_messages(:test_pipeline, [~s({"id": 1, "total": 10}), ~s({"id": 2, "total": 20})])
    assert_receive {:ack, ^ref, successful, []} = _ack, 1_000
    assert length(successful) == 2
  end

  # Pure transforms are still unit-tested directly
  test "normalize/1 trims ids" do
    assert MyApp.OrderPipeline.normalize(%{"id" => " 1 "}) == %{"id" => "1"}
  end
end
```

## Unique-syntax / API cheat sheet

| Feature | Syntax | Note |
|---|---|---|
| Define pipeline | `use Broadway` + `start_link/1` | returns child spec for supervision tree |
| Start pipeline | `Broadway.start_link(__MODULE__, name:, producer:, processors:, batchers:)` | name is required for `test_messages` |
| Producer config | `module: {BroadwaySQS.Producer, queue_name: "orders"}` | `{module, opts}` tuple |
| Processors | `processors: [default: [concurrency: 10]]` | named groups; `handle_message/3` runs per message |
| Batchers | `batchers: [db: [batch_size: 100, batch_timeout: 5_000]]` | group messages into batches |
| Handle message | `def handle_message(_processor, %Message{}, _ctx)` | required callback |
| Handle batch | `def handle_batch(:db, messages, info, ctx)` | optional; return messages to ack |
| Handle failed | `def handle_failed(messages, ctx)` | inspect/log failed messages |
| Transform data | `Message.update_data(message, &decode/1)` | update `message.data` |
| Route to batcher | `Message.put_batcher(message, :db)` | matches a configured batcher name |
| Batch key | `Message.put_batch_key(message, key)` | messages with same key share a batch |
| Mark failed | `Message.failed(message, reason)` | skips acknowledgement success |
| Rate limit | `rate_limiting: [allowed: 100, interval: 1_000]` | per producer/processor group |
| Partitioning | `partition_by: & &1.metadata.account_id` | ordering per partition |
| Test messages | `Broadway.test_messages(name, [data])` | requires `Broadway.DummyProducer` |

## Deliberately missing

- No storage or business logic of its own — producers fetch, your callbacks transform/persist.
- No built-in scheduler/cron — Broadway is event-driven; Oban or a scheduler triggers periodic jobs.
- No exactly-once guarantee — delivery is at-least-once; callbacks and writes must be idempotent.
- No global ordering — ordering is per partition/batch key at best; concurrent processors reorder freely.
- No HTTP or UI — it is a data plane; Phoenix/LiveDashboard/Telemetry observe it.
- No built-in dead-letter queue — `handle_failed/2` is where you record or forward failed messages.
- No cross-pipeline coordination — pipelines are independent children; orchestrate via PubSub or shared stores.

## Pitfalls worth internalizing

- **At-least-once means idempotency** — a crash after a write but before acknowledgement replays the message; use upserts/idempotency keys.
- **Ack happens after the batch** — if you have batchers, returning from `handle_message` does not acknowledge; the batcher must return messages (or `Message.failed` for bad rows).
- **One bad message can fail a whole batch** — validate per message in `handle_message` (mark failed) so batch writes only see valid rows.
- **Swallowing exceptions breaks retries** — rescue inside callbacks only if you return `Message.failed/2`; otherwise let Broadway catch it and mark the message failed.
- **Global ordering is not guaranteed** — messages are processed concurrently; use `partition_by`/`put_batch_key` or downstream ordering by key.
- **Producer concurrency multiplies throughput and ordering risk** — one producer is often enough; producer groups reading the same queue can reorder events.
- **Don't do slow per-message I/O in `handle_message` if batching is the goal** — push bulk work to `handle_batch` (DB inserts, S3 uploads) and keep processors fast.
- **Pipeline failures are isolated** — Broadway restarts processors/batchers, but messages in flight are redelivered by the producer; verify your source's visibility timeout is long enough.
- **Telemetry is how you know it works** — attach to `[:broadway, :processor, :message, :stop]` and `[:broadway, :batch_processor, :batch, :stop]` for throughput, failures, and latency.
