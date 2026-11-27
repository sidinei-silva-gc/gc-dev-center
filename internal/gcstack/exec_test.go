package gcstack

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// stubScript escreve um executável com o corpo dado e devolve um Resolver que
// responde por aquele nome de ferramenta.
func stubScript(t *testing.T, tool, body string) Resolver {
	t.Helper()
	path := filepath.Join(t.TempDir(), tool)
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"+body+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	return Resolver{Configured: map[string]string{tool: path}}
}

func TestListReleasesRunsWithTheLoginShellEnvironment(t *testing.T) {
	// Um app gráfico não herda o ambiente do shell. Se o leitor rodar com o
	// ambiente da janela, um dev que exporta KUBECONFIG no .zshrc vê "cluster
	// parado" — indistinguível de um cluster realmente parado, sem sintoma
	// nenhum para investigar.
	r := stubScript(t, "helm", `printf '[{"name":"%s","status":"deployed"}]' "$GC_STACK_PATH"`)

	releases, err := ListReleases(context.Background(), r, "/caminho/esperado")
	if err != nil {
		t.Fatalf("ListReleases falhou: %v", err)
	}
	if len(releases) != 1 {
		t.Fatalf("esperava 1 release, recebeu %d", len(releases))
	}
	if releases[0].Name != "/caminho/esperado" {
		t.Errorf("o comando não recebeu GC_STACK_PATH: recebeu %q", releases[0].Name)
	}
}

// shortenReadTimeout encurta o teto de leitura durante um teste.
func shortenReadTimeout(t *testing.T, d time.Duration) {
	t.Helper()
	original := readTimeout
	readTimeout = d
	t.Cleanup(func() { readTimeout = original })
}

func TestListReleasesGivesUpInsteadOfHangingForever(t *testing.T) {
	shortenReadTimeout(t, 300*time.Millisecond)

	// A interface relê o cluster a cada 10s. Sem teto, um kubectl preso contra
	// uma API travada empilha processos até o app ficar inutilizável.
	r := stubScript(t, "helm", "sleep 30")

	start := time.Now()
	releases, err := ListReleases(context.Background(), r, t.TempDir())
	elapsed := time.Since(start)

	if err != nil {
		t.Fatalf("tempo esgotado não é erro de aplicação: %v", err)
	}
	if len(releases) != 0 {
		t.Errorf("esperava nenhum release, recebeu %v", releases)
	}
	if elapsed > readTimeout+3*time.Second {
		t.Errorf("demorou %s; o teto é %s", elapsed, readTimeout)
	}
}

func TestClusterStatusGivesUpInsteadOfHangingForever(t *testing.T) {
	shortenReadTimeout(t, 300*time.Millisecond)

	r := stubScript(t, "kind", "sleep 30")

	start := time.Now()
	state, err := ClusterStatus(context.Background(), r, t.TempDir())
	elapsed := time.Since(start)

	if err != nil {
		t.Fatalf("tempo esgotado não é erro de aplicação: %v", err)
	}
	if state.Up {
		t.Error("sem resposta do kind o cluster não está de pé")
	}
	if elapsed > readTimeout+3*time.Second {
		t.Errorf("demorou %s; o teto é %s", elapsed, readTimeout)
	}
}
