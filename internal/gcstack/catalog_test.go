package gcstack

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const stackSingle = `dependencies:
- postgres
commands:
  up: .infra/deploy-dev.sh
  down: gc deployer uninstall alpha-api
  check: gc deployer check alpha-api
`

const stackBundle = `dependencies:
- alpha
- mysql
commands:
  up: "echo ok"
  down: "echo ok"
  check: "echo ok"
`

const stackBroken = "dependencies:\n  - mysql\n commands:\n    up: \"mal indentado\n"

// buildStackRoot monta uma árvore de gc-stack em disco para o teste. É feita em
// tempo de execução porque um dos casos é um diretório vazio, que o git não
// versiona.
func buildStackRoot(t *testing.T) string {
	t.Helper()
	root := t.TempDir()

	write := func(rel, content string) {
		path := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	write("projects/alpha/.stack", stackSingle)
	write("projects/gamma/.stack", stackBroken)
	write("projects/legacy/README.md", "projeto clonado sem .stack\n")
	write("platform/projects/mysql/.stack", stackSingle)
	write("platform/projects/mysql/mcp/.stack", stackSingle)
	write("platform/projects/stacks/v1.stack", stackBundle)

	// beta existe mas está vazio: clone interrompido ou nunca feito.
	if err := os.MkdirAll(filepath.Join(root, "projects", "beta"), 0o755); err != nil {
		t.Fatal(err)
	}
	return root
}

func catalogByID(t *testing.T, root string) map[string]Project {
	t.Helper()
	projects, err := Catalog(root)
	if err != nil {
		t.Fatalf("Catalog falhou: %v", err)
	}
	byID := make(map[string]Project, len(projects))
	for _, p := range projects {
		byID[p.ID] = p
	}
	return byID
}

func TestCatalogGroupsByOrigin(t *testing.T) {
	got := catalogByID(t, buildStackRoot(t))

	for id, want := range map[string]Group{
		"alpha": GroupServices,
		"mysql": GroupPlatform,
		"stacks/v1": GroupStacks,
	} {
		p, ok := got[id]
		if !ok {
			t.Errorf("projeto %q ausente do catálogo", id)
			continue
		}
		if p.Group != want {
			t.Errorf("%s: esperava grupo %q, recebeu %q", id, want, p.Group)
		}
	}
}

func TestCatalogMarksUncloned(t *testing.T) {
	got := catalogByID(t, buildStackRoot(t))

	beta, ok := got["beta"]
	if !ok {
		t.Fatal("diretório vazio deveria aparecer como projeto não clonado")
	}
	if beta.Cloned {
		t.Error("diretório vazio não é um projeto clonado")
	}
}

func TestCatalogMarksClonedProjectWithoutStackFile(t *testing.T) {
	got := catalogByID(t, buildStackRoot(t))

	legacy, ok := got["legacy"]
	if !ok {
		t.Fatal("projeto legado deveria aparecer no catálogo")
	}
	if !legacy.Cloned {
		t.Error("projeto com arquivos é clonado, mesmo sem .stack")
	}
	if legacy.HasStackFile {
		t.Error("legacy não tem .stack")
	}
	if legacy.Invalid {
		t.Error("ausência de .stack não é invalidez")
	}
}

func TestCatalogSurvivesInvalidStackFile(t *testing.T) {
	got := catalogByID(t, buildStackRoot(t))

	gamma, ok := got["gamma"]
	if !ok {
		t.Fatal("projeto com .stack inválido deveria continuar no catálogo")
	}
	if !gamma.Invalid {
		t.Error("gamma tem .stack ilegível e deveria estar marcado como inválido")
	}
	// O catálogo inteiro sobrevive a um .stack quebrado.
	if _, ok := got["alpha"]; !ok {
		t.Error("um .stack inválido não pode derrubar os outros projetos")
	}
}

func TestCatalogNestsSubprojects(t *testing.T) {
	got := catalogByID(t, buildStackRoot(t))

	mcp, ok := got["mysql/mcp"]
	if !ok {
		t.Fatal("subprojeto mysql/mcp ausente do catálogo")
	}
	if mcp.Parent != "mysql" {
		t.Errorf("Parent: esperava mysql, recebeu %q", mcp.Parent)
	}
	if mcp.Group != GroupPlatform {
		t.Errorf("subprojeto herda o grupo do pai, recebeu %q", mcp.Group)
	}
}

func TestCatalogReadsBundleDependencies(t *testing.T) {
	got := catalogByID(t, buildStackRoot(t))

	v1 := got["stacks/v1"]
	want := []string{"alpha", "mysql"}
	if !slices.Equal(v1.Dependencies, want) {
		t.Errorf("Dependencies: esperava %v, recebeu %v", want, v1.Dependencies)
	}
	if len(v1.Releases) != 0 {
		t.Errorf("bundle não declara release, recebeu %v", v1.Releases)
	}
}

func TestCatalogReadsReleases(t *testing.T) {
	got := catalogByID(t, buildStackRoot(t))

	want := []string{"alpha-api"}
	if !slices.Equal(got["alpha"].Releases, want) {
		t.Errorf("Releases: esperava %v, recebeu %v", want, got["alpha"].Releases)
	}
}

func TestCatalogErrorsWhenStackPathUnreadable(t *testing.T) {
	if _, err := Catalog(filepath.Join(t.TempDir(), "nao-existe")); err == nil {
		t.Error("esperava erro quando o caminho do gc-stack não existe")
	}
}

func TestCatalogIgnoresVendoredDirectories(t *testing.T) {
	root := buildStackRoot(t)

	// Um .stack dentro de node_modules ou .git é dependência de terceiro ou
	// lixo de histórico, nunca um subprojeto.
	for _, rel := range []string{
		"projects/alpha/node_modules/pacote/.stack",
		"projects/alpha/.git/modules/x/.stack",
		"projects/alpha/vendor/lib/.stack",
	} {
		path := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(stackSingle), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	for id := range catalogByID(t, root) {
		if strings.Contains(id, "pacote") || strings.Contains(id, "lib") || strings.Contains(id, "x") {
			t.Errorf("catálogo capturou um .stack vendorizado: %q", id)
		}
	}
}

func TestCatalogIgnoresDeeplyNestedStackFiles(t *testing.T) {
	root := buildStackRoot(t)

	deep := filepath.Join(root, "projects/alpha/a/b/c/d/.stack")
	if err := os.MkdirAll(filepath.Dir(deep), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(deep, []byte(stackSingle), 0o644); err != nil {
		t.Fatal(err)
	}

	if _, ok := catalogByID(t, root)["alpha/d"]; ok {
		t.Error("subprojeto fundo demais não deveria entrar no catálogo")
	}
}

func TestCatalogPrefixesBundleIDWithStacks(t *testing.T) {
	// O `gc` resolve projetos por diretório, e os bundles são arquivos soltos
	// dentro de platform/projects/stacks. Os guias do gc-stack os invocam como
	// `gc project up stacks/<nome>`; sem o prefixo o comando falha.
	got := catalogByID(t, buildStackRoot(t))

	bundle, ok := got["stacks/v1"]
	if !ok {
		t.Fatalf("esperava o bundle com ID stacks/v1, recebi %v", keysOf(got))
	}
	if bundle.Name != "v1" {
		t.Errorf("o nome exibido continua sendo v1, recebeu %q", bundle.Name)
	}
	if _, bare := got["v1"]; bare {
		t.Error("o ID sem prefixo não deveria existir")
	}
}

func keysOf(m map[string]Project) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}

func TestUpArgsUsesTheProjectID(t *testing.T) {
	p := Project{ID: "stacks/v1", Group: GroupStacks, Dependencies: []string{"alpha", "mysql"}}

	want := []string{"project", "up", "stacks/v1"}
	if got := UpArgs(p); !slices.Equal(got, want) {
		t.Errorf("esperava %v, recebeu %v", want, got)
	}
}

func TestDownArgsExpandsBundleIntoDependencies(t *testing.T) {
	// `gc project down` não percorre dependências, e o `down` de um bundle é
	// `echo ok`: mandar o bundle derrubaria nada e ainda sairia com sucesso.
	p := Project{ID: "stacks/v1", Group: GroupStacks, Dependencies: []string{"alpha", "mysql"}}

	want := []string{"project", "down", "alpha", "mysql"}
	if got := DownArgs(p); !slices.Equal(got, want) {
		t.Errorf("esperava %v, recebeu %v", want, got)
	}
}

func TestDownArgsUsesTheProjectIDForNonBundles(t *testing.T) {
	p := Project{ID: "alpha", Group: GroupServices, Dependencies: []string{"postgres"}}

	want := []string{"project", "down", "alpha"}
	if got := DownArgs(p); !slices.Equal(got, want) {
		t.Errorf("dependências não são derrubadas junto: esperava %v, recebeu %v", want, got)
	}
}

func TestDownArgsEmptyForBundleWithoutDependencies(t *testing.T) {
	p := Project{ID: "stacks/vazio", Group: GroupStacks}

	if got := DownArgs(p); got != nil {
		t.Errorf("sem dependências não há o que descer, recebeu %v", got)
	}
}
