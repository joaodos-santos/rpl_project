package analytics

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"rpl-v2/internal/domain"
	"rpl-v2/internal/parser"
)

const SnapshotSchemaVersion = "1.1"

var knownOperators = map[string]string{
	"TAM": "LATAM Brasil",
	"GLO": "GOL Linhas Aéreas",
	"AZU": "Azul Linhas Aéreas",
	"ACN": "Azul Conecta",
	"SID": "Sideral Linhas Aéreas",
	"MWM": "Modern Logistics",
	"CQB": "Abaeté Aviação",
	"TTL": "Total Linhas Aéreas",
	"PTB": "Voepass",
	"ABJ": "Abaeté",
	"LTG": "LATAM Cargo Brasil",
	"ARG": "Aerolíneas Argentinas",
	"AVA": "Avianca",
	"CMP": "Copa Airlines",
	"TAP": "TAP Air Portugal",
}

var ptShortWeekdays = map[int]string{
	1: "Seg",
	2: "Ter",
	3: "Qua",
	4: "Qui",
	5: "Sex",
	6: "Sáb",
	7: "Dom",
}

var ptFullWeekdays = map[int]string{
	1: "Segunda-feira",
	2: "Terça-feira",
	3: "Quarta-feira",
	4: "Quinta-feira",
	5: "Sexta-feira",
	6: "Sábado",
	7: "Domingo",
}

// BuildPlanViews cria a lista completa de visualização dos planos lidos (originais + resultado),
// preservando exatamente a ordem do arquivo original e sem alterar o estado do plano.
func BuildPlanViews(res *domain.ProcessResult) []domain.PlanView {
	views := make([]domain.PlanView, 0, len(res.Plans))
	for i, p := range res.Plans {
		origLine2 := p.Line2Original
		if origLine2 == "" {
			origLine2 = p.Line2Raw
		}

		view := domain.PlanView{
			Index:    i + 1,
			Callsign: p.Callsign,
			ADEP:     p.ADEP,
			ADES:     p.ADES,
			OriginalLines: []string{
				p.Line0,
				p.Line1Raw,
				origLine2,
				p.Line3,
			},
		}

		switch p.Status {
		case domain.StatusRemoved:
			view.Status = domain.PlanViewRemoved
			view.ExcludedBy = p.ExcludedBy
		case domain.StatusModified:
			view.Status = domain.PlanViewModified
			view.ModifiedBy = p.ModifiedBy
			view.CorrectedLines = formattedLines(p)
		default:
			view.Status = domain.PlanViewUnchanged
			view.CorrectedLines = formattedLines(p)
		}

		views = append(views, view)
	}
	return views
}

// BuildDashboardSnapshot calcula todas as métricas analíticas exclusivamente sobre
// os planos resultantes (corrigidos, ou seja, Status != StatusRemoved), incluindo
// o ciclo cronológico de 7 dias reais e a distribuição horária (00h..23h UTC) dia a dia.
func BuildDashboardSnapshot(res *domain.ProcessResult) domain.DashboardSnapshot {
	opCounts := make(map[string]int)
	adepCounts := make(map[string]int)
	adesCounts := make(map[string]int)
	pairCounts := make(map[string]int)
	acCounts := make(map[string]int)

	startDate := resolveCycleStartDate(res)
	cycleDates := make([]time.Time, 7)
	cycleDays := make([]domain.CycleDayStats, 7)
	for i := 0; i < 7; i++ {
		d := startDate.AddDate(0, 0, i)
		cycleDates[i] = d
		isoDay := isoWeekday(d.Weekday())
		shortLbl := ptShortWeekdays[isoDay]
		fullLbl := ptFullWeekdays[isoDay]
		shortDate := d.Format("02/01")
		displayDate := d.Format("02/01/2006")

		hours := make([]domain.HourBucket, 24)
		for h := 0; h < 24; h++ {
			hours[h] = domain.HourBucket{
				Hour:  h,
				Label: fmt.Sprintf("%02dh", h),
				Count: 0,
			}
		}

		cycleDays[i] = domain.CycleDayStats{
			Date:               d.Format("2006-01-02"),
			DisplayDate:        displayDate,
			ShortDate:          shortDate,
			DayOfWeek:          isoDay,
			ShortLabel:         shortLbl,
			AxisLabel:          fmt.Sprintf("%s %s", shortLbl, shortDate),
			FullLabel:          fmt.Sprintf("%s, %s", fullLbl, displayDate),
			Count:              0,
			HourlyDistribution: hours,
		}
	}

	totalWeeklyFlights := 0

	for _, p := range res.Plans {
		if p.Status == domain.StatusRemoved {
			continue
		}

		op := p.Operator
		if op == "" {
			op = "N/I"
		}
		opCounts[op]++

		if p.ADEP != "" {
			adepCounts[p.ADEP]++
		}
		if p.ADES != "" {
			adesCounts[p.ADES]++
		}
		if p.ADEP != "" && p.ADES != "" {
			pairCounts[p.ADEP+" → "+p.ADES]++
		}

		ac := p.AircraftType
		if ac == "" {
			ac = "N/I"
		}
		acCounts[ac]++

		validFrom, hasFrom := parseCompactDate(p.ValidFrom)
		validTo, hasTo := parseCompactDate(p.ValidTo)
		hour, hasHour := parseEOBTHour(p.EOBT)

		for idx, d := range cycleDates {
			if !matchesWeekday(p.DaysOfWeek, cycleDays[idx].DayOfWeek) {
				continue
			}
			if hasFrom && d.Before(validFrom) {
				continue
			}
			if hasTo && d.After(validTo) {
				continue
			}

			cycleDays[idx].Count++
			totalWeeklyFlights++
			if hasHour {
				cycleDays[idx].HourlyDistribution[hour].Count++
			}
		}
	}

	byOperator := mapToSortedItems(opCounts, func(code string) string {
		if name, ok := knownOperators[code]; ok {
			return fmt.Sprintf("%s (%s)", code, name)
		}
		return code
	})
	byADEP := mapToSortedItems(adepCounts, identityLabel)
	byADES := mapToSortedItems(adesCounts, identityLabel)
	byRoutePair := mapToSortedItems(pairCounts, identityLabel)
	byAircraftType := mapToSortedItems(acCounts, identityLabel)

	return domain.DashboardSnapshot{
		SchemaVersion:  SnapshotSchemaVersion,
		FIR:            res.Info.FIR,
		RPLDate:        res.Info.Date,
		CycleStartDate: cycleDays[0].Date,
		CycleEndDate:   cycleDays[6].Date,
		GeneratedAt:    time.Now().UTC(),
		Summary: domain.DashboardSummary{
			TotalRead:           res.Info.TotalRead,
			TotalResulting:      res.Info.TotalResulting,
			TotalRemoved:        res.Info.TotalRemoved,
			TotalModifiedPlans:  res.Info.TotalModifiedPlans,
			TotalModifications:  res.Info.TotalModifications,
			TotalWeeklyFlights:  totalWeeklyFlights,
			UniqueOperators:     len(byOperator),
			UniqueADEPs:         len(byADEP),
			UniqueADESs:         len(byADES),
			UniqueRoutePairs:    len(byRoutePair),
			UniqueAircraftTypes: len(byAircraftType),
		},
		ByOperator:     byOperator,
		ByADEP:         byADEP,
		ByADES:         byADES,
		ByRoutePair:    byRoutePair,
		ByAircraftType: byAircraftType,
		CycleDays:      cycleDays,
	}
}

// resolveCycleStartDate usa prioritariamente a data do cabeçalho (DD/MM/AA ou DD/MM/AAAA);
// caso indisponível, usa a menor data inicial de validade entre os planos resultantes.
func resolveCycleStartDate(res *domain.ProcessResult) time.Time {
	if d, ok := parseHeaderDate(res.Info.Date); ok {
		return d
	}

	var earliest time.Time
	found := false
	for _, p := range res.Plans {
		if p.Status == domain.StatusRemoved {
			continue
		}
		if d, ok := parseCompactDate(p.ValidFrom); ok {
			if !found || d.Before(earliest) {
				earliest = d
				found = true
			}
		}
	}
	if found {
		return earliest
	}

	now := time.Now().UTC()
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
}

func parseHeaderDate(raw string) (time.Time, bool) {
	s := strings.TrimSpace(raw)
	for _, layout := range []string{"02/01/06", "02/01/2006"} {
		if t, err := time.Parse(layout, s); err == nil {
			return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC), true
		}
	}
	return time.Time{}, false
}

func parseCompactDate(raw string) (time.Time, bool) {
	s := strings.TrimSpace(raw)
	if len(s) != 6 {
		return time.Time{}, false
	}
	t, err := time.Parse("020106", s)
	if err != nil {
		return time.Time{}, false
	}
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC), true
}

func parseEOBTHour(eobt string) (int, bool) {
	if len(eobt) < 2 {
		return 0, false
	}
	hr, err := strconv.Atoi(eobt[:2])
	if err != nil || hr < 0 || hr > 23 {
		return 0, false
	}
	return hr, true
}

func isoWeekday(wd time.Weekday) int {
	if wd == time.Sunday {
		return 7
	}
	return int(wd)
}

func matchesWeekday(daysOfWeek string, targetISO int) bool {
	if targetISO < 1 || targetISO > 7 {
		return false
	}
	targetChar := byte('0' + targetISO)
	for i := 0; i < len(daysOfWeek); i++ {
		if daysOfWeek[i] == targetChar {
			return true
		}
	}
	return false
}

func identityLabel(code string) string { return code }

func mapToSortedItems(m map[string]int, labelFn func(string) string) []domain.CountItem {
	items := make([]domain.CountItem, 0, len(m))
	for code, count := range m {
		items = append(items, domain.CountItem{
			Code:  code,
			Label: labelFn(code),
			Count: count,
		})
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].Count != items[j].Count {
			return items[i].Count > items[j].Count
		}
		return items[i].Code < items[j].Code
	})
	return items
}

func formattedLines(p *domain.Plan) []string {
	formatted := strings.TrimSuffix(parser.FormatPlan(p), "\n")
	return strings.Split(formatted, "\n")
}
