package rules

import "rpl-v2/internal/domain"

// ExclusionRule define uma regra que remove um RPL caso Match retorne true.
type ExclusionRule interface {
	Metadata() domain.RuleMetadata
	Match(p *domain.Plan) bool
}

// ModificationRule define uma regra que pode modificar um RPL in-place,
// retornando true somente quando efetivamente aplicou uma alteração.
type ModificationRule interface {
	Metadata() domain.RuleMetadata
	Apply(p *domain.Plan) bool
}

// RuleSet agrupa as regras de exclusão e modificação de uma FIR específica.
type RuleSet struct {
	FIR           domain.FIR
	Exclusions    []ExclusionRule
	Modifications []ModificationRule
}

// RuleProvider abstrai a origem das regras por FIR.
// Implementação padrão: JSONRuleProvider (backend/config/cindactas/{fir}/rules.json + aerodromos.txt).
type RuleProvider interface {
	GetRuleSet(fir domain.FIR) (*RuleSet, error)
}

// FuncExclusionRule é uma implementação concisa de ExclusionRule baseada em função.
type FuncExclusionRule struct {
	Meta    domain.RuleMetadata
	Matcher func(p *domain.Plan) bool
}

func (r FuncExclusionRule) Metadata() domain.RuleMetadata { return r.Meta }
func (r FuncExclusionRule) Match(p *domain.Plan) bool     { return r.Matcher(p) }

// FuncModificationRule é uma implementação concisa de ModificationRule baseada em função.
type FuncModificationRule struct {
	Meta    domain.RuleMetadata
	Applier func(p *domain.Plan) bool
}

func (r FuncModificationRule) Metadata() domain.RuleMetadata { return r.Meta }
func (r FuncModificationRule) Apply(p *domain.Plan) bool     { return r.Applier(p) }
