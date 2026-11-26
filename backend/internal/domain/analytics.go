package domain

import "time"

// PlanViewStatus representa o status visual de cada plano lido na tela de resultado.
type PlanViewStatus string

const (
	PlanViewUnchanged PlanViewStatus = "unchanged"
	PlanViewModified  PlanViewStatus = "modified"
	PlanViewRemoved   PlanViewStatus = "removed"
)

// PlanView representa um plano lido para visualização detalhada/acordeão no frontend.
type PlanView struct {
	Index          int            `json:"index"`
	Callsign       string         `json:"callsign"`
	ADEP           string         `json:"adep"`
	ADES           string         `json:"ades"`
	Status         PlanViewStatus `json:"status"`
	OriginalLines  []string       `json:"originalLines"`
	CorrectedLines []string       `json:"correctedLines,omitempty"`
	ExcludedBy     *RuleMetadata  `json:"excludedBy,omitempty"`
	ModifiedBy     []RuleMetadata `json:"modifiedBy,omitempty"`
}

// CountItem representa um item agregado genérico de contagem (operador, ADEP, ADES, rota, aeronave).
type CountItem struct {
	Code  string `json:"code"`
	Label string `json:"label"`
	Count int    `json:"count"`
}

// HourBucket representa a distribuição de voos por hora cheia de EOBT em UTC (0..23).
type HourBucket struct {
	Hour  int    `json:"hour"`
	Label string `json:"label"`
	Count int    `json:"count"`
}

// CycleDayStats representa um dia real em ordem cronológica dentro do ciclo de 7 dias do RPL,
// contendo o total de voos previstos e sua distribuição horária (00h..23h UTC).
type CycleDayStats struct {
	Date               string       `json:"date"`               // ISO YYYY-MM-DD
	DisplayDate        string       `json:"displayDate"`        // DD/MM/YYYY
	ShortDate          string       `json:"shortDate"`          // DD/MM
	DayOfWeek          int          `json:"dayOfWeek"`          // 1=Segunda .. 7=Domingo (padrão ICAO/RPL)
	ShortLabel         string       `json:"shortLabel"`         // Ex.: "Qui"
	AxisLabel          string       `json:"axisLabel"`          // Ex.: "Qui 26/11"
	FullLabel          string       `json:"fullLabel"`          // Ex.: "Quinta-feira, 26/11/2026"
	Count              int          `json:"count"`              // Total de voos previstos nessa data
	HourlyDistribution []HourBucket `json:"hourlyDistribution"` // 24 faixas (00h..23h UTC)
}

// DashboardSummary agrega indicadores gerais do snapshot analítico.
type DashboardSummary struct {
	TotalRead           int `json:"totalRead"`
	TotalResulting      int `json:"totalResulting"`
	TotalRemoved        int `json:"totalRemoved"`
	TotalModifiedPlans  int `json:"totalModifiedPlans"`
	TotalModifications  int `json:"totalModifications"`
	TotalWeeklyFlights  int `json:"totalWeeklyFlights"`
	UniqueOperators     int `json:"uniqueOperators"`
	UniqueADEPs         int `json:"uniqueADEPs"`
	UniqueADESs         int `json:"uniqueADESs"`
	UniqueRoutePairs    int `json:"uniqueRoutePairs"`
	UniqueAircraftTypes int `json:"uniqueAircraftTypes"`
}

// DashboardSnapshot define o contrato JSON limpo e autocontido das estatísticas analíticas
// calculadas sobre os planos resultantes (corrigidos), estruturado para futura persistência
// e comparação histórica em banco de dados.
type DashboardSnapshot struct {
	SchemaVersion  string           `json:"schemaVersion"`
	RPLName        string           `json:"rplName,omitempty"`
	FIR            FIR              `json:"fir"`
	RPLDate        string           `json:"rplDate"`
	CycleStartDate string           `json:"cycleStartDate"` // ISO YYYY-MM-DD do 1º dia do ciclo
	CycleEndDate   string           `json:"cycleEndDate"`   // ISO YYYY-MM-DD do 7º dia do ciclo
	GeneratedAt    time.Time        `json:"generatedAt"`
	Summary        DashboardSummary `json:"summary"`
	ByOperator     []CountItem      `json:"byOperator"`
	ByADEP         []CountItem      `json:"byADEP"`
	ByADES         []CountItem      `json:"byADES"`
	ByRoutePair    []CountItem      `json:"byRoutePair"`
	ByAircraftType []CountItem      `json:"byAircraftType"`
	CycleDays      []CycleDayStats  `json:"cycleDays"` // 7 dias em ordem cronológica com EOBT dia a dia
}
