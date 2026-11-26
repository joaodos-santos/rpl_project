package parser

import (
	"strings"

	"rpl-v2/internal/domain"
)

// FormatHeader serializa o cabeçalho do arquivo RPL corrigido/removido.
func FormatHeader(header []string) string {
	var b strings.Builder
	for _, line := range header {
		b.WriteString(line)
		b.WriteByte('\n')
	}
	return b.String()
}

// FormatPlan serializa um plano de voo de volta ao formato de 4 linhas aceito pelo SAGITARIO.
// Ao contrário do legado, esta função é puramente de leitura e nunca muta o estado do plano.
func FormatPlan(p *domain.Plan) string {
	var b strings.Builder
	b.WriteString(p.Line0)
	b.WriteByte('\n')
	b.WriteString(strings.Join(p.Route, " "))
	b.WriteByte('\n')
	b.WriteString(formatLine2(p))
	b.WriteByte('\n')
	b.WriteString(p.Line3)
	b.WriteByte('\n')
	return b.String()
}

func formatLine2(p *domain.Plan) string {
	if !p.HasPBN && !p.PBNChanged && !p.EETChanged && !p.Line2Changed {
		return p.Line2Raw
	}

	tokens := make([]string, len(p.Line2Tokens))
	copy(tokens, p.Line2Tokens)

	// Atualiza, insere ou remove bloco PBN/ conforme o estado atual.
	if p.HasPBN && p.PBNIndex >= 0 && p.PBNIndex < len(tokens) {
		if len(p.PBN) > 0 {
			tokens[p.PBNIndex] = "PBN/" + strings.Join(p.PBN, "")
		} else if p.PBNChanged {
			tokens = append(tokens[:p.PBNIndex], tokens[p.PBNIndex+1:]...)
		}
	} else if p.PBNChanged && len(p.PBN) > 0 {
		tokens = append(tokens, "PBN/"+strings.Join(p.PBN, ""))
	}

	// Atualiza ou insere bloco EET/ sem risco de corromper o ADES quando HasEET == false.
	if p.EETChanged {
		eetTokens := make([]string, 0, len(p.EET))
		for i, entry := range p.EET {
			if i == 0 {
				eetTokens = append(eetTokens, "EET/"+entry.Location+entry.Elapsed)
			} else {
				eetTokens = append(eetTokens, entry.Location+entry.Elapsed)
			}
		}

		// Localiza o bloco EET/ na slice atual (seguro mesmo se PBN foi removido antes).
		eetStart, eetEnd := -1, -1
		for i, tok := range tokens {
			if strings.HasPrefix(tok, "EET/") {
				eetStart = i
				eetEnd = i
			} else if eetStart >= 0 && i > eetStart {
				if strings.Contains(tok, "/") {
					break
				}
				eetEnd = i
			}
		}

		if eetStart >= 0 && eetEnd >= eetStart && eetEnd < len(tokens) {
			updated := make([]string, 0, len(tokens)-(eetEnd-eetStart+1)+len(eetTokens))
			updated = append(updated, tokens[:eetStart]...)
			updated = append(updated, eetTokens...)
			updated = append(updated, tokens[eetEnd+1:]...)
			tokens = updated
		} else if len(eetTokens) > 0 {
			// Plano não possuía EET/ originalmente: anexa ao final da linha 2 com segurança.
			tokens = append(tokens, eetTokens...)
		}
	}

	return strings.Join(tokens, " ")
}
