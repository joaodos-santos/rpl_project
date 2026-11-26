package engine_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"rpl-v2/internal/domain"
	"rpl-v2/internal/engine"
	"rpl-v2/internal/rules"
)

func makeSyntheticRPL(fir string, blocks ...string) []byte {
	var b strings.Builder
	b.WriteString("@     * ------------------------ *\r\n")
	b.WriteString("@        RPL RVSM " + fir + " - 26/11/26\r\n")
	b.WriteString("@     * ------------------------ *\r\n")
	b.WriteString("@\r\n\r\n")
	for _, blk := range blocks {
		b.WriteString(strings.TrimSpace(blk))
		b.WriteString("\r\n")
	}
	return []byte(b.String())
}

func TestBugFixesSBRE(t *testing.T) {
	proc := setupTestProcessor(t)

	// 1. OPMIG (corrigido) deve ser removido; OPIMG não deve ser removido.
	// 2. SBIL + OPTEB deve realmente inserir 1724S04158W DCT antes de OPTEB.
	// 3. SBFZ->SBSV sem UZ19, SNLN->SBCF sem IFR e SBRF->SBBE sem MUMAG/PAPEL não devem gerar panic.
	raw := makeSyntheticRPL("SBRE",
		`#C 261126 GOL1001 1234567 261126 021226 IS B738/M SW/C SBRF 1200
/N0450F350 OPMIG UZ21 REC
SBGR 0300 C/ EQPT/SDFG PBN/A1B1C1D1S1S2 OPR/GOL
@`,
		`#C 261126 GOL1002 1234567 261126 021226 IS B738/M SW/C SBRF 1210
/N0450F350 OPIMG UZ21 REC
SBGR 0300 C/ EQPT/SDFG PBN/A1B1C1D1O2S2 OPR/GOL
@`,
		`#C 261126 AZU2001 1234567 261126 021226 IS E295/M SW/C SBIL 1300
/N0430F340 DCT OPTEB UZ10
SBGR 0200 C/ EQPT/SDFG PBN/A1B1C1D1S1S2 OPR/AZUL
@`,
		`#C 261126 TAM3001 1234567 261126 021226 IS A320/M SW/C SBFZ 1400
/N0450F360 UGEPO UZ22 FROTI
SBSV 0130 C/ EQPT/SDFG PBN/A1B1O2S2 OPR/TAM
@`,
		`#C 261126 ACN4001 1234567 261126 021226 IS C208/L S/C SNLN 1500
/N0155F090 VFR DCT
SBCF 0110 C/ EQPT/SDFG PBN/B2O2S1 OPR/ACN
@`,
		`#C 261126 AZU5001 1234567 261126 021226 IS A320/M SW/C SBRF 1600
/N0450F360 REC UZ10 BEL
SBBE 0230 C/ EQPT/SDFG PBN/A1B1O2S2 OPR/AZUL
@`,
	)

	res, err := proc.Process(raw, domain.FIRSBRE)
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if res.Info.TotalRemoved != 1 {
		t.Fatalf("esperado 1 plano removido (OPMIG), obtido %d", res.Info.TotalRemoved)
	}
	assertRuleCount(t, res.ExclusionStats, "SBRE-EXC-04", 1)
	if !strings.Contains(res.RemovedContent, "GOL1001") {
		t.Errorf("GOL1001 (OPMIG) deveria estar em _REMOVIDOS.txt")
	}
	if !strings.Contains(res.CorrectedContent, "GOL1002") {
		t.Errorf("GOL1002 (OPIMG) deveria permanecer em _CORRIGIDO.txt")
	}
	if !strings.Contains(res.CorrectedContent, "/N0430F340 1724S04158W DCT OPTEB UZ10") {
		t.Errorf("SBIL+OPTEB não inseriu coordenada corretamente:\n%s", res.CorrectedContent)
	}
	// AZU2001 teve PBN S1 removido (S2 prevalece) E regra SBRE-MOD-05 aplicada: deve continuar aparecendo no _DETALHADO.txt!
	if !strings.Contains(res.CorrectedContent, "PBN/A1B1C1D1S2") {
		t.Errorf("esperava normalização de PBN removendo S1 quando S2 está presente")
	}
	if !strings.Contains(res.DetailedContent, "AZU2001 - 1 planos") {
		t.Errorf("AZU2001 deveria constar no _DETALHADO.txt mesmo com alteração de PBN")
	}
}

func TestBugFixesSBCWAndMultipleModifications(t *testing.T) {
	proc := setupTestProcessor(t)

	// 1. UZ65 ANSOK (sem EDMOX) deve inserir ESILO (bug de operador booleano corrigido).
	// 2. SBCG sem UZ42 com ZARES não deve disparar SBCW-MOD-03; com UZ42 e ZARES deve trocar ZARES->NEVKU e remover EET/SBCW mantendo EET/SBBS.
	// 3. Múltiplas modificações no mesmo plano: ADEP SBCG, ADES SBSP, rota com UZ65 ANSOK, UZ42 ZARES e UTLOT -> 3 regras no mesmo plano!
	// 4. UKBEV e SBCF->SBSP removidos corretamente.
	raw := makeSyntheticRPL("SBCW",
		`#C 261126 AZU1111 1234567 261126 021226 IS E295/M SW/C SBCG 1200
/N0440F370 UZ65 ANSOK UZ42 ZARES UTLOT
SBSP 0130 C/ EQPT/SDFG PBN/B1C1D1O1S2 EET/SBCW0010 SBBS0040
@`,
		`#C 261126 AZU2222 1234567 261126 021226 IS E295/M SW/C SBCG 1300
/N0440F370 ENROD ZARES
SBGR 0130 C/ EQPT/SDFG PBN/B1C1D1O1S2 EET/SBBS0040
@`,
		`#C 261126 GOL3333 1234567 261126 021226 IS B738/M SW/C SBFL 1400
/N0440F350 UKBEV1A UZ10
SBGR 0100 C/ EQPT/SDFG PBN/B1O1S2
@`,
		`#C 261126 TAM4444 1234567 261126 021226 IS A320/M SW/C SBCF 1500
/N0440F350 DCT TESTE
SBSP 0100 C/ EQPT/SDFG PBN/B1O1S2
@`,
	)

	res, err := proc.Process(raw, domain.FIRSBCW)
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if res.Info.TotalRemoved != 2 {
		t.Fatalf("esperado 2 removidos (UKBEV e SBCF->SBSP), obtido %d", res.Info.TotalRemoved)
	}
	assertRuleCount(t, res.ExclusionStats, "SBCW-EXC-02", 1)
	assertRuleCount(t, res.ExclusionStats, "SBCW-EXC-05", 1)

	// AZU1111 deve ter sofrido 3 modificações no mesmo plano!
	if res.Info.TotalModifiedPlans != 1 {
		t.Errorf("esperado TotalModifiedPlans = 1, obtido %d", res.Info.TotalModifiedPlans)
	}
	if res.Info.TotalModifications != 3 {
		t.Errorf("esperado TotalModifications = 3 (múltiplas modificações), obtido %d", res.Info.TotalModifications)
	}
	assertRuleCount(t, res.ModificationStats, "SBCW-MOD-01", 1) // UZ65 ESILO ANSOK
	assertRuleCount(t, res.ModificationStats, "SBCW-MOD-03", 1) // UZ42 ZARES -> NEVKU + remove EET/SBCW
	assertRuleCount(t, res.ModificationStats, "SBCW-MOD-26", 1) // UTLOT -> PAKAT

	if !strings.Contains(res.CorrectedContent, "/N0440F370 UZ65 ESILO ANSOK UZ42 NEVKU PAKAT") {
		t.Errorf("rota de múltiplas modificações incorreta:\n%s", res.CorrectedContent)
	}
	if !strings.Contains(res.CorrectedContent, "EET/SBBS0040") || strings.Contains(res.CorrectedContent, "SBCW0010") {
		t.Errorf("EET de AZU1111 deveria remover SBCW0010 e manter EET/SBBS0040:\n%s", res.CorrectedContent)
	}
	// AZU2222 (sem UZ42) não deve ter ZARES substituído.
	if !strings.Contains(res.CorrectedContent, "/N0440F370 ENROD ZARES") {
		t.Errorf("AZU2222 sem UZ42 não deveria ter sido modificado")
	}
}

func TestInsertEETWithoutPreviousEETPreservesADES(t *testing.T) {
	proc := setupTestProcessor(t)

	raw := makeSyntheticRPL("SBAZ",
		`#C 261126 GOL9001 1234567 261126 021226 IS B738/M SW/C SBRB 1200
/N0450F370 VURUP Z84 PAPEL GILMU
SBBR 0300 C/ EQPT/SDFG PBN/A1B1O2S2 OPR/GOL
@`,
	)

	res, err := proc.Process(raw, domain.FIRSBAZ)
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	// Todas as 4 regras de SBAZ devem atuar juntas nesse único plano!
	if res.Info.TotalModifiedPlans != 1 || res.Info.TotalModifications != 4 {
		t.Fatalf("esperado 1 plano com 4 modificações, obtido planos=%d mods=%d", res.Info.TotalModifiedPlans, res.Info.TotalModifications)
	}
	if !strings.Contains(res.CorrectedContent, "/N0450F370 0316S04213W VURUP PAPEL 0441S04243W GILMU") {
		t.Errorf("rota SBAZ incorreta:\n%s", res.CorrectedContent)
	}
	if !strings.Contains(res.CorrectedContent, "SBBR 0300 C/ EQPT/SDFG PBN/A1B1O2S2 OPR/GOL EET/SBBS0202") {
		t.Errorf("ADES SBBR deveria ser preservado e EET/SBBS0202 anexado ao final:\n%s", res.CorrectedContent)
	}
}

func TestAerodromeHotReloadReplacement(t *testing.T) {
	tmpDir := t.TempDir()
	for _, fir := range []string{"sbbs", "sbre"} {
		dir := filepath.Join(tmpDir, fir)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "aerodromos.txt"), []byte("SBBR\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	store, err := rules.NewAerodromeStore(tmpDir)
	if err != nil {
		t.Fatalf("falha ao criar store: %v", err)
	}
	provider, err := rules.NewJSONRuleProvider(filepath.Join("..", "..", "config", "cindactas"), store)
	if err != nil {
		t.Fatalf("falha ao criar JSONRuleProvider: %v", err)
	}
	proc := engine.NewProcessor(provider)

	raw := makeSyntheticRPL("SBBS",
		`#C 261126 AZU7001 1234567 261126 021226 IS A320/M SW/C SBGO 1200
/N0440F340 DCT TESTE
SBBR 0030 C/ EQPT/SDFG PBN/A1B1O2S2
@`,
	)

	// Antes da atualização, SBGO não está em aerodromos.txt -> deve ser removido.
	res1, err := proc.Process(raw, domain.FIRSBBS)
	if err != nil {
		t.Fatal(err)
	}
	if res1.Info.TotalRemoved != 1 {
		t.Fatalf("esperava SBGO removido antes do reload, obtido %d", res1.Info.TotalRemoved)
	}

	// Rejeita arquivo com código inválido.
	if _, err := store.Replace(domain.FIRSBBS, []byte("CODIGO_INVALIDO\n")); err == nil {
		t.Fatalf("esperava erro ao substituir aerodromos.txt com ICAO inválido")
	}

	// Substitui aerodromos.txt incluindo SBGO -> deve gravar no disco e aplicar imediatamente.
	meta, err := store.Replace(domain.FIRSBBS, []byte("sbbr\nsbgo\n\n"))
	if err != nil {
		t.Fatalf("erro ao substituir aerodromos.txt: %v", err)
	}
	if meta.Count != 2 {
		t.Fatalf("esperado 2 aeródromos, obtido %d", meta.Count)
	}

	diskContent, err := os.ReadFile(filepath.Join(tmpDir, "sbbs", "aerodromos.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if string(diskContent) != "SBBR\nSBGO\n" {
		t.Errorf("conteúdo gravado no disco inesperado: %q", string(diskContent))
	}

	res2, err := proc.Process(raw, domain.FIRSBBS)
	if err != nil {
		t.Fatal(err)
	}
	if res2.Info.TotalRemoved != 0 || res2.Info.TotalResulting != 1 {
		t.Fatalf("após reload, SBGO deveria ser aceito; removidos=%d resultantes=%d", res2.Info.TotalRemoved, res2.Info.TotalResulting)
	}
}

func TestUnifiedAerodromeRuleAcrossAllCindactas(t *testing.T) {
	// Diretório inicialmente vazio: nenhuma FIR tem aerodromos.txt -> servidor sobe normalmente
	// e executa apenas as regras manuais para qualquer FIR (inclusive SBCW e SBAZ).
	tmpDir := t.TempDir()
	store, err := rules.NewAerodromeStore(tmpDir)
	if err != nil {
		t.Fatalf("NewAerodromeStore não deveria falhar sem aerodromos.txt: %v", err)
	}
	provider, err := rules.NewJSONRuleProvider(filepath.Join("..", "..", "config", "cindactas"), store)
	if err != nil {
		t.Fatalf("falha ao criar JSONRuleProvider: %v", err)
	}
	proc := engine.NewProcessor(provider)

	// Em SBCW:
	// - Plano 1: ADEP SBNM (com MOXAP -> KEKAR)
	// - Plano 2: ADEP SBGO -> SBGR (regra manual SBCW-EXC-08)
	// - Plano 3: ADEP SXXX (fora de qualquer lista futura de aeródromos)
	rawSBCW := makeSyntheticRPL("SBCW",
		`#C 261126 AZU1001 1234567 261126 021226 IS E295/M SW/C SBNM 1200
/N0440F340 MOXAP UZ10
SBFL 0100 C/ EQPT/SDFG PBN/A1B1O2S2
@`,
		`#C 261126 GOL1002 1234567 261126 021226 IS B738/M SW/C SBGO 1300
/N0440F350 DCT TESTE
SBGR 0110 C/ EQPT/SDFG PBN/A1B1O2S2
@`,
		`#C 261126 TAM1003 1234567 261126 021226 IS A320/M SW/C SXXX 1400
/N0440F350 DCT TESTE
SBCT 0100 C/ EQPT/SDFG PBN/A1B1O2S2
@`,
	)

	// 1) SEM aerodromos.txt para SBCW: pula filtro de ADEP; apenas SBGO->SBGR é removido pela regra manual.
	resBefore, err := proc.Process(rawSBCW, domain.FIRSBCW)
	if err != nil {
		t.Fatalf("erro sem aerodromos.txt em SBCW: %v", err)
	}
	if resBefore.Info.TotalRemoved != 1 || resBefore.Info.TotalResulting != 2 {
		t.Fatalf("sem aerodromos.txt esperava 1 removido e 2 resultantes, obtido rem=%d res=%d", resBefore.Info.TotalRemoved, resBefore.Info.TotalResulting)
	}
	assertRuleCount(t, resBefore.ExclusionStats, "SBCW-EXC-08", 1)

	// 2) Envia aerodromos.txt para SBCW (contendo SBNM e SBGO, mas NÃO SXXX):
	//    - SXXX passa a ser removido imediatamente pela regra unificada SBCW-EXC-ADEP (1ª regra)
	//    - SBGO está na lista, mas continua sendo avaliado e removido pela regra manual SBCW-EXC-08!
	//    - SBNM está na lista e continua recebendo a modificação MOXAP -> KEKAR!
	if _, err := store.Replace(domain.FIRSBCW, []byte("SBNM\nSBGO\n")); err != nil {
		t.Fatalf("erro ao cadastrar aerodromos.txt para SBCW: %v", err)
	}

	resAfter, err := proc.Process(rawSBCW, domain.FIRSBCW)
	if err != nil {
		t.Fatalf("erro com aerodromos.txt em SBCW: %v", err)
	}
	if resAfter.Info.TotalRemoved != 2 || resAfter.Info.TotalResulting != 1 {
		t.Fatalf("com aerodromos.txt esperava 2 removidos e 1 resultante, obtido rem=%d res=%d", resAfter.Info.TotalRemoved, resAfter.Info.TotalResulting)
	}
	if resAfter.ExclusionStats[0].Rule.ID != "SBCW-EXC-ADEP" {
		t.Fatalf("regra unificada de aeródromos deveria ser a 1ª exclusão, obtido %s", resAfter.ExclusionStats[0].Rule.ID)
	}
	assertRuleCount(t, resAfter.ExclusionStats, "SBCW-EXC-ADEP", 1)
	assertRuleCount(t, resAfter.ExclusionStats, "SBCW-EXC-08", 1)
	assertRuleCount(t, resAfter.ModificationStats, "SBCW-MOD-02", 1)

	// 3) Mesmo comportamento dinâmico para SBAZ (que antes não tinha nenhuma regra de exclusão).
	rawSBAZ := makeSyntheticRPL("SBAZ",
		`#C 261126 AZU3001 1234567 261126 021226 IS E295/M SW/C SBEG 1200
/N0440F340 VURUP
SBBE 0200 C/ EQPT/SDFG PBN/A1B1O2S2
@`,
		`#C 261126 TAM3002 1234567 261126 021226 IS A320/M SW/C SBGR 1300
/N0440F350 DCT TESTE
SBEG 0300 C/ EQPT/SDFG PBN/A1B1O2S2
@`,
	)

	resAZNoFile, err := proc.Process(rawSBAZ, domain.FIRSBAZ)
	if err != nil {
		t.Fatal(err)
	}
	if resAZNoFile.Info.TotalRemoved != 0 {
		t.Fatalf("SBAZ sem aerodromos.txt não deveria remover planos, removeu %d", resAZNoFile.Info.TotalRemoved)
	}

	if _, err := store.Replace(domain.FIRSBAZ, []byte("SBEG\n")); err != nil {
		t.Fatal(err)
	}
	resAZWithFile, err := proc.Process(rawSBAZ, domain.FIRSBAZ)
	if err != nil {
		t.Fatal(err)
	}
	if resAZWithFile.Info.TotalRemoved != 1 || resAZWithFile.Info.TotalResulting != 1 {
		t.Fatalf("SBAZ com aerodromos.txt deveria remover SBGR e manter SBEG; rem=%d res=%d", resAZWithFile.Info.TotalRemoved, resAZWithFile.Info.TotalResulting)
	}
	assertRuleCount(t, resAZWithFile.ExclusionStats, "SBAZ-EXC-ADEP", 1)
	assertRuleCount(t, resAZWithFile.ModificationStats, "SBAZ-MOD-01", 1)
}
