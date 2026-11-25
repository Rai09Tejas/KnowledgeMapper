package api

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/graphql-go/graphql"
	"github.com/tejasrai/knowledge-mapper/internal/graph"
)

func NewHandler(store graph.Store) http.Handler {
	schema, err := newSchema(store)
	if err != nil {
		panic(err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok\n"))
	})
	mux.HandleFunc("/graphql", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "use POST", http.StatusMethodNotAllowed)
			return
		}
		var request struct {
			Query         string         `json:"query"`
			Variables     map[string]any `json:"variables"`
			OperationName string         `json:"operationName"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			http.Error(w, "invalid JSON request", http.StatusBadRequest)
			return
		}
		result := graphql.Do(graphql.Params{Context: r.Context(), Schema: schema, RequestString: request.Query, VariableValues: request.Variables, OperationName: request.OperationName})
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(result)
	})
	return mux
}

func newSchema(store graph.Store) (graphql.Schema, error) {
	elementType := graphql.NewObject(graphql.ObjectConfig{Name: "Element", Fields: graphql.Fields{
		"id": &graphql.Field{Type: graphql.NewNonNull(graphql.ID)}, "title": &graphql.Field{Type: graphql.NewNonNull(graphql.String)}, "kind": &graphql.Field{Type: graphql.NewNonNull(graphql.String)}, "description": &graphql.Field{Type: graphql.String}, "metadata": &graphql.Field{Type: graphql.String, Resolve: func(p graphql.ResolveParams) (any, error) { return metadataJSON(p.Source), nil }},
	}})
	relationshipType := graphql.NewObject(graphql.ObjectConfig{Name: "Relationship", Fields: graphql.Fields{
		"id": &graphql.Field{Type: graphql.NewNonNull(graphql.ID)}, "sourceId": &graphql.Field{Type: graphql.NewNonNull(graphql.ID)}, "targetId": &graphql.Field{Type: graphql.NewNonNull(graphql.ID)}, "kind": &graphql.Field{Type: graphql.NewNonNull(graphql.String)}, "description": &graphql.Field{Type: graphql.String},
	}})
	neighborhoodType := graphql.NewObject(graphql.ObjectConfig{Name: "Neighborhood", Fields: graphql.Fields{"element": &graphql.Field{Type: graphql.NewNonNull(elementType)}, "nodes": &graphql.Field{Type: graphql.NewNonNull(graphql.NewList(graphql.NewNonNull(elementType)))}, "relationships": &graphql.Field{Type: graphql.NewNonNull(graphql.NewList(graphql.NewNonNull(relationshipType)))}}})
	query := graphql.NewObject(graphql.ObjectConfig{Name: "Query", Fields: graphql.Fields{
		"element": &graphql.Field{Type: elementType, Args: graphql.FieldConfigArgument{"id": &graphql.ArgumentConfig{Type: graphql.NewNonNull(graphql.ID)}}, Resolve: func(p graphql.ResolveParams) (any, error) { return store.Element(p.Context, p.Args["id"].(string)) }},
		"elements": &graphql.Field{Type: graphql.NewNonNull(graphql.NewList(graphql.NewNonNull(elementType))), Args: listArgs(), Resolve: func(p graphql.ResolveParams) (any, error) {
			return store.Elements(p.Context, stringArg(p, "kind"), intArg(p, "limit"))
		}},
		"searchElements": &graphql.Field{Type: graphql.NewNonNull(graphql.NewList(graphql.NewNonNull(elementType))), Args: graphql.FieldConfigArgument{"query": &graphql.ArgumentConfig{Type: graphql.NewNonNull(graphql.String)}, "kind": &graphql.ArgumentConfig{Type: graphql.String}, "limit": &graphql.ArgumentConfig{Type: graphql.Int}}, Resolve: func(p graphql.ResolveParams) (any, error) {
			return store.Search(p.Context, p.Args["query"].(string), stringArg(p, "kind"), intArg(p, "limit"))
		}},
		"neighborhood": &graphql.Field{Type: neighborhoodType, Args: graphql.FieldConfigArgument{"id": &graphql.ArgumentConfig{Type: graphql.NewNonNull(graphql.ID)}}, Resolve: func(p graphql.ResolveParams) (any, error) {
			return store.Neighborhood(p.Context, p.Args["id"].(string))
		}},
	}})
	mutation := graphql.NewObject(graphql.ObjectConfig{Name: "Mutation", Fields: graphql.Fields{
		"createElement": &graphql.Field{Type: graphql.NewNonNull(elementType), Args: graphql.FieldConfigArgument{"title": &graphql.ArgumentConfig{Type: graphql.NewNonNull(graphql.String)}, "kind": &graphql.ArgumentConfig{Type: graphql.NewNonNull(graphql.String)}, "description": &graphql.ArgumentConfig{Type: graphql.String}, "metadata": &graphql.ArgumentConfig{Type: graphql.String}}, Resolve: func(p graphql.ResolveParams) (any, error) {
			m, err := decodeMetadata(stringArg(p, "metadata"))
			if err != nil {
				return nil, err
			}
			return store.CreateElement(p.Context, graph.CreateElementInput{Title: p.Args["title"].(string), Kind: p.Args["kind"].(string), Description: stringArg(p, "description"), Metadata: m})
		}},
		"createRelationship": &graphql.Field{Type: graphql.NewNonNull(relationshipType), Args: graphql.FieldConfigArgument{"sourceId": &graphql.ArgumentConfig{Type: graphql.NewNonNull(graphql.ID)}, "targetId": &graphql.ArgumentConfig{Type: graphql.NewNonNull(graphql.ID)}, "kind": &graphql.ArgumentConfig{Type: graphql.NewNonNull(graphql.String)}, "description": &graphql.ArgumentConfig{Type: graphql.String}}, Resolve: func(p graphql.ResolveParams) (any, error) {
			return store.CreateRelationship(p.Context, graph.CreateRelationshipInput{SourceID: p.Args["sourceId"].(string), TargetID: p.Args["targetId"].(string), Kind: p.Args["kind"].(string), Description: stringArg(p, "description")})
		}},
	}})
	return graphql.NewSchema(graphql.SchemaConfig{Query: query, Mutation: mutation})
}
func listArgs() graphql.FieldConfigArgument {
	return graphql.FieldConfigArgument{"kind": &graphql.ArgumentConfig{Type: graphql.String}, "limit": &graphql.ArgumentConfig{Type: graphql.Int}}
}
func stringArg(p graphql.ResolveParams, key string) string {
	if v, ok := p.Args[key].(string); ok {
		return v
	}
	return ""
}
func intArg(p graphql.ResolveParams, key string) int {
	if v, ok := p.Args[key].(int); ok {
		return v
	}
	return 0
}
func decodeMetadata(raw string) (map[string]string, error) {
	if raw == "" {
		return map[string]string{}, nil
	}
	var m map[string]string
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		return nil, errors.New("metadata must be a JSON object with string values")
	}
	return m, nil
}
func metadataJSON(source any) string {
	e, ok := source.(graph.Element)
	if !ok {
		return "{}"
	}
	b, _ := json.Marshal(e.Metadata)
	return string(b)
}
