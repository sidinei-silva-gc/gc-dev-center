package doctor

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/GamersClub/gc-dev-center/internal/gcstack"
)

// stubTool escreve um executável que sai com o código pedido.
func stubTool(t *testing.T, dir, name string, exitCode int) string {
	t.Helper()
	path := filepath.Join(dir, name)
	script := "#!/bin/sh\nexit " + itoa(exitCode) + "\n"
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	return string(rune('0' + n))
}

func failing(string) (string, error) { return "", errors.New("não achado") }

func byName(checks []Check) map[string]Check {
	out := make(map[string]Check, len(checks))
	for _, c := range checks {
		out[c.Name] = c
	}
	return out
}

func validStackRoot(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	for _, sub := range []string{"platform", "projects"} {
		if err := os.Mkdir(filepath.Join(root, sub), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func TestRunReportsMissingToolAsNotOK(t *testing.T) {
	r := gcstack.Resolver{LookPath: failing, ShellLookup: failing}

	got := byName(Run(context.Background(), r, validStackRoot(t)))

	kind, ok := got["kind"]
	if !ok {
		t.Fatal("o check de kind deveria existir")
	}
	if kind.OK {
		t.Error("kind não foi encontrado e não deveria estar OK")
	}
	if kind.Detail == "" {
		t.Error("um check reprovado precisa dizer o porquê")
	}
}

func TestRunReportsResolvedToolAsOK(t *testing.T) {
	dir := t.TempDir()
	path := stubTool(t, dir, "kind", 0)
	r := gcstack.Resolver{
		Configured:  map[string]string{"kind": path},
		LookPath:    failing,
		ShellLookup: failing,
	}

	got := byName(Run(context.Background(), r, validStackRoot(t)))

	if !got["kind"].OK {
		t.Error("kind resolvido deveria estar OK")
	}
	if got["kind"].Detail != path {
		t.Errorf("Detail deveria trazer o caminho absoluto, recebeu %q", got["kind"].Detail)
	}
}

func TestRunFlagsInvalidStackPath(t *testing.T) {
	r := gcstack.Resolver{LookPath: failing, ShellLookup: failing}

	got := byName(Run(context.Background(), r, filepath.Join(t.TempDir(), "nao-existe")))

	stack, ok := got[CheckGCStack]
	if !ok {
		t.Fatal("o check do gc-stack deveria existir")
	}
	if stack.OK {
		t.Error("caminho inexistente não é um gc-stack válido")
	}
}

func TestRunApprovesValidStackPath(t *testing.T) {
	r := gcstack.Resolver{LookPath: failing, ShellLookup: failing}

	got := byName(Run(context.Background(), r, validStackRoot(t)))

	if !got[CheckGCStack].OK {
		t.Error("diretório com platform/ e projects/ é um gc-stack válido")
	}
}

func TestRunReportsDockerDaemonDownEvenWhenBinaryExists(t *testing.T) {
	dir := t.TempDir()
	// O binário existe, mas o daemon não responde: `docker info` falha.
	r := gcstack.Resolver{
		Configured:  map[string]string{"docker": stubTool(t, dir, "docker", 1)},
		LookPath:    failing,
		ShellLookup: failing,
	}

	got := byName(Run(context.Background(), r, validStackRoot(t)))

	if !got["docker"].OK {
		t.Error("o binário do docker existe, o check do binário deveria passar")
	}
	if got[CheckDockerDaemon].OK {
		t.Error("daemon fora do ar deveria reprovar, mesmo com o binário presente")
	}
}

func TestRunApprovesDockerDaemonWhenInfoSucceeds(t *testing.T) {
	dir := t.TempDir()
	r := gcstack.Resolver{
		Configured:  map[string]string{"docker": stubTool(t, dir, "docker", 0)},
		LookPath:    failing,
		ShellLookup: failing,
	}

	got := byName(Run(context.Background(), r, validStackRoot(t)))

	if !got[CheckDockerDaemon].OK {
		t.Error("`docker info` saindo 0 significa daemon respondendo")
	}
}

func TestRunNeverPanicsWithEmptyResolver(t *testing.T) {
	// Resolver zerado: nenhum campo de lookup preenchido.
	checks := Run(context.Background(), gcstack.Resolver{}, "")

	if len(checks) == 0 {
		t.Fatal("esperava a lista completa de checks mesmo sem nada resolvido")
	}
	for _, c := range checks {
		if c.Name == CheckOperatingSystem {
			continue // o SO é o único que não depende de resolução
		}
		if c.OK {
			t.Errorf("check %q não deveria passar com resolver vazio", c.Name)
		}
	}
}

func TestRunAlwaysReportsOperatingSystem(t *testing.T) {
	got := byName(Run(context.Background(), gcstack.Resolver{}, ""))

	os, ok := got[CheckOperatingSystem]
	if !ok {
		t.Fatal("o check de sistema operacional deveria existir")
	}
	if os.Detail == "" {
		t.Error("o check de SO deveria dizer qual sistema e arquitetura")
	}
}
