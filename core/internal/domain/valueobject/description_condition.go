package valueobject

import (
	"strings"

	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
)

// TextMatchOp is how a rule compares a description with its value.
type TextMatchOp string

const (
	TextContains   TextMatchOp = "CONTAINS"
	TextStartsWith TextMatchOp = "STARTS_WITH"
	TextEquals     TextMatchOp = "EQUALS"
)

// MaxConditionLength caps the value of a description condition.
const MaxConditionLength = 100

// DescriptionCondition matches item descriptions. Both sides are compared in
// NormalizeText form, so case, accents, spaces and punctuation don't matter.
type DescriptionCondition struct {
	Op    TextMatchOp
	Value string
	// Normalized is Value in NormalizeText form.
	Normalized string
}

// NewDescriptionCondition validates a condition; the value must have a letter or a digit.
func NewDescriptionCondition(op, value string) (DescriptionCondition, error) {
	c := DescriptionCondition{Op: TextMatchOp(op), Value: strings.TrimSpace(value)}
	switch c.Op {
	case TextContains, TextStartsWith, TextEquals:
	default:
		return DescriptionCondition{}, domainerr.Validation("invalid description op %q: use CONTAINS, STARTS_WITH or EQUALS", op)
	}
	if len([]rune(c.Value)) > MaxConditionLength {
		return DescriptionCondition{}, domainerr.Validation("the description value must have at most %d characters", MaxConditionLength)
	}
	if c.Normalized = NormalizeText(c.Value); c.Normalized == "" {
		return DescriptionCondition{}, domainerr.Validation("the description value must have a letter or a digit")
	}
	return c, nil
}

// Matches says whether description satisfies the condition.
func (c DescriptionCondition) Matches(description string) bool {
	d := NormalizeText(description)
	switch c.Op {
	case TextStartsWith:
		return strings.HasPrefix(d, c.Normalized)
	case TextEquals:
		return d == c.Normalized
	default:
		return strings.Contains(d, c.Normalized)
	}
}
