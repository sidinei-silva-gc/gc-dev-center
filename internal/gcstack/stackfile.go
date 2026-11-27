package gcstack

import (
	"fmt"
	"os"
	"strings"

	"github.com/goccy/go-yaml"
)

// Commands são os comandos que o .stack declara para o ciclo de vida do projeto.
type Commands struct {
	Up    string `yaml:"up"`
	Down  string `yaml:"down"`
	Check string `yaml:"check"`
}

// StackFile é o conteúdo de um arquivo .stack.
type StackFile struct {
	Dependencies []string `yaml:"dependencies"`
	Commands     Commands `yaml:"commands"`
	Localstack   string   `yaml:"localstack"`
}

// ParseStackFile lê e valida um .stack.
func ParseStackFile(path string) (*StackFile, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var sf StackFile
	if err := yaml.Unmarshal(data, &sf); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return &sf, nil
}

// deployerVerbs são as formas de invocar o deployer que carregam nomes de release.
var deployerVerbs = []string{"gc deployer check", "gc deployer uninstall"}

// segmentSeparators quebram uma string de comando em comandos individuais. Um
// .stack pode encadear várias chamadas ao deployer — service-matchmaking usa
// `&&` com quebra de linha — e cada uma declara releases diferentes.
var segmentSeparators = []string{"&&", "||", ";", "\n", "|"}

// ReleaseNames devolve os releases que o projeto instala.
//
// O .stack não tem campo para isso, e o nome do release raramente é o do projeto:
// worker-v1-go instala nove. Os nomes só existem como argumentos de
// `gc deployer check|uninstall` dentro da string de comando, então são extraídos
// por parse — o bash nunca é executado no caminho de leitura.
//
// Sem uma chamada ao deployer não há como saber os releases, e a resposta é uma
// lista vazia. Casar por prefixo do nome do projeto inventaria releases que o
// .stack não declara e impediria distinguir "rodando" de "parcial".
func (s *StackFile) ReleaseNames() []string {
	for _, cmd := range []string{s.Commands.Check, s.Commands.Down} {
		if names := extractDeployerArgs(cmd); len(names) > 0 {
			return names
		}
	}
	return nil
}

// extractDeployerArgs varre todos os comandos encadeados, não só o primeiro.
func extractDeployerArgs(command string) []string {
	var names []string
	seen := map[string]bool{}

	for _, segment := range splitSegments(command) {
		for _, name := range argsAfterVerb(segment) {
			if !seen[name] {
				seen[name] = true
				names = append(names, name)
			}
		}
	}
	return names
}

// splitSegments quebra a string em comandos individuais.
func splitSegments(command string) []string {
	segments := []string{command}

	for _, sep := range segmentSeparators {
		var next []string
		for _, segment := range segments {
			next = append(next, strings.Split(segment, sep)...)
		}
		segments = next
	}
	return segments
}

// argsAfterVerb devolve os argumentos de uma única invocação do deployer.
// A continuação de linha do shell (`\`) sobra depois da quebra e não é um nome.
func argsAfterVerb(segment string) []string {
	normalized := strings.Join(strings.Fields(segment), " ")

	for _, verb := range deployerVerbs {
		rest, found := strings.CutPrefix(normalized, verb)
		if !found {
			continue
		}
		var names []string
		for _, token := range strings.Fields(rest) {
			if token == "\\" {
				continue
			}
			names = append(names, token)
		}
		return names
	}
	return nil
}
