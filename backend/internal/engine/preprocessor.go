package engine

import "rpl-v2/internal/domain"

// Preprocess executa o pré-tratamento único e obrigatório em todos os planos antes das regras regionais:
// 1) Normalização de PBN (resolução de conflitos e remoção de duplicatas)
// 2) Conversão A -> F em rotas com REA (com verificação segura de limites)
// 3) Remoção de "DCT" quando a rota possui 3 ou mais tokens
func Preprocess(p *domain.Plan) {
	normalizePBN(p)
	convertAltitudeToFL(p)
	if len(p.Route) >= 3 {
		p.RemoveAllTokens("DCT")
	}
}

func normalizePBN(p *domain.Plan) {
	if !p.HasPBN || len(p.PBN) == 0 {
		return
	}

	original := make([]string, len(p.PBN))
	copy(original, p.PBN)

	has := make(map[string]bool, len(p.PBN))
	for _, code := range p.PBN {
		has[code] = true
	}

	// Bloqueios do legado: S2 exclui S1, C4 exclui C3, D4 exclui D3.
	blocked := map[string]bool{}
	if has["S2"] {
		blocked["S1"] = true
	}
	if has["C4"] {
		blocked["C3"] = true
	}
	if has["D4"] {
		blocked["D3"] = true
	}

	seen := make(map[string]bool, len(p.PBN))
	cleaned := make([]string, 0, len(p.PBN))
	for _, code := range p.PBN {
		if blocked[code] || seen[code] {
			continue
		}
		seen[code] = true
		cleaned = append(cleaned, code)
	}

	p.PBN = cleaned
	if len(cleaned) != len(original) {
		p.PBNChanged = true
		return
	}
	for i := range cleaned {
		if cleaned[i] != original[i] {
			p.PBNChanged = true
			return
		}
	}
}

// convertAltitudeToFL unifica o comportamento seguro de RPLSBCW/rpl/RPL.py:mudaAF
// para todos os CINDACTAs.
func convertAltitudeToFL(p *domain.Plan) {
	if !p.HasToken("REA") {
		return
	}
	for i, tok := range p.Route {
		if len(tok) >= 7 && tok[0] == '/' && tok[6] == 'A' {
			p.Route[i] = tok[:6] + "F" + p.Level
		} else if len(tok) >= 18 && tok[0] == '2' && tok[17] == 'A' {
			suffix := ""
			if len(tok) > 19 {
				suffix = tok[19:]
			}
			p.Route[i] = tok[:17] + "F0" + suffix
		}
	}
}
