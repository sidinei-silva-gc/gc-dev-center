// Package config guarda a configuração do GC Dev Center em disco.
//
// A config é a verdade sobre onde está o gc-stack: a variável GC_STACK_PATH
// serve só como palpite inicial, porque um app gráfico aberto pelo lançador do
// desktop não herda o ambiente do shell.
package config

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

const appDir = "gc-dev-center"

// Config é o estado persistido do app.
type Config struct {
	StackPath string `json:"stackPath"`
	GCBinPath string `json:"gcBinPath"`
}

// Path devolve o caminho do arquivo de configuração, respeitando
// XDG_CONFIG_HOME e caindo em ~/.config quando ela não está definida.
func Path() string {
	base := os.Getenv("XDG_CONFIG_HOME")
	if base == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return filepath.Join(".config", appDir, "config.json")
		}
		base = filepath.Join(home, ".config")
	}
	return filepath.Join(base, appDir, "config.json")
}

// Load lê a configuração. Arquivo ausente não é erro: devolve uma Config zerada,
// que é o estado de quem abriu o app pela primeira vez.
func Load() (*Config, error) {
	data, err := os.ReadFile(Path())
	if errors.Is(err, fs.ErrNotExist) {
		return &Config{}, nil
	}
	if err != nil {
		return nil, err
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

// Save grava a configuração, criando o diretório quando preciso.
func Save(c *Config) error {
	path := Path()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}

	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o644)
}

// ValidStackPath diz se o caminho aponta para um gc-stack utilizável. Checa a
// presença de platform/ e projects/, que são o esqueleto mínimo do repositório.
func ValidStackPath(path string) bool {
	if path == "" {
		return false
	}
	for _, sub := range []string{"platform", "projects"} {
		info, err := os.Stat(filepath.Join(path, sub))
		if err != nil || !info.IsDir() {
			return false
		}
	}
	return true
}

// ValidStackPath aplica a checagem ao caminho guardado na configuração.
func (c *Config) ValidStackPath() bool {
	return ValidStackPath(c.StackPath)
}
