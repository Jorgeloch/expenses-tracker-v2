package v1_test

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/presentation/docs/v1/swagger"
)

// authSpec is the part of the generated doc the session contract (ADR 0031, 0034) is checked on.
type authSpec struct {
	Paths map[string]map[string]struct {
		Responses map[string]json.RawMessage `json:"responses"`
	} `json:"paths"`
	Definitions map[string]struct {
		Required   []string                   `json:"required"`
		Properties map[string]json.RawMessage `json:"properties"`
	} `json:"definitions"`
}

func loadAuthSpec(t *testing.T) authSpec {
	t.Helper()
	var spec authSpec
	if err := json.Unmarshal([]byte(swagger.SwaggerInfov1.ReadDoc()), &spec); err != nil {
		t.Fatal(err)
	}
	return spec
}

func TestAuthContractDocumentsSessionRoutes(t *testing.T) {
	spec := loadAuthSpec(t)
	tests := []struct {
		path      string
		status    []string
		forbidden []string
	}{
		{"/auth/register", []string{"201", "400", "409", "413", "415", "422", "429"}, nil},
		{"/auth/login", []string{"200", "400", "401", "413", "415", "429"}, nil},
		{"/auth/refresh", []string{"200", "400", "401", "413", "415", "429"}, nil},
		{"/auth/logout", []string{"204", "400", "413", "415"}, []string{"429"}},
	}
	for _, tt := range tests {
		op, ok := spec.Paths[tt.path]["post"]
		if !ok {
			t.Errorf("POST %s is not documented", tt.path)
			continue
		}
		for _, status := range tt.status {
			if _, ok := op.Responses[status]; !ok {
				t.Errorf("POST %s doesn't document %s", tt.path, status)
			}
		}
		for _, status := range tt.forbidden {
			if _, ok := op.Responses[status]; ok {
				t.Errorf("POST %s documents %s but isn't limited", tt.path, status)
			}
		}
	}
}

func TestAuthContractSchemas(t *testing.T) {
	spec := loadAuthSpec(t)
	tests := map[string][]string{
		"LoginResponse":    {"token", "expiresAt", "refreshToken", "refreshExpiresAt", "user"},
		"RegisterResponse": {"token", "expiresAt", "refreshToken", "refreshExpiresAt", "user"},
		"RefreshResponse":  {"token", "expiresAt", "refreshToken", "refreshExpiresAt"},
		"RefreshRequest":   {"refreshToken"},
		"LogoutRequest":    {"refreshToken"},
	}
	for name, fields := range tests {
		def, ok := spec.Definitions[name]
		if !ok {
			t.Errorf("schema %s is missing", name)
			continue
		}
		for _, f := range fields {
			if _, ok := def.Properties[f]; !ok {
				t.Errorf("%s has no property %q", name, f)
			}
		}
	}
	for _, name := range []string{"RefreshRequest", "LogoutRequest"} {
		if !slices.Contains(spec.Definitions[name].Required, "refreshToken") {
			t.Errorf("%s.refreshToken must be required", name)
		}
	}
}

func TestAuthContractBodyRoutesDocument413And415(t *testing.T) {
	spec := loadAuthSpec(t)
	// Every JSON-body operation documents the body limits (S2, S3).
	for path, ops := range spec.Paths {
		for method, op := range ops {
			if method == "get" || method == "delete" {
				continue
			}
			if _, has400 := op.Responses["400"]; !has400 {
				continue // no body to decode (e.g. stop, upload documents its own errors)
			}
			for _, status := range []string{"413", "415"} {
				if _, ok := op.Responses[status]; !ok {
					t.Errorf("%s %s doesn't document %s", method, path, status)
				}
			}
		}
	}
}
