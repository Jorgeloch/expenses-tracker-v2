package valueobject

import "github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"

// TaggedKind is the kind of item a tag is on. Expenses are tagged one by one; incomes and
// recurring expenses are tagged per series, so a split keeps the tags.
type TaggedKind string

const (
	TaggedExpense          TaggedKind = "EXPENSE"
	TaggedIncome           TaggedKind = "INCOME"
	TaggedRecurringExpense TaggedKind = "RECURRING_EXPENSE"
)

// IsExpense says whether the kind is money going out, the only kind a person share can
// be on.
func (k TaggedKind) IsExpense() bool { return k == TaggedExpense || k == TaggedRecurringExpense }

// TagSource says how a tag got on an item.
type TagSource string

const (
	// TagManual tags were set by the user; rules never touch them.
	TagManual TagSource = "MANUAL"
	// TagRule tags were added by a tag rule and are refreshed by applying the rules.
	TagRule TagSource = "RULE"
)

// RuleTarget is which kind of item a tag rule applies to.
type RuleTarget string

const (
	RuleOnExpense          RuleTarget = "EXPENSE"
	RuleOnRecurringExpense RuleTarget = "RECURRING_EXPENSE"
	RuleOnIncome           RuleTarget = "INCOME"
	RuleOnAny              RuleTarget = "ANY"
)

// ParseRuleTarget validates a rule target name; empty means ANY.
func ParseRuleTarget(s string) (RuleTarget, error) {
	t := RuleTarget(s)
	switch t {
	case "":
		return RuleOnAny, nil
	case RuleOnExpense, RuleOnRecurringExpense, RuleOnIncome, RuleOnAny:
		return t, nil
	default:
		return "", domainerr.Validation("invalid appliesTo %q: use EXPENSE, RECURRING_EXPENSE, INCOME or ANY", s)
	}
}

// Includes says whether the target covers items of kind k.
func (t RuleTarget) Includes(k TaggedKind) bool {
	return t == RuleOnAny || string(t) == string(k)
}

// TagMatch says whether a tag filter wants items with any of the tags or with all of them.
type TagMatch string

const (
	MatchAnyTag  TagMatch = "any"
	MatchAllTags TagMatch = "all"
)

// ParseTagMatch validates a tag match mode; empty means any.
func ParseTagMatch(s string) (TagMatch, error) {
	switch TagMatch(s) {
	case "", MatchAnyTag:
		return MatchAnyTag, nil
	case MatchAllTags:
		return MatchAllTags, nil
	default:
		return "", domainerr.Validation("invalid tagMatch %q: use any or all", s)
	}
}
