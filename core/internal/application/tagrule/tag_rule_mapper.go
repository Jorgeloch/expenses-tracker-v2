package tagrule

import (
	"github.com/jorgeloch/expreses_tracker/core/internal/application"
	appdto "github.com/jorgeloch/expreses_tracker/core/internal/application/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/tagging"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/tagrule/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
)

func toTagRuleDTO(r entity.TagRule) dto.TagRuleDTO {
	out := dto.TagRuleDTO{
		ID:        r.ID.String(),
		Name:      r.Name,
		Priority:  r.Priority,
		Enabled:   r.Enabled,
		AppliesTo: string(r.AppliesTo),
		Conditions: dto.RuleConditionsDTO{
			BankAccountID: application.FormatOptionalID(r.Conditions.BankAccountID),
			CardID:        application.FormatOptionalID(r.Conditions.CardID),
		},
		Actions: make([]appdto.TagRefDTO, len(r.Actions)),
	}
	if d := r.Conditions.Description; d != nil {
		out.Conditions.Description = &dto.DescriptionConditionDTO{Op: string(d.Op), Value: d.Value}
	}
	for i, a := range r.Actions {
		out.Actions[i] = appdto.TagRefDTO{TagID: a.TagID.String(), Share: tagging.ToShareDTO(a.Share)}
	}
	return out
}
