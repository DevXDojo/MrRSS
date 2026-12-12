package routes

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestSwaggerPathsAreRegistered(t *testing.T) {
	data, err := os.ReadFile("../../docs/SERVER_MODE/swagger.json")
	if err != nil {
		t.Fatal(err)
	}
	var spec struct {
		BasePath string                     `json:"basePath"`
		Paths    map[string]json.RawMessage `json:"paths"`
	}
	if err := json.Unmarshal(data, &spec); err != nil {
		t.Fatal(err)
	}
	if spec.BasePath != "/api" || len(spec.Paths) == 0 {
		t.Fatalf("invalid Swagger base path %q or empty paths", spec.BasePath)
	}
	mux := http.NewServeMux()
	RegisterAPIRoutes(mux, nil)
	for path := range spec.Paths {
		url := spec.BasePath + strings.ReplaceAll(path, "{id}", "1")
		if _, pattern := mux.Handler(httptest.NewRequest(http.MethodGet, url, nil)); pattern == "" {
			t.Errorf("Swagger path %s has no registered route", url)
		}
	}
}
