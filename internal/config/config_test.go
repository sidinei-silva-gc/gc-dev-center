package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadReturnsEmptyConfigWhenFileMissing(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	cfg, err := Load()
	if err != nil {
		t.Fatalf("esperava err nil, recebeu %v", err)
	}
	if cfg.StackPath != "" {
		t.Errorf("esperava StackPath vazio, recebeu %q", cfg.StackPath)
	}
}

func TestSaveThenLoadRoundTrips(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	if err := Save(&Config{StackPath: "/x", GCBinPath: "/usr/bin/gc"}); err != nil {
		t.Fatalf("Save falhou: %v", err)
	}

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load falhou: %v", err)
	}
	if cfg.StackPath != "/x" {
		t.Errorf("StackPath: esperava %q, recebeu %q", "/x", cfg.StackPath)
	}
	if cfg.GCBinPath != "/usr/bin/gc" {
		t.Errorf("GCBinPath: esperava %q, recebeu %q", "/usr/bin/gc", cfg.GCBinPath)
	}
}

func TestPathRespectsXDGConfigHome(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)

	got := Path()
	if !strings.HasPrefix(got, dir) {
		t.Errorf("esperava caminho começando com %q, recebeu %q", dir, got)
	}
	if filepath.Base(got) != "config.json" {
		t.Errorf("esperava arquivo config.json, recebeu %q", filepath.Base(got))
	}
}

func TestValidStackPathFalseWhenDirectoryMissing(t *testing.T) {
	if ValidStackPath(filepath.Join(t.TempDir(), "nao-existe")) {
		t.Error("esperava false para diretório inexistente")
	}
}

func TestValidStackPathFalseWhenNotAStack(t *testing.T) {
	if ValidStackPath(t.TempDir()) {
		t.Error("esperava false para diretório sem platform/ e projects/")
	}
}

func TestValidStackPathTrueForRealLayout(t *testing.T) {
	dir := t.TempDir()
	for _, sub := range []string{"platform", "projects"} {
		if err := os.Mkdir(filepath.Join(dir, sub), 0o755); err != nil {
			t.Fatal(err)
		}
	}

	if !ValidStackPath(dir) {
		t.Error("esperava true para diretório com platform/ e projects/")
	}
}

func TestConfigValidStackPathDelegatesToFreeFunction(t *testing.T) {
	dir := t.TempDir()
	for _, sub := range []string{"platform", "projects"} {
		if err := os.Mkdir(filepath.Join(dir, sub), 0o755); err != nil {
			t.Fatal(err)
		}
	}

	cfg := &Config{StackPath: dir}
	if !cfg.ValidStackPath() {
		t.Error("método deveria concordar com a função livre")
	}

	empty := &Config{StackPath: ""}
	if empty.ValidStackPath() {
		t.Error("StackPath vazio não é um gc-stack válido")
	}
}
