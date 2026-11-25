package api

import (
	"bytes"
	"github.com/tejasrai/knowledge-mapper/internal/graph"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGraphQLCreatesAndQueriesElement(t *testing.T) {
	h := NewHandler(graph.NewMemoryStore())
	body := `{"query":"mutation { createElement(title: \"Neo4j\", kind: \"database\") { id title kind } }"}`
	r := httptest.NewRequest(http.MethodPost, "/graphql", bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusOK || strings.Contains(w.Body.String(), `"errors"`) || !strings.Contains(w.Body.String(), `"Neo4j"`) {
		t.Fatalf("unexpected response: %d %s", w.Code, w.Body.String())
	}
}
