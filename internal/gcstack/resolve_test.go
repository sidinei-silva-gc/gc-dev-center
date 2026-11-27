package gcstack

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// writeExecutable cria um arquivo executável vazio e devolve seu caminho.
func writeExecutable(t *testing.T, dir, name string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

func errLookup(string) (string, error) { return "", errors.New("não achado") }

func TestResolvePrefersConfiguredPath(t *testing.T) {
	dir := t.TempDir()
	configured := writeExecutable(t, dir, "gc")

	r := Resolver{
		Configured: map[string]string{"gc": configured},
		LookPath:   func(string) (string, error) { return "/outro/gc", nil },
	}

	got, err := r.Resolve("gc")
	if err != nil {
		t.Fatalf("Resolve falhou: %v", err)
	}
	if got != configured {
		t.Errorf("esperava o caminho configurado %q, recebeu %q", configured, got)
	}
}

func TestResolveFallsBackToGoPathBin(t *testing.T) {
	dir := t.TempDir()
	want := writeExecutable(t, dir, "gc")

	r := Resolver{GoPathBin: dir, LookPath: errLookup, ShellLookup: errLookup}

	got, err := r.Resolve("gc")
	if err != nil {
		t.Fatalf("Resolve falhou: %v", err)
	}
	if got != want {
		t.Errorf("esperava %q, recebeu %q", want, got)
	}
}

func TestResolveFallsBackToShellLookupWhenNotOnPath(t *testing.T) {
	r := Resolver{
		LookPath:    errLookup,
		ShellLookup: func(string) (string, error) { return "/via/shell/kind", nil },
	}

	got, err := r.Resolve("kind")
	if err != nil {
		t.Fatalf("Resolve falhou: %v", err)
	}
	if got != "/via/shell/kind" {
		t.Errorf("esperava o caminho do shell, recebeu %q", got)
	}
}

func TestResolveErrorsWhenNowhereFound(t *testing.T) {
	r := Resolver{LookPath: errLookup, ShellLookup: errLookup}

	_, err := r.Resolve("helm")
	if err == nil {
		t.Fatal("esperava erro quando nenhuma fonte acha a ferramenta")
	}
	if !strings.Contains(err.Error(), "helm") {
		t.Errorf("o erro deveria nomear a ferramenta, recebeu %q", err.Error())
	}
}

func TestResolveIgnoresNonExecutableInGoPathBin(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "gc"), []byte("texto"), 0o644); err != nil {
		t.Fatal(err)
	}

	r := Resolver{GoPathBin: dir, LookPath: errLookup, ShellLookup: errLookup}

	if _, err := r.Resolve("gc"); err == nil {
		t.Error("arquivo sem bit de execução não deveria contar como a ferramenta")
	}
}

func TestChildEnvCarriesStackPath(t *testing.T) {
	env := ChildEnv("/x")

	if !slices.Contains(env, "GC_STACK_PATH=/x") {
		t.Errorf("esperava GC_STACK_PATH=/x no ambiente, recebeu %v", env)
	}
}

func TestChildEnvOverridesInheritedStackPath(t *testing.T) {
	t.Setenv("GC_STACK_PATH", "/caminho/velho")

	env := ChildEnv("/caminho/novo")

	var found []string
	for _, kv := range env {
		if strings.HasPrefix(kv, "GC_STACK_PATH=") {
			found = append(found, kv)
		}
	}
	if len(found) != 1 {
		t.Fatalf("esperava exatamente uma entrada GC_STACK_PATH, recebeu %v", found)
	}
	if found[0] != "GC_STACK_PATH=/caminho/novo" {
		t.Errorf("esperava o valor novo, recebeu %q", found[0])
	}
}
