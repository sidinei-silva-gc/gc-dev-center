package gcstack

import (
	"context"
	"testing"
)

func TestNewResolverWiresLookupsAndGoPathBin(t *testing.T) {
	r := NewResolver(map[string]string{"gc": "/x/gc"})

	if r.LookPath == nil {
		t.Error("LookPath deveria estar ligado ao exec.LookPath")
	}
	if r.ShellLookup == nil {
		t.Error("ShellLookup deveria estar ligado à consulta no shell de login")
	}
	if r.GoPathBin == "" {
		t.Error("GoPathBin deveria apontar para o bin do GOPATH")
	}
	if r.Configured["gc"] != "/x/gc" {
		t.Errorf("a configuração deveria ser preservada, recebeu %v", r.Configured)
	}
}

func TestProjectsCombinesCatalogAndStatus(t *testing.T) {
	root := buildStackRoot(t)

	// Sem helm resolvível não há release nenhum: tudo que declara release está
	// parado, e o que não declara é desconhecido.
	views, err := Projects(context.Background(), failingResolver(), root)
	if err != nil {
		t.Fatalf("Projects falhou: %v", err)
	}

	byID := make(map[string]ProjectView, len(views))
	for _, v := range views {
		byID[v.ID] = v
	}

	if got := byID["alpha"].Status; got != StatusStopped {
		t.Errorf("alpha declara release e nada está de pé: esperava %q, recebeu %q", StatusStopped, got)
	}
	if got := byID["legacy"].Status; got != StatusUnknown {
		t.Errorf("legacy não declara release: esperava %q, recebeu %q", StatusUnknown, got)
	}
	if got := byID["stacks/v1"].Status; got != StatusStopped {
		t.Errorf("bundle com dependências paradas: esperava %q, recebeu %q", StatusStopped, got)
	}
	if byID["alpha"].Name != "alpha" {
		t.Error("a view deveria carregar os campos do projeto")
	}
}

func TestProjectsErrorsWhenStackPathInvalid(t *testing.T) {
	if _, err := Projects(context.Background(), failingResolver(), t.TempDir()); err == nil {
		t.Error("esperava erro quando o caminho não é um gc-stack")
	}
}
