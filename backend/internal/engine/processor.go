package engine

import (
	"fmt"

	"rpl-v2/internal/domain"
	"rpl-v2/internal/parser"
	"rpl-v2/internal/rules"
)

// Processor é o motor único responsável por executar todo o ciclo de tratamento de RPL
// para qualquer um dos 4 CINDACTAs.
type Processor struct {
	provider rules.RuleProvider
}

// NewProcessor instancia o motor único com o provedor de regras configurado.
func NewProcessor(provider rules.RuleProvider) *Processor {
	return &Processor{provider: provider}
}

// Process executa parsing, validação de FIR, pré-tratamento comum, regras de exclusão,
// múltiplas regras de modificação e geração dos 4 arquivos de saída + resumo INFO.
func (p *Processor) Process(content []byte, expectedFIR domain.FIR) (*domain.ProcessResult, error) {
	parsed, err := parser.Parse(content, expectedFIR)
	if err != nil {
		return nil, err
	}

	ruleSet, err := p.provider.GetRuleSet(parsed.FIR)
	if err != nil {
		return nil, fmt.Errorf("erro ao obter regras para %s: %w", parsed.FIR, err)
	}

	excStats := make([]domain.RuleStat, len(ruleSet.Exclusions))
	for i, r := range ruleSet.Exclusions {
		excStats[i] = domain.RuleStat{
			Rule:           r.Metadata(),
			CallsignCounts: make(map[string]int),
		}
	}

	modStats := make([]domain.RuleStat, len(ruleSet.Modifications))
	for i, r := range ruleSet.Modifications {
		modStats[i] = domain.RuleStat{
			Rule:           r.Metadata(),
			CallsignCounts: make(map[string]int),
		}
	}

	totalRemoved := 0
	totalModifiedPlans := 0
	totalModifications := 0

	for _, plan := range parsed.Plans {
		Preprocess(plan)

		// 1. Regras de exclusão (primeira regra atendida remove o plano).
		excluded := false
		for i, rule := range ruleSet.Exclusions {
			meta := rule.Metadata()
			if !meta.Enabled {
				continue
			}
			if rule.Match(plan) {
				plan.Status = domain.StatusRemoved
				metaCopy := meta
				plan.ExcludedBy = &metaCopy
				excStats[i].Count++
				excStats[i].CallsignCounts[plan.Callsign]++
				totalRemoved++
				excluded = true
				break
			}
		}
		if excluded {
			continue
		}

		// 2. Regras de modificação (avalia TODAS as regras ativas, permitindo múltiplas modificações por plano).
		planModified := false
		for i, rule := range ruleSet.Modifications {
			meta := rule.Metadata()
			if !meta.Enabled {
				continue
			}
			if rule.Apply(plan) {
				planModified = true
				plan.Status = domain.StatusModified
				plan.ModifiedBy = append(plan.ModifiedBy, meta)
				modStats[i].Count++
				modStats[i].CallsignCounts[plan.Callsign]++
				totalModifications++
			}
		}
		if planModified {
			totalModifiedPlans++
		}
	}

	warning := ""
	if parsed.AlreadyProcessed {
		warning = "Este arquivo já passou por tratamento anteriormente!"
	}

	totalResulting := len(parsed.Plans) - totalRemoved
	result := &domain.ProcessResult{
		Info: domain.InfoSummary{
			ReprocessedWarning: warning,
			FIR:                parsed.FIR,
			Date:               parsed.Date,
			TotalRead:          len(parsed.Plans),
			TotalRemoved:       totalRemoved,
			TotalModifiedPlans: totalModifiedPlans,
			TotalModifications: totalModifications,
			TotalResulting:     totalResulting,
		},
		Header:            parsed.Header,
		Plans:             parsed.Plans,
		ExclusionStats:    excStats,
		ModificationStats: modStats,
	}

	GenerateReports(result)
	return result, nil
}
