package api_test

import (
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"rpl-v2/internal/api"
	"rpl-v2/internal/cgna"
	"rpl-v2/internal/engine"
	"rpl-v2/internal/rules"
	"rpl-v2/internal/storage"
)

func setupTestAPI(t *testing.T) (*httptest.Server, string) {
	t.Helper()
	configDir := filepath.Join(t.TempDir(), "cindactas")
	tempJobsDir := filepath.Join(t.TempDir(), "temp-jobs")
	detalhadosDir := filepath.Join(t.TempDir(), "detalhados")

	for _, fir := range []string{"sbbs", "sbre"} {
		dir := filepath.Join(configDir, fir)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "aerodromos.txt"), []byte("SBRF\nSBBR\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	aeroStore, err := rules.NewAerodromeStore(configDir)
	if err != nil {
		t.Fatal(err)
	}
	provider, err := rules.NewJSONRuleProvider(filepath.Join("..", "..", "config", "cindactas"), aeroStore)
	if err != nil {
		t.Fatal(err)
	}
	proc := engine.NewProcessor(provider)
	fileStore, err := storage.NewFileStorage(tempJobsDir, detalhadosDir)
	if err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(configDir, "wiki.md"), []byte("## 1 — Teste Wiki\n\n1. Passo inicial.\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	srv := api.NewServer(proc, provider, aeroStore, fileStore, cgna.NewClient("http://127.0.0.1:1"), filepath.Join(configDir, "wiki.md"))
	ts := httptest.NewServer(srv.Routes())
	t.Cleanup(ts.Close)
	return ts, configDir
}

func postMultipart(t *testing.T, url, filename string, content []byte, fields map[string]string) *http.Response {
	t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	if filename != "" {
		part, err := w.CreateFormFile("file", filename)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := part.Write(content); err != nil {
			t.Fatal(err)
		}
	}
	for k, v := range fields {
		if err := w.WriteField(k, v); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}

	req, err := http.NewRequest(http.MethodPost, url, &buf)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", w.FormDataContentType())
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	return resp
}

func TestValidateEndpointAllCases(t *testing.T) {
	ts, _ := setupTestAPI(t)

	validSample := []byte("@     * ------------------------ *\r\n" +
		"@        RPL RVSM SBRE - 15/01/20\r\n" + // Data antiga deve ser aceita normalmente!
		"@     * ------------------------ *\r\n@\r\n\r\n" +
		"#C 261126 AZU1001 1234567 261126 021226 IS A320/M SW/C SBRF 1200\r\n" +
		"/N0450F360 DCT MUMAG PAPEL\r\n" +
		"SBBE 0230 C/ EQPT/SDFG PBN/A1B1O2S2\r\n@\r\n")

	// 1. Arquivo válido (independentemente da data).
	resp := postMultipart(t, ts.URL+"/api/v1/cindactas/SBRE/validate", "RPL_SBRE.txt", validSample, nil)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		t.Fatalf("esperava 200 em /validate, obtido %d: %s", resp.StatusCode, string(b))
	}
	var valOK struct {
		Valid      bool   `json:"valid"`
		FIR        string `json:"fir"`
		Date       string `json:"date"`
		TotalPlans int    `json:"totalPlans"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&valOK); err != nil {
		t.Fatal(err)
	}
	if !valOK.Valid || valOK.FIR != "SBRE" || valOK.Date != "15/01/20" || valOK.TotalPlans != 1 {
		t.Fatalf("resposta inesperada de /validate: %+v", valOK)
	}

	// 2. Extensão inválida (.csv).
	rExt := postMultipart(t, ts.URL+"/api/v1/cindactas/SBRE/validate", "arquivo.csv", validSample, nil)
	rExt.Body.Close()
	if rExt.StatusCode != http.StatusBadRequest {
		t.Errorf("esperava 400 para extensão não-.txt, obtido %d", rExt.StatusCode)
	}

	// 3. Arquivo vazio.
	rEmpty := postMultipart(t, ts.URL+"/api/v1/cindactas/SBRE/validate", "vazio.txt", []byte("   \n"), nil)
	rEmpty.Body.Close()
	if rEmpty.StatusCode != http.StatusUnprocessableEntity {
		t.Errorf("esperava 422 para arquivo vazio, obtido %d", rEmpty.StatusCode)
	}

	// 4. Cabeçalho inválido.
	rBadHdr := postMultipart(t, ts.URL+"/api/v1/cindactas/SBRE/validate", "invalido.txt", []byte("texto qualquer\n"), nil)
	rBadHdr.Body.Close()
	if rBadHdr.StatusCode != http.StatusUnprocessableEntity {
		t.Errorf("esperava 422 para cabeçalho inválido, obtido %d", rBadHdr.StatusCode)
	}

	// 5. FIR incompatível (SBRE enviado em SBBS).
	rMismatch := postMultipart(t, ts.URL+"/api/v1/cindactas/SBBS/validate", "RPL_SBRE.txt", validSample, nil)
	rMismatch.Body.Close()
	if rMismatch.StatusCode != http.StatusUnprocessableEntity {
		t.Errorf("esperava 422 para FIR incompatível, obtido %d", rMismatch.StatusCode)
	}

	// 6. Arquivo já processado anteriormente (CORRIGIDO AUTOMATICAMENTE).
	alreadyProcessed := []byte("@     * ------------------------ *\r\n" +
		"@        RPL RVSM SBRE - 26/11/26\r\n" +
		"@     * ------------------------ *\r\n" +
		"@----!!!!!!!----CORRIGIDO AUTOMATICAMENTE----!!!!!!!----\r\n" +
		"#C 261126 AZU1001 1234567 261126 021226 IS A320/M SW/C SBRF 1200\r\n" +
		"/N0450F360 MUMAG TNA PAPEL\r\n" +
		"SBBE 0230 C/ EQPT/SDFG PBN/A1B1O2S2\r\n@\r\n")
	rAlready := postMultipart(t, ts.URL+"/api/v1/cindactas/SBRE/validate", "RPL_CORRIGIDO.txt", alreadyProcessed, nil)
	rAlready.Body.Close()
	if rAlready.StatusCode != http.StatusUnprocessableEntity {
		t.Errorf("esperava 422 para arquivo já processado, obtido %d", rAlready.StatusCode)
	}

	// 7. Cabeçalho válido mas sem nenhum bloco de plano de voo.
	noPlans := []byte("@     * ------------------------ *\r\n" +
		"@        RPL RVSM SBRE - 26/11/26\r\n" +
		"@     * ------------------------ *\r\n@\r\n")
	rNoPlans := postMultipart(t, ts.URL+"/api/v1/cindactas/SBRE/validate", "sem_planos.txt", noPlans, nil)
	rNoPlans.Body.Close()
	if rNoPlans.StatusCode != http.StatusUnprocessableEntity {
		t.Errorf("esperava 422 para arquivo sem blocos de planos, obtido %d", rNoPlans.StatusCode)
	}
}

func TestAPIProcessRPLNameDownloadAndAerodromesReplace(t *testing.T) {
	ts, configDir := setupTestAPI(t)

	// 1. Listar CINDACTAs.
	resp, err := http.Get(ts.URL + "/api/v1/cindactas")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /cindactas status = %d", resp.StatusCode)
	}

	// 2. Endpoint removido /error-report não deve mais existir (404).
	rRemoved := postMultipart(t, ts.URL+"/api/v1/cindactas/SBRE/error-report", "erros.txt", []byte("erro"), nil)
	rRemoved.Body.Close()
	if rRemoved.StatusCode != http.StatusNotFound {
		t.Fatalf("esperava 404 para rota removida /error-report, obtido %d", rRemoved.StatusCode)
	}

	sample := []byte("@     * ------------------------ *\r\n" +
		"@        RPL RVSM SBRE - 26/11/26\r\n" +
		"@     * ------------------------ *\r\n@\r\n\r\n" +
		"#C 261126 AZU1001 1234567 261126 021226 IS A320/M SW/C SBRF 1200\r\n" +
		"/N0450F360 DCT MUMAG PAPEL\r\n" +
		"SBBE 0230 C/ EQPT/SDFG PBN/A1B1O2S2\r\n@\r\n")

	// 3. Processar sem rplName ou com rplName inválido (>8 chars ou caractere especial) deve falhar com 400.
	for _, badName := range []string{"", "RPL 315", "RPL-315", "RPL123456"} {
		rBad := postMultipart(t, ts.URL+"/api/v1/cindactas/SBRE/process", "RPL_SBRE.txt", sample, map[string]string{"rplName": badName})
		rBad.Body.Close()
		if rBad.StatusCode != http.StatusBadRequest {
			t.Errorf("esperava 400 para rplName=%q, obtido %d", badName, rBad.StatusCode)
		}
	}

	// 4. Processar arquivo válido com rplName="rpl315" e baixar os 4 arquivos de saída.
	procResp := postMultipart(t, ts.URL+"/api/v1/cindactas/SBRE/process", "RPL_SBRE_261126.txt", sample, map[string]string{"rplName": "rpl315"})
	defer procResp.Body.Close()
	if procResp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(procResp.Body)
		t.Fatalf("POST /process status = %d, body=%s", procResp.StatusCode, string(body))
	}

	var payload struct {
		JobID   string            `json:"jobId"`
		RPLName string            `json:"rplName"`
		Files   map[string]string `json:"files"`
		Info    struct {
			TotalRead          int `json:"totalRead"`
			TotalModifications int `json:"totalModifications"`
		} `json:"info"`
		Dashboard struct {
			RPLName string `json:"rplName"`
		} `json:"dashboard"`
	}
	if err := json.NewDecoder(procResp.Body).Decode(&payload); err != nil {
		t.Fatal(err)
	}
	if payload.RPLName != "RPL315" || payload.Dashboard.RPLName != "RPL315" {
		t.Errorf("esperava rplName='RPL315', obtido resp=%q dash=%q", payload.RPLName, payload.Dashboard.RPLName)
	}
	if payload.Info.TotalRead != 1 || payload.Info.TotalModifications != 1 {
		t.Fatalf("resultado inesperado: %+v", payload.Info)
	}

	for _, kind := range []string{"corrigido", "removidos", "estatistica", "detalhado"} {
		dlResp, err := http.Get(ts.URL + payload.Files[kind])
		if err != nil {
			t.Fatal(err)
		}
		dlBody, _ := io.ReadAll(dlResp.Body)
		dlResp.Body.Close()
		if dlResp.StatusCode != http.StatusOK {
			t.Fatalf("download %s falhou com status %d", kind, dlResp.StatusCode)
		}
		if kind == "corrigido" && !strings.Contains(string(dlBody), "MUMAG TNA PAPEL") {
			t.Errorf("arquivo corrigido sem modificação esperada: %s", string(dlBody))
		}
	}

	// 5. Validar erro 422 ao enviar arquivo SBRE para o endpoint de SBBS.
	wrongResp := postMultipart(t, ts.URL+"/api/v1/cindactas/SBBS/process", "RPL_SBRE.txt", sample, map[string]string{"rplName": "RPL315"})
	wrongResp.Body.Close()
	if wrongResp.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("esperado 422 para FIR incompatível, obtido %d", wrongResp.StatusCode)
	}

	// 6. Substituir aerodromos.txt via API inclusive para SBCW (que antes não tinha) e confirmar disco.
	aeroResp := postMultipart(t, ts.URL+"/api/v1/cindactas/SBCW/aerodromes", "aerodromos.txt", []byte("SBCT\nSBFL\n"), nil)
	defer aeroResp.Body.Close()
	if aeroResp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(aeroResp.Body)
		t.Fatalf("POST /aerodromes SBCW status = %d, body=%s", aeroResp.StatusCode, string(body))
	}
	savedAero, err := os.ReadFile(filepath.Join(configDir, "sbcw", "aerodromos.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if string(savedAero) != "SBCT\nSBFL\n" {
		t.Errorf("aerodromos.txt salvo no disco incorreto: %q", string(savedAero))
	}
}

func TestGetRulesEndpointWithoutAndWithJobID(t *testing.T) {
	ts, _ := setupTestAPI(t)

	// 1. Consulta sem jobId: retorna regras normalmente, sem erro, incluindo regra automática de aerodromos.txt.
	resp, err := http.Get(ts.URL + "/api/v1/cindactas/SBRE/rules")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /rules status = %d", resp.StatusCode)
	}

	var listNoJob struct {
		FIR        string `json:"fir"`
		JobMatched bool   `json:"jobMatched"`
		Aerodromes struct {
			Configured bool `json:"configured"`
			Count      int  `json:"count"`
		} `json:"aerodromes"`
		Exclusions []struct {
			ID        string `json:"id"`
			Automatic bool   `json:"automatic"`
			Impact    *struct {
				Count     int      `json:"count"`
				Callsigns []string `json:"callsigns"`
			} `json:"impact"`
		} `json:"exclusions"`
		Modifications []struct {
			ID     string `json:"id"`
			Impact *struct {
				Count     int      `json:"count"`
				Callsigns []string `json:"callsigns"`
			} `json:"impact"`
		} `json:"modifications"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&listNoJob); err != nil {
		t.Fatal(err)
	}
	if listNoJob.FIR != "SBRE" || listNoJob.JobMatched {
		t.Fatalf("resposta inesperada sem jobId: %+v", listNoJob)
	}
	if !listNoJob.Aerodromes.Configured || listNoJob.Aerodromes.Count != 2 {
		t.Fatalf("aerodromos deveria estar configurado em SBRE: %+v", listNoJob.Aerodromes)
	}
	if len(listNoJob.Exclusions) != 5 || !listNoJob.Exclusions[0].Automatic || listNoJob.Exclusions[0].ID != "SBRE-EXC-ADEP" {
		t.Fatalf("esperava 5 exclusões com SBRE-EXC-ADEP automática na posição 0, obtido %+v", listNoJob.Exclusions)
	}
	if len(listNoJob.Modifications) != 28 {
		t.Fatalf("esperava 28 modificações em SBRE, obtido %d", len(listNoJob.Modifications))
	}
	if listNoJob.Exclusions[0].Impact != nil {
		t.Errorf("sem jobId, impact deveria ser nil")
	}

	// 2. Processa um arquivo com 1 plano modificado (SBRE-MOD-28) e 1 plano excluído por aerodromos.txt (SBRE-EXC-ADEP).
	sample := []byte("@     * ------------------------ *\r\n" +
		"@        RPL RVSM SBRE - 26/11/26\r\n" +
		"@     * ------------------------ *\r\n@\r\n\r\n" +
		"#C 261126 AZU1001 1234567 261126 021226 IS A320/M SW/C SBRF 1200\r\n" +
		"/N0450F360 DCT MUMAG PAPEL\r\n" +
		"SBBE 0230 C/ EQPT/SDFG PBN/A1B1O2S2\r\n@\r\n" +
		"#C 261126 TAM9999 1234567 261126 021226 IS A320/M SW/C SXXX 1300\r\n" +
		"/N0450F360 DCT TESTE\r\n" +
		"SBGR 0230 C/ EQPT/SDFG PBN/A1B1O2S2\r\n@\r\n")

	procResp := postMultipart(t, ts.URL+"/api/v1/cindactas/SBRE/process", "RPL_SBRE.txt", sample, map[string]string{"rplName": "RPL315"})
	defer procResp.Body.Close()
	if procResp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(procResp.Body)
		t.Fatalf("POST /process falhou (%d): %s", procResp.StatusCode, string(b))
	}
	var procOut struct {
		JobID string `json:"jobId"`
	}
	if err := json.NewDecoder(procResp.Body).Decode(&procOut); err != nil {
		t.Fatal(err)
	}

	// 3. Consulta /rules?jobId=<jobID> e verifica contagens e CALLSIGNs exatos.
	respJob, err := http.Get(ts.URL + "/api/v1/cindactas/SBRE/rules?jobId=" + procOut.JobID)
	if err != nil {
		t.Fatal(err)
	}
	defer respJob.Body.Close()
	if respJob.StatusCode != http.StatusOK {
		t.Fatalf("GET /rules?jobId status = %d", respJob.StatusCode)
	}

	var listWithJob struct {
		JobMatched bool `json:"jobMatched"`
		Exclusions []struct {
			ID     string `json:"id"`
			Impact *struct {
				Count     int      `json:"count"`
				Callsigns []string `json:"callsigns"`
			} `json:"impact"`
		} `json:"exclusions"`
		Modifications []struct {
			ID     string `json:"id"`
			Impact *struct {
				Count     int      `json:"count"`
				Callsigns []string `json:"callsigns"`
			} `json:"impact"`
		} `json:"modifications"`
	}
	if err := json.NewDecoder(respJob.Body).Decode(&listWithJob); err != nil {
		t.Fatal(err)
	}
	if !listWithJob.JobMatched {
		t.Fatalf("esperava jobMatched=true para jobId válido da mesma FIR")
	}

	// SBRE-EXC-ADEP deve acusar TAM9999 (count=1).
	excAdep := listWithJob.Exclusions[0]
	if excAdep.Impact == nil || excAdep.Impact.Count != 1 || len(excAdep.Impact.Callsigns) != 1 || excAdep.Impact.Callsigns[0] != "TAM9999" {
		t.Errorf("impacto inesperado em SBRE-EXC-ADEP: %+v", excAdep)
	}

	// SBRE-MOD-28 deve acusar AZU1001 (count=1).
	foundMod28 := false
	for _, m := range listWithJob.Modifications {
		if m.ID == "SBRE-MOD-28" {
			foundMod28 = true
			if m.Impact == nil || m.Impact.Count != 1 || len(m.Impact.Callsigns) != 1 || m.Impact.Callsigns[0] != "AZU1001" {
				t.Errorf("impacto inesperado em SBRE-MOD-28: %+v", m)
			}
		}
	}
	if !foundMod28 {
		t.Errorf("SBRE-MOD-28 não encontrada na resposta")
	}

	// 4. Consulta /rules em outra FIR (SBBS) com jobId de SBRE deve responder 200 sem erro e com jobMatched=false.
	respOther, err := http.Get(ts.URL + "/api/v1/cindactas/SBBS/rules?jobId=" + procOut.JobID)
	if err != nil {
		t.Fatal(err)
	}
	defer respOther.Body.Close()
	if respOther.StatusCode != http.StatusOK {
		t.Fatalf("GET /SBBS/rules?jobId=<SBRE> deveria retornar 200, obtido %d", respOther.StatusCode)
	}
	var otherOut struct {
		JobMatched bool `json:"jobMatched"`
	}
	if err := json.NewDecoder(respOther.Body).Decode(&otherOut); err != nil {
		t.Fatal(err)
	}
	if otherOut.JobMatched {
		t.Errorf("jobId de SBRE não deveria ser associado a SBBS")
	}
}

func TestGetWikiEndpointReadsLiveFromDisk(t *testing.T) {
	ts, configDir := setupTestAPI(t)

	// 1. Primeira leitura retorna conteúdo inicial e updatedAt preenchido.
	resp1, err := http.Get(ts.URL + "/api/v1/wiki")
	if err != nil {
		t.Fatal(err)
	}
	defer resp1.Body.Close()
	if resp1.StatusCode != http.StatusOK {
		t.Fatalf("GET /wiki status = %d", resp1.StatusCode)
	}
	var w1 struct {
		Content   string `json:"content"`
		UpdatedAt string `json:"updatedAt"`
	}
	if err := json.NewDecoder(resp1.Body).Decode(&w1); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(w1.Content, "Passo inicial.") || w1.UpdatedAt == "" {
		t.Fatalf("resposta inicial de /wiki inesperada: %+v", w1)
	}

	// 2. Edita wiki.md no disco sem reiniciar o servidor e verifica leitura imediata em tempo real.
	updatedContent := "## 1 — Procedimento Editado no gort\n\n> Aviso atualizado ao vivo.\n"
	if err := os.WriteFile(filepath.Join(configDir, "wiki.md"), []byte(updatedContent), 0o644); err != nil {
		t.Fatal(err)
	}

	resp2, err := http.Get(ts.URL + "/api/v1/wiki")
	if err != nil {
		t.Fatal(err)
	}
	defer resp2.Body.Close()
	if resp2.StatusCode != http.StatusOK {
		t.Fatalf("GET /wiki após edição status = %d", resp2.StatusCode)
	}
	var w2 struct {
		Content   string `json:"content"`
		UpdatedAt string `json:"updatedAt"`
	}
	if err := json.NewDecoder(resp2.Body).Decode(&w2); err != nil {
		t.Fatal(err)
	}
	if w2.Content != updatedContent {
		t.Errorf("GET /wiki não refletiu edição em tempo real: obtido %q, esperado %q", w2.Content, updatedContent)
	}
}
