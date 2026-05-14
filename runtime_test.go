package apidk

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestLoadOperations(t *testing.T) {
	specPath := writeSpec(t, `
openapi: 3.0.3
servers:
  - url: https://example.com
paths:
  /things/{id}:
    get:
      operationId: getThing
      summary: Get one thing.
  /search:
    get:
      operationId: searchThings
      summary: Search things.
`)

	runtime, err := Load(specPath)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	operations := runtime.Operations()
	if len(operations) != 2 {
		t.Fatalf("len(Operations()) = %d, want 2", len(operations))
	}
	if operations[0].OperationID != "searchThings" {
		t.Fatalf("operations[0].OperationID = %q, want searchThings", operations[0].OperationID)
	}
	if operations[1].Method != "GET" || operations[1].Path != "/things/{id}" {
		t.Fatalf("operations[1] = %#v, want GET /things/{id}", operations[1])
	}
}

func TestCallBuildsPathAndQuery(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Fatalf("method = %s, want GET", r.Method)
		}
		if r.URL.EscapedPath() != "/api/things/abc%2F123" {
			t.Fatalf("escaped path = %s, want /api/things/abc%%2F123", r.URL.EscapedPath())
		}
		if got := r.URL.Query().Get("verbose"); got != "true" {
			t.Fatalf("verbose query = %q, want true", got)
		}
		fmt.Fprint(w, `{"ok":true}`)
	}))
	defer server.Close()

	spec := []byte(`
openapi: 3.0.3
servers:
  - url: https://example.invalid
paths:
  /things/{id}:
    get:
      operationId: getThing
      summary: Get one thing.
`)

	runtime, err := Parse(spec, WithBaseURL(server.URL+"/api"))
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	res, err := runtime.Call(context.Background(), "getThing", map[string]string{
		"id":      "abc/123",
		"verbose": "true",
	})
	if err != nil {
		t.Fatalf("Call() error = %v", err)
	}
	if string(res.Body) != `{"ok":true}` {
		t.Fatalf("body = %s, want {\"ok\":true}", res.Body)
	}
}

func TestCallRequiresPathParam(t *testing.T) {
	runtime, err := Parse([]byte(`
openapi: 3.0.3
servers:
  - url: https://example.com
paths:
  /things/{id}:
    get:
      operationId: getThing
`))
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	_, err = runtime.Call(context.Background(), "getThing", nil)
	if err == nil {
		t.Fatal("Call() error = nil, want missing path parameter error")
	}
}

func writeSpec(t *testing.T, content string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "openapi.yaml")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write spec: %v", err)
	}
	return path
}
