package gcstack

import (
	"context"
	"errors"
	"testing"
)

func releases(pairs ...string) []Release {
	var out []Release
	for i := 0; i < len(pairs); i += 2 {
		out = append(out, Release{Name: pairs[i], Status: pairs[i+1]})
	}
	return out
}

func TestParseHelmListReadsNameAndStatus(t *testing.T) {
	raw := []byte(`[
	  {"name":"alpha-api","namespace":"default","revision":"3","status":"deployed","chart":"app-1.0.0"},
	  {"name":"alpha-cron","namespace":"default","revision":"1","status":"failed","chart":"app-1.0.0"}
	]`)

	got, err := ParseHelmList(raw)
	if err != nil {
		t.Fatalf("ParseHelmList falhou: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("esperava 2 releases, recebeu %d", len(got))
	}
	if got[0].Name != "alpha-api" || got[0].Status != "deployed" {
		t.Errorf("primeiro release: recebeu %+v", got[0])
	}
	if got[1].Status != "failed" {
		t.Errorf("segundo release: esperava failed, recebeu %q", got[1].Status)
	}
}

func TestParseHelmListAcceptsEmptyOutput(t *testing.T) {
	got, err := ParseHelmList([]byte(`[]`))
	if err != nil {
		t.Fatalf("lista vazia não é erro: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("esperava nenhum release, recebeu %v", got)
	}
}

func TestProjectStatusRunningWhenAllDeployed(t *testing.T) {
	p := Project{Releases: []string{"a", "b", "c"}}
	rs := releases("a", "deployed", "b", "deployed", "c", "deployed")

	if got := ProjectStatus(p, rs); got != StatusRunning {
		t.Errorf("esperava %q, recebeu %q", StatusRunning, got)
	}
}

func TestProjectStatusPartialWhenSomeDeployed(t *testing.T) {
	p := Project{Releases: []string{"a", "b", "c"}}
	rs := releases("a", "deployed", "b", "deployed")

	if got := ProjectStatus(p, rs); got != StatusPartial {
		t.Errorf("esperava %q, recebeu %q", StatusPartial, got)
	}
}

func TestProjectStatusTreatsFailedAsNotDeployed(t *testing.T) {
	p := Project{Releases: []string{"a", "b"}}
	rs := releases("a", "deployed", "b", "failed")

	// helm status sai 0 mesmo com release failed; só "deployed" conta como de pé.
	if got := ProjectStatus(p, rs); got != StatusPartial {
		t.Errorf("release failed não está de pé: esperava %q, recebeu %q", StatusPartial, got)
	}
}

func TestProjectStatusStoppedWhenNoneFound(t *testing.T) {
	p := Project{Releases: []string{"a", "b"}}

	if got := ProjectStatus(p, nil); got != StatusStopped {
		t.Errorf("esperava %q, recebeu %q", StatusStopped, got)
	}
}

func TestProjectStatusUnknownWhenNoReleasesIdentified(t *testing.T) {
	p := Project{Releases: nil}
	rs := releases("qualquer-coisa", "deployed")

	if got := ProjectStatus(p, rs); got != StatusUnknown {
		t.Errorf("sem release declarado o status é desconhecido, recebeu %q", got)
	}
}

func TestBundleStatusAggregatesDependencies(t *testing.T) {
	cases := []struct {
		name string
		deps []Status
		want Status
	}{
		{"todas rodando", []Status{StatusRunning, StatusRunning}, StatusRunning},
		{"mistura", []Status{StatusRunning, StatusStopped}, StatusPartial},
		{"todas paradas", []Status{StatusStopped, StatusStopped}, StatusStopped},
		{"parcial contamina", []Status{StatusRunning, StatusPartial}, StatusPartial},
		{"sem dependências", nil, StatusUnknown},
		{"desconhecida é ignorada", []Status{StatusRunning, StatusUnknown}, StatusRunning},
		{"só desconhecidas", []Status{StatusUnknown}, StatusUnknown},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := BundleStatus(tc.deps); got != tc.want {
				t.Errorf("esperava %q, recebeu %q", tc.want, got)
			}
		})
	}
}

func TestCatalogStatusResolvesBundlesFromDependencies(t *testing.T) {
	projects := []Project{
		{ID: "alpha", Group: GroupServices, Releases: []string{"alpha-api"}},
		{ID: "beta", Group: GroupServices, Releases: []string{"beta-api"}},
		{ID: "stacks/v1", Group: GroupStacks, Dependencies: []string{"alpha", "beta"}},
	}
	rs := releases("alpha-api", "deployed", "beta-api", "deployed")

	got := CatalogStatus(projects, rs)

	if got["alpha"] != StatusRunning {
		t.Errorf("alpha: esperava %q, recebeu %q", StatusRunning, got["alpha"])
	}
	if got["stacks/v1"] != StatusRunning {
		t.Errorf("bundle deveria agregar as dependências: recebeu %q", got["stacks/v1"])
	}
}

func TestCatalogStatusBundleIsPartialWhenOneDependencyIsDown(t *testing.T) {
	projects := []Project{
		{ID: "alpha", Group: GroupServices, Releases: []string{"alpha-api"}},
		{ID: "beta", Group: GroupServices, Releases: []string{"beta-api"}},
		{ID: "stacks/v1", Group: GroupStacks, Dependencies: []string{"alpha", "beta"}},
	}
	rs := releases("alpha-api", "deployed")

	if got := CatalogStatus(projects, rs)["stacks/v1"]; got != StatusPartial {
		t.Errorf("esperava %q, recebeu %q", StatusPartial, got)
	}
}

func TestCatalogStatusIgnoresUnknownDependency(t *testing.T) {
	projects := []Project{
		{ID: "stacks/v1", Group: GroupStacks, Dependencies: []string{"nao-existe"}},
	}

	if got := CatalogStatus(projects, nil)["stacks/v1"]; got != StatusUnknown {
		t.Errorf("dependência fora do catálogo: esperava %q, recebeu %q", StatusUnknown, got)
	}
}

func TestListReleasesReturnsEmptyWhenClusterDown(t *testing.T) {
	r := Resolver{
		LookPath:    func(string) (string, error) { return "", errors.New("sem helm") },
		ShellLookup: func(string) (string, error) { return "", errors.New("sem helm") },
	}

	got, err := ListReleases(context.Background(), r, t.TempDir())
	if err != nil {
		t.Fatalf("cluster fora do ar não é erro de aplicação: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("esperava nenhum release, recebeu %v", got)
	}
}
