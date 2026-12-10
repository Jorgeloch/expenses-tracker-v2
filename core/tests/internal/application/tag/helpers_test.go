package tag_test

import (
	"context"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/tag"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/tag/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

type fixture struct {
	repos  *ts.Repositories
	create tag.CreateTag
	list   tag.ListTags
	get    tag.GetTag
	update tag.UpdateTag
	delete tag.DeleteTag
}

func newFixture() fixture {
	r := ts.NewRepositories()
	return fixture{
		repos:  r,
		create: tag.CreateTag{Tags: r.Tags},
		list:   tag.ListTags{Tags: r.Tags},
		get:    tag.GetTag{Tags: r.Tags},
		update: tag.UpdateTag{Tags: r.Tags, Rules: r.TagRules, Assignments: r.TagAssignments, Tx: r.Tx},
		delete: tag.DeleteTag{Tags: r.Tags, Rules: r.TagRules, Assignments: r.TagAssignments, Tx: r.Tx},
	}
}

func (f fixture) mustCreate(t *testing.T, ctx context.Context, name string, person bool) dto.TagDTO {
	t.Helper()
	got, err := f.create.Execute(ctx, dto.CreateTagRequestDTO{Name: name, IsPerson: person})
	if err != nil {
		t.Fatalf("create tag %q: %v", name, err)
	}
	return got
}

// rule stores a rule giving the tag (with an optional share), for the user of ctx.
func (f fixture) rule(t *testing.T, ctx context.Context, user valueobject.ID, tagIDs []valueobject.ID, share *valueobject.Share) entity.TagRule {
	t.Helper()
	cond, _ := valueobject.NewDescriptionCondition("CONTAINS", "x")
	var actions []entity.RuleAction
	for i, id := range tagIDs {
		a := entity.RuleAction{TagID: id}
		if i == 0 {
			a.Share = share
		}
		actions = append(actions, a)
	}
	name := "rule"
	r, err := entity.NewTagRule(user, entity.TagRuleDetails{Name: &name, Conditions: &entity.RuleConditions{Description: &cond}, Actions: &actions})
	if err != nil {
		t.Fatal(err)
	}
	if err := f.repos.TagRules.Create(ctx, r); err != nil {
		t.Fatal(err)
	}
	return r
}
