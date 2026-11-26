package rules

import (
	"fmt"

	"rpl-v2/internal/domain"
)

var firShortSuffix = map[domain.FIR]string{
	domain.FIRSBBS: "BS",
	domain.FIRSBCW: "CW",
	domain.FIRSBRE: "RE",
	domain.FIRSBAZ: "AZ",
}

// newAerodromeExclusionRule cria a regra dinâmica unificada de exclusão por ADEP
// fora da lista aerodromos.txt da FIR. É injetada como 1ª regra pelo JSONRuleProvider
// sempre que existir um arquivo aerodromos.txt configurado para a FIR.
func newAerodromeExclusionRule(fir domain.FIR, aerodromes *AerodromeStore) ExclusionRule {
	suffix := firShortSuffix[fir]
	if suffix == "" {
		suffix = string(fir)
	}
	return FuncExclusionRule{
		Meta: domain.RuleMetadata{
			ID:          fmt.Sprintf("%s-EXC-ADEP", fir),
			FIR:         fir,
			Order:       0,
			Kind:        domain.RuleKindExclusion,
			Enabled:     true,
			Description: fmt.Sprintf("ADEP não pertence à FIR-%s: ", suffix),
		},
		Matcher: func(plan *domain.Plan) bool {
			return !aerodromes.Contains(fir, plan.ADEP)
		},
	}
}
