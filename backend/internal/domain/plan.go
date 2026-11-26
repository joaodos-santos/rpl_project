package domain

import (
	"fmt"
	"strings"
)

// PlanStatus representa o estado final de um plano de voo repetitivo (RPL).
type PlanStatus string

const (
	StatusActive   PlanStatus = "A" // Mantido sem alterações por regras regionais
	StatusModified PlanStatus = "M" // Modificado por uma ou mais regras regionais
	StatusRemoved  PlanStatus = "R" // Removido por uma regra de exclusão
)

// EETEntry representa um par de localidade (4 letras) e tempo estimado no campo EET/.
type EETEntry struct {
	Location string
	Elapsed  string
}

// Plan representa um bloco de 4 linhas de um arquivo RPL-RVSM do CGNA.
type Plan struct {
	// Linhas originais sem terminadores de linha (\r\n).
	Line0         string
	Line1Raw      string
	Line2Original string // Linha 2 exatamente como veio no arquivo original (antes de remover parênteses)
	Line2Raw      string
	Line3         string

	// Campos extraídos.
	ADEP         string
	ADES         string
	Callsign     string // Matrícula / indicativo da aeronave (ex.: AZU2491)
	Operator     string // Prefixo ICAO do operador (ex.: AZU, GLO, TAM, ACN)
	DaysOfWeek   string // Frequência semanal 1..7 (ex.: "1234567", "246")
	ValidFrom    string // Data inicial de validade do plano (DDMMYY, ex.: "261126")
	ValidTo      string // Data final de validade do plano (DDMMYY, ex.: "021226"; vazio se indeterminado)
	AircraftType string // Tipo ICAO da aeronave sem categoria de esteira (ex.: A320, B738)
	EOBT         string // Horário estimado de calço fora em UTC (HHMM, ex.: "1550")
	Speed        string
	Level        string

	// Tokens da linha 1 (Route[0] é velocidade/nível, seguido dos fixos/aerovias).
	Route []string

	// Tokens da linha 2 (após remoção de parênteses) e metadados de PBN/EET.
	Line2Tokens []string
	PBN         []string
	HasPBN      bool
	PBNIndex    int
	PBNChanged  bool

	EET        []EETEntry
	HasEET     bool
	EETStart   int // índice inicial em Line2Tokens (-1 se não existir originalmente)
	EETEnd     int // índice final inclusivo em Line2Tokens (-1 se não existir originalmente)
	EETChanged bool

	// Sinalizadores de mutação genérica em campos escalares (para serialização segura sem afetar planos inalterados).
	Line0Changed bool
	Line2Changed bool

	// Resultado do processamento.
	Status     PlanStatus
	ExcludedBy *RuleMetadata
	ModifiedBy []RuleMetadata
}

// HasToken informa se a rota contém exatamente o token especificado.
func (p *Plan) HasToken(tok string) bool {
	return p.TokenIndex(tok) >= 0
}

// TokenIndex retorna o índice da primeira ocorrência de tok em Route, ou -1.
func (p *Plan) TokenIndex(tok string) int {
	for i, t := range p.Route {
		if t == tok {
			return i
		}
	}
	return -1
}

// SubsequenceIndex retorna o índice inicial da primeira ocorrência contígua de seq em Route, ou -1.
func (p *Plan) SubsequenceIndex(seq ...string) int {
	if len(seq) == 0 || len(p.Route) < len(seq) {
		return -1
	}
	for i := 0; i <= len(p.Route)-len(seq); i++ {
		matched := true
		for j := range seq {
			if p.Route[i+j] != seq[j] {
				matched = false
				break
			}
		}
		if matched {
			return i
		}
	}
	return -1
}

// InsertBeforeIndex insere um ou mais tokens antes do índice informado.
func (p *Plan) InsertBeforeIndex(idx int, tokens ...string) {
	if idx < 0 || idx > len(p.Route) || len(tokens) == 0 {
		return
	}
	expanded := expandTokens(tokens)
	out := make([]string, 0, len(p.Route)+len(expanded))
	out = append(out, p.Route[:idx]...)
	out = append(out, expanded...)
	out = append(out, p.Route[idx:]...)
	p.Route = out
}

// InsertAfterIndex insere um ou mais tokens logo após o índice informado.
func (p *Plan) InsertAfterIndex(idx int, tokens ...string) {
	p.InsertBeforeIndex(idx+1, tokens...)
}

// AppendTokens adiciona tokens ao final da rota.
func (p *Plan) AppendTokens(tokens ...string) {
	p.Route = append(p.Route, expandTokens(tokens)...)
}

// RemoveTokenAt remove o token na posição idx.
func (p *Plan) RemoveTokenAt(idx int) {
	if idx < 0 || idx >= len(p.Route) {
		return
	}
	p.Route = append(p.Route[:idx], p.Route[idx+1:]...)
}

// RemoveFirstToken remove a primeira ocorrência de target em Route.
func (p *Plan) RemoveFirstToken(target string) bool {
	idx := p.TokenIndex(target)
	if idx < 0 {
		return false
	}
	p.RemoveTokenAt(idx)
	return true
}

// RemoveAllTokens remove todas as ocorrências de target em Route.
func (p *Plan) RemoveAllTokens(target string) bool {
	removed := false
	out := p.Route[:0]
	for _, tok := range p.Route {
		if tok == target {
			removed = true
			continue
		}
		out = append(out, tok)
	}
	p.Route = out
	return removed
}

// ReplaceRange substitui os tokens em [start, start+length) pelos novos tokens.
func (p *Plan) ReplaceRange(start, length int, replacement ...string) {
	if start < 0 || length < 0 || start+length > len(p.Route) {
		return
	}
	expanded := expandTokens(replacement)
	out := make([]string, 0, len(p.Route)-length+len(expanded))
	out = append(out, p.Route[:start]...)
	out = append(out, expanded...)
	out = append(out, p.Route[start+length:]...)
	p.Route = out
}

// ReplaceFirstToken substitui a primeira ocorrência de target pelos tokens de replacement.
func (p *Plan) ReplaceFirstToken(target string, replacement ...string) bool {
	idx := p.TokenIndex(target)
	if idx < 0 {
		return false
	}
	p.ReplaceRange(idx, 1, replacement...)
	return true
}

// SetRouteKeepSpeedLevel substitui toda a rota mantendo Route[0] (velocidade/nível).
func (p *Plan) SetRouteKeepSpeedLevel(tokens ...string) {
	expanded := expandTokens(tokens)
	if len(p.Route) == 0 {
		p.Route = expanded
		return
	}
	speedLevel := p.Route[0]
	out := make([]string, 0, 1+len(expanded))
	out = append(out, speedLevel)
	out = append(out, expanded...)
	p.Route = out
}

// SetRouteFull substitui completamente todos os tokens de Route (incluindo posição 0).
func (p *Plan) SetRouteFull(tokens ...string) {
	p.Route = expandTokens(tokens)
}

// HasEETLocation verifica se existe um EET para a localidade de 4 letras informada.
func (p *Plan) HasEETLocation(loc string) bool {
	for _, e := range p.EET {
		if e.Location == loc {
			return true
		}
	}
	return false
}

// RemoveEET remove todas as entradas de EET com a localidade informada.
func (p *Plan) RemoveEET(loc string) bool {
	if len(loc) != 4 {
		return false
	}
	out := make([]EETEntry, 0, len(p.EET))
	removed := false
	for _, e := range p.EET {
		if e.Location == loc {
			removed = true
			continue
		}
		out = append(out, e)
	}
	if removed {
		p.EET = out
		p.EETChanged = true
	}
	return removed
}

// InsertEET adiciona um novo par (localidade, tempo) ao EET do plano.
func (p *Plan) InsertEET(loc, elapsed string) {
	if len(loc) != 4 {
		return
	}
	p.EET = append(p.EET, EETEntry{
		Location: loc,
		Elapsed:  elapsed,
	})
	p.EETChanged = true
}

// ReplaceEETLocation substitui todas as ocorrências da localidade oldLoc por newLoc no EET.
func (p *Plan) ReplaceEETLocation(oldLoc, newLoc string) bool {
	if len(oldLoc) != 4 || len(newLoc) != 4 {
		return false
	}
	changed := false
	for i := range p.EET {
		if p.EET[i].Location == oldLoc {
			p.EET[i].Location = newLoc
			changed = true
		}
	}
	if changed {
		p.EETChanged = true
	}
	return changed
}

// KeepOnlyLastEET mantém apenas o último elemento da lista de EET.
func (p *Plan) KeepOnlyLastEET() bool {
	if len(p.EET) <= 1 {
		return false
	}
	p.EET = []EETEntry{p.EET[len(p.EET)-1]}
	p.EETChanged = true
	return true
}

// expandTokens garante que strings com espaços (ex.: "W18 DOGPA") sejam armazenadas como tokens individuais,
// permitindo que regras subsequentes em modo de múltiplas modificações encontrem esses fixos corretamente.
func expandTokens(tokens []string) []string {
	out := make([]string, 0, len(tokens))
	for _, t := range tokens {
		fields := strings.Fields(t)
		out = append(out, fields...)
	}
	return out
}

// Clone cria uma cópia profunda independente do plano, permitindo simulações (dry-run)
// sem qualquer mutação no plano original.
func (p *Plan) Clone() *Plan {
	if p == nil {
		return nil
	}
	cp := *p
	if p.Route != nil {
		cp.Route = make([]string, len(p.Route))
		copy(cp.Route, p.Route)
	}
	if p.Line2Tokens != nil {
		cp.Line2Tokens = make([]string, len(p.Line2Tokens))
		copy(cp.Line2Tokens, p.Line2Tokens)
	}
	if p.PBN != nil {
		cp.PBN = make([]string, len(p.PBN))
		copy(cp.PBN, p.PBN)
	}
	if p.EET != nil {
		cp.EET = make([]EETEntry, len(p.EET))
		copy(cp.EET, p.EET)
	}
	if p.ExcludedBy != nil {
		metaCopy := *p.ExcludedBy
		cp.ExcludedBy = &metaCopy
	}
	if p.ModifiedBy != nil {
		cp.ModifiedBy = make([]RuleMetadata, len(p.ModifiedBy))
		copy(cp.ModifiedBy, p.ModifiedBy)
	}
	return &cp
}

// rmkSpan retorna o intervalo [start, end) em Line2Tokens ocupado pelo bloco RMK/,
// ou (-1, -1) se o plano não possuir RMK/.
func (p *Plan) rmkSpan() (int, int) {
	start := -1
	for i, tok := range p.Line2Tokens {
		if strings.HasPrefix(tok, "RMK/") {
			start = i
			break
		}
	}
	if start < 0 {
		return -1, -1
	}
	end := start + 1
	for end < len(p.Line2Tokens) && !strings.Contains(p.Line2Tokens[end], "/") {
		end++
	}
	return start, end
}

// RMK retorna o texto contido após "RMK/" na linha 2 (vazio se não houver RMK/).
func (p *Plan) RMK() string {
	start, end := p.rmkSpan()
	if start < 0 {
		return ""
	}
	parts := make([]string, 0, end-start)
	first := strings.TrimPrefix(p.Line2Tokens[start], "RMK/")
	if first != "" {
		parts = append(parts, first)
	}
	for i := start + 1; i < end; i++ {
		parts = append(parts, p.Line2Tokens[i])
	}
	return strings.Join(parts, " ")
}

// SetRMK define ou substitui o conteúdo de RMK/ na linha 2.
// Se val for vazio, remove o bloco RMK/.
func (p *Plan) SetRMK(val string) bool {
	trimmed := strings.TrimSpace(val)
	if p.RMK() == trimmed && ((trimmed == "" && func() bool { s, _ := p.rmkSpan(); return s < 0 }()) || trimmed != "") {
		return false
	}
	start, end := p.rmkSpan()
	if trimmed == "" {
		if start < 0 {
			return false
		}
		p.Line2Tokens = append(p.Line2Tokens[:start], p.Line2Tokens[end:]...)
		p.Line2Changed = true
		p.refreshLine2Indices()
		return true
	}

	fields := strings.Fields(trimmed)
	rmkTokens := make([]string, 0, len(fields))
	rmkTokens = append(rmkTokens, "RMK/"+fields[0])
	rmkTokens = append(rmkTokens, fields[1:]...)

	if start >= 0 {
		updated := make([]string, 0, len(p.Line2Tokens)-(end-start)+len(rmkTokens))
		updated = append(updated, p.Line2Tokens[:start]...)
		updated = append(updated, rmkTokens...)
		updated = append(updated, p.Line2Tokens[end:]...)
		p.Line2Tokens = updated
	} else {
		p.Line2Tokens = append(p.Line2Tokens, rmkTokens...)
	}
	p.Line2Changed = true
	p.refreshLine2Indices()
	return true
}

// AppendRMK adiciona texto ao RMK/ existente (ou cria RMK/ caso não exista).
func (p *Plan) AppendRMK(val string) bool {
	trimmed := strings.TrimSpace(val)
	if trimmed == "" {
		return false
	}
	cur := p.RMK()
	if cur == "" {
		return p.SetRMK(trimmed)
	}
	return p.SetRMK(cur + " " + trimmed)
}

// RemoveRMK remove um trecho específico de RMK/ (ou todo o bloco RMK/ se target for vazio).
func (p *Plan) RemoveRMK(target string) bool {
	cur := p.RMK()
	if cur == "" {
		return false
	}
	trimmed := strings.TrimSpace(target)
	if trimmed == "" {
		return p.SetRMK("")
	}
	if !strings.Contains(cur, trimmed) {
		return false
	}
	next := strings.Join(strings.Fields(strings.ReplaceAll(cur, trimmed, "")), " ")
	return p.SetRMK(next)
}

// AddPBN adiciona um ou mais códigos PBN de 2 caracteres (sem duplicar).
func (p *Plan) AddPBN(codes ...string) bool {
	changed := false
	for _, raw := range codes {
		code := strings.ToUpper(strings.TrimSpace(raw))
		if code == "" {
			continue
		}
		exists := false
		for _, c := range p.PBN {
			if c == code {
				exists = true
				break
			}
		}
		if !exists {
			p.PBN = append(p.PBN, code)
			changed = true
		}
	}
	if changed {
		p.PBNChanged = true
	}
	return changed
}

// RemovePBN remove um ou mais códigos PBN do plano.
func (p *Plan) RemovePBN(codes ...string) bool {
	if len(p.PBN) == 0 || len(codes) == 0 {
		return false
	}
	removeSet := make(map[string]bool, len(codes))
	for _, c := range codes {
		removeSet[strings.ToUpper(strings.TrimSpace(c))] = true
	}
	out := make([]string, 0, len(p.PBN))
	changed := false
	for _, c := range p.PBN {
		if removeSet[c] {
			changed = true
			continue
		}
		out = append(out, c)
	}
	if changed {
		p.PBN = out
		p.PBNChanged = true
	}
	return changed
}

// SetPBN substitui a lista de códigos PBN do plano.
func (p *Plan) SetPBN(codes ...string) bool {
	next := make([]string, 0, len(codes))
	for _, c := range codes {
		v := strings.ToUpper(strings.TrimSpace(c))
		if v != "" {
			next = append(next, v)
		}
	}
	if len(next) == len(p.PBN) {
		same := true
		for i := range next {
			if next[i] != p.PBN[i] {
				same = false
				break
			}
		}
		if same {
			return false
		}
	}
	p.PBN = next
	p.PBNChanged = true
	return true
}

// SetScalarField altera um campo escalar do plano mantendo sincronia com Line0, Route[0] e Line2Tokens.
func (p *Plan) SetScalarField(field, val string) (bool, error) {
	f := strings.ToLower(strings.TrimSpace(field))
	switch f {
	case "adep":
		if p.ADEP == val {
			return false, nil
		}
		p.ADEP = val
		p.replaceLine0TokenFromEnd(2, val)
		return true, nil
	case "ades":
		if p.ADES == val {
			return false, nil
		}
		p.ADES = val
		if len(p.Line2Tokens) > 0 {
			p.Line2Tokens[0] = val
			p.Line2Changed = true
		}
		return true, nil
	case "callsign":
		if p.Callsign == val {
			return false, nil
		}
		p.Callsign = val
		p.replaceLine0TokenAt(2, val)
		return true, nil
	case "days", "days_of_week":
		if p.DaysOfWeek == val {
			return false, nil
		}
		p.DaysOfWeek = val
		p.replaceLine0TokenAt(3, val)
		return true, nil
	case "valid_from":
		if p.ValidFrom == val {
			return false, nil
		}
		p.ValidFrom = val
		p.replaceLine0TokenAt(4, val)
		return true, nil
	case "valid_to":
		if p.ValidTo == val {
			return false, nil
		}
		p.ValidTo = val
		fields := strings.Fields(p.Line0)
		if len(fields) >= 11 {
			p.replaceLine0TokenAt(5, val)
		}
		return true, nil
	case "aircraft", "aircraft_type":
		if p.AircraftType == val {
			return false, nil
		}
		p.AircraftType = val
		fields := strings.Fields(p.Line0)
		if len(fields) >= 6 {
			idx := len(fields) - 4
			parts := strings.SplitN(fields[idx], "/", 2)
			if len(parts) == 2 {
				p.replaceLine0TokenAt(idx, val+"/"+parts[1])
			} else {
				p.replaceLine0TokenAt(idx, val)
			}
		}
		return true, nil
	case "eobt":
		if p.EOBT == val {
			return false, nil
		}
		p.EOBT = val
		p.replaceLine0TokenFromEnd(1, val)
		return true, nil
	case "speed":
		if p.Speed == val || len(p.Route) == 0 || len(p.Route[0]) < 7 {
			return false, nil
		}
		p.Speed = val
		p.Route[0] = p.Route[0][:2] + val + p.Route[0][6:]
		return true, nil
	case "level":
		if p.Level == val || len(p.Route) == 0 || len(p.Route[0]) < 7 {
			return false, nil
		}
		p.Level = val
		p.Route[0] = p.Route[0][:7] + val
		return true, nil
	case "rmk":
		return p.SetRMK(val), nil
	default:
		return false, fmt.Errorf("campo escalar não suportado para alteração: %q", field)
	}
}

func (p *Plan) replaceLine0TokenAt(idx int, newVal string) {
	fields := strings.Fields(p.Line0)
	if idx < 0 || idx >= len(fields) {
		return
	}
	fields[idx] = newVal
	p.Line0 = strings.Join(fields, " ")
	p.Line0Changed = true
}

func (p *Plan) replaceLine0TokenFromEnd(offset int, newVal string) {
	fields := strings.Fields(p.Line0)
	idx := len(fields) - offset
	if idx < 0 || idx >= len(fields) {
		return
	}
	fields[idx] = newVal
	p.Line0 = strings.Join(fields, " ")
	p.Line0Changed = true
}

func (p *Plan) refreshLine2Indices() {
	p.HasPBN = false
	p.PBNIndex = -1
	for i, tok := range p.Line2Tokens {
		if strings.HasPrefix(tok, "PBN/") {
			p.HasPBN = true
			p.PBNIndex = i
			break
		}
	}
	p.HasEET = false
	p.EETStart = -1
	p.EETEnd = -1
	for i, tok := range p.Line2Tokens {
		if strings.HasPrefix(tok, "EET/") {
			p.HasEET = true
			p.EETStart = i
			p.EETEnd = i
		} else if p.HasEET && i > p.EETStart {
			if strings.Contains(tok, "/") {
				break
			}
			p.EETEnd = i
		}
	}
}
