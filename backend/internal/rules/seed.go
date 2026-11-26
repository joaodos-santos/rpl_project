package rules

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// SeedConfigDir garante que todos os arquivos padrão de configuração por FIR (rules.json e aerodromos.txt)
// existentes em defaultConfigDir sejam copiados para configDir caso ainda não existam no volume montado.
// Arquivos já presentes em configDir NUNCA são sobrescritos.
func SeedConfigDir(configDir, defaultConfigDir string) ([]string, error) {
	if strings.TrimSpace(configDir) == "" {
		return nil, fmt.Errorf("configDir não pode ser vazio")
	}
	if err := os.MkdirAll(configDir, 0o755); err != nil {
		return nil, fmt.Errorf("erro ao criar diretório de configuração (%s): %w", configDir, err)
	}

	if strings.TrimSpace(defaultConfigDir) == "" {
		return nil, nil
	}
	cleanConfig := filepath.Clean(configDir)
	cleanDefault := filepath.Clean(defaultConfigDir)
	if cleanConfig == cleanDefault {
		return nil, nil
	}

	info, err := os.Stat(cleanDefault)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, fmt.Errorf("erro ao inspecionar defaultConfigDir (%s): %w", cleanDefault, err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("defaultConfigDir não é um diretório: %s", cleanDefault)
	}

	var seeded []string
	err = filepath.WalkDir(cleanDefault, func(srcPath string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			return nil
		}

		// Copia somente arquivos de configuração conhecidos (rules.json, aerodromos.txt e wiki.md).
		name := strings.ToLower(d.Name())
		if name != "rules.json" && name != "aerodromos.txt" && name != "wiki.md" {
			return nil
		}

		relPath, err := filepath.Rel(cleanDefault, srcPath)
		if err != nil {
			return err
		}
		dstPath := filepath.Join(cleanConfig, relPath)

		if _, statErr := os.Stat(dstPath); statErr == nil {
			// Arquivo já existe no volume montado: preserva integralmente sem sobrescrever.
			return nil
		} else if !errors.Is(statErr, os.ErrNotExist) {
			return fmt.Errorf("erro ao verificar %s: %w", dstPath, statErr)
		}

		if err := os.MkdirAll(filepath.Dir(dstPath), 0o755); err != nil {
			return fmt.Errorf("erro ao criar subdiretório %s: %w", filepath.Dir(dstPath), err)
		}

		copied, err := copyFileExclusive(srcPath, dstPath)
		if err != nil {
			return fmt.Errorf("erro ao copiar seed %s -> %s: %w", srcPath, dstPath, err)
		}
		if copied {
			seeded = append(seeded, filepath.ToSlash(relPath))
		}
		return nil
	})
	if err != nil {
		return seeded, err
	}

	sort.Strings(seeded)
	return seeded, nil
}

// copyFileExclusive copia src para dst usando O_CREATE|O_EXCL para garantir atomicamente
// que um arquivo existente nunca seja sobrescrito.
func copyFileExclusive(srcPath, dstPath string) (bool, error) {
	src, err := os.Open(srcPath)
	if err != nil {
		return false, err
	}
	defer src.Close()

	dst, err := os.OpenFile(dstPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		if errors.Is(err, os.ErrExist) {
			return false, nil
		}
		return false, err
	}

	if _, err := io.Copy(dst, src); err != nil {
		dst.Close()
		_ = os.Remove(dstPath)
		return false, err
	}
	if err := dst.Close(); err != nil {
		_ = os.Remove(dstPath)
		return false, err
	}
	return true, nil
}
