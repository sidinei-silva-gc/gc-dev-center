package gcstack

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Group diz de onde o projeto vem na árvore do gc-stack.
type Group string

const (
	GroupServices Group = "servicos"
	GroupPlatform Group = "plataforma"
	GroupStacks   Group = "stacks"
)

// Project é uma entrada do catálogo do gc-stack.
type Project struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	Group        Group    `json:"group"`
	Path         string   `json:"path"`
	Parent       string   `json:"parent,omitempty"`
	Cloned       bool     `json:"cloned"`
	HasStackFile bool     `json:"hasStackFile"`
	Invalid      bool     `json:"invalid"`
	Dependencies []string `json:"dependencies"`
	Releases     []string `json:"releases"`
}

// Catalog descobre os projetos do gc-stack.
//
// O universo de projetos é o conjunto de diretórios que existem em disco:
// o gc-stack não mantém lista de projetos ainda não clonados, e `gc project init`
// recebe um nome digitado. Um diretório vazio é um clone que não aconteceu.
func Catalog(stackPath string) ([]Project, error) {
	var projects []Project

	services, err := scanProjectDirs(filepath.Join(stackPath, "projects"), GroupServices)
	if err != nil {
		return nil, err
	}
	projects = append(projects, services...)

	platform, err := scanProjectDirs(filepath.Join(stackPath, "platform", "projects"), GroupPlatform)
	if err != nil {
		return nil, err
	}
	projects = append(projects, platform...)

	// Os bundles são arquivos <nome>.stack soltos, não diretórios.
	bundles, err := scanBundles(filepath.Join(stackPath, "platform", "projects", "stacks"))
	if err != nil {
		return nil, err
	}
	projects = append(projects, bundles...)

	sort.Slice(projects, func(i, j int) bool { return projects[i].ID < projects[j].ID })
	return projects, nil
}

func scanProjectDirs(root string, group Group) ([]Project, error) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}

	var projects []Project
	for _, entry := range entries {
		if !entry.IsDir() || entry.Name() == "stacks" {
			continue
		}

		dir := filepath.Join(root, entry.Name())
		p := newProject(entry.Name(), entry.Name(), group, dir, "")
		projects = append(projects, p)
		projects = append(projects, discoverSubprojects(dir, entry.Name(), group)...)
	}
	return projects, nil
}

// prunedDirs nunca contêm subprojetos: são dependências de terceiros, artefatos
// de build ou histórico do git. Descer neles custa segundos numa árvore real.
var prunedDirs = map[string]bool{
	".git": true, "node_modules": true, "vendor": true, "dist": true,
	"build": true, "target": true, ".venv": true, ".terraform": true,
	".next": true, "coverage": true,
}

// maxSubprojectDepth limita quão fundo um .stack pode estar para contar como
// subprojeto. O mais fundo que o gc-stack tem é service-gcid/services/kratos.
const maxSubprojectDepth = 3

// discoverSubprojects acha .stack aninhados, como mysql/mcp ou
// service-gcid/services/kratos. O subprojeto herda o grupo do pai.
func discoverSubprojects(dir, parent string, group Group) []Project {
	var projects []Project

	_ = filepath.WalkDir(dir, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return nil
		}

		if entry.IsDir() {
			if path == dir {
				return nil
			}
			if prunedDirs[entry.Name()] || depthBelow(dir, path) > maxSubprojectDepth {
				return filepath.SkipDir
			}
			return nil
		}

		if entry.Name() != ".stack" {
			return nil
		}
		subDir := filepath.Dir(path)
		if subDir == dir {
			return nil // é o .stack do próprio projeto
		}
		name := filepath.Base(subDir)
		projects = append(projects, newProject(parent+"/"+name, name, group, subDir, parent))
		return nil
	})

	return projects
}

func depthBelow(root, path string) int {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return maxSubprojectDepth + 1
	}
	return len(strings.Split(rel, string(filepath.Separator)))
}

func scanBundles(dir string) ([]Project, error) {
	entries, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	var projects []Project
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".stack") {
			continue
		}
		name := strings.TrimSuffix(entry.Name(), ".stack")
		// O `gc` resolve projetos por diretório; os bundles só são alcançáveis
		// como subprojetos da pasta stacks. Os guias invocam `stacks/<nome>`.
		p := Project{
			ID:           "stacks/" + name,
			Name:         name,
			Group:        GroupStacks,
			Path:         dir,
			Cloned:       true,
			HasStackFile: true,
		}
		applyStackFile(&p, filepath.Join(dir, entry.Name()))
		projects = append(projects, p)
	}
	return projects, nil
}

func newProject(id, name string, group Group, dir, parent string) Project {
	p := Project{
		ID:     id,
		Name:   name,
		Group:  group,
		Path:   dir,
		Parent: parent,
		Cloned: hasContent(dir),
	}

	stackPath := filepath.Join(dir, ".stack")
	if _, err := os.Stat(stackPath); err == nil {
		p.HasStackFile = true
		applyStackFile(&p, stackPath)
	}
	return p
}

// applyStackFile preenche dependências e releases. Um .stack ilegível marca só
// este projeto como inválido — o catálogo inteiro continua de pé.
func applyStackFile(p *Project, stackPath string) {
	sf, err := ParseStackFile(stackPath)
	if err != nil {
		p.Invalid = true
		return
	}
	p.Dependencies = sf.Dependencies
	p.Releases = sf.ReleaseNames()
}

// hasContent diz se o diretório tem algum arquivo. Um diretório vazio é um
// projeto que nunca foi clonado, ou um clone interrompido.
func hasContent(dir string) bool {
	entries, err := os.ReadDir(dir)
	return err == nil && len(entries) > 0
}

// UpArgs monta o comando que sobe o projeto. O `gc` resolve as dependências
// sozinho, inclusive as de um bundle.
func UpArgs(p Project) []string {
	return []string{"project", "up", p.ID}
}

// DownArgs monta o comando que desce o projeto.
//
// Um bundle precisa ser expandido nas suas dependências: `gc project down` não
// percorre dependências — ao contrário do up — e o `down` de um bundle é
// `echo ok`. Mandar o bundle derrubaria nada e ainda sairia com sucesso, que é
// pior do que falhar.
func DownArgs(p Project) []string {
	if p.Group != GroupStacks {
		return []string{"project", "down", p.ID}
	}
	if len(p.Dependencies) == 0 {
		return nil
	}
	return append([]string{"project", "down"}, p.Dependencies...)
}
