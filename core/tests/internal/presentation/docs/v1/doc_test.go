package v1_test

import (
	"encoding/json"
	"regexp"
	"sort"
	"strings"
	"testing"

	apiv1 "github.com/jorgeloch/expreses_tracker/core/internal/presentation/api/v1"
	"github.com/jorgeloch/expreses_tracker/core/internal/presentation/docs/v1/swagger"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

// ginParam matches Gin path parameters (":id") so they can be compared with OpenAPI ("{id}").
var ginParam = regexp.MustCompile(`:(\w+)`)

// TestOpenAPIMatchesRoutes fails when the v1 contract (docs/v1) and the routes mounted by
// api/v1 drift apart: every v1 route must be documented, and every documented operation
// must exist. After changing a contract, run `go generate ./internal/presentation/docs/...`.
func TestOpenAPIMatchesRoutes(t *testing.T) {
	var spec struct {
		BasePath string                                `json:"basePath"`
		Paths    map[string]map[string]json.RawMessage `json:"paths"`
	}
	if err := json.Unmarshal([]byte(swagger.SwaggerInfov1.ReadDoc()), &spec); err != nil {
		t.Fatalf("invalid generated doc: %v", err)
	}
	if spec.BasePath != apiv1.BasePath {
		t.Fatalf("doc basePath %q, routes mounted at %q", spec.BasePath, apiv1.BasePath)
	}

	documented := map[string]bool{}
	for path, ops := range spec.Paths {
		for method := range ops {
			documented[strings.ToUpper(method)+" "+spec.BasePath+path] = true
		}
	}
	routed := map[string]bool{}
	for _, r := range ts.NewServer(t, ts.ServerOptions{}).Routes() {
		if strings.HasPrefix(r.Path, apiv1.BasePath+"/") {
			routed[r.Method+" "+ginParam.ReplaceAllString(r.Path, "{$1}")] = true
		}
	}

	for _, missing := range missingKeys(routed, documented) {
		t.Errorf("route not documented: %s (annotate its interface in docs/v1 and run go generate)", missing)
	}
	for _, stale := range missingKeys(documented, routed) {
		t.Errorf("documented operation has no route: %s", stale)
	}
}

func missingKeys(a, b map[string]bool) []string {
	var out []string
	for k := range a {
		if !b[k] {
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return out
}
