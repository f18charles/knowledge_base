# Graph Databases in Use

Stores where nodes and edges (or RDF triples) are the primary data model and traversal is the main operation. Multi-model systems are included when graph is a first-class API.

## Quick table

| Database | Model | Primary use | License / hosting | Status |
|---|---|---|---|---|
| Neo4j | Property graph (Cypher) | General-purpose graph, recommendations, fraud, knowledge graphs | GPLv3/AGPL + commercial + AuraDB | Market leader |
| Amazon Neptune | Property graph + RDF (Gremlin/openCypher/SPARQL) | AWS-managed graph workloads, identity graphs | Commercial (AWS) | Established on AWS |
| JanusGraph | Distributed property graph (TinkerPop/Gremlin) | Huge graphs on Cassandra/HBase/BerkeleyDB | Open source (Apache 2.0) | Niche, big-data |
| ArangoDB | Multi-model (graph + document + KV, AQL) | Apps needing graph traversal plus documents | Source-available/commercial + open core | Established |
| TigerGraph | Native distributed property graph (GSQL) | Deep-link analytics, fraud, supply chain at scale | Commercial + free tier | Niche/enterprise |
| Memgraph | In-memory property graph (Cypher-compatible) | Real-time graph analytics, streaming/cyber | Open source (BSL) + commercial | Growing |
| Dgraph | Distributed graph (GraphQL-like query) | High-throughput graph, knowledge graphs | Open source (Apache 2.0) | Niche |
| SurrealDB | Multi-model (document + graph + relational-ish) | Real-time apps, unified backend experiments | Open source (BSL) + commercial | Emerging |

## Profiles

**Neo4j** — the most widely used graph database. Native property-graph storage with index-free adjacency, the Cypher query language (and openCypher/GQL alignment), ACID transactions, clustering for reads, and a large ecosystem (APOC, Neo4j Bloom, Graph Data Science library). Managed via AuraDB. License differs by edition (GPLv3 Community, commercial Enterprise, AGPL for some drivers).

**Amazon Neptune** — AWS's managed graph database supporting both RDF (SPARQL) and property graphs (Gremlin, openCypher), with Neptune Analytics for graph analytics. Chosen when AWS-managed operations and integration matter.

**JanusGraph** — open-source distributed graph built on pluggable storage backends (Cassandra, HBase, BerkeleyDB) and Elasticsearch for indexes; uses TinkerPop/Gremlin. Suited to very large graphs where Neo4j's single-node/cluster model is insufficient, at the cost of operational complexity.

**ArangoDB** — multi-model database with documents, key-value, and graph traversals in one engine, queried with AQL. Useful when a product needs both document flexibility and relationship traversal.

**TigerGraph** — distributed native graph platform with GSQL for deep-link analytics and parallel traversal; used in fraud, supply chain, and customer 360 at large enterprises. Commercial.

**Memgraph** — in-memory, Cypher-compatible graph database optimized for real-time streaming graph analytics (Kafka/stream sources), technology used in cybersecurity and network analysis. Open-source (BSL) with commercial features.

**Dgraph** — horizontally distributed graph database with its own query language (DQL) and GraphQL support; designed for high write throughput. Smaller ecosystem.

**SurrealDB** — newer multi-model database combining document, graph, and relational features with a SQL-like query language and realtime subscriptions; interesting for unified app backends but young.

## How to choose (short)

- Default and most jobs/skills: **Neo4j**.
- Managed on AWS: **Neptune**.
- Document + graph in one: **ArangoDB**.
- Very large open-source graph on big-data storage: **JanusGraph**.
- Enterprise deep-link analytics: **TigerGraph**; real-time streaming graphs: **Memgraph**.
