package rules

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"rpl-v2/internal/domain"
)

// JSONRuleProvider carrega as regras declarativas de backend/config/cindactas/{fir}/rules.json
// para memória com proteção por sync.RWMutex (pronto para hot-reload sem reiniciar o container).
// A regra de exclusão por aerodromos.txt é aplicada de forma unificada como 1ª regra sempre que
// houver um arquivo aerodromos.txt configurado para a FIR.
type JSONRuleProvider struct {
	baseDir    string
	aerodromes *AerodromeStore

	mu       sync.RWMutex
	ruleSets map[domain.FIR]*RuleSet
	rawFiles map[domain.FIR]*RuleFile
}

// NewJSONRuleProvider inicializa o provedor carregando todos os arquivos rules.json dos 4 CINDACTAs.
func NewJSONRuleProvider(baseDir string, aerodromes *AerodromeStore) (*JSONRuleProvider, error) {
	p := &JSONRuleProvider{
		baseDir:    baseDir,
		aerodromes: aerodromes,
		ruleSets:   make(map[domain.FIR]*RuleSet),
		rawFiles:   make(map[domain.FIR]*RuleFile),
	}

	if err := p.ReloadAll(); err != nil {
		return nil, err
	}
	return p, nil
}

// FilePath retorna o caminho completo do arquivo rules.json de uma FIR.
func (p *JSONRuleProvider) FilePath(fir domain.FIR) string {
	return filepath.Join(p.baseDir, strings.ToLower(string(fir)), "rules.json")
}

// ReloadAll recarrega os arquivos rules.json de todos os 4 CINDACTAs de forma segura.
func (p *JSONRuleProvider) ReloadAll() error {
	for _, info := range domain.AllCindactas() {
		if err := p.Reload(info.FIR); err != nil {
			return err
		}
	}
	return nil
}

// Reload lê, valida e compila o rules.json de uma FIR do disco para a memória (hot-reload).
func (p *JSONRuleProvider) Reload(fir domain.FIR) error {
	path := p.FilePath(fir)
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("erro ao ler rules.json de %s (%s): %w", fir, path, err)
	}

	rf, rs, err := ParseAndCompileRuleFile(fir, data)
	if err != nil {
		return fmt.Errorf("erro ao compilar rules.json de %s (%s): %w", fir, path, err)
	}

	p.mu.Lock()
	p.ruleSets[fir] = rs
	p.rawFiles[fir] = rf
	p.mu.Unlock()
	return nil
}

// ParseAndCompileRuleFile decodifica e compila um arquivo JSON de regras validando sua integridade.
func ParseAndCompileRuleFile(expectedFIR domain.FIR, data []byte) (*RuleFile, *RuleSet, error) {
	var rf RuleFile
	if err := json.Unmarshal(data, &rf); err != nil {
		return nil, nil, fmt.Errorf("JSON inválido: %w", err)
	}
	if rf.FIR == "" {
		rf.FIR = expectedFIR
	}
	if expectedFIR != "" && rf.FIR != expectedFIR {
		return nil, nil, fmt.Errorf("FIR no rules.json (%s) difere da FIR esperada (%s)", rf.FIR, expectedFIR)
	}

	exclusions := make([]ExclusionRule, 0, len(rf.Exclusions))
	for i, def := range rf.Exclusions {
		rule, err := CompileExclusionRule(rf.FIR, def)
		if err != nil {
			return nil, nil, fmt.Errorf("exclusions[%d]: %w", i, err)
		}
		exclusions = append(exclusions, rule)
	}

	modifications := make([]ModificationRule, 0, len(rf.Modifications))
	for i, def := range rf.Modifications {
		rule, err := CompileModificationRule(rf.FIR, def)
		if err != nil {
			return nil, nil, fmt.Errorf("modifications[%d]: %w", i, err)
		}
		modifications = append(modifications, rule)
	}

	return &rf, &RuleSet{
		FIR:           rf.FIR,
		Exclusions:    exclusions,
		Modifications: modifications,
	}, nil
}

// GetRuleFile retorna uma cópia somente-leitura das definições carregadas do rules.json da FIR.
func (p *JSONRuleProvider) GetRuleFile(fir domain.FIR) (*RuleFile, error) {
	p.mu.RLock()
	rf, ok := p.rawFiles[fir]
	p.mu.RUnlock()
	if !ok || rf == nil {
		return nil, fmt.Errorf("definições de regras não encontradas para a FIR %s", fir)
	}
	excs := make([]RuleDefinition, len(rf.Exclusions))
	copy(excs, rf.Exclusions)
	mods := make([]RuleDefinition, len(rf.Modifications))
	copy(mods, rf.Modifications)
	return &RuleFile{
		Version:       rf.Version,
		FIR:           rf.FIR,
		Exclusions:    excs,
		Modifications: mods,
	}, nil
}

// GetRuleSet retorna o conjunto de regras vigente para a FIR, injetando a regra unificada de
// aerodromos.txt como primeira exclusão sempre que houver lista carregada para a FIR.
func (p *JSONRuleProvider) GetRuleSet(fir domain.FIR) (*RuleSet, error) {
	p.mu.RLock()
	base, ok := p.ruleSets[fir]
	p.mu.RUnlock()
	if !ok {
		return nil, fmt.Errorf("conjunto de regras não encontrado para a FIR %s", fir)
	}

	exclusions := make([]ExclusionRule, 0, len(base.Exclusions)+1)
	if p.aerodromes != nil && p.aerodromes.IsConfigured(fir) {
		exclusions = append(exclusions, newAerodromeExclusionRule(fir, p.aerodromes))
	}
	exclusions = append(exclusions, base.Exclusions...)

	mods := make([]ModificationRule, len(base.Modifications))
	copy(mods, base.Modifications)

	return &RuleSet{
		FIR:           fir,
		Exclusions:    exclusions,
		Modifications: mods,
	}, nil
}
