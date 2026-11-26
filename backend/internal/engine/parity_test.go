package engine_test

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"rpl-v2/internal/domain"
	"rpl-v2/internal/engine"
	"rpl-v2/internal/parser"
	"rpl-v2/internal/rules"
)

func setupTestProcessor(t *testing.T) *engine.Processor {
	t.Helper()
	configDir := filepath.Join("..", "..", "config", "cindactas")
	store, err := rules.NewAerodromeStore(configDir)
	if err != nil {
		t.Fatalf("falha ao carregar aerodromos.txt: %v", err)
	}
	provider, err := rules.NewJSONRuleProvider(configDir, store)
	if err != nil {
		t.Fatalf("falha ao carregar rules.json: %v", err)
	}
	return engine.NewProcessor(provider)
}

func sha256Hex(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}

func readExampleFile(t *testing.T, name string) []byte {
	t.Helper()
	path := filepath.Join("..", "..", "..", "projeto-antigo", "EXEMPLOS", name)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Skipf("arquivo de exemplo real não encontrado em %s: %v", path, err)
	}
	return data
}

func TestParityWithRealCGNAExamples(t *testing.T) {
	proc := setupTestProcessor(t)

	cases := []struct {
		name               string
		fir                domain.FIR
		filename           string
		wantRead           int
		wantRemoved        int
		wantModPlans       int
		wantMods           int
		wantResulting      int
		wantDate           string
		wantCorrectedSHA   string
		wantRemovedSHA     string
		wantStatisticsSHA  string
		wantDetailedSHA    string
		wantInfoSHA        string
		extraCheck         func(t *testing.T, res *domain.ProcessResult)
	}{
		{
			name:              "CINDACTA I - SBBS",
			fir:               domain.FIRSBBS,
			filename:          "RPL_RVSM_SBBS_20261123_175148UTC.txt",
			wantRead:          5419,
			wantRemoved:       1684,
			wantModPlans:      117,
			wantMods:          117,
			wantResulting:     3735,
			wantDate:          "26/11/26",
			wantCorrectedSHA:  "6cfae6143e55f2ec42dc48b5ff41e6ae128eec66b0f6a5ebf2bdbe790c94ab6c",
			wantRemovedSHA:    "447450f353d1ec178c6c88311fe2e6b76833bb99ddc872aa4b172c5b24bdfb0b",
			wantStatisticsSHA: "a1a67322ba03cff6659e7b726aee4e2666a358d0ae913cda2e3b7f20277cdfdb",
			wantDetailedSHA:   "18f01ff6c49b53738ccaaa341943791ef3f181c48610f1e4512e5682cbf91c33",
			wantInfoSHA:       "5df06ee149a9533a5009828d31d4b690d36b3e41628b61c6f6b8545a7fb2e37f",
			extraCheck: func(t *testing.T, res *domain.ProcessResult) {
				// Confirma remoções principais idênticas ao legado.
				assertRuleCount(t, res.ExclusionStats, "SBBS-EXC-ADEP", 51)
				assertRuleCount(t, res.ExclusionStats, "SBBS-EXC-02", 127)
				assertRuleCount(t, res.ExclusionStats, "SBBS-EXC-03", 806)
				assertRuleCount(t, res.ExclusionStats, "SBBS-EXC-04", 649)
				assertRuleCount(t, res.ExclusionStats, "SBBS-EXC-05", 44)
				assertRuleCount(t, res.ExclusionStats, "SBBS-EXC-11", 7)
				assertRuleCount(t, res.ModificationStats, "SBBS-MOD-03", 1)
				// No legado havia 5 falsos positivos em GERTU (120) e 2 em NUXEL (2) que não removiam nenhum EET.
				assertRuleCount(t, res.ModificationStats, "SBBS-MOD-13", 115)
				assertRuleCount(t, res.ModificationStats, "SBBS-MOD-15", 0)
				assertRuleCount(t, res.ModificationStats, "SBBS-MOD-17", 1)
			},
		},
		{
			name:              "CINDACTA II - SBCW",
			fir:               domain.FIRSBCW,
			filename:          "RPL_RVSM_SBCW_20261123_175439UTC.txt",
			wantRead:          4437,
			wantRemoved:       115,
			wantModPlans:      107,
			wantMods:          107,
			wantResulting:     4322,
			wantDate:          "26/11/26",
			wantCorrectedSHA:  "3ada486699dff3dfafa63e39fdc3b8273fb55f66ead1ae0ec41433173c1ae940",
			wantRemovedSHA:    "24bb39006def828d97b275c93e75c9233f9b4a2a8001fc63f8c5763a91e89a35",
			wantStatisticsSHA: "7e8e4a518e31ca1543ff649c66aa9000353bd7a629d5ddbb8a0e65ce7af3c2f3",
			wantDetailedSHA:   "ce62ed3a90e464d288b26087011651fd47529b79bfe102cef8662f72aebc8af0",
			wantInfoSHA:       "830a81449adcbd19950973c479750892b0de619d324aad87671f75a532f012d1",
			extraCheck: func(t *testing.T, res *domain.ProcessResult) {
				assertRuleCount(t, res.ExclusionStats, "SBCW-EXC-01", 115)
				// Valida que os índices/descrições de SBCW estão alinhados (inclusive a regra 28 SBFL->SBCH USTUN).
				if len(res.ModificationStats) != 28 {
					t.Fatalf("esperado 28 regras de modificação em SBCW, obtido %d", len(res.ModificationStats))
				}
				assertRuleCount(t, res.ModificationStats, "SBCW-MOD-02", 1)
				assertRuleCount(t, res.ModificationStats, "SBCW-MOD-03", 41)
				assertRuleCount(t, res.ModificationStats, "SBCW-MOD-07", 10)
				// Os 22 planos SBGL->SBRF restantes só possuem EET/SBRE0028 (sem SBBS), logo não são falsamente contabilizados.
				assertRuleCount(t, res.ModificationStats, "SBCW-MOD-09", 0)
				assertRuleCount(t, res.ModificationStats, "SBCW-MOD-14", 25)
				assertRuleCount(t, res.ModificationStats, "SBCW-MOD-25", 2)
				assertRuleCount(t, res.ModificationStats, "SBCW-MOD-26", 16)
				assertRuleCount(t, res.ModificationStats, "SBCW-MOD-28", 3)
			},
		},
		{
			name:              "CINDACTA III - SBRE",
			fir:               domain.FIRSBRE,
			filename:          "RPL_RVSM_SBRE_20261123_181422UTC.txt",
			wantRead:          1769,
			wantRemoved:       29,
			wantModPlans:      208,
			wantMods:          249,
			wantResulting:     1740,
			wantDate:          "26/11/26",
			wantCorrectedSHA:  "e914792dd65730874ca030df1be74d864b0ddd70a0048b2d51f507fd73f648a0",
			wantRemovedSHA:    "25e1949590a1a4332fee049031f68e09764c33483e148195cf8800c129b86eba",
			wantStatisticsSHA: "b36a7011cf5610b0525cb9b069f833e05565c1ed65705c7b7e348502c3a9286b",
			wantDetailedSHA:   "0edc4d3465428c666b0d00b6dc639f786a995cc5c9df4174133a9f23da415da0",
			wantInfoSHA:       "7f694dc6c96808f6f2af9da46b970f70acfe688b149573302788db9e8ea2c764",
			extraCheck: func(t *testing.T, res *domain.ProcessResult) {
				assertRuleCount(t, res.ExclusionStats, "SBRE-EXC-ADEP", 26)
				assertRuleCount(t, res.ExclusionStats, "SBRE-EXC-05", 3)
				assertRuleCount(t, res.ModificationStats, "SBRE-MOD-04", 15)
				assertRuleCount(t, res.ModificationStats, "SBRE-MOD-05", 2)
				assertRuleCount(t, res.ModificationStats, "SBRE-MOD-08", 41)
				assertRuleCount(t, res.ModificationStats, "SBRE-MOD-09", 27)
				// Com múltiplas modificações, os 41 planos SBFZ->SBGL (MOD-08) também recebem UN857 MOLSU (109 + 41 = 150).
				assertRuleCount(t, res.ModificationStats, "SBRE-MOD-19", 150)
				assertRuleCount(t, res.ModificationStats, "SBRE-MOD-28", 3)

				// Verifica que o bug legado em SBIL + OPTEB foi corrigido e a coordenada realmente entrou no CORRIGIDO.
				if !strings.Contains(res.CorrectedContent, "1724S04158W DCT OPTEB") {
					t.Errorf("esperava coordenada 1724S04158W DCT antes de OPTEB nos planos SBIL de SBRE")
				}
			},
		},
		{
			name:              "CINDACTA IV - SBAZ",
			fir:               domain.FIRSBAZ,
			filename:          "RPL_RVSM_SBAZ_20261123_175421UTC.txt",
			wantRead:          847,
			wantRemoved:       0,
			wantModPlans:      2,
			wantMods:          2,
			wantResulting:     847,
			wantDate:          "26/11/26",
			wantCorrectedSHA:  "1ac301676a923e86d556a55f1010bc972347f967cc06d83d10f86e1c3290e3db",
			wantRemovedSHA:    "0ad3c509bbb055b19b2970e20f2808d58c4eb55325760e295a7c5f7f0a306de2",
			wantStatisticsSHA: "8a68561effecc08eae61e93b04f4cd673ef754ed284b072d215818512038af3b",
			wantDetailedSHA:   "5ff9c268a313ab53b28b66b5a07d802e9aa589465398940a833d3ce52546dcb7",
			wantInfoSHA:       "245e07b2bb79bfd1601bf832ffb51a9f7a3636069d1139aa49c304c8091f86c9",
			extraCheck: func(t *testing.T, res *domain.ProcessResult) {
				assertRuleCount(t, res.ModificationStats, "SBAZ-MOD-02", 2)
				if !strings.Contains(res.CorrectedContent, "PAPEL 0441S04243W GILMU") {
					t.Errorf("esperava coordenada 0441S04243W inserida entre PAPEL e GILMU")
				}
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			raw := readExampleFile(t, tc.filename)
			res, err := proc.Process(raw, tc.fir)
			if err != nil {
				t.Fatalf("erro inesperado ao processar %s: %v", tc.filename, err)
			}

			if res.Info.FIR != tc.fir {
				t.Errorf("FIR = %s, esperado %s", res.Info.FIR, tc.fir)
			}
			if res.Info.Date != tc.wantDate {
				t.Errorf("Date = %s, esperado %s", res.Info.Date, tc.wantDate)
			}
			if res.Info.TotalRead != tc.wantRead {
				t.Errorf("TotalRead = %d, esperado %d", res.Info.TotalRead, tc.wantRead)
			}
			if res.Info.TotalRemoved != tc.wantRemoved {
				t.Errorf("TotalRemoved = %d, esperado %d", res.Info.TotalRemoved, tc.wantRemoved)
			}
			if res.Info.TotalModifiedPlans != tc.wantModPlans {
				t.Errorf("TotalModifiedPlans = %d, esperado %d", res.Info.TotalModifiedPlans, tc.wantModPlans)
			}
			if res.Info.TotalModifications != tc.wantMods {
				t.Errorf("TotalModifications = %d, esperado %d", res.Info.TotalModifications, tc.wantMods)
			}
			if res.Info.TotalResulting != tc.wantResulting {
				t.Errorf("TotalResulting = %d, esperado %d", res.Info.TotalResulting, tc.wantResulting)
			}

			// Paridade criptográfica byte a byte com o baseline pré-migração (variação ZERO).
			if got := sha256Hex(res.CorrectedContent); got != tc.wantCorrectedSHA {
				t.Errorf("_CORRIGIDO.txt SHA256 = %s, esperado %s", got, tc.wantCorrectedSHA)
			}
			if got := sha256Hex(res.RemovedContent); got != tc.wantRemovedSHA {
				t.Errorf("_REMOVIDOS.txt SHA256 = %s, esperado %s", got, tc.wantRemovedSHA)
			}
			if got := sha256Hex(res.StatisticsContent); got != tc.wantStatisticsSHA {
				t.Errorf("_ESTATISTICA.txt SHA256 = %s, esperado %s", got, tc.wantStatisticsSHA)
			}
			if got := sha256Hex(res.DetailedContent); got != tc.wantDetailedSHA {
				t.Errorf("_DETALHADO.txt SHA256 = %s, esperado %s", got, tc.wantDetailedSHA)
			}
			if got := sha256Hex(res.InfoContent); got != tc.wantInfoSHA {
				t.Errorf("_INFO SHA256 = %s, esperado %s", got, tc.wantInfoSHA)
			}

			assertOutputFilesInvariant(t, res)
			if tc.extraCheck != nil {
				tc.extraCheck(t, res)
			}
		})
	}
}

func TestHeaderValidationAndFIRMismatch(t *testing.T) {
	proc := setupTestProcessor(t)

	// 1. Arquivo de SBBS enviado na rota de SBRE deve retornar erro de FIR incorreta.
	sbbsRaw := readExampleFile(t, "RPL_RVSM_SBBS_20261123_175148UTC.txt")
	_, err := proc.Process(sbbsRaw, domain.FIRSBRE)
	var mismatch *parser.FIRMismatchError
	if !errors.As(err, &mismatch) {
		t.Fatalf("esperado FIRMismatchError, obtido: %v", err)
	}
	if mismatch.FileFIR != domain.FIRSBBS || mismatch.ExpectedFIR != domain.FIRSBRE {
		t.Fatalf("FIRMismatchError incorreto: %+v", mismatch)
	}

	// 2. Arquivo inválido sem cabeçalho RPL RVSM.
	_, err = proc.Process([]byte("arquivo qualquer sem cabecalho\n"), domain.FIRSBRE)
	if !errors.Is(err, parser.ErrInvalidRPLFile) {
		t.Fatalf("esperado ErrInvalidRPLFile, obtido: %v", err)
	}

	// 3. Reprocessar o arquivo _CORRIGIDO.txt deve gerar aviso sem falhar.
	sbazRaw := readExampleFile(t, "RPL_RVSM_SBAZ_20261123_175421UTC.txt")
	first, err := proc.Process(sbazRaw, domain.FIRSBAZ)
	if err != nil {
		t.Fatalf("erro no primeiro processamento: %v", err)
	}
	second, err := proc.Process([]byte(first.CorrectedContent), domain.FIRSBAZ)
	if err != nil {
		t.Fatalf("erro no reprocessamento: %v", err)
	}
	if second.Info.ReprocessedWarning == "" {
		t.Errorf("esperava aviso de reprocessamento no segundo processamento")
	}
	if second.Info.TotalRead != first.Info.TotalResulting {
		t.Errorf("esperava ler %d planos no reprocessamento, leu %d", first.Info.TotalResulting, second.Info.TotalRead)
	}
}

func assertRuleCount(t *testing.T, stats []domain.RuleStat, ruleID string, want int) {
	t.Helper()
	for _, s := range stats {
		if s.Rule.ID == ruleID {
			if s.Count != want {
				t.Errorf("regra %s (%s): count = %d, esperado %d", ruleID, s.Rule.Description, s.Count, want)
			}
			return
		}
	}
	t.Errorf("regra %s não encontrada nas estatísticas", ruleID)
}

func assertOutputFilesInvariant(t *testing.T, res *domain.ProcessResult) {
	t.Helper()

	// 1. Contagem exata de planos nos arquivos CORRIGIDO e REMOVIDOS.
	corrPlans := countPlanHeaders(res.CorrectedContent)
	if corrPlans != res.Info.TotalResulting {
		t.Errorf("_CORRIGIDO.txt tem %d planos, esperado %d", corrPlans, res.Info.TotalResulting)
	}
	remvPlans := countPlanHeaders(res.RemovedContent)
	if remvPlans != res.Info.TotalRemoved {
		t.Errorf("_REMOVIDOS.txt tem %d planos, esperado %d", remvPlans, res.Info.TotalRemoved)
	}

	// 2. Banner de correção automática presente nos dois arquivos.
	if !strings.Contains(res.CorrectedContent, parser.AutoCorrectedBanner) {
		t.Errorf("_CORRIGIDO.txt sem banner CORRIGIDO AUTOMATICAMENTE")
	}
	if !strings.Contains(res.RemovedContent, parser.AutoCorrectedBanner) {
		t.Errorf("_REMOVIDOS.txt sem banner CORRIGIDO AUTOMATICAMENTE")
	}

	// 3. Soma das contagens por matrícula em cada regra bate com o total da regra (garante correção do bug PBN/estado='F').
	sumExc := 0
	for _, s := range res.ExclusionStats {
		sumExc += s.Count
		csSum := 0
		for _, c := range s.CallsignCounts {
			csSum += c
		}
		if csSum != s.Count {
			t.Errorf("inconsistência em %s: count=%d, soma por matrícula=%d", s.Rule.ID, s.Count, csSum)
		}
	}
	if sumExc != res.Info.TotalRemoved {
		t.Errorf("soma das exclusões=%d difere de TotalRemoved=%d", sumExc, res.Info.TotalRemoved)
	}

	sumMod := 0
	for _, s := range res.ModificationStats {
		sumMod += s.Count
		csSum := 0
		for _, c := range s.CallsignCounts {
			csSum += c
		}
		if csSum != s.Count {
			t.Errorf("inconsistência em %s: count=%d, soma por matrícula=%d", s.Rule.ID, s.Count, csSum)
		}
	}
	if sumMod != res.Info.TotalModifications {
		t.Errorf("soma das modificações=%d difere de TotalModifications=%d", sumMod, res.Info.TotalModifications)
	}

	// 4. Seção final do _DETALHADO.txt soma exatamente TotalResulting (garante correção do bug rplarray).
	marker := "-----------------INDICATIVOS PROCESSADOS COM SUA RESPECTIVA QUANTIDADE:\n"
	idx := strings.Index(res.DetailedContent, marker)
	if idx < 0 {
		t.Fatalf("_DETALHADO.txt sem seção de indicativos processados")
	}
	tail := strings.TrimSpace(res.DetailedContent[idx+len(marker):])
	lines := strings.Split(tail, "\n")
	sumTail := 0
	for _, line := range lines {
		if strings.HasPrefix(line, "Total de Planos no RPL: ") {
			continue
		}
		parts := strings.Split(line, " - ")
		if len(parts) == 2 {
			numStr := strings.TrimSuffix(parts[1], " planos")
			n, err := strconv.Atoi(numStr)
			if err != nil {
				t.Fatalf("erro ao parsear linha do detalhado %q: %v", line, err)
			}
			sumTail += n
		}
	}
	if sumTail != res.Info.TotalResulting {
		t.Errorf("soma de indicativos processados no _DETALHADO.txt = %d, esperado %d", sumTail, res.Info.TotalResulting)
	}
}

func countPlanHeaders(content string) int {
	count := 0
	for _, line := range strings.Split(content, "\n") {
		if strings.HasPrefix(line, "#") {
			count++
		}
	}
	return count
}
