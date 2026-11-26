package domain

import (
	"fmt"
	"strings"
)

// FIR identifica uma Região de Informação de Voo controlada por um CINDACTA.
type FIR string

const (
	FIRSBBS FIR = "SBBS" // CINDACTA I  - Brasília
	FIRSBCW FIR = "SBCW" // CINDACTA II - Curitiba
	FIRSBRE FIR = "SBRE" // CINDACTA III - Recife
	FIRSBAZ FIR = "SBAZ" // CINDACTA IV - Amazônico
)

// CindactaInfo descreve os metadados operacionais de cada centro regional.
type CindactaInfo struct {
	FIR                FIR    `json:"fir"`
	Slug               string `json:"slug"`
	Cindacta           string `json:"cindacta"`
	Region             string `json:"region"`
	UsesAerodromesFile bool   `json:"usesAerodromesFile"`
}

var cindactas = []CindactaInfo{
	{
		FIR:                FIRSBBS,
		Slug:               "cindacta1",
		Cindacta:           "CINDACTA I",
		Region:             "Brasília (FIR-BS)",
		UsesAerodromesFile: true,
	},
	{
		FIR:                FIRSBCW,
		Slug:               "cindacta2",
		Cindacta:           "CINDACTA II",
		Region:             "Curitiba (FIR-CW)",
		UsesAerodromesFile: true,
	},
	{
		FIR:                FIRSBRE,
		Slug:               "cindacta3",
		Cindacta:           "CINDACTA III",
		Region:             "Recife (FIR-RE)",
		UsesAerodromesFile: true,
	},
	{
		FIR:                FIRSBAZ,
		Slug:               "cindacta4",
		Cindacta:           "CINDACTA IV",
		Region:             "Amazônico (FIR-AZ)",
		UsesAerodromesFile: true,
	},
}

// AllCindactas retorna a lista ordenada dos 4 CINDACTAs suportados.
func AllCindactas() []CindactaInfo {
	out := make([]CindactaInfo, len(cindactas))
	copy(out, cindactas)
	return out
}

// ParseFIR valida e normaliza uma string de FIR ou slug (ex.: "SBRE", "sbre", "cindacta3").
func ParseFIR(raw string) (FIR, error) {
	v := strings.ToUpper(strings.TrimSpace(raw))
	switch v {
	case string(FIRSBBS), "CINDACTA1":
		return FIRSBBS, nil
	case string(FIRSBCW), "CINDACTA2":
		return FIRSBCW, nil
	case string(FIRSBRE), "CINDACTA3":
		return FIRSBRE, nil
	case string(FIRSBAZ), "CINDACTA4":
		return FIRSBAZ, nil
	default:
		return "", fmt.Errorf("FIR não encontrada: %q", raw)
	}
}

// GetCindactaInfo retorna os metadados de uma FIR válida.
func GetCindactaInfo(fir FIR) (CindactaInfo, bool) {
	for _, c := range cindactas {
		if c.FIR == fir {
			return c, true
		}
	}
	return CindactaInfo{}, false
}
