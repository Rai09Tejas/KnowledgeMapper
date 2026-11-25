package graph

import "time"

type Element struct {
	ID          string            `json:"id"`
	Title       string            `json:"title"`
	Kind        string            `json:"kind"`
	Description string            `json:"description"`
	Metadata    map[string]string `json:"metadata"`
	CreatedAt   time.Time         `json:"createdAt"`
	UpdatedAt   time.Time         `json:"updatedAt"`
}

type Relationship struct {
	ID          string    `json:"id"`
	SourceID    string    `json:"sourceId"`
	TargetID    string    `json:"targetId"`
	Kind        string    `json:"kind"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"createdAt"`
}

type Neighborhood struct {
	Element       Element        `json:"element"`
	Nodes         []Element      `json:"nodes"`
	Relationships []Relationship `json:"relationships"`
}

type CreateElementInput struct {
	Title, Kind, Description string
	Metadata                 map[string]string
}
type CreateRelationshipInput struct{ SourceID, TargetID, Kind, Description string }
