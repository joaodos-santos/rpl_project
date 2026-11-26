package rules_test

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"rpl-v2/internal/domain"
	"rpl-v2/internal/parser"
	"rpl-v2/internal/rules"
)

func intPtr(v int) *int { return &v }

func parseSinglePlan(t *testing.T, fir, l0, l1, l2 string) *domain.Plan {
	t.Helper()
	raw := "@     * ------------------------ *\r\n" +
		"@        RPL RVSM " + fir + " - 26/11/26\r\n" +
		"@     * ------------------------ *\r\n@\r\n\r\n" +
		l0 + "\r\n" + l1 + "\r\n" + l2 + "\r\n@\r\n"
	parsed, err := parser.Parse([]byte(raw), domain.FIR(fir))
	if err != nil {
		t.Fatalf("erro ao parsear plano de teste: %v", err)
	}
	if len(parsed.Plans) != 1 {
		t.Fatalf("esperado 1 plano, obtido %d", len(parsed.Plans))
	}
	return parsed.Plans[0]
}

func TestDeclarativeConditionsAllFieldsAndOperators(t *testing.T) {
	plan := parseSinglePlan(
		t,
		"SBRE",
		"#C 261126 AZU2491 1234567 261126 021226 IS A320/M SW/C SBRF 1550",
		"/N0450F360 REC UZ10 MUMAG PAPEL BEL",
		"SBBE 0230 C/ EQPT/SDFG PBN/A1B1O2S2 EET/SBBS0045 SBAZ0130 RMK/TCAS EQUIPPED",
	)

	testCases := []struct {
		name string
		cond *rules.ConditionGroup
		want bool
	}{
		{
			name: "multiplos campos escalares e de lista (all)",
			cond: &rules.ConditionGroup{
				All: []rules.ConditionNode{
					{Field: "callsign", Op: "equals", Value: "AZU2491"},
					{Field: "callsign", Op: "starts_with", Value: "AZU"},
					{Field: "callsign", Op: "ends_with", Value: "2491"},
					{Field: "operator", Op: "in", Values: []string{"AZU", "GLO"}},
					{Field: "adep", Op: "equals", Value: "SBRF"},
					{Field: "ades", Op: "not_equals", Value: "SBGR"},
					{Field: "aircraft", Op: "equals", Value: "A320"},
					{Field: "eobt", Op: "regex", Value: `^15\d{2}$`},
					{Field: "days", Op: "contains", Value: "5"},
					{Field: "days", Op: "not_contains", Value: "9"},
					{Field: "speed", Op: "equals", Value: "0450"},
					{Field: "level", Op: "equals", Value: "360"},
					{Field: "rmk", Op: "contains", Value: "TCAS"},
					{Field: "route", Op: "sequence", Values: []string{"UZ10", "MUMAG", "PAPEL"}},
					{Field: "route", Op: "token_at", Index: intPtr(1), Value: "REC"},
					{Field: "route", Op: "token_at", Index: intPtr(-1), Value: "BEL"},
					{Field: "route", Op: "length_eq", IntValue: intPtr(6)},
					{Field: "eet", Op: "contains", Value: "SBAZ"},
					{Field: "eet", Op: "token_at", Index: intPtr(0), Value: "SBBS"},
					{Field: "eet", Op: "length_gte", IntValue: intPtr(2)},
					{Field: "pbn", Op: "contains", Value: "S2"},
					{Field: "pbn", Op: "not_in", Values: []string{"C3", "D3"}},
				},
			},
			want: true,
		},
		{
			name: "grupo any e not aninhados",
			cond: &rules.ConditionGroup{
				Any: []rules.ConditionNode{
					{Field: "adep", Op: "equals", Value: "SBGR"},
					{
						All: []rules.ConditionNode{
							{Field: "aircraft", Op: "in", Values: []string{"A320", "A321"}},
							{Field: "route", Op: "not_sequence", Values: []string{"PAPEL", "MUMAG"}},
						},
					},
				},
				Not: &rules.ConditionNode{
					Field: "rmk", Op: "contains", Value: "HOSP",
				},
			},
			want: true,
		},
		{
			name: "falha quando condicao negativa e violada",
			cond: &rules.ConditionGroup{
				All: []rules.ConditionNode{
					{Field: "adep", Op: "equals", Value: "SBRF"},
					{Field: "eet", Op: "not_contains", Value: "SBBS"},
				},
			},
			want: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			rule, err := rules.CompileExclusionRule(domain.FIRSBRE, rules.RuleDefinition{
				ID:          "TEST-COND",
				Order:       1,
				Enabled:     true,
				Description: tc.name,
				Conditions:  tc.cond,
			})
			if err != nil {
				t.Fatalf("falha ao compilar regra: %v", err)
			}
			if got := rule.Match(plan); got != tc.want {
				t.Errorf("Match() = %v, esperado %v", got, tc.want)
			}
		})
	}
}

func TestDeclarativeActionsGenericFieldsAndSerialization(t *testing.T) {
	plan := parseSinglePlan(
		t,
		"SBRE",
		"#C 261126 AZU2491 1234567 261126 021226 IS A320/M SW/C SBRF 1550",
		"/N0450F360 REC UZ10 MUMAG PAPEL",
		"SBBE 0230 C/ EQPT/SDFG PBN/A1B1O2S2 EET/SBBS0045 RMK/TCAS",
	)

	modRule, err := rules.CompileModificationRule(domain.FIRSBRE, rules.RuleDefinition{
		ID:          "TEST-MOD-GENERIC",
		Order:       1,
		Enabled:     true,
		Description: "Modifica rota, EET, PBN, RMK e campos escalares",
		Conditions: &rules.ConditionGroup{
			All: []rules.ConditionNode{
				{Field: "callsign", Op: "starts_with", Value: "AZU"},
				{Field: "aircraft", Op: "equals", Value: "A320"},
			},
		},
		Actions: []rules.ActionSpec{
			{Type: "insert_after_token", Target: "MUMAG", Tokens: []string{"TNA"}, AvoidDuplicate: true},
			{Type: "append_tokens", Tokens: []string{"BEL"}, AvoidDuplicate: true},
			{Type: "insert_eet", Location: "SBAZ", Elapsed: "0140", AvoidDuplicate: true},
			{Type: "add_pbn", Values: []string{"D2"}},
			{Type: "remove_pbn", Values: []string{"O2"}},
			{Type: "append_rmk", Value: "RPLV2"},
			{Type: "set_field", Field: "eobt", Value: "1605"},
			{Type: "set_field", Field: "ades", Value: "SBSL"},
		},
	})
	if err != nil {
		t.Fatalf("falha ao compilar modificação genérica: %v", err)
	}

	if !modRule.Apply(plan) {
		t.Fatalf("esperava que a regra genérica aplicasse modificações")
	}

	formatted := parser.FormatPlan(plan)
	expectedSnippets := []string{
		"SBRF 1605",
		"/N0450F360 REC UZ10 MUMAG TNA PAPEL BEL",
		"SBSL 0230",
		"PBN/A1B1S2D2",
		"EET/SBBS0045 SBAZ0140",
		"RMK/TCAS RPLV2",
	}
	for _, want := range expectedSnippets {
		if !strings.Contains(formatted, want) {
			t.Errorf("plano formatado não contém %q:\n%s", want, formatted)
		}
	}
}

func TestJSONRuleProviderHotReloadAndConcurrency(t *testing.T) {
	tmpDir := t.TempDir()
	for _, info := range domain.AllCindactas() {
		dir := filepath.Join(tmpDir, strings.ToLower(string(info.FIR)))
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		initial := `{"version":1,"fir":"` + string(info.FIR) + `","exclusions":[],"modifications":[]}`
		if err := os.WriteFile(filepath.Join(dir, "rules.json"), []byte(initial), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	aeroStore, err := rules.NewAerodromeStore(tmpDir)
	if err != nil {
		t.Fatal(err)
	}
	provider, err := rules.NewJSONRuleProvider(tmpDir, aeroStore)
	if err != nil {
		t.Fatalf("falha ao iniciar JSONRuleProvider: %v", err)
	}

	rs1, err := provider.GetRuleSet(domain.FIRSBAZ)
	if err != nil || len(rs1.Exclusions) != 0 {
		t.Fatalf("esperava 0 exclusões iniciais em SBAZ, obtido len=%d err=%v", len(rs1.Exclusions), err)
	}

	// Atualiza rules.json no disco e faz hot-reload sem recriar o provider.
	updated := `{
		"version": 1,
		"fir": "SBAZ",
		"exclusions": [
			{
				"id": "SBAZ-EXC-HOT",
				"order": 1,
				"enabled": true,
				"description": "Exclusão hot-reload: ",
				"conditions": { "all": [{ "field": "adep", "op": "equals", "value": "SBEG" }] }
			}
		],
		"modifications": []
	}`
	if err := os.WriteFile(provider.FilePath(domain.FIRSBAZ), []byte(updated), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := provider.Reload(domain.FIRSBAZ); err != nil {
		t.Fatalf("falha no Reload de SBAZ: %v", err)
	}

	rs2, err := provider.GetRuleSet(domain.FIRSBAZ)
	if err != nil || len(rs2.Exclusions) != 1 || rs2.Exclusions[0].Metadata().ID != "SBAZ-EXC-HOT" {
		t.Fatalf("hot-reload não refletiu a nova regra: %+v err=%v", rs2, err)
	}

	// Acesso concorrente de leitura e reload protegido por sync.RWMutex.
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < 20; j++ {
				if id%2 == 0 {
					_, _ = provider.GetRuleSet(domain.FIRSBAZ)
				} else {
					_ = provider.Reload(domain.FIRSBAZ)
				}
			}
		}(i)
	}
	wg.Wait()
}

func TestInvalidRuleDefinitionsFailFast(t *testing.T) {
	if _, err := rules.CompileExclusionRule(domain.FIRSBRE, rules.RuleDefinition{
		ID:         "BAD-FIELD",
		Enabled:    true,
		Conditions: &rules.ConditionGroup{All: []rules.ConditionNode{{Field: "campo_inexistente", Op: "equals", Value: "X"}}},
	}); err == nil {
		t.Errorf("esperava erro para campo desconhecido")
	}

	if _, err := rules.CompileExclusionRule(domain.FIRSBRE, rules.RuleDefinition{
		ID:         "BAD-REGEX",
		Enabled:    true,
		Conditions: &rules.ConditionGroup{All: []rules.ConditionNode{{Field: "route", Op: "regex", Value: "[invalid"}}},
	}); err == nil {
		t.Errorf("esperava erro para regex inválida")
	}

	if _, err := rules.CompileModificationRule(domain.FIRSBRE, rules.RuleDefinition{
		ID:      "BAD-ACTION",
		Enabled: true,
		Actions: []rules.ActionSpec{{Type: "acao_desconhecida"}},
	}); err == nil {
		t.Errorf("esperava erro para tipo de ação desconhecido")
	}
}
