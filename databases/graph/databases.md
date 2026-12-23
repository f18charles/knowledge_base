# Graph Databases in Use

Index of graph databases: stores where nodes and edges (or RDF triples) are the primary data model and traversal is the main operation. Multi-model systems are included when graph is a first-class API. Detailed notes for each database live in its own `<db>.md` file (linked below).

## Index

| Database | Model/type | Records stored | Main reason to choose it | License / hosting | Status |
|---|---|---|---|---|---|
| [Neo4j](./neo4j.md) | Native property graph (Cypher) | Labelled nodes, typed property edges, paths — hot/warm operational relationship data | Multi-hop traversal via index-free adjacency with the broadest Cypher tooling | Community GPLv3; Enterprise commercial; AuraDB managed | Market leader |
| [Amazon Neptune](./neptune.md) | Managed property graph + RDF (Gremlin, openCypher, SPARQL) | Vertices/edges or RDF triples — hot/warm AWS-hosted relationship data | Managed graph in AWS with both property-graph and RDF/SPARQL APIs | Commercial (AWS-managed only) | Established on AWS |
| [JanusGraph](./janusgraph.md) | Distributed property graph (Gremlin, TinkerPop) | Vertices/edges stored as adjacency in Cassandra/HBase/ScyllaDB — large warm/historical graphs | Horizontally scalable open-source graph on storage you already run | Apache 2.0; self-managed | Niche, big-data |
| [ArangoDB](./arangodb.md) | Multi-model document + graph + key-value (AQL) | JSON documents and `_from`/`_to` edge documents — hot/warm app data | Document flexibility and graph traversal in one engine/transaction | Source BUSL 1.1 (older Apache 2.0); Community binaries non-commercial (100 GiB); Enterprise commercial; Cloud | Established |
| [TigerGraph](./tigergraph.md) | Distributed native property graph (GSQL) | Schema-typed vertices/edges — warm analytical graph loaded from operational systems | Parallel deep-link analytics at enterprise scale | Commercial/proprietary; free Community Edition with limits; Cloud | Niche / enterprise |
| [Memgraph](./memgraph.md) | In-memory property graph (Cypher-compatible) | RAM-resident nodes/edges continuously updated from streams — hot operational graph | Real-time streaming graph analytics with Cypher/driver compatibility | Community BSL 1.1 (internal production use; Apache 2.0 in 2030); Enterprise commercial | Growing |
| [Dgraph](./dgraph.md) | Distributed sharded graph (DQL, GraphQL API) | UID nodes and RDF-style predicates/triples — hot/warm high-write graph | Horizontal write scale with distributed ACID transactions and GraphQL | Apache 2.0 since v25.0; self-managed | Niche |
| [SurrealDB](./surrealdb.md) | Multi-model document + graph + relational (SurrealQL) | Record-ID documents, `RELATE` edge records, geo/vector/time-series values — hot app data | Documents, graph, live queries, and row-level permissions in one engine | Core BSL 1.1 (converts to Apache 2.0); SDKs open source; Surreal Cloud managed | Emerging |

## How to choose (short)

- Default and most jobs/skills: **Neo4j**.
- Managed on AWS (and RDF/SPARQL needed): **Neptune**.
- Document + graph in one engine: **ArangoDB** (or **SurrealDB** for live apps, accepting younger maturity).
- Very large open-source graph on big-data storage: **JanusGraph**; high-write distributed graph: **Dgraph**.
- Enterprise deep-link analytics: **TigerGraph**; real-time streaming in-memory graph: **Memgraph**.
- In all cases, pair the graph with a relational/document system of record rather than replacing it.
