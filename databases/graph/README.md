# Graph Databases

Data is stored as **nodes (entities)** and **edges (relationships)**, with relationships as first-class citizens that carry their own properties and direction. Traversal (following edges) is the core operation rather than joins.

## Types of records

- **Node records** — entities with a label/type and key-value properties (a person, account, product, service, document).
- **Edge records** — typed, directed relationships with their own properties (since, weight, role, amount); stored explicitly and traversed directly.
- **RDF triples (RDF stores)** — subject–predicate–object statements, optionally grouped in named graphs (Neptune, for example).
- **Hot/warm role:** mostly **hot/warm operational relationship data** traversed in real time — fraud checks, recommendations, identity/access, network topology. Graph stores are also used for **historical lineage and knowledge graphs** (warm, occasionally colder) where the connections matter more than raw volume. Cold archival and bulk tabular analytics usually stay in a relational, document, or lakehouse store alongside the graph.

Detailed per-database notes live in `<db>.md` files listed in `databases.md`.

## Typical scenarios

- Social networks and friend-of-friend queries
- Fraud detection and financial crime rings
- Recommendation engines
- Knowledge graphs and master data
- Data lineage, identity/access graphs, network topology

## Strengths

- **Extremely fast relationship traversal** — query performance depends on the size of the connected subgraph, not the total dataset, for index-free adjacency engines.
- **Intuitive modeling** — real-world relationship networks map directly to nodes/edges without flattening into join tables.
- **First-class relationships** — edges can have properties (since, weight, role) and be traversed in both directions cheaply.
- **Expressive query languages** — Cypher, Gremlin, SPARQL (RDF stores), AQL make multi-hop patterns readable.

## Weaknesses

- **Not suitable for non-relational workloads** — large-scale aggregation, full scans, and bulk tabular analytics are not its strength.
- **Ecosystem relatively niche** — fewer tools, managed options, and practitioners than relational/document databases.
- **Scaling writes and huge graphs is hard** — sharding a graph while keeping traversals fast is a known hard problem; many engines scale vertically or via read replicas.
- **Modeling discipline needed** — supernodes (high-degree nodes) and deep traversals can blow up query times.

## Unique characteristics

**"Relationships are data."** In relational databases relationships are implicit foreign keys joined at query time; in graph databases relationships are explicit stored entities you can traverse directly. "Friends of friends" is a natural pointer chase rather than a multi-way join.

## When to use / avoid

- **Use** when the value is in the connections and multi-hop queries (recommendations, fraud, lineage, knowledge graphs).
- **Avoid** when the workload is mostly tabular aggregation, simple CRUD, or massive write throughput; pair a graph with a relational/document store rather than replacing it.

## Related

- `databases/graph/databases.md` — graph databases in active use.
- `databases/relational/README.md` — recursive CTEs and join-based alternatives.
