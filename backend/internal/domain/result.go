package domain

// RuleKind indica se uma regra é de exclusão ou de modificação.
type RuleKind string

const (
	RuleKindExclusion    RuleKind = "exclusion"
	RuleKindModification RuleKind = "modification"
)

// RuleMetadata armazena os metadados estáveis de uma regra.
// Estruturado para suportar persistência e cadastro dinâmico via interface web na Fase 2.
type RuleMetadata struct {
	ID          string   `json:"id"`
	FIR         FIR      `json:"fir"`
	Order       int      `json:"order"`
	Kind        RuleKind `json:"kind"`
	Description string   `json:"description"`
	Enabled     bool     `json:"enabled"`
}

// RuleStat consolida a contagem total e por matrícula de uma regra aplicada.
type RuleStat struct {
	Rule           RuleMetadata   `json:"rule"`
	Count          int            `json:"count"`
	CallsignCounts map[string]int `json:"callsignCounts,omitempty"`
}

// InfoSummary contém o resumo exibido ao operador na tela de resultado (antigo _INFO.txt).
type InfoSummary struct {
	ReprocessedWarning string `json:"reprocessedWarning,omitempty"`
	FIR                FIR    `json:"fir"`
	Date               string `json:"date"`
	TotalRead          int    `json:"totalRead"`
	TotalRemoved       int    `json:"totalRemoved"`
	TotalModifiedPlans int    `json:"totalModifiedPlans"`
	TotalModifications int    `json:"totalModifications"`
	TotalResulting     int    `json:"totalResulting"`
}

// ProcessResult agrega todos os artefatos gerados pelo motor único de processamento.
type ProcessResult struct {
	Info              InfoSummary `json:"info"`
	Header            []string    `json:"-"`
	Plans             []*Plan     `json:"-"`
	ExclusionStats    []RuleStat  `json:"exclusionStats"`
	ModificationStats []RuleStat  `json:"modificationStats"`

	// Conteúdo pronto dos 4 arquivos de saída + resumo textual.
	CorrectedContent  string `json:"-"`
	RemovedContent    string `json:"-"`
	StatisticsContent string `json:"-"`
	DetailedContent   string `json:"-"`
	InfoContent       string `json:"-"`
}
