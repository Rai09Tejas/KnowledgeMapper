<p align="center">
  <img src="https://raw.githubusercontent.com/Rai09Tejas/KnowledgeMapper/main/docs/architecture.svg" width="100%" alt="Knowledge Mapper architecture" />
</p>

# Knowledge Mapper

**A graph-backed API for capturing concepts, connecting them, and retrieving local context.**

[Source code](https://github.com/Rai09Tejas/KnowledgeMapper) · [Product brief](docs/PRD.md)

> **Project type:** working MVP / backend engineering sample  
> **Stack:** Go 1.22 · GraphQL · Neo4j · Docker Compose

## The problem

A flat collection of notes makes relationships between concepts difficult to query. Knowledge Mapper models the information as **elements** and **typed, directed relationships**, then exposes graph operations through one GraphQL endpoint.

The workflow: create an element, connect it to another element, search the graph, and inspect the neighbourhood around a selected node.

## What is implemented

- Create and retrieve knowledge elements with a title, kind, description and string metadata.
- Create directed relationships between existing elements.
- List and search elements by text and optional kind.
- Retrieve an element's immediate graph neighbourhood.
- Run against an in-memory store or Neo4j using the same API.
- Expose a health endpoint and shut down the HTTP server gracefully.

## Architecture and the main design decision

The GraphQL layer depends on a small storage interface, not directly on Neo4j.

- **Memory store:** selected when no Neo4j URI is configured. It keeps local development and unit tests independent of an external database.
- **Neo4j store:** selected through environment configuration when durable graph persistence is needed.
- **GraphQL layer:** resolves requests through the storage interface, so the API contract does not need to change when the storage mode changes.

The Neo4j implementation passes values as Cypher parameters rather than building query strings from user input. The HTTP server also uses request contexts and a bounded graceful-shutdown window.

## API surface

| Operation | Purpose |
|---|---|
| Query `element(id)` | Retrieve one element |
| Query `elements(kind, limit)` | List elements, optionally filtered by kind |
| Query `searchElements(query, kind, limit)` | Search titles and descriptions |
| Query `neighborhood(id)` | Return a node and its adjacent nodes/relationships |
| Mutation `createElement(...)` | Add an element |
| Mutation `createRelationship(...)` | Connect two existing elements |

Example mutation:

~~~~graphql
mutation CreateElement {
  createElement(
    title: "GraphQL"
    kind: "technology"
    description: "API query language"
  ) {
    id
    title
    kind
  }
}
~~~~

## Run it locally

Requirements: Go 1.22+.

### Run without a database

From the repository root:

~~~~sh
go test ./...
go run ./cmd/server
~~~~

Check the health endpoint with `curl http://localhost:8080/healthz`. The GraphQL endpoint is `http://localhost:8080/graphql`.

### Run with Neo4j

~~~~sh
docker compose up -d
export NEO4J_URI=neo4j://localhost:7687
export NEO4J_USERNAME=neo4j
export NEO4J_PASSWORD=knowledge-mapper-dev
go run ./cmd/server
~~~~

Neo4j Browser is available at `http://localhost:7474`. Stop the database with `docker compose down`.

The credentials in the Compose file are for local development only. Replace them before using any shared or deployed environment.

## Where to inspect the code

| Concern | File |
|---|---|
| GraphQL schema, HTTP handler and resolvers | [internal/api/graphql.go](internal/api/graphql.go) |
| Shared storage contract | [internal/graph/store.go](internal/graph/store.go) |
| In-memory graph implementation | [internal/graph/memory.go](internal/graph/memory.go) |
| Neo4j implementation | [internal/graph/neo4j.go](internal/graph/neo4j.go) |
| Process lifecycle and graceful shutdown | [cmd/server/main.go](cmd/server/main.go) |
| Product requirements and scope | [docs/PRD.md](docs/PRD.md) |

## Tests and current boundaries

The committed tests currently exercise in-memory neighbourhood retrieval, rejection of a relationship when its referenced elements do not exist, and a GraphQL handler path that creates an element using the in-memory store.

The repository does **not** currently demonstrate authentication, tenant isolation, a visual interface, Neo4j integration tests, or production-scale performance testing. Search is a case-insensitive substring match; it is not a relevance-ranked search engine.

## What I would improve next

1. Add Neo4j integration tests, ideally against an ephemeral database in CI.
2. Add pagination and explicit query limits to the public API contract.
3. Define stronger constraints for element and relationship types.
4. Add authentication and tenant-scoped access before exposing user data.
5. Add structured observability around query latency and persistence errors.

The goal is not to claim a production graph platform. It is to make the API/storage boundary, graph model and trade-offs small enough to inspect and discuss.
