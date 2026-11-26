package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"rpl-v2/internal/analytics"
	"rpl-v2/internal/cgna"
	"rpl-v2/internal/domain"
	"rpl-v2/internal/engine"
	"rpl-v2/internal/parser"
	"rpl-v2/internal/rules"
	"rpl-v2/internal/storage"
)

const maxUploadBytes = 25 << 20 // 25 MiB

var rplNameRe = regexp.MustCompile(`^[A-Za-z0-9]{1,8}$`)

// Server encapsula todas as dependências dos endpoints REST da API.
type Server struct {
	processor  *engine.Processor
	provider   rules.RuleProvider
	aerodromes *rules.AerodromeStore
	storage    *storage.FileStorage
	cgnaClient *cgna.Client
	wikiPath   string
}

// NewServer cria uma nova instância da API HTTP.
func NewServer(
	processor *engine.Processor,
	provider rules.RuleProvider,
	aerodromes *rules.AerodromeStore,
	store *storage.FileStorage,
	cgnaClient *cgna.Client,
	wikiPath string,
) *Server {
	return &Server{
		processor:  processor,
		provider:   provider,
		aerodromes: aerodromes,
		storage:    store,
		cgnaClient: cgnaClient,
		wikiPath:   wikiPath,
	}
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleCGNAStatus(w http.ResponseWriter, r *http.Request) {
	status := s.cgnaClient.FetchStatus(r.Context())
	writeJSON(w, http.StatusOK, status)
}

type wikiResponse struct {
	Content   string    `json:"content"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// handleGetWiki lê o arquivo wiki.md diretamente do disco a cada requisição (sem cache),
// permitindo edições no servidor de produção sem reiniciar o container.
func (s *Server) handleGetWiki(w http.ResponseWriter, r *http.Request) {
	if strings.TrimSpace(s.wikiPath) == "" {
		writeError(w, http.StatusNotFound, "Arquivo wiki.md não configurado")
		return
	}
	info, err := os.Stat(s.wikiPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			writeError(w, http.StatusNotFound, "Arquivo wiki.md não encontrado")
			return
		}
		writeError(w, http.StatusInternalServerError, "Erro ao acessar wiki.md")
		return
	}
	data, err := os.ReadFile(s.wikiPath)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Erro ao ler wiki.md")
		return
	}
	writeJSON(w, http.StatusOK, wikiResponse{
		Content:   string(data),
		UpdatedAt: info.ModTime().UTC(),
	})
}

type cindactaSummary struct {
	domain.CindactaInfo
	ExclusionRuleCount    int                     `json:"exclusionRuleCount"`
	ModificationRuleCount int                     `json:"modificationRuleCount"`
	Aerodromes            rules.AerodromeFileInfo `json:"aerodromes"`
}

type ruleFileReader interface {
	GetRuleFile(fir domain.FIR) (*rules.RuleFile, error)
}

type ruleViewImpact struct {
	Count          int            `json:"count"`
	Callsigns      []string       `json:"callsigns"`
	CallsignCounts map[string]int `json:"callsignCounts,omitempty"`
}

type ruleView struct {
	ID          string                `json:"id"`
	FIR         domain.FIR            `json:"fir"`
	Order       int                   `json:"order"`
	Kind        domain.RuleKind       `json:"kind"`
	Enabled     bool                  `json:"enabled"`
	Automatic   bool                  `json:"automatic,omitempty"`
	Description string                `json:"description"`
	Conditions  *rules.ConditionGroup `json:"conditions,omitempty"`
	Actions     []rules.ActionSpec    `json:"actions,omitempty"`
	Impact      *ruleViewImpact       `json:"impact,omitempty"`
}

type rulesListResponse struct {
	FIR           domain.FIR              `json:"fir"`
	Cindacta      string                  `json:"cindacta"`
	Region        string                  `json:"region"`
	Aerodromes    rules.AerodromeFileInfo `json:"aerodromes"`
	JobID         string                  `json:"jobId,omitempty"`
	JobMatched    bool                    `json:"jobMatched"`
	Exclusions    []ruleView              `json:"exclusions"`
	Modifications []ruleView              `json:"modifications"`
}

func (s *Server) handleGetRules(w http.ResponseWriter, r *http.Request) {
	fir, err := domain.ParseFIR(r.PathValue("fir"))
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	reader, ok := s.provider.(ruleFileReader)
	if !ok {
		writeError(w, http.StatusInternalServerError, "provedor de regras não suporta consulta declarativa")
		return
	}

	rf, err := reader.GetRuleFile(fir)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	info, _ := domain.GetCindactaInfo(fir)
	aeroInfo := s.aerodromes.Info(fir)

	jobID := strings.TrimSpace(r.URL.Query().Get("jobId"))
	var jobMeta *storage.JobMeta
	jobMatched := false
	if jobID != "" && s.storage != nil {
		if loaded, loadErr := s.storage.LoadJobMeta(jobID); loadErr == nil && loaded.FIR == fir {
			jobMeta = loaded
			jobMatched = true
		}
	}

	makeImpact := func(ruleID string) *ruleViewImpact {
		if !jobMatched || jobMeta == nil {
			return nil
		}
		imp, exists := jobMeta.RuleImpacts[ruleID]
		if !exists {
			return &ruleViewImpact{Count: 0, Callsigns: []string{}}
		}
		cs := imp.Callsigns
		if cs == nil {
			cs = []string{}
		}
		return &ruleViewImpact{
			Count:          imp.Count,
			Callsigns:      cs,
			CallsignCounts: imp.CallsignCounts,
		}
	}

	exclusions := make([]ruleView, 0, len(rf.Exclusions)+1)
	if aeroInfo.Configured {
		autoID := fmt.Sprintf("%s-EXC-ADEP", fir)
		suffix := string(fir)
		if len(suffix) == 4 {
			suffix = suffix[2:]
		}
		exclusions = append(exclusions, ruleView{
			ID:          autoID,
			FIR:         fir,
			Order:       0,
			Kind:        domain.RuleKindExclusion,
			Enabled:     true,
			Automatic:   true,
			Description: fmt.Sprintf("ADEP não pertence à FIR-%s (lista aerodromos.txt da BDS)", suffix),
			Impact:      makeImpact(autoID),
		})
	}

	for _, def := range rf.Exclusions {
		exclusions = append(exclusions, ruleView{
			ID:          def.ID,
			FIR:         fir,
			Order:       def.Order,
			Kind:        domain.RuleKindExclusion,
			Enabled:     def.Enabled,
			Description: strings.TrimSpace(strings.TrimRight(strings.TrimSpace(def.Description), ":")),
			Conditions:  def.Conditions,
			Impact:      makeImpact(def.ID),
		})
	}

	modifications := make([]ruleView, 0, len(rf.Modifications))
	for _, def := range rf.Modifications {
		desc := strings.TrimSpace(def.Description)
		desc = strings.TrimSpace(strings.TrimSuffix(desc, "->"))
		modifications = append(modifications, ruleView{
			ID:          def.ID,
			FIR:         fir,
			Order:       def.Order,
			Kind:        domain.RuleKindModification,
			Enabled:     def.Enabled,
			Description: desc,
			Conditions:  def.Conditions,
			Actions:     def.Actions,
			Impact:      makeImpact(def.ID),
		})
	}

	resp := rulesListResponse{
		FIR:           fir,
		Cindacta:      info.Cindacta,
		Region:        info.Region,
		Aerodromes:    aeroInfo,
		JobMatched:    jobMatched,
		Exclusions:    exclusions,
		Modifications: modifications,
	}
	if jobMatched {
		resp.JobID = jobID
	}

	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleListCindactas(w http.ResponseWriter, r *http.Request) {
	list := domain.AllCindactas()
	out := make([]cindactaSummary, 0, len(list))
	for _, info := range list {
		rs, _ := s.provider.GetRuleSet(info.FIR)
		excCount, modCount := 0, 0
		if rs != nil {
			excCount = len(rs.Exclusions)
			modCount = len(rs.Modifications)
		}
		out = append(out, cindactaSummary{
			CindactaInfo:          info,
			ExclusionRuleCount:    excCount,
			ModificationRuleCount: modCount,
			Aerodromes:            s.aerodromes.Info(info.FIR),
		})
	}
	writeJSON(w, http.StatusOK, out)
}

type validateResponse struct {
	Valid      bool       `json:"valid"`
	FIR        domain.FIR `json:"fir,omitempty"`
	Date       string     `json:"date,omitempty"`
	TotalPlans int        `json:"totalPlans,omitempty"`
	Filename   string     `json:"filename,omitempty"`
	Error      string     `json:"error,omitempty"`
	Errors     []string   `json:"errors,omitempty"`
}

// handleValidateRPL valida o arquivo enviado no upload antes de liberar o botão "Tratar RPL".
// A validação ocorre independentemente da data do arquivo.
func (s *Server) handleValidateRPL(w http.ResponseWriter, r *http.Request) {
	fir, err := domain.ParseFIR(r.PathValue("fir"))
	if err != nil {
		writeValidationErrors(w, http.StatusBadRequest, []string{err.Error()})
		return
	}

	filename, content, statusCode, errMsg := readUploadedTxt(r, "Nenhum arquivo RPL foi selecionado")
	if errMsg != "" {
		writeValidationErrors(w, statusCode, []string{errMsg})
		return
	}

	validationErrors := validateRPLContent(content, fir)
	if len(validationErrors) > 0 {
		writeValidationErrors(w, http.StatusUnprocessableEntity, validationErrors)
		return
	}

	parsed, err := parser.Parse(content, fir)
	if err != nil {
		writeValidationErrors(w, http.StatusUnprocessableEntity, []string{err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, validateResponse{
		Valid:      true,
		FIR:        parsed.FIR,
		Date:       parsed.Date,
		TotalPlans: len(parsed.Plans),
		Filename:   filename,
	})
}

func validateRPLContent(content []byte, expectedFIR domain.FIR) []string {
	var errs []string

	if len(bytes.TrimSpace(content)) == 0 {
		return []string{"O arquivo enviado está vazio."}
	}
	if bytes.IndexByte(content, 0) >= 0 || !utf8.Valid(content) {
		return []string{"O arquivo não é um arquivo de texto legível válido (.txt)."}
	}

	parsed, err := parser.Parse(content, expectedFIR)
	if err != nil {
		var mismatch *parser.FIRMismatchError
		if errors.Is(err, parser.ErrInvalidRPLFile) || errors.As(err, &mismatch) {
			return []string{err.Error()}
		}
		return []string{fmt.Sprintf("Erro de integridade estrutural no arquivo RPL: %v", err)}
	}

	if parsed.AlreadyProcessed {
		errs = append(errs, "Este arquivo já passou por tratamento anteriormente (contém a marcação CORRIGIDO AUTOMATICAMENTE). Utilize o arquivo original extraído do Portal do CGNA.")
	}

	if len(parsed.Plans) == 0 {
		errs = append(errs, "Nenhum bloco de plano de voo válido foi encontrado no arquivo (são esperados blocos de 4 linhas iniciados por '#').")
	}

	return errs
}

type processResponse struct {
	JobID             string                   `json:"jobId"`
	RPLName           string                   `json:"rplName"`
	Info              domain.InfoSummary       `json:"info"`
	InfoText          string                   `json:"infoText"`
	Files             map[string]string        `json:"files"`
	Filenames         map[string]string        `json:"filenames"`
	ExclusionStats    []domain.RuleStat        `json:"exclusionStats"`
	ModificationStats []domain.RuleStat        `json:"modificationStats"`
	Plans             []domain.PlanView        `json:"plans"`
	Dashboard         domain.DashboardSnapshot `json:"dashboard"`
}

func (s *Server) handleProcessRPL(w http.ResponseWriter, r *http.Request) {
	fir, err := domain.ParseFIR(r.PathValue("fir"))
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	filename, content, statusCode, errMsg := readUploadedTxt(r, "Nenhum arquivo RPL foi selecionado")
	if errMsg != "" {
		writeError(w, statusCode, errMsg)
		return
	}

	rawRPLName := strings.TrimSpace(r.FormValue("rplName"))
	if !rplNameRe.MatchString(rawRPLName) {
		writeError(w, http.StatusBadRequest, "Informe um Nome do RPL válido: obrigatório, apenas letras e números (A-Z, 0-9) e no máximo 8 caracteres (ex: RPL315).")
		return
	}
	rplName := strings.ToUpper(rawRPLName)

	result, err := s.processor.Process(content, fir)
	if err != nil {
		var mismatch *parser.FIRMismatchError
		if errors.Is(err, parser.ErrInvalidRPLFile) || errors.As(err, &mismatch) {
			writeError(w, http.StatusUnprocessableEntity, err.Error())
			return
		}
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	meta, err := s.storage.SaveJob(filename, content, result)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Erro ao salvar arquivos gerados: "+err.Error())
		return
	}

	dash := analytics.BuildDashboardSnapshot(result)
	dash.RPLName = rplName

	resp := processResponse{
		JobID:    meta.JobID,
		RPLName:  rplName,
		Info:     result.Info,
		InfoText: result.InfoContent,
		Files: map[string]string{
			"corrigido":   fmt.Sprintf("/api/v1/jobs/%s/files/corrigido", meta.JobID),
			"removidos":   fmt.Sprintf("/api/v1/jobs/%s/files/removidos", meta.JobID),
			"estatistica": fmt.Sprintf("/api/v1/jobs/%s/files/estatistica", meta.JobID),
			"detalhado":   fmt.Sprintf("/api/v1/jobs/%s/files/detalhado", meta.JobID),
		},
		Filenames: map[string]string{
			"corrigido":   meta.Files[storage.FileCorrigido],
			"removidos":   meta.Files[storage.FileRemovidos],
			"estatistica": meta.Files[storage.FileEstatistica],
			"detalhado":   meta.Files[storage.FileDetalhado],
		},
		ExclusionStats:    result.ExclusionStats,
		ModificationStats: result.ModificationStats,
		Plans:             analytics.BuildPlanViews(result),
		Dashboard:         dash,
	}

	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleDownloadJobFile(w http.ResponseWriter, r *http.Request) {
	jobID := r.PathValue("jobId")
	kind := storage.FileKind(strings.ToLower(strings.TrimSpace(r.PathValue("kind"))))

	fullPath, downloadName, err := s.storage.ResolveJobFile(jobID, kind)
	if err != nil {
		writeError(w, http.StatusNotFound, "Arquivo não encontrado, efetue o carregamento novamente. Em caso de dúvida, contate o CINDACTA III")
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, downloadName))
	http.ServeFile(w, r, fullPath)
}

func (s *Server) handleGetAerodromes(w http.ResponseWriter, r *http.Request) {
	fir, err := domain.ParseFIR(r.PathValue("fir"))
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, s.aerodromes.Info(fir))
}

func (s *Server) handleDownloadAerodromes(w http.ResponseWriter, r *http.Request) {
	fir, err := domain.ParseFIR(r.PathValue("fir"))
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	raw, err := s.aerodromes.ReadRaw(fir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			writeError(w, http.StatusNotFound, "Arquivo aerodromos.txt não configurado para esta FIR")
			return
		}
		writeError(w, http.StatusInternalServerError, "Erro ao ler aerodromos.txt")
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="aerodromos_%s.txt"`, strings.ToLower(string(fir))))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(raw)
}

func (s *Server) handleReplaceAerodromes(w http.ResponseWriter, r *http.Request) {
	fir, err := domain.ParseFIR(r.PathValue("fir"))
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	_, content, statusCode, errMsg := readUploadedTxt(r, "Nenhum arquivo aerodromos.txt foi selecionado")
	if errMsg != "" {
		writeError(w, statusCode, errMsg)
		return
	}

	meta, err := s.aerodromes.Replace(fir, content)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"message":    fmt.Sprintf("Arquivo aerodromos.txt da FIR %s atualizado com sucesso (%d aeródromos).", fir, meta.Count),
		"aerodromes": meta,
	})
}

func readUploadedTxt(r *http.Request, missingMsg string) (filename string, content []byte, statusCode int, errMsg string) {
	r.Body = http.MaxBytesReader(nil, r.Body, maxUploadBytes)
	if err := r.ParseMultipartForm(maxUploadBytes); err != nil {
		return "", nil, http.StatusBadRequest, "Não foi possível ler o arquivo enviado (tamanho máximo: 25 MB)"
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		return "", nil, http.StatusBadRequest, missingMsg
	}
	defer file.Close()

	if !strings.HasSuffix(strings.ToLower(strings.TrimSpace(header.Filename)), ".txt") {
		return "", nil, http.StatusBadRequest, "O arquivo deverá ser no formato .txt"
	}

	data, err := io.ReadAll(file)
	if err != nil {
		return "", nil, http.StatusInternalServerError, "Erro ao ler o conteúdo do arquivo enviado"
	}
	return header.Filename, data, 0, ""
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func writeValidationErrors(w http.ResponseWriter, status int, errs []string) {
	first := ""
	if len(errs) > 0 {
		first = errs[0]
	}
	writeJSON(w, status, validateResponse{
		Valid:  false,
		Error:  first,
		Errors: errs,
	})
}
