package engine

import (
	"fmt"
	"sort"
	"strings"

	"rpl-v2/internal/domain"
	"rpl-v2/internal/parser"
)

// GenerateReports preenche os 4 arquivos de saída (CORRIGIDO, REMOVIDOS, ESTATISTICA, DETALHADO)
// e o resumo textual INFO no ProcessResult.
func GenerateReports(res *domain.ProcessResult) {
	res.CorrectedContent = buildCorrectedFile(res)
	res.RemovedContent = buildRemovedFile(res)
	res.StatisticsContent = buildStatisticsFile(res)
	res.DetailedContent = buildDetailedFile(res)
	res.InfoContent = buildInfoFile(res)
}

func buildCorrectedFile(res *domain.ProcessResult) string {
	var b strings.Builder
	b.WriteString(parser.FormatHeader(res.Header))
	for _, plan := range res.Plans {
		if plan.Status != domain.StatusRemoved {
			b.WriteString(parser.FormatPlan(plan))
		}
	}
	return b.String()
}

func buildRemovedFile(res *domain.ProcessResult) string {
	var b strings.Builder
	b.WriteString(parser.FormatHeader(res.Header))
	for _, plan := range res.Plans {
		if plan.Status == domain.StatusRemoved {
			b.WriteString(parser.FormatPlan(plan))
		}
	}
	return b.String()
}

func buildStatisticsFile(res *domain.ProcessResult) string {
	var b strings.Builder
	b.WriteString("-----------------Remoções: \n")
	for _, stat := range res.ExclusionStats {
		fmt.Fprintf(&b, "%s%d\n", stat.Rule.Description, stat.Count)
	}
	fmt.Fprintf(&b, "Total de remoções: %d\n\n", res.Info.TotalRemoved)

	b.WriteString("-----------------Modificação devido a acordos operacionais ou pontos de HANDOFF:\n")
	for _, stat := range res.ModificationStats {
		fmt.Fprintf(&b, "%s%d\n", stat.Rule.Description, stat.Count)
	}
	fmt.Fprintf(&b, "Total de modificações: %d\n\n", res.Info.TotalModifications)

	b.WriteString("-----------------Total de Planos a serem inseridos:\n")
	fmt.Fprintf(&b, "Total de Planos no RPL CORRIGIDO: %d\n", res.Info.TotalResulting)
	return b.String()
}

func buildDetailedFile(res *domain.ProcessResult) string {
	var b strings.Builder

	b.WriteString("-----------------Remoções: \n")
	for _, stat := range res.ExclusionStats {
		fmt.Fprintf(&b, "%s%d\n", stat.Rule.Description, stat.Count)
		writeSortedCallsignCounts(&b, stat.CallsignCounts)
	}
	fmt.Fprintf(&b, "Total de remoções: %d\n\n", res.Info.TotalRemoved)

	b.WriteString("-----------------Modificação devido a acordos operacionais ou pontos de HANDOFF:\n")
	for _, stat := range res.ModificationStats {
		fmt.Fprintf(&b, "%s%d\n", stat.Rule.Description, stat.Count)
		writeSortedCallsignCounts(&b, stat.CallsignCounts)
	}
	fmt.Fprintf(&b, "Total de Modificações: %d\n\n", res.Info.TotalModifications)

	b.WriteString("-----------------INDICATIVOS PROCESSADOS COM SUA RESPECTIVA QUANTIDADE:\n")
	processedCounts := make(map[string]int)
	processedTotal := 0
	for _, plan := range res.Plans {
		if plan.Status != domain.StatusRemoved {
			processedCounts[plan.Callsign]++
			processedTotal++
		}
	}
	writeSortedCallsignCounts(&b, processedCounts)
	fmt.Fprintf(&b, "Total de Planos no RPL: %d\n", processedTotal)

	return b.String()
}

func buildInfoFile(res *domain.ProcessResult) string {
	var b strings.Builder
	if res.Info.ReprocessedWarning != "" {
		b.WriteString(res.Info.ReprocessedWarning)
		b.WriteByte('\n')
	}
	fmt.Fprintf(&b, "RPL: %s - %s\n", res.Info.FIR, res.Info.Date)
	fmt.Fprintf(&b, "Planos Lidos: %d\n", res.Info.TotalRead)
	fmt.Fprintf(&b, "Planos Removidos: %d\n", res.Info.TotalRemoved)
	fmt.Fprintf(&b, "Planos Modificados: %d\n", res.Info.TotalModifiedPlans)
	if res.Info.TotalModifications != res.Info.TotalModifiedPlans {
		fmt.Fprintf(&b, "Total de Modificações Aplicadas: %d\n", res.Info.TotalModifications)
	}
	fmt.Fprintf(&b, "Planos Resultantes: %d", res.Info.TotalResulting)
	return b.String()
}

func writeSortedCallsignCounts(b *strings.Builder, counts map[string]int) {
	if len(counts) == 0 {
		return
	}
	keys := make([]string, 0, len(counts))
	for k := range counts {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Fprintf(b, "%s - %d planos\n", k, counts[k])
	}
}
