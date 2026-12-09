package persistence_test

import (
	"sort"
	"sync"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/infrastructure/persistence"
	"gorm.io/gorm/schema"
)

// TestModelsMatchSchema fails when a GORM model and its migrated table drift apart: every
// model field must be a column, and every column must be a model field.
func TestModelsMatchSchema(t *testing.T) {
	db := openTestDB(t)
	var cache sync.Map

	for _, model := range persistence.Models() {
		s, err := schema.Parse(model, &cache, db.NamingStrategy)
		if err != nil {
			t.Fatalf("parse %T: %v", model, err)
		}
		cols, err := db.Migrator().ColumnTypes(model)
		if err != nil {
			t.Fatalf("columns of %s: %v", s.Table, err)
		}

		fromDB := map[string]bool{}
		for _, c := range cols {
			fromDB[c.Name()] = true
		}
		fromModel := map[string]bool{}
		for _, f := range s.Fields {
			if f.DBName != "" {
				fromModel[f.DBName] = true
			}
		}

		if missing := missingKeys(fromModel, fromDB); len(missing) > 0 {
			t.Errorf("%s: model fields without a column: %v", s.Table, missing)
		}
		if missing := missingKeys(fromDB, fromModel); len(missing) > 0 {
			t.Errorf("%s: columns without a model field: %v", s.Table, missing)
		}
	}
}

// missingKeys returns the keys of a that aren't in b, sorted.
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
