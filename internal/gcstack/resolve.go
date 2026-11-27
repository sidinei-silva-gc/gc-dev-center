// Package gcstack é o único ponto de contato do app com os processos e os
// arquivos do GC Stack. Nada fora deste pacote chama exec.Command nem conhece
// helm, kubectl, kind ou docker.
package gcstack

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Resolver acha o caminho absoluto de uma ferramenta externa.
//
// Um app gráfico aberto pelo lançador do desktop não herda o PATH do shell, e o
// setup.sh do gc-stack instala um `alias gc=` quando detecta conflito de nome.
// Alias não existe em shell não-interativo e pode apontar para uma instalação
// antiga, então nenhuma etapa aqui consulta alias.
type Resolver struct {
	// Configured mapeia nome da ferramenta para caminho absoluto, vindo da
	// configuração do app. Tem precedência sobre todo o resto.
	Configured map[string]string
	// GoPathBin é o diretório bin do GOPATH, onde o `gc` é instalado.
	GoPathBin string
	// LookPath e ShellLookup são injetáveis para teste. Em produção são
	// exec.LookPath e uma consulta via `$SHELL -lc 'command -v <tool>'`.
	LookPath    func(string) (string, error)
	ShellLookup func(string) (string, error)
}

// Resolve devolve o caminho absoluto da ferramenta, tentando nesta ordem:
// configuração do app, GOPATH/bin, PATH do processo e, por último, o PATH de um
// shell de login.
func (r Resolver) Resolve(tool string) (string, error) {
	if path, ok := r.Configured[tool]; ok && isExecutable(path) {
		return path, nil
	}

	if r.GoPathBin != "" {
		candidate := filepath.Join(r.GoPathBin, tool)
		if isExecutable(candidate) {
			return candidate, nil
		}
	}

	for _, lookup := range []func(string) (string, error){r.LookPath, r.ShellLookup} {
		if lookup == nil {
			continue
		}
		if path, err := lookup(tool); err == nil && path != "" {
			return path, nil
		}
	}

	return "", fmt.Errorf("ferramenta %q não encontrada: nem na configuração, nem no GOPATH/bin, nem no PATH", tool)
}

func isExecutable(path string) bool {
	info, err := os.Stat(path)
	if err != nil || info.IsDir() {
		return false
	}
	return info.Mode().Perm()&0o111 != 0
}

// ShellLookup procura a ferramenta no PATH de um shell de login, que é onde o
// setup.sh do gc-stack deixa o GOPATH/bin. Serve como produção do campo de mesmo
// nome no Resolver.
func ShellLookup(tool string) (string, error) {
	out, err := loginShell("command -v " + tool)
	if err != nil {
		return "", err
	}
	path := strings.TrimSpace(out)
	if path == "" {
		return "", fmt.Errorf("shell de login não achou %q", tool)
	}
	return path, nil
}

// ChildEnv monta o ambiente dos processos-filho a partir de um shell de login,
// não do ambiente do processo gráfico. Os scripts `up` dos .stack dependem disso:
// chamam `gc deployer install` pelo nome e leem GITHUB_ACCESS_TOKEN e HOST_HOME.
//
// GC_STACK_PATH é sempre sobrescrito com o caminho que o app tem como verdade.
func ChildEnv(stackPath string) []string {
	base := os.Environ()
	if out, err := loginShell("env"); err == nil {
		if parsed := parseEnv(out); len(parsed) > 0 {
			base = parsed
		}
	}

	env := make([]string, 0, len(base)+1)
	for _, kv := range base {
		if strings.HasPrefix(kv, "GC_STACK_PATH=") {
			continue
		}
		env = append(env, kv)
	}
	return append(env, "GC_STACK_PATH="+stackPath)
}

// loginShell roda um comando num shell de login não-interativo, que é o que
// carrega o ambiente real do dev sem trazer aliases junto.
func loginShell(command string) (string, error) {
	shell := os.Getenv("SHELL")
	if shell == "" {
		shell = "/bin/sh"
	}
	out, err := exec.Command(shell, "-lc", command).Output()
	return string(out), err
}

// parseEnv lê a saída de `env`, ignorando linhas que não sejam KEY=valor —
// valores multilinha aparecem como continuação e não têm sinal de igual próprio.
func parseEnv(raw string) []string {
	var env []string
	for _, line := range strings.Split(raw, "\n") {
		key, _, found := strings.Cut(line, "=")
		if !found || key == "" || strings.ContainsAny(key, " \t") {
			continue
		}
		env = append(env, line)
	}
	return env
}
