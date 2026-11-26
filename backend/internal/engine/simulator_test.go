package engine_test

import (
	"strings"
	"testing"

	"rpl-v2/internal/domain"
	"rpl-v2/internal/engine"
	"rpl-v2/internal/parser"
	"rpl-v2/internal/rules"
)

func TestSimulateRuleDryRunModificationAndExclusion(t *testing.T) {
	raw := makeSyntheticRPL("SBRE",
		`#C 261126 AZU1001 1234567 261126 021226 IS A320/M SW/C SBRF 1200
/N0450F360 REC UZ10 MUMAG PAPEL
SBBE 0230 C/ EQPT/SDFG PBN/A1B1O2S2 EET/SBBS0045
@`,
		`#C 261126 GOL2002 1234567 261126 021226 IS B738/M SW/C SBSV 1400
/N0450F350 OPMIG UZ21 REC
SBGR 0300 C/ EQPT/SDFG PBN/A1B1O2S2
@`,
		`#C 261126 TAM3003 1234567 261126 021226 IS A321/M SW/C SBRF 1800
/N0450F360 REC UZ10 BEL
SBBE 0230 C/ EQPT/SDFG PBN/A1B1O2S2
@`,
	)

	parsed, err := parser.Parse(raw, domain.FIRSBRE)
	if err != nil {
		t.Fatalf("erro no parse: %v", err)
	}

	// Guarda snapshots originais para provar que SimulateRule NÃO muta os planos originais.
	origFormatted := make([]string, len(parsed.Plans))
	for i, pl := range parsed.Plans {
		origFormatted[i] = parser.FormatPlan(pl)
	}

	// 1. Dry-run de regra candidata de MODIFICAÇÃO.
	modCandidate := rules.RuleDefinition{
		ID:          "CANDIDATE-MOD-01",
		FIR:         domain.FIRSBRE,
		Kind:        domain.RuleKindModification,
		Enabled:     true,
		Description: "Insere TNA entre MUMAG e PAPEL e adiciona RMK/DRYRUN",
		Conditions: &rules.ConditionGroup{
			All: []rules.ConditionNode{
				{Field: "adep", Op: "equals", Value: "SBRF"},
				{Field: "ades", Op: "equals", Value: "SBBE"},
				{Field: "route", Op: "sequence", Values: []string{"MUMAG", "PAPEL"}},
			},
		},
		Actions: []rules.ActionSpec{
			{Type: "replace_sequence", Sequence: []string{"MUMAG", "PAPEL"}, Tokens: []string{"MUMAG", "TNA", "PAPEL"}},
			{Type: "append_rmk", Value: "DRYRUN"},
		},
	}

	modSim, err := engine.SimulateRule(parsed.Plans, modCandidate)
	if err != nil {
		t.Fatalf("SimulateRule (modification) falhou: %v", err)
	}
	if modSim.TotalEvaluated != 3 || modSim.AffectedCount != 1 {
		t.Fatalf("esperado TotalEvaluated=3 e AffectedCount=1, obtido %+v", modSim)
	}
	imp := modSim.Impacts[0]
	if imp.PlanIndex != 0 || imp.Callsign != "AZU1001" || imp.Action != "modified" {
		t.Errorf("impacto inesperado: %+v", imp)
	}
	if !strings.Contains(imp.Before, "MUMAG PAPEL") || strings.Contains(imp.Before, "TNA") {
		t.Errorf("Before deveria refletir o plano original:\n%s", imp.Before)
	}
	if !strings.Contains(imp.After, "MUMAG TNA PAPEL") || !strings.Contains(imp.After, "RMK/DRYRUN") {
		t.Errorf("After deveria refletir as alterações simuladas:\n%s", imp.After)
	}

	// 2. Dry-run de regra candidata de EXCLUSÃO.
	excCandidate := rules.RuleDefinition{
		ID:          "CANDIDATE-EXC-01",
		FIR:         domain.FIRSBRE,
		Kind:        domain.RuleKindExclusion,
		Enabled:     true,
		Description: "Exclui planos com OPMIG ou EOBT após 17h",
		Conditions: &rules.ConditionGroup{
			Any: []rules.ConditionNode{
				{Field: "route", Op: "contains", Value: "OPMIG"},
				{Field: "eobt", Op: "starts_with", Value: "18"},
			},
		},
	}

	excSim, err := engine.SimulateRule(parsed.Plans, excCandidate)
	if err != nil {
		t.Fatalf("SimulateRule (exclusion) falhou: %v", err)
	}
	if excSim.TotalEvaluated != 3 || excSim.AffectedCount != 2 {
		t.Fatalf("esperado TotalEvaluated=3 e AffectedCount=2, obtido %+v", excSim)
	}
	if excSim.Impacts[0].Callsign != "GOL2002" || excSim.Impacts[1].Callsign != "TAM3003" {
		t.Errorf("planos excluídos inesperados: %+v", excSim.Impacts)
	}
	if excSim.Impacts[0].Action != "excluded" || excSim.Impacts[0].After != "" {
		t.Errorf("impacto de exclusão deveria ter action=excluded e after vazio: %+v", excSim.Impacts[0])
	}

	// 3. Confirma imutabilidade absoluta dos planos originais após ambas as simulações.
	for i, pl := range parsed.Plans {
		afterOrig := parser.FormatPlan(pl)
		if afterOrig != origFormatted[i] {
			t.Fatalf("plano original %d foi mutado pelo SimulateRule!\nantes:\n%s\ndepois:\n%s", i, origFormatted[i], afterOrig)
		}
		if pl.Status != domain.StatusActive || pl.ExcludedBy != nil || len(pl.ModifiedBy) != 0 {
			t.Fatalf("metadados de status do plano original %d foram alterados", i)
		}
	}
}

func TestSimulateRuleOnRealSBREFile(t *testing.T) {
	raw := readExampleFile(t, "RPL_RVSM_SBRE_20261123_181422UTC.txt")
	parsed, err := parser.Parse(raw, domain.FIRSBRE)
	if err != nil {
		t.Fatal(err)
	}

	candidate := rules.RuleDefinition{
		ID:          "SIM-SBRE-MOD-28",
		FIR:         domain.FIRSBRE,
		Kind:        domain.RuleKindModification,
		Enabled:     true,
		Description: "Simulação MUMAG PAPEL -> MUMAG TNA PAPEL em SBRF->SBBE",
		Conditions: &rules.ConditionGroup{
			All: []rules.ConditionNode{
				{Field: "adep", Op: "equals", Value: "SBRF"},
				{Field: "ades", Op: "equals", Value: "SBBE"},
			},
		},
		Actions: []rules.ActionSpec{
			{Type: "replace_sequence", Sequence: []string{"MUMAG", "PAPEL"}, Tokens: []string{"MUMAG", "TNA", "PAPEL"}},
		},
	}

	sim, err := engine.SimulateRule(parsed.Plans, candidate)
	if err != nil {
		t.Fatal(err)
	}
	if sim.TotalEvaluated != 1769 {
		t.Errorf("TotalEvaluated = %d, esperado 1769", sim.TotalEvaluated)
	}
	if sim.AffectedCount != 3 {
		t.Errorf("AffectedCount = %d, esperado 3", sim.AffectedCount)
	}
}
