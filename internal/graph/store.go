package graph

import "context"

type Store interface {
	CreateElement(context.Context, CreateElementInput) (Element, error)
	Element(context.Context, string) (Element, error)
	Elements(context.Context, string, int) ([]Element, error)
	Search(context.Context, string, string, int) ([]Element, error)
	CreateRelationship(context.Context, CreateRelationshipInput) (Relationship, error)
	Neighborhood(context.Context, string) (Neighborhood, error)
}
