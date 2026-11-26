package rules_test

import (
	"os"
	"path/filepath"
	"testing"

	"rpl-v2/internal/rules"
)

func TestSeedConfigDirCopiesMissingWithoutOverwritingExisting(t *testing.T) {
	defaultDir := filepath.Join(t.TempDir(), "default-config")
	targetDir := filepath.Join(t.TempDir(), "config")

	// Cria seed padrão para SBBS (rules.json + aerodromos.txt) e SBAZ (rules.json).
	for _, f := range []struct {
		rel     string
		content string
	}{
		{"sbbs/rules.json", `{"version":1,"fir":"SBBS","exclusions":[],"modifications":[]}`},
		{"sbbs/aerodromos.txt", "SBBR\nSBGO\n"},
		{"sbaz/rules.json", `{"version":1,"fir":"SBAZ","exclusions":[],"modifications":[]}`},
	} {
		p := filepath.Join(defaultDir, f.rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(f.content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	// Simula um volume montado onde o operador já customizou sbbs/aerodromos.txt.
	customAeroPath := filepath.Join(targetDir, "sbbs", "aerodromos.txt")
	if err := os.MkdirAll(filepath.Dir(customAeroPath), 0o755); err != nil {
		t.Fatal(err)
	}
	customContent := "SBBR\nSBCF\nSBGR\n"
	if err := os.WriteFile(customAeroPath, []byte(customContent), 0o644); err != nil {
		t.Fatal(err)
	}

	seeded, err := rules.SeedConfigDir(targetDir, defaultDir)
	if err != nil {
		t.Fatalf("SeedConfigDir falhou: %v", err)
	}

	// Apenas sbaz/rules.json e sbbs/rules.json devem ser copiados; sbbs/aerodromos.txt não pode ser sobrescrito!
	if len(seeded) != 2 {
		t.Fatalf("esperava 2 arquivos seeded, obtido %v", seeded)
	}

	gotAero, err := os.ReadFile(customAeroPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(gotAero) != customContent {
		t.Errorf("aerodromos.txt existente foi sobrescrito! obtido=%q esperado=%q", string(gotAero), customContent)
	}

	for _, rel := range []string{"sbbs/rules.json", "sbaz/rules.json"} {
		if _, err := os.Stat(filepath.Join(targetDir, rel)); err != nil {
			t.Errorf("arquivo padrão %s não foi copiado no seed: %v", rel, err)
		}
	}

	// Segunda execução não deve copiar nada novamente.
	seededAgain, err := rules.SeedConfigDir(targetDir, defaultDir)
	if err != nil {
		t.Fatalf("segunda chamada a SeedConfigDir falhou: %v", err)
	}
	if len(seededAgain) != 0 {
		t.Errorf("esperava 0 arquivos na segunda execução, obtido %v", seededAgain)
	}
}
