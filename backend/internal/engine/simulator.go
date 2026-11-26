package engine

import (
	"fmt"

	"rpl-v2/internal/domain"
	"rpl-v2/internal/parser"
	"rpl-v2/internal/rules"
)

// SimulatedPlanImpact descreve o impacto previsto de uma regra avulsa sobre um plano específico.
type SimulatedPlanImpact struct {
	PlanIndex int    `json:"planIndex"`
	Callsign  string `json:"callsign"`
	ADEP      string `json:"adep"`
	ADES      string `json:"ades"`
	Action    string `json:"action"` // "excluded" ou "modified"
	Before    string `json:"before"`
	After     string `json:"after,omitempty"`
}

// SimulationResult consolida o resultado de um dry-run (SimulateRule) sem alterar os planos originais.
type SimulationResult struct {
	Rule           domain.RuleMetadata   `json:"rule"`
	TotalEvaluated int                   `json:"totalEvaluated"`
	AffectedCount  int                   `json:"affectedCount"`
	Impacts        []SimulatedPlanImpact `json:"impacts"`
}

// SimulateRule avalia uma regra candidata avulsa (exclusão ou modificação) contra uma lista de planos
// em modo dry-run: nenhum plano original é modificado e cada plano afetado retorna seu estado antes e depois.
func SimulateRule(plans []*domain.Plan, candidate rules.RuleDefinition) (*SimulationResult, error) {
	kind := candidate.Kind
	if kind == "" {
		if len(candidate.Actions) == 0 || (len(candidate.Actions) == 1 && candidate.Actions[0].Type == "exclude") {
			kind = domain.RuleKindExclusion
		} else {
			kind = domain.RuleKindModification
		}
	}

	var excRule rules.ExclusionRule
	var modRule rules.ModificationRule
	var meta domain.RuleMetadata
	var err error

	switch kind {
	case domain.RuleKindExclusion:
		excRule, err = rules.CompileExclusionRule(candidate.FIR, candidate)
		if err != nil {
			return nil, fmt.Errorf("erro ao compilar regra candidata de exclusão: %w", err)
		}
		meta = excRule.Metadata()
	case domain.RuleKindModification:
		modRule, err = rules.CompileModificationRule(candidate.FIR, candidate)
		if err != nil {
			return nil, fmt.Errorf("erro ao compilar regra candidata de modificação: %w", err)
		}
		meta = modRule.Metadata()
	default:
		return nil, fmt.Errorf("tipo de regra inválido para simulação: %q", kind)
	}

	res := &SimulationResult{
		Rule:           meta,
		TotalEvaluated: len(plans),
		Impacts:        make([]SimulatedPlanImpact, 0),
	}

	for idx, original := range plans {
		if original == nil {
			continue
		}
		cloned := original.Clone()
		Preprocess(cloned)
		before := parser.FormatPlan(cloned)

		switch kind {
		case domain.RuleKindExclusion:
			if excRule.Match(cloned) {
				res.Impacts = append(res.Impacts, SimulatedPlanImpact{
					PlanIndex: idx,
					Callsign:  original.Callsign,
					ADEP:      original.ADEP,
					ADES:      original.ADES,
					Action:    "excluded",
					Before:    before,
				})
			}
		case domain.RuleKindModification:
			if modRule.Apply(cloned) {
				res.Impacts = append(res.Impacts, SimulatedPlanImpact{
					PlanIndex: idx,
					Callsign:  original.Callsign,
					ADEP:      original.ADEP,
					ADES:      original.ADES,
					Action:    "modified",
					Before:    before,
					After:     parser.FormatPlan(cloned),
				})
			}
		}
	}

	res.AffectedCount = len(res.Impacts)
	return res, nil
}
