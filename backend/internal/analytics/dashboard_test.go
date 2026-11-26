package analytics_test

import (
	"os"
	"path/filepath"
	"testing"

	"rpl-v2/internal/analytics"
	"rpl-v2/internal/domain"
	"rpl-v2/internal/engine"
	"rpl-v2/internal/rules"
)

func setupProc(t *testing.T) *engine.Processor {
	t.Helper()
	configDir := filepath.Join("..", "..", "config", "cindactas")
	store, err := rules.NewAerodromeStore(configDir)
	if err != nil {
		t.Fatalf("erro ao carregar aerodromos: %v", err)
	}
	provider, err := rules.NewJSONRuleProvider(configDir, store)
	if err != nil {
		t.Fatalf("erro ao carregar rules.json: %v", err)
	}
	return engine.NewProcessor(provider)
}

func TestBuildDashboardChronologicalCycleAndDailyEOBT(t *testing.T) {
	proc := setupProc(t)

	// Cabeçalho 26/11/26 = Quinta-feira -> ciclo de 7 dias:
	// [0] Qui 26/11 (day 4), [1] Sex 27/11 (day 5), [2] Sáb 28/11 (day 6),
	// [3] Dom 29/11 (day 7), [4] Seg 30/11 (day 1), [5] Ter 01/12 (day 2), [6] Qua 02/12 (day 3)
	//
	// Planos:
	// 1) SID9304: 10 tokens (validade aberta a partir de 26/04/26), freq 12345 (Seg..Sex), EOBT 2330 -> opera Qui 26/11, Sex 27/11, Seg 30/11, Ter 01/12, Qua 02/12 (5 dias)
	// 2) AZU1001: 11 tokens, janela 26/11/26 a 29/11/26, freq 46 (Qui, Sáb), EOBT 0815 -> opera SOMENTE Qui 26/11 e Sáb 28/11 (2 dias)
	// 3) TAM3003: 11 tokens, janela 01/12/26 a 02/12/26, freq 1234567, EOBT 0845 -> opera SOMENTE Ter 01/12 e Qua 02/12 (2 dias, fora de Qui..Seg!)
	// 4) GOL2002: excluído (OPMIG) -> não entra no dashboard.
	raw := []byte("@     * ------------------------ *\r\n" +
		"@        RPL RVSM SBRE - 26/11/26\r\n" +
		"@     * ------------------------ *\r\n@\r\n\r\n" +
		"#C 260426 SID9304 12345   260426        IS B734/M SW/C SBRF 2330\r\n" +
		"/N0450F340 DCT REC UZ10 BEL\r\n" +
		"SBBE 0230 C/ EQPT/SDFG PBN/A1B1O2S2\r\n@\r\n" +
		"#C 261126 AZU1001 46      261126 291126 IS A320/M SW/C SBRF 0815\r\n" +
		"/N0450F360 DCT MUMAG PAPEL\r\n" +
		"SBBE 0230 C/ EQPT/SDFG PBN/A1B1O2S2\r\n@\r\n" +
		"#C 011226 TAM3003 1234567 011226 021226 IS A321/M SW/C SBRF 0845\r\n" +
		"/N0450F350 DCT REC UZ10 BEL\r\n" +
		"SBBE 0230 C/ EQPT/SDFG PBN/A1B1O2S2\r\n@\r\n" +
		"#C 261126 GOL2002 1234567 261126 021226 IS B738/M SW/C SBRF 1400\r\n" +
		"/N0450F350 OPMIG UZ21 REC\r\n" +
		"SBGR 0300 C/ EQPT/SDFG PBN/A1B1O2S2\r\n@\r\n")

	res, err := proc.Process(raw, domain.FIRSBRE)
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}

	views := analytics.BuildPlanViews(res)
	if len(views) != 4 {
		t.Fatalf("esperado 4 PlanViews, obtido %d", len(views))
	}
	if views[0].Status != domain.PlanViewUnchanged {
		t.Errorf("plano 0 deveria ser unchanged, obtido %s", views[0].Status)
	}
	if views[1].Status != domain.PlanViewModified || len(views[1].ModifiedBy) != 1 {
		t.Errorf("plano 1 deveria ser modified com 1 regra, obtido %+v", views[1])
	}
	if views[3].Status != domain.PlanViewRemoved || views[3].ExcludedBy == nil {
		t.Errorf("plano 3 deveria ser removed com ExcludedBy, obtido %+v", views[3])
	}

	snap := analytics.BuildDashboardSnapshot(res)
	if snap.SchemaVersion != analytics.SnapshotSchemaVersion {
		t.Errorf("SchemaVersion = %q", snap.SchemaVersion)
	}
	if snap.CycleStartDate != "2026-11-26" || snap.CycleEndDate != "2026-12-02" {
		t.Fatalf("ciclo inesperado: %s a %s", snap.CycleStartDate, snap.CycleEndDate)
	}
	if snap.Summary.TotalResulting != 3 {
		t.Fatalf("TotalResulting = %d, esperado 3", snap.Summary.TotalResulting)
	}
	// Total semanal = 5 (SID9304) + 2 (AZU1001) + 2 (TAM3003) = 9
	if snap.Summary.TotalWeeklyFlights != 9 {
		t.Errorf("TotalWeeklyFlights = %d, esperado 9", snap.Summary.TotalWeeklyFlights)
	}

	if len(snap.CycleDays) != 7 {
		t.Fatalf("CycleDays deveria ter 7 dias, obtido %d", len(snap.CycleDays))
	}

	expectedAxis := []string{"Qui 26/11", "Sex 27/11", "Sáb 28/11", "Dom 29/11", "Seg 30/11", "Ter 01/12", "Qua 02/12"}
	expectedCounts := []int{2, 1, 1, 0, 1, 2, 2}

	for i := 0; i < 7; i++ {
		day := snap.CycleDays[i]
		if day.AxisLabel != expectedAxis[i] {
			t.Errorf("dia[%d].AxisLabel = %q, esperado %q", i, day.AxisLabel, expectedAxis[i])
		}
		if day.Count != expectedCounts[i] {
			t.Errorf("dia[%d] (%s) Count = %d, esperado %d", i, day.AxisLabel, day.Count, expectedCounts[i])
		}
		if len(day.HourlyDistribution) != 24 {
			t.Fatalf("dia[%d] deveria ter 24 horas, obtido %d", i, len(day.HourlyDistribution))
		}
		// Soma das 24 horas do dia deve bater exatamente com day.Count!
		sumH := 0
		for _, hb := range day.HourlyDistribution {
			sumH += hb.Count
		}
		if sumH != day.Count {
			t.Errorf("dia[%d] soma das horas (%d) != day.Count (%d)", i, sumH, day.Count)
		}
	}

	// Verifica distribuição horária específica de Qui 26/11 (SID9304 23h + AZU1001 08h)
	qui := snap.CycleDays[0]
	if qui.FullLabel != "Quinta-feira, 26/11/2026" {
		t.Errorf("FullLabel = %q", qui.FullLabel)
	}
	if qui.HourlyDistribution[8].Count != 1 || qui.HourlyDistribution[23].Count != 1 || qui.HourlyDistribution[14].Count != 0 {
		t.Errorf("Qui 26/11 horas inesperadas: 08h=%d 23h=%d 14h=%d", qui.HourlyDistribution[8].Count, qui.HourlyDistribution[23].Count, qui.HourlyDistribution[14].Count)
	}

	// Verifica distribuição horária específica de Ter 01/12 (SID9304 23h + TAM3003 08h)
	ter := snap.CycleDays[5]
	if ter.HourlyDistribution[8].Count != 1 || ter.HourlyDistribution[23].Count != 1 {
		t.Errorf("Ter 01/12 horas inesperadas: 08h=%d 23h=%d", ter.HourlyDistribution[8].Count, ter.HourlyDistribution[23].Count)
	}

	// Linha de 10 tokens deve extrair B734 corretamente (nunca "SW").
	foundB734 := false
	for _, ac := range snap.ByAircraftType {
		if ac.Code == "B734" && ac.Count == 1 {
			foundB734 = true
		}
		if ac.Code == "SW" {
			t.Errorf("tipo de aeronave incorreto 'SW' extraído de linha de 10 tokens")
		}
	}
	if !foundB734 {
		t.Errorf("esperava tipo de aeronave B734 em ByAircraftType: %+v", snap.ByAircraftType)
	}
}

func TestDashboardOnRealSBBSExample(t *testing.T) {
	path := filepath.Join("..", "..", "..", "projeto-antigo", "EXEMPLOS", "RPL_RVSM_SBBS_20261123_175148UTC.txt")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Skipf("arquivo real não encontrado: %v", err)
	}

	proc := setupProc(t)
	res, err := proc.Process(raw, domain.FIRSBBS)
	if err != nil {
		t.Fatal(err)
	}

	views := analytics.BuildPlanViews(res)
	if len(views) != res.Info.TotalRead {
		t.Fatalf("len(views)=%d difere de TotalRead=%d", len(views), res.Info.TotalRead)
	}

	snap := analytics.BuildDashboardSnapshot(res)
	if snap.CycleStartDate != "2026-11-26" || snap.CycleEndDate != "2026-12-02" {
		t.Fatalf("ciclo SBBS inesperado: %s a %s", snap.CycleStartDate, snap.CycleEndDate)
	}
	if len(snap.CycleDays) != 7 {
		t.Fatalf("esperado 7 CycleDays, obtido %d", len(snap.CycleDays))
	}

	sumWeekly := 0
	for _, d := range snap.CycleDays {
		sumWeekly += d.Count
		sumDayHours := 0
		for _, h := range d.HourlyDistribution {
			sumDayHours += h.Count
		}
		if sumDayHours != d.Count {
			t.Errorf("dia %s: soma horária (%d) difere do total do dia (%d)", d.Date, sumDayHours, d.Count)
		}
	}
	if sumWeekly != snap.Summary.TotalWeeklyFlights {
		t.Errorf("soma dos 7 dias (%d) difere de TotalWeeklyFlights (%d)", sumWeekly, snap.Summary.TotalWeeklyFlights)
	}
	for _, ac := range snap.ByAircraftType {
		if ac.Code == "SW" || ac.Code == "S" {
			t.Errorf("equipamento vazou para AircraftType: %+v", ac)
		}
	}
}
