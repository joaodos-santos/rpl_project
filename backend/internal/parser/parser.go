package parser

import (
	"errors"
	"fmt"
	"regexp"
	"strings"

	"rpl-v2/internal/domain"
)

const AutoCorrectedBanner = "@----!!!!!!!----CORRIGIDO AUTOMATICAMENTE----!!!!!!!----"

var (
	headerPattern    = regexp.MustCompile(`RPL RVSM (\w+) - (\d{2}/\d{2}/\d{2})`)
	correctedPattern = regexp.MustCompile(`CORRIGIDO AUTOMATICAMENTE`)

	ErrInvalidRPLFile = errors.New("Arquivo não é um arquivo RPL-RVSM válido. Efetue o download no Portal do CGNA")
)

// FIRMismatchError indica que o arquivo enviado pertence a uma FIR diferente da selecionada.
type FIRMismatchError struct {
	FileFIR     domain.FIR
	ExpectedFIR domain.FIR
}

func (e *FIRMismatchError) Error() string {
	return fmt.Sprintf(
		"Arquivo RPL referente à FIR %s. Acesse a página do Regional correspondente ou utilize um arquivo RPL da FIR %s",
		e.FileFIR,
		e.ExpectedFIR,
	)
}

// ParsedFile representa um arquivo RPL-RVSM validado e já particionado em planos de 4 linhas.
type ParsedFile struct {
	FIR              domain.FIR
	Date             string
	AlreadyProcessed bool
	Header           []string
	Plans            []*domain.Plan
}

// Parse lê, valida o cabeçalho/FIR e converte o conteúdo de um arquivo RPL-RVSM em planos estruturados.
func Parse(content []byte, expectedFIR domain.FIR) (*ParsedFile, error) {
	normalized := strings.ReplaceAll(string(content), "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\r", "\n")
	rawLines := strings.Split(normalized, "\n")

	// Remove apenas uma linha vazia final proveniente de trailing newline.
	if len(rawLines) > 0 && rawLines[len(rawLines)-1] == "" {
		rawLines = rawLines[:len(rawLines)-1]
	}

	var detectedRegional string
	var detectedDate string
	alreadyProcessed := false

	for _, line := range rawLines {
		if detectedRegional == "" {
			if m := headerPattern.FindStringSubmatch(line); len(m) == 3 {
				detectedRegional = m[1]
				detectedDate = m[2]
			}
		}
		if !alreadyProcessed && correctedPattern.MatchString(line) {
			alreadyProcessed = true
		}
	}

	if detectedRegional == "" {
		return nil, ErrInvalidRPLFile
	}

	fileFIR, err := domain.ParseFIR(detectedRegional)
	if err != nil {
		return nil, fmt.Errorf("FIR não encontrada: %s", detectedRegional)
	}

	if expectedFIR != "" && fileFIR != expectedFIR {
		return nil, &FIRMismatchError{
			FileFIR:     fileFIR,
			ExpectedFIR: expectedFIR,
		}
	}

	// Preserva as 3 primeiras linhas do cabeçalho e adiciona a marcação de correção automática.
	header := make([]string, 0, 4)
	headerLimit := 3
	if len(rawLines) < headerLimit {
		headerLimit = len(rawLines)
	}
	header = append(header, rawLines[:headerLimit]...)
	header = append(header, AutoCorrectedBanner)

	// Localiza onde iniciam os planos (primeira linha começando com '#').
	startIdx := -1
	for idx, line := range rawLines {
		if strings.HasPrefix(line, "#") {
			startIdx = idx
			break
		}
	}

	plans := make([]*domain.Plan, 0)
	if startIdx >= 0 {
		body := rawLines[startIdx:]
		for i := 0; i+3 < len(body); i += 4 {
			plan, parseErr := parsePlanBlock(body[i], body[i+1], body[i+2], body[i+3])
			if parseErr != nil {
				return nil, fmt.Errorf("erro ao ler plano na linha %d: %w", startIdx+i+1, parseErr)
			}
			plans = append(plans, plan)
		}
	}

	return &ParsedFile{
		FIR:              fileFIR,
		Date:             detectedDate,
		AlreadyProcessed: alreadyProcessed,
		Header:           header,
		Plans:            plans,
	}, nil
}

func parsePlanBlock(l0, l1, l2, l3 string) (*domain.Plan, error) {
	cleanedL2 := strings.ReplaceAll(strings.ReplaceAll(l2, "(", ""), ")", "")

	f0 := strings.Fields(l0)
	if len(f0) < 4 {
		return nil, fmt.Errorf("linha 0 inválida: %q", l0)
	}

	route := strings.Fields(l1)
	if len(route) == 0 {
		return nil, fmt.Errorf("linha 1 sem rota: %q", l1)
	}

	f2 := strings.Fields(cleanedL2)
	if len(f2) == 0 {
		return nil, fmt.Errorf("linha 2 vazia: %q", l2)
	}

	callsign := f0[2]
	daysOfWeek := ""
	if len(f0) > 3 {
		daysOfWeek = f0[3]
	}
	validFrom := ""
	if len(f0) > 4 {
		validFrom = f0[4]
	} else if len(f0) > 1 {
		validFrom = f0[1]
	}
	validTo := ""
	// Em linhas com 11+ tokens, f0[5] é a data final (DDMMYY); em linhas com 10 tokens a validade final é aberta.
	if len(f0) >= 11 {
		validTo = f0[5]
	}
	aircraftType := ""
	if len(f0) >= 6 {
		aircraftType = strings.SplitN(f0[len(f0)-4], "/", 2)[0]
	}
	eobt := f0[len(f0)-1]

	p := &domain.Plan{
		Line0:         l0,
		Line1Raw:      l1,
		Line2Original: l2,
		Line2Raw:      cleanedL2,
		Line3:         l3,
		Callsign:      callsign,
		Operator:      extractOperatorPrefix(callsign),
		DaysOfWeek:    daysOfWeek,
		ValidFrom:     validFrom,
		ValidTo:       validTo,
		AircraftType:  aircraftType,
		EOBT:          eobt,
		ADEP:          f0[len(f0)-2],
		ADES:          f2[0],
		Route:         route,
		Line2Tokens:   f2,
		PBNIndex:      -1,
		EETStart:      -1,
		EETEnd:        -1,
		Status:        domain.StatusActive,
	}

	// Extrai velocidade e nível de voo de Route[0] (ex.: /N0450F350).
	if len(route[0]) >= 7 {
		p.Speed = route[0][2:6]
		p.Level = route[0][7:]
	}

	// Extrai PBN/ em pares de 2 caracteres.
	for i, tok := range f2 {
		if strings.HasPrefix(tok, "PBN/") {
			p.HasPBN = true
			p.PBNIndex = i
			pbnBody := tok[4:]
			pbnCodes := make([]string, 0, len(pbnBody)/2)
			for x := 0; x+1 < len(pbnBody); x += 2 {
				pbnCodes = append(pbnCodes, pbnBody[x:x+2])
			}
			p.PBN = pbnCodes
			break
		}
	}

	// Extrai EET/ (ex.: EET/SBRE0034 SBBS0151).
	for i, tok := range f2 {
		if strings.HasPrefix(tok, "EET/") {
			p.HasEET = true
			p.EETStart = i
			p.EETEnd = i
			rest := tok[4:]
			if len(rest) >= 4 {
				p.EET = append(p.EET, domain.EETEntry{
					Location: rest[:4],
					Elapsed:  rest[4:],
				})
			}
		} else if p.HasEET && i > p.EETStart {
			if strings.Contains(tok, "/") {
				break
			}
			if len(tok) >= 4 {
				p.EET = append(p.EET, domain.EETEntry{
					Location: tok[:4],
					Elapsed:  tok[4:],
				})
				p.EETEnd = i
			}
		}
	}

	return p, nil
}

// extractOperatorPrefix extrai o prefixo alfabético inicial do indicativo (ex.: "TAM4789" -> "TAM").
func extractOperatorPrefix(callsign string) string {
	s := strings.ToUpper(strings.TrimSpace(callsign))
	end := 0
	for end < len(s) && s[end] >= 'A' && s[end] <= 'Z' {
		end++
	}
	if end > 0 {
		return s[:end]
	}
	if len(s) >= 3 {
		return s[:3]
	}
	return s
}
