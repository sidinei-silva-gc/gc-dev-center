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

// shellOperators encerram a lista de argumentos do deployer dentro do comando.
var shellOperators = []string{"&&", "||", ";", "|", ">", ">>", "<", "#"}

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

func extractDeployerArgs(command string) []string {
	normalized := strings.Join(strings.Fields(command), " ")

	for _, verb := range deployerVerbs {
		_, rest, found := strings.Cut(normalized, verb)
		if !found {
			continue
		}
		if names := takeUntilOperator(strings.Fields(rest)); len(names) > 0 {
			return names
		}
	}
	return nil
}

func takeUntilOperator(tokens []string) []string {
	var names []string
	for _, token := range tokens {
		for _, op := range shellOperators {
			if strings.HasPrefix(token, op) {
				return names
			}
		}
		names = append(names, token)
	}
	return names
}
