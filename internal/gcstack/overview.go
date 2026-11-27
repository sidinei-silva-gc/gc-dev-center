package gcstack

import (
	"context"
	"go/build"
	"os"
	"os/exec"
	"path/filepath"
)

// ProjectView é um projeto com o seu estado no cluster já resolvido. É o que a
// interface consome: a tela não cruza catálogo com releases por conta própria.
type ProjectView struct {
	Project
	Status Status `json:"status"`
}

// NewResolver monta o Resolver de produção.
func NewResolver(configured map[string]string) Resolver {
	return Resolver{
		Configured:  configured,
		GoPathBin:   goPathBin(),
		LookPath:    exec.LookPath,
		ShellLookup: ShellLookup,
	}
}

// goPathBin acha o bin do GOPATH, que é onde o setup.sh do gc-stack instala o gc.
func goPathBin() string {
	if gopath := os.Getenv("GOPATH"); gopath != "" {
		return filepath.Join(gopath, "bin")
	}
	if gobin := os.Getenv("GOBIN"); gobin != "" {
		return gobin
	}
	return filepath.Join(build.Default.GOPATH, "bin")
}

// Projects devolve o catálogo com o status de cada projeto já resolvido.
//
// Cluster parado não é erro: os releases vêm vazios e todo projeto que declara
// release aparece como parado. Erro aqui significa que o caminho do gc-stack não
// serve, que é um problema de configuração e não de ambiente.
func Projects(ctx context.Context, r Resolver, stackPath string) ([]ProjectView, error) {
	projects, err := Catalog(stackPath)
	if err != nil {
		return nil, err
	}

	releases, err := ListReleases(ctx, r, stackPath)
	if err != nil {
		return nil, err
	}

	status := CatalogStatus(projects, releases)
	views := make([]ProjectView, 0, len(projects))
	for _, p := range projects {
		views = append(views, ProjectView{Project: p, Status: status[p.ID]})
	}
	return views, nil
}
