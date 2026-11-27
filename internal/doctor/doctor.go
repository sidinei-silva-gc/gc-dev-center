// Package doctor verifica o que o GC Dev Center precisa para funcionar.
//
// Deliberadamente não replica os mínimos de versão do gc-stack: eles vivem em
// configs.ToolDependencies e quem os checa é o `gc doctor`, que o app oferece
// como botão separado. Duplicá-los aqui seria a dívida que diverge em silêncio.
//
// Checagens que exigem o cluster de pé (vault, credenciais AWS) também ficam de
// fora, para não reportar vermelho num host corretamente configurado com o
// cluster parado.
package doctor

import (
	"context"
	"fmt"
	"os/exec"
	"runtime"
	"strings"

	"github.com/GamersClub/gc-dev-center/internal/config"
	"github.com/GamersClub/gc-dev-center/internal/gcstack"
)

// Nomes dos checks que não são simplesmente o nome de uma ferramenta.
const (
	CheckOperatingSystem = "sistema operacional"
	CheckDockerDaemon    = "docker em execução"
	CheckGitHubKey       = "chave do github"
	CheckGCStack         = "gc-stack"
)

// requiredTools são os binários que o app precisa achar e executar.
var requiredTools = []string{"gc", "docker", "kind", "kubectl", "helm", "go", "gh"}

// Check é o resultado de uma verificação.
type Check struct {
	Name   string `json:"name"`
	OK     bool   `json:"ok"`
	Detail string `json:"detail"`
}

// Run executa todas as verificações. Nunca falha: um ambiente quebrado é
// justamente o que esta função existe para descrever.
func Run(ctx context.Context, r gcstack.Resolver, stackPath string) []Check {
	checks := []Check{operatingSystem()}

	var dockerPath string
	for _, tool := range requiredTools {
		path, err := r.Resolve(tool)
		if err != nil {
			checks = append(checks, Check{Name: tool, Detail: err.Error()})
			continue
		}
		if tool == "docker" {
			dockerPath = path
		}
		checks = append(checks, Check{Name: tool, OK: true, Detail: path})
	}

	checks = append(checks, dockerDaemon(ctx, dockerPath), githubKey(ctx, r), gcStack(stackPath))
	return checks
}

func operatingSystem() Check {
	detail := fmt.Sprintf("%s/%s", runtime.GOOS, runtime.GOARCH)

	if runtime.GOOS == "windows" {
		return Check{
			Name:   CheckOperatingSystem,
			Detail: detail + " — o GC Stack não roda em Windows nativo, use o WSL2",
		}
	}
	return Check{Name: CheckOperatingSystem, OK: true, Detail: detail}
}

// dockerDaemon separa "o binário existe" de "o daemon responde": com o Docker
// parado o comando está lá e nada funciona.
func dockerDaemon(ctx context.Context, dockerPath string) Check {
	if dockerPath == "" {
		return Check{Name: CheckDockerDaemon, Detail: "docker não encontrado"}
	}
	if err := exec.CommandContext(ctx, dockerPath, "info").Run(); err != nil {
		return Check{Name: CheckDockerDaemon, Detail: "o daemon do docker não respondeu"}
	}
	return Check{Name: CheckDockerDaemon, OK: true, Detail: "daemon respondendo"}
}

// githubKey pergunta ao próprio ssh qual identidade ele usaria para o github, o
// que respeita includeIf e entradas Host específicas na configuração do usuário.
// `ssh -G` apenas resolve a configuração: não abre conexão.
func githubKey(ctx context.Context, r gcstack.Resolver) Check {
	sshPath, err := r.Resolve("ssh")
	if err != nil {
		return Check{Name: CheckGitHubKey, Detail: "ssh não encontrado"}
	}

	out, err := exec.CommandContext(ctx, sshPath, "-G", "github.com").Output()
	if err != nil {
		return Check{Name: CheckGitHubKey, Detail: "não foi possível ler a configuração do ssh"}
	}

	for line := range strings.SplitSeq(string(out), "\n") {
		identity, found := strings.CutPrefix(strings.TrimSpace(line), "identityfile ")
		if !found {
			continue
		}
		path := expandHome(strings.TrimSpace(identity))
		if fileExists(path) {
			return Check{Name: CheckGitHubKey, OK: true, Detail: path}
		}
	}
	return Check{Name: CheckGitHubKey, Detail: "nenhuma identidade configurada para github.com existe em disco"}
}

func gcStack(stackPath string) Check {
	if stackPath == "" {
		return Check{Name: CheckGCStack, Detail: "nenhum caminho configurado"}
	}
	if !config.ValidStackPath(stackPath) {
		return Check{
			Name:   CheckGCStack,
			Detail: stackPath + " — não contém platform/ e projects/",
		}
	}
	return Check{Name: CheckGCStack, OK: true, Detail: stackPath}
}
