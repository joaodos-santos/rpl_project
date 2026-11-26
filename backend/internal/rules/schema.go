package rules

import "rpl-v2/internal/domain"

// RuleFile representa o arquivo externo backend/config/cindactas/{fir}/rules.json.
type RuleFile struct {
	Version       int              `json:"version"`
	FIR           domain.FIR       `json:"fir"`
	Exclusions    []RuleDefinition `json:"exclusions"`
	Modifications []RuleDefinition `json:"modifications"`
}

// RuleDefinition descreve de forma declarativa uma regra de exclusão ou modificação.
// Também é utilizada diretamente por engine.SimulateRule para simulações (dry-run).
type RuleDefinition struct {
	ID          string          `json:"id"`
	FIR         domain.FIR      `json:"fir,omitempty"`
	Order       int             `json:"order"`
	Kind        domain.RuleKind `json:"kind,omitempty"`
	Enabled     bool            `json:"enabled"`
	Description string          `json:"description"`
	Conditions  *ConditionGroup `json:"conditions,omitempty"`
	Actions     []ActionSpec    `json:"actions,omitempty"`
}

// ConditionGroup combina condições com operadores lógicos (AND / OR / NOT).
// Quando múltiplas chaves (all, any, not) são informadas no mesmo grupo, todas precisam ser verdadeiras.
type ConditionGroup struct {
	All []ConditionNode `json:"all,omitempty"`
	Any []ConditionNode `json:"any,omitempty"`
	Not *ConditionNode  `json:"not,omitempty"`
}

// ConditionNode representa tanto um predicado folha (field + op) quanto um subgrupo lógico aninhado.
type ConditionNode struct {
	// Subgrupo lógico (opcional).
	All []ConditionNode `json:"all,omitempty"`
	Any []ConditionNode `json:"any,omitempty"`
	Not *ConditionNode  `json:"not,omitempty"`

	// Predicado folha sobre qualquer campo do plano.
	Field    string   `json:"field,omitempty"`
	Op       string   `json:"op,omitempty"`
	Value    string   `json:"value,omitempty"`
	Values   []string `json:"values,omitempty"`
	Index    *int     `json:"index,omitempty"`
	IntValue *int     `json:"intValue,omitempty"`
}

// ActionSpec descreve uma ação declarativa sobre qualquer campo do plano.
type ActionSpec struct {
	Type           string          `json:"type"`
	When           *ConditionGroup `json:"when,omitempty"`
	StopIfApplied  bool            `json:"stopIfApplied,omitempty"`
	Field          string          `json:"field,omitempty"`
	Target         string          `json:"target,omitempty"`
	Sequence       []string        `json:"sequence,omitempty"`
	Tokens         []string        `json:"tokens,omitempty"`
	Value          string          `json:"value,omitempty"`
	Values         []string        `json:"values,omitempty"`
	Location       string          `json:"location,omitempty"`
	Elapsed        string          `json:"elapsed,omitempty"`
	Index          *int            `json:"index,omitempty"`
	AvoidDuplicate bool            `json:"avoidDuplicate,omitempty"`
}
