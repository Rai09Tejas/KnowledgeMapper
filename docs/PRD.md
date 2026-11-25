# Knowledge Mapper — Product Requirements Document

## Overview

Knowledge Mapper is a lightweight API for capturing ideas, notes, people, projects, and resources as a connected graph. Consumers use GraphQL to create knowledge elements, connect them with meaningful relationships, and retrieve the local context around any element.

## Problem

Traditional note collections hide relationships between concepts. Users need a programmable way to store those relationships and ask questions such as “what is connected to this project?” or “which concepts mention GraphQL?”.

## MVP goals

- Store named knowledge elements with a type, description, and flexible metadata.
- Create directed, typed relationships between elements.
- Search elements by text and type.
- Retrieve an element’s immediate graph neighbourhood.
- Expose all capabilities through a documented GraphQL endpoint.
- Persist to Neo4j in production while allowing a no-dependency in-memory development mode.

## Users and core stories

- As a knowledge worker, I can add a concept so it is available for later linking.
- As a knowledge worker, I can connect a resource to a concept with a relationship such as `REFERENCES`.
- As an API client, I can search my graph and inspect an element’s connected context in one request.
- As an operator, I can run the service locally before provisioning Neo4j.

## Functional requirements

1. Elements have an ID, title, kind, optional description, JSON metadata, and timestamps.
2. Relationships have an ID, source, target, kind, optional description, and timestamps.
3. GraphQL supports `element`, `elements`, `searchElements`, `neighborhood`, `createElement`, and `createRelationship`.
4. Invalid or missing input returns a GraphQL error. Relationships cannot point to absent elements.
5. Neo4j connection details are read from environment variables; when no URI is configured, use in-memory storage.

## Non-functional requirements

- Go 1.22+ service with graceful shutdown and health endpoint.
- Parameterized Cypher only; no user input is interpolated into Cypher.
- API request logs must not include GraphQL variables or credentials.
- Unit tests cover graph behaviour and GraphQL operations.

## Out of scope for MVP

- Authentication, multi-tenancy, visualization UI, full-text indexes, and graph algorithms.

## Success criteria

- `go test ./...` passes.
- A user can start the API with no external services and issue the sample GraphQL mutation/query in the README.
- With `NEO4J_URI`, `NEO4J_USERNAME`, and `NEO4J_PASSWORD`, the same API persists graph data in Neo4j.
