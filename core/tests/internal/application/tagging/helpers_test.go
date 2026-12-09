package tagging_test

import (
	"context"
	"errors"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/tagging"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

type fixture struct {
	t      *testing.T
	ctx    context.Context
	user   valueobject.ID
	repos  *ts.Repositories
	tagger tagging.Tagger
}

func newFixture(t *testing.T) fixture {
	ctx, user := ts.UserContext(t)
	r := ts.NewRepositories()
	return fixture{t: t, ctx: ctx, user: user, repos: r, tagger: ts.NewTagger(r)}
}

func (f fixture) tag(name string, person bool) entity.Tag {
	f.t.Helper()
	tag, err := entity.NewTag(f.user, name, "", person)
	if err != nil {
		f.t.Fatal(err)
	}
	if err := f.repos.Tags.Create(f.ctx, tag); err != nil {
		f.t.Fatal(err)
	}
	return tag
}

// rule stores a rule matching descriptions that contain text.
func (f fixture) rule(text string, priority int, actions ...entity.RuleAction) entity.TagRule {
	f.t.Helper()
	cond, err := valueobject.NewDescriptionCondition("CONTAINS", text)
	if err != nil {
		f.t.Fatal(err)
	}
	name := "rule " + text
	r, err := entity.NewTagRule(f.user, entity.TagRuleDetails{
		Name: &name, Priority: &priority, Conditions: &entity.RuleConditions{Description: &cond}, Actions: &actions,
	})
	if err != nil {
		f.t.Fatal(err)
	}
	if err := f.repos.TagRules.Create(f.ctx, r); err != nil {
		f.t.Fatal(err)
	}
	return r
}

func (f fixture) expense(description string, cents int64) tagging.Item {
	id, _ := valueobject.GenerateID()
	return tagging.Item{
		ID: id, Amount: valueobject.NewMoney(cents),
		Subject: entity.RuleSubject{Kind: valueobject.TaggedExpense, Description: description},
	}
}

func (f fixture) income(description string) tagging.Item {
	id, _ := valueobject.GenerateID()
	return tagging.Item{
		ID: id, Amount: valueobject.NewMoney(1000),
		Subject: entity.RuleSubject{Kind: valueobject.TaggedIncome, Description: description},
	}
}

func (f fixture) tagsOf(item tagging.Item) []dto.ItemTagDTO {
	f.t.Helper()
	got, err := f.tagger.LoadOne(f.ctx, f.user, item.Kind(), item.ID)
	if err != nil {
		f.t.Fatal(err)
	}
	return got
}

func ref(tag entity.Tag, share *dto.ShareDTO) dto.TagRefDTO {
	return dto.TagRefDTO{TagID: tag.ID.String(), Share: share}
}

func percent(p string) *dto.ShareDTO { return &dto.ShareDTO{Percent: &p} }

func amount(a string) *dto.ShareDTO { return &dto.ShareDTO{Amount: &a} }

func action(tag entity.Tag, share *valueobject.Share) entity.RuleAction {
	return entity.RuleAction{TagID: tag.ID, Share: share}
}

func pct(t *testing.T, bps int) *valueobject.Share {
	t.Helper()
	s, err := valueobject.PercentShare(bps)
	if err != nil {
		t.Fatal(err)
	}
	return &s
}

func isValidation(err error) bool { return errors.Is(err, domainerr.ErrValidation) }

func names(tags []dto.ItemTagDTO) []string {
	out := []string{}
	for _, tg := range tags {
		out = append(out, tg.Name)
	}
	return out
}
