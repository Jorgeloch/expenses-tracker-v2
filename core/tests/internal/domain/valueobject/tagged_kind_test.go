package valueobject_test

import (
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
)

func TestTaggedKindIsExpense(t *testing.T) {
	if !valueobject.TaggedExpense.IsExpense() || !valueobject.TaggedRecurringExpense.IsExpense() || valueobject.TaggedIncome.IsExpense() {
		t.Error("only expenses and recurring expenses are expense kinds")
	}
}

func TestParseRuleTarget(t *testing.T) {
	checkParse(t, valueobject.ParseRuleTarget,
		[]string{"EXPENSE", "RECURRING_EXPENSE", "INCOME", "ANY"}, "expense", "OTHER")
	if got, err := valueobject.ParseRuleTarget(""); err != nil || got != valueobject.RuleOnAny {
		t.Errorf(`ParseRuleTarget("") = %q, %v; want ANY`, got, err)
	}
}

func TestRuleTargetIncludes(t *testing.T) {
	kinds := []valueobject.TaggedKind{valueobject.TaggedExpense, valueobject.TaggedIncome, valueobject.TaggedRecurringExpense}
	targets := map[valueobject.RuleTarget]valueobject.TaggedKind{
		valueobject.RuleOnExpense:          valueobject.TaggedExpense,
		valueobject.RuleOnIncome:           valueobject.TaggedIncome,
		valueobject.RuleOnRecurringExpense: valueobject.TaggedRecurringExpense,
	}
	for _, k := range kinds {
		if !valueobject.RuleOnAny.Includes(k) {
			t.Errorf("ANY should include %s", k)
		}
		for target, only := range targets {
			if got := target.Includes(k); got != (k == only) {
				t.Errorf("%s.Includes(%s) = %v", target, k, got)
			}
		}
	}
}

func TestParseTagMatch(t *testing.T) {
	checkParse(t, valueobject.ParseTagMatch, []string{"any", "all"}, "ANY", "none")
	if got, err := valueobject.ParseTagMatch(""); err != nil || got != valueobject.MatchAnyTag {
		t.Errorf(`ParseTagMatch("") = %q, %v; want any`, got, err)
	}
}
