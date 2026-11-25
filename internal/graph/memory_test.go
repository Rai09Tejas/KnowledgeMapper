package graph

import (
	"context"
	"testing"
)

func TestMemoryStoreNeighborhood(t *testing.T) {
	s := NewMemoryStore()
	ctx := context.Background()
	a, err := s.CreateElement(ctx, CreateElementInput{Title: "GraphQL", Kind: "technology"})
	if err != nil {
		t.Fatal(err)
	}
	b, err := s.CreateElement(ctx, CreateElementInput{Title: "API Design", Kind: "note"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.CreateRelationship(ctx, CreateRelationshipInput{SourceID: b.ID, TargetID: a.ID, Kind: "REFERENCES"}); err != nil {
		t.Fatal(err)
	}
	n, err := s.Neighborhood(ctx, a.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(n.Nodes) != 1 || n.Nodes[0].ID != b.ID || len(n.Relationships) != 1 {
		t.Fatalf("unexpected neighborhood: %#v", n)
	}
}
func TestMemoryStoreRejectsDanglingRelationship(t *testing.T) {
	_, err := NewMemoryStore().CreateRelationship(context.Background(), CreateRelationshipInput{SourceID: "missing", TargetID: "missing", Kind: "LINKS"})
	if err == nil {
		t.Fatal("expected error")
	}
}
