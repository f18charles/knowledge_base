---
title: TDengine Database
type: database
status: draft
confidence: medium
sources:
  - https://docs.taosdata.com/
  - https://github.com/taosdata/TDengine
  - https://docs.taosdata.com/reference/taos-sql/
tags: [databases, time-series, tdengine]
created: 2026-12-23
updated: 2026-12-23
---

# TDengine

A purpose-built time-series database for IoT and industrial telemetry from TAOS Data. Its distinguishing model is "one table per device" with supertables that group device tables and their tags, designed for very high ingest rates from many devices.

## Types of records it stores

- **Device telemetry rows** — timestamp plus one or more typed columns (numeric, boolean, string, timestamp, JSON, binary), stored in a per-device subtable.
- **Tags and supertables** — each subtable belongs to a supertable (STable); static device metadata (location, model, group) lives as tags on the supertable, while measurements stay in subtables.
- **Hot role** — recent data in the active time-range blocks served from local storage with in-memory caching; stream processing computes rolling results as data arrives.
- **Warm/cold role** — data is stored in time-ordered blocks with per-column compression and can be tiered: older partitions can be moved to object storage (S3, etc.) and retained or dropped under retention/TTL settings. Downsampling is typically done through stream processing or queries rather than incremental rollups.
- **Schemaless records** — schemaless ingestion maps incoming JSON/line-protocol fields into columns automatically.

## Main reason to choose it

High-ingest industrial/IoT telemetry with a device-centric data model: teams pick TDengine when they have huge numbers of devices and want per-device tables, supertable tags, and SQL-like queries without building that model on a generic TSDB.

## Use cases

- Industrial IoT and manufacturing sensor telemetry.
- Energy/utility metering and smart-grid monitoring.
- Connected vehicles and fleet telemetry.
- Building automation and HVAC monitoring.
- Device fleet management with per-device history and latest values.
- Real-time stream processing and event-driven rules on device data.
- Large-scale telemetry deployments, especially in China/APAC industrial markets.

## How it works

- **Storage engine** — time-series optimized, columnar blocks per time range; one table per device (subtable) and supertables for shared schema/tags; per-column compression; time partition retention and tiered storage.
- **Query language** — TDengine SQL (T-SQL-like: `SELECT`, `WHERE`, `GROUP BY`, `PARTITION BY`, `INTERVAL`, `FILL`, `SLIDING`, `STATE_WINDOW`, `SESSION_WINDOW`); REST API via taosAdapter; client connectors for many languages.
- **Ingestion** — native protocol, REST/taosAdapter, InfluxDB line protocol, OpenTSDB JSON, Prometheus remote write, MQTT, and schemaless endpoints.
- **Cluster architecture** — mnode (management), vnode (data/virtual nodes) grouped into vgroups; databases specify replication factor and vgroup count; data sharded across vgroups and replicated within each.
- **Streaming** — built-in stream processing (`CREATE STREAM`) and event-driven subscription/message queue features for real-time processing on ingest.
- **Consistency** — writes are committed on the leader vnode and replicated to replicas according to the database's replica setting; no multi-table ACID transactions.
- **Edition split** — open-source community edition (AGPL-3.0) includes core cluster/replication; Enterprise/Cloud (commercial) adds tiered storage, advanced HA/security, and managed service.

## Strengths

- Device-per-table + supertable tags model maps naturally to IoT fleets and keeps per-device queries cheap.
- Very high ingest throughput with per-column compression.
- SQL-like query language with time-series windowing and built-in stream processing.
- Ecosystem of connectors and industrial protocols; strong presence in energy/industrial projects.

## Weaknesses

- AGPL-3.0 license on the community edition is a concern for some commercial products.
- Smaller global ecosystem and community than Postgres/Prometheus; documentation and tooling are strongest around Chinese deployments.
- Not a general-purpose SQL database: limited joins, updates, and transactional semantics.
- Cluster operations and edition/feature boundaries (Enterprise vs OSS) add complexity.

## Key facts

| Attribute | Detail |
|---|---|
| License / hosting | AGPL-3.0 community edition; TDengine Enterprise and TDengine Cloud commercial |
| Query language / API | TDengine SQL; REST; native connectors; line protocol, OpenTSDB, Prometheus remote write, MQTT ingest |
| Consistency / transactions | Writes committed on the leader vnode and replicated per the database replica setting; no multi-table ACID transactions |
| Scaling model | Shared-nothing cluster: mnode/vnode/vgroup sharding + replication; tiered storage in Enterprise |
| Typical records | Per-device timestamped sensor/telemetry rows with static tags |
| Maturity | Mature in industrial/IoT niches; less common in general software stacks |

## When to choose it — and what to pair with it

- **Choose** when you have many IoT/industrial devices and want a device-centric schema with high ingest and SQL-like queries.
- **Choose** when built-in stream processing on telemetry is valuable.
- **Avoid** if AGPL licensing is incompatible with your product, or if you need general SQL/transactions and joins.
- **Avoid** for logs/events or relational business data.
- **Pair with** a relational database for device registry, customers, and billing; pair with Kafka/EMQX for buffering and device connectivity.
- **Pair with** Grafana for dashboards and alerting.

## Related notes

- [Time-Series Databases](README.md)
- [Time-Series index](databases.md)
- [InfluxDB](influxdb.md), [QuestDB](questdb.md)
- [Relational Databases](../relational/README.md) — metadata pairing
