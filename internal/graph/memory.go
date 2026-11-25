package graph

import (
	"context"
	"errors"
	"sort"
	"strings"
	"sync"
	"time"

	"crypto/rand"
	"encoding/hex"
)

var ErrNotFound = errors.New("graph item not found")

type MemoryStore struct {
	mu            sync.RWMutex
	elements      map[string]Element
	relationships map[string]Relationship
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{elements: map[string]Element{}, relationships: map[string]Relationship{}}
}
func (s *MemoryStore) CreateElement(_ context.Context, in CreateElementInput) (Element, error) {
	if strings.TrimSpace(in.Title) == "" || strings.TrimSpace(in.Kind) == "" {
		return Element{}, errors.New("title and kind are required")
	}
	now := time.Now().UTC()
	e := Element{ID: newID(), Title: in.Title, Kind: in.Kind, Description: in.Description, Metadata: in.Metadata, CreatedAt: now, UpdatedAt: now}
	if e.Metadata == nil {
		e.Metadata = map[string]string{}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.elements[e.ID] = e
	return e, nil
}
func (s *MemoryStore) Element(_ context.Context, id string) (Element, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	e, ok := s.elements[id]
	if !ok {
		return Element{}, ErrNotFound
	}
	return e, nil
}
func (s *MemoryStore) Elements(_ context.Context, kind string, limit int) ([]Element, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]Element, 0)
	for _, e := range s.elements {
		if kind == "" || e.Kind == kind {
			out = append(out, e)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.Before(out[j].CreatedAt) })
	return capResults(out, limit), nil
}
func (s *MemoryStore) Search(_ context.Context, query, kind string, limit int) ([]Element, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	q := strings.ToLower(query)
	out := make([]Element, 0)
	for _, e := range s.elements {
		if (kind == "" || e.Kind == kind) && (strings.Contains(strings.ToLower(e.Title), q) || strings.Contains(strings.ToLower(e.Description), q)) {
			out = append(out, e)
		}
	}
	return capResults(out, limit), nil
}
func (s *MemoryStore) CreateRelationship(_ context.Context, in CreateRelationshipInput) (Relationship, error) {
	if in.SourceID == "" || in.TargetID == "" || in.Kind == "" {
		return Relationship{}, errors.New("sourceId, targetId and kind are required")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.elements[in.SourceID]; !ok {
		return Relationship{}, ErrNotFound
	}
	if _, ok := s.elements[in.TargetID]; !ok {
		return Relationship{}, ErrNotFound
	}
	r := Relationship{ID: newID(), SourceID: in.SourceID, TargetID: in.TargetID, Kind: in.Kind, Description: in.Description, CreatedAt: time.Now().UTC()}
	s.relationships[r.ID] = r
	return r, nil
}
func (s *MemoryStore) Neighborhood(_ context.Context, id string) (Neighborhood, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	center, ok := s.elements[id]
	if !ok {
		return Neighborhood{}, ErrNotFound
	}
	n := Neighborhood{Element: center}
	seen := map[string]bool{id: true}
	for _, r := range s.relationships {
		if r.SourceID == id || r.TargetID == id {
			n.Relationships = append(n.Relationships, r)
			other := r.SourceID
			if other == id {
				other = r.TargetID
			}
			if !seen[other] {
				n.Nodes = append(n.Nodes, s.elements[other])
				seen[other] = true
			}
		}
	}
	return n, nil
}
func capResults(items []Element, limit int) []Element {
	if limit <= 0 {
		limit = 50
	}
	if limit < len(items) {
		return items[:limit]
	}
	return items
}
func newID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}
