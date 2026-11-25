package graph

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/neo4j/neo4j-go-driver/v5/neo4j"
)

type Config struct{ URI, Username, Password string }

func ConfigFromEnv() Config {
	return Config{URI: os.Getenv("NEO4J_URI"), Username: os.Getenv("NEO4J_USERNAME"), Password: os.Getenv("NEO4J_PASSWORD")}
}

// NewStore chooses an in-memory store when Neo4j is not configured, keeping local development friction-free.
func NewStore(ctx context.Context, c Config) (Store, func(), error) {
	if c.URI == "" {
		return NewMemoryStore(), func() {}, nil
	}
	d, err := neo4j.NewDriverWithContext(c.URI, neo4j.BasicAuth(c.Username, c.Password, ""))
	if err != nil {
		return nil, nil, fmt.Errorf("create Neo4j driver: %w", err)
	}
	if err = d.VerifyConnectivity(ctx); err != nil {
		d.Close(ctx)
		return nil, nil, fmt.Errorf("connect Neo4j: %w", err)
	}
	return NewNeo4jStore(d), func() { _ = d.Close(context.Background()) }, nil
}

type Neo4jStore struct{ driver neo4j.DriverWithContext }

func NewNeo4jStore(d neo4j.DriverWithContext) *Neo4jStore { return &Neo4jStore{driver: d} }
func (s *Neo4jStore) CreateElement(ctx context.Context, in CreateElementInput) (Element, error) {
	metadata, _ := json.Marshal(in.Metadata)
	r, err := s.execute(ctx, `CREATE (e:Element {id: randomUUID(), title: $title, kind: $kind, description: $description, metadata: $metadata, createdAt: datetime(), updatedAt: datetime()}) RETURN e`, map[string]any{"title": in.Title, "kind": in.Kind, "description": in.Description, "metadata": string(metadata)})
	if err != nil {
		return Element{}, err
	}
	return elementFromNode(r[0].Values[0].(neo4j.Node)), nil
}
func (s *Neo4jStore) Element(ctx context.Context, id string) (Element, error) {
	r, err := s.execute(ctx, `MATCH (e:Element {id: $id}) RETURN e`, map[string]any{"id": id})
	if err != nil {
		return Element{}, err
	}
	if len(r) == 0 {
		return Element{}, ErrNotFound
	}
	return elementFromNode(r[0].Values[0].(neo4j.Node)), nil
}
func (s *Neo4jStore) Elements(ctx context.Context, kind string, limit int) ([]Element, error) {
	return s.find(ctx, `MATCH (e:Element) WHERE $kind = '' OR e.kind = $kind RETURN e ORDER BY e.createdAt LIMIT $limit`, map[string]any{"kind": kind, "limit": normalizeLimit(limit)})
}
func (s *Neo4jStore) Search(ctx context.Context, q, kind string, limit int) ([]Element, error) {
	return s.find(ctx, `MATCH (e:Element) WHERE ($kind = '' OR e.kind = $kind) AND (toLower(e.title) CONTAINS toLower($query) OR toLower(e.description) CONTAINS toLower($query)) RETURN e ORDER BY e.createdAt LIMIT $limit`, map[string]any{"query": q, "kind": kind, "limit": normalizeLimit(limit)})
}
func (s *Neo4jStore) CreateRelationship(ctx context.Context, in CreateRelationshipInput) (Relationship, error) {
	r, err := s.execute(ctx, `MATCH (a:Element {id:$sourceId}), (b:Element {id:$targetId}) CREATE (a)-[r:CONNECTED {id: randomUUID(), kind:$kind, description:$description, createdAt:datetime()}]->(b) RETURN r`, map[string]any{"sourceId": in.SourceID, "targetId": in.TargetID, "kind": in.Kind, "description": in.Description})
	if err != nil {
		return Relationship{}, err
	}
	if len(r) == 0 {
		return Relationship{}, ErrNotFound
	}
	rel := r[0].Values[0].(neo4j.Relationship)
	return relationshipFromNeo(rel, in.SourceID, in.TargetID), nil
}
func (s *Neo4jStore) Neighborhood(ctx context.Context, id string) (Neighborhood, error) {
	center, err := s.Element(ctx, id)
	if err != nil {
		return Neighborhood{}, err
	}
	r, err := s.execute(ctx, `MATCH (e:Element {id:$id})-[r:CONNECTED]-(n:Element) RETURN n, r, startNode(r).id, endNode(r).id`, map[string]any{"id": id})
	if err != nil {
		return Neighborhood{}, err
	}
	out := Neighborhood{Element: center}
	for _, row := range r {
		out.Nodes = append(out.Nodes, elementFromNode(row.Values[0].(neo4j.Node)))
		out.Relationships = append(out.Relationships, relationshipFromNeo(row.Values[1].(neo4j.Relationship), row.Values[2].(string), row.Values[3].(string)))
	}
	return out, nil
}
func (s *Neo4jStore) find(ctx context.Context, q string, p map[string]any) ([]Element, error) {
	r, err := s.execute(ctx, q, p)
	if err != nil {
		return nil, err
	}
	out := make([]Element, 0, len(r))
	for _, row := range r {
		out = append(out, elementFromNode(row.Values[0].(neo4j.Node)))
	}
	return out, nil
}
func (s *Neo4jStore) execute(ctx context.Context, q string, p map[string]any) ([]*neo4j.Record, error) {
	session := s.driver.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeWrite})
	defer session.Close(ctx)
	result, err := session.Run(ctx, q, p)
	if err != nil {
		return nil, err
	}
	return result.Collect(ctx)
}
func normalizeLimit(n int) int {
	if n <= 0 {
		return 50
	}
	return n
}
func elementFromNode(n neo4j.Node) Element {
	p := n.Props
	return Element{ID: p["id"].(string), Title: p["title"].(string), Kind: p["kind"].(string), Description: p["description"].(string), Metadata: mapString(p["metadata"])}
}
func relationshipFromNeo(r neo4j.Relationship, s, t string) Relationship {
	return Relationship{ID: r.Props["id"].(string), SourceID: s, TargetID: t, Kind: r.Props["kind"].(string), Description: r.Props["description"].(string)}
}
func mapString(v any) map[string]string {
	if v == nil {
		return map[string]string{}
	}
	out := map[string]string{}
	switch raw := v.(type) {
	case string:
		_ = json.Unmarshal([]byte(raw), &out)
	case map[string]any:
		for k, v := range raw {
			out[k] = fmt.Sprint(v)
		}
	}
	return out
}
