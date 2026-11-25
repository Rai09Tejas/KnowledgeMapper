# Knowledge Mapper

A Go GraphQL API for a connected knowledge graph. Neo4j stores elements and typed relationships; the API exposes them at a separate GraphQL endpoint.

## Local setup — Neo4j plus API

### 1. Requirements

- Docker Desktop must be running.
- Go 1.22 or later must be installed.

### 2. Start Neo4j

From the project root, run:

```sh
docker compose up -d
docker compose ps
```

The `neo4j` service should show `Up`. Its first launch downloads the database image, which can take a few minutes. If it does not start, inspect the logs with `docker compose logs neo4j`.

Neo4j's own browser is available at http://localhost:7474. Sign in with `neo4j` and `knowledge-mapper-dev`. This is **not** the application API.

### 3. Start Knowledge Mapper

Open a second terminal in the project root and run:

```sh
NEO4J_URI=neo4j://localhost:7687 \
NEO4J_USERNAME=neo4j \
NEO4J_PASSWORD=knowledge-mapper-dev \
go run ./cmd/server
```

Keep this terminal running. The application API is now at http://localhost:8080/graphql. Check it with:

```sh
curl http://localhost:8080/healthz
```

It must return `ok` before sending GraphQL requests.

### 4. Create an element

Run this in a third terminal. It uses GraphQL variables, avoiding fragile quote escaping:

```sh
curl -X POST http://localhost:8080/graphql \
  -H 'content-type: application/json' \
  -d '{"query":"mutation CreateElement($title: String!, $kind: String!) { createElement(title: $title, kind: $kind) { id title kind } }","variables":{"title":"GraphQL","kind":"technology"}}'
```

Copy the returned `id`. Create a second element with the same command, changing the title and kind.

### 5. Connect two elements

Replace `SOURCE_ID` and `TARGET_ID` with the two IDs returned above:

```sh
curl -X POST http://localhost:8080/graphql \
  -H 'content-type: application/json' \
  -d '{"query":"mutation CreateRelationship($source: ID!, $target: ID!) { createRelationship(sourceId: $source, targetId: $target, kind: \"REFERENCES\") { id kind sourceId targetId } }","variables":{"source":"SOURCE_ID","target":"TARGET_ID"}}'
```

### 6. Inspect an element's graph

Replace `ELEMENT_ID` with one of the IDs:

```sh
curl -X POST http://localhost:8080/graphql \
  -H 'content-type: application/json' \
  -d '{"query":"query Neighborhood($id: ID!) { neighborhood(id: $id) { element { id title kind } nodes { id title kind } relationships { kind sourceId targetId } } }","variables":{"id":"ELEMENT_ID"}}'
```

## Important ports

| Address | Purpose |
| --- | --- |
| http://localhost:7474 | Neo4j Browser UI — use this to inspect the database. |
| `neo4j://localhost:7687` | Neo4j Bolt connection used by the Go server. |
| http://localhost:8080/graphql | Knowledge Mapper GraphQL API — send mutations and queries here. |

## Running without Neo4j

For a temporary in-memory graph, omit the three `NEO4J_*` variables and run `go run ./cmd/server`. Data is lost when the process stops.

To stop the local database, run `docker compose down`. Add `-v` only if you deliberately want to delete all Neo4j data.

See [the PRD](docs/PRD.md) for MVP scope and decisions.
