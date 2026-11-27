package gcstack

import (
	"path/filepath"
	"slices"
	"testing"
)

func parseFixture(t *testing.T, name string) *StackFile {
	t.Helper()
	sf, err := ParseStackFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatalf("ParseStackFile(%s) falhou: %v", name, err)
	}
	return sf
}

func TestParseReadsDependenciesAndCommands(t *testing.T) {
	sf := parseFixture(t, "worker-v1-go.stack")

	want := []string{"mysql", "localstack"}
	if !slices.Equal(sf.Dependencies, want) {
		t.Errorf("Dependencies: esperava %v, recebeu %v", want, sf.Dependencies)
	}
	if sf.Commands.Up != ".infra/deploy-dev.sh" {
		t.Errorf("Up: esperava .infra/deploy-dev.sh, recebeu %q", sf.Commands.Up)
	}
	if sf.Localstack != ".infra/localstack.sh" {
		t.Errorf("Localstack: esperava .infra/localstack.sh, recebeu %q", sf.Localstack)
	}
}

func TestReleaseNamesFromMultilineCheck(t *testing.T) {
	got := parseFixture(t, "worker-v1-go.stack").ReleaseNames()

	if len(got) != 9 {
		t.Fatalf("esperava 9 releases, recebeu %d: %v", len(got), got)
	}
	if got[0] != "worker-v1-go-create-match" {
		t.Errorf("primeiro release: esperava worker-v1-go-create-match, recebeu %q", got[0])
	}
	if got[8] != "worker-v1-go-process-match" {
		t.Errorf("último release: esperava worker-v1-go-process-match, recebeu %q", got[8])
	}
}

func TestReleaseNamesFromSingleLineCheck(t *testing.T) {
	got := parseFixture(t, "single.stack").ReleaseNames()

	want := []string{"service-account-backend"}
	if !slices.Equal(got, want) {
		t.Errorf("esperava %v, recebeu %v", want, got)
	}
}

func TestReleaseNamesComeFromDeployerArgsNotProjectName(t *testing.T) {
	got := parseFixture(t, "payment.stack").ReleaseNames()

	want := []string{
		"service-payment-system-api",
		"service-payment-system-cron",
		"service-payment-system-worker",
	}
	if !slices.Equal(got, want) {
		t.Fatalf("esperava %v, recebeu %v", want, got)
	}
	// O nome do projeto nunca é um release por si só: casar por prefixo
	// inventaria um release que o .stack não declara.
	if slices.Contains(got, "service-payment-system") {
		t.Error("o nome do projeto não é um release")
	}
}

func TestReleaseNamesEmptyForEchoCommand(t *testing.T) {
	if got := parseFixture(t, "bundle.stack").ReleaseNames(); len(got) != 0 {
		t.Errorf("bundle não declara release, recebeu %v", got)
	}
}

func TestReleaseNamesEmptyForNonDeployerCommand(t *testing.T) {
	if got := parseFixture(t, "script.stack").ReleaseNames(); len(got) != 0 {
		t.Errorf("check que roda script próprio não declara release, recebeu %v", got)
	}
}

func TestReleaseNamesFallsBackToDownWhenCheckHasNone(t *testing.T) {
	sf := &StackFile{Commands: Commands{
		Check: ".infra/check-dev.sh",
		Down:  "gc deployer uninstall alfa beta",
	}}

	want := []string{"alfa", "beta"}
	if got := sf.ReleaseNames(); !slices.Equal(got, want) {
		t.Errorf("esperava %v, recebeu %v", want, got)
	}
}

func TestReleaseNamesStopsAtShellOperator(t *testing.T) {
	sf := &StackFile{Commands: Commands{
		Check: "gc deployer check alfa beta && echo pronto",
	}}

	want := []string{"alfa", "beta"}
	if got := sf.ReleaseNames(); !slices.Equal(got, want) {
		t.Errorf("esperava %v, recebeu %v", want, got)
	}
}

func TestParseReturnsErrorOnInvalidYAML(t *testing.T) {
	if _, err := ParseStackFile(filepath.Join("testdata", "broken.stack")); err == nil {
		t.Error("esperava erro em YAML inválido")
	}
}

func TestParseReturnsErrorWhenFileMissing(t *testing.T) {
	if _, err := ParseStackFile(filepath.Join("testdata", "nao-existe.stack")); err == nil {
		t.Error("esperava erro para arquivo inexistente")
	}
}

func TestReleaseNamesFindsEveryDeployerInvocation(t *testing.T) {
	// service-matchmaking encadeia duas chamadas ao deployer com && e quebra de
	// linha. Ler só a primeira diria "rodando" com o worker caído — exatamente a
	// mentira que declarar os releases existe para evitar.
	got := parseFixture(t, "matchmaking.stack").ReleaseNames()

	want := []string{"service-matchmaking", "service-matchmaking-worker"}
	if !slices.Equal(got, want) {
		t.Errorf("esperava %v, recebeu %v", want, got)
	}
}

func TestReleaseNamesNeverReturnsDeployerVerbs(t *testing.T) {
	// Uma lista por linha, sem &&: o fallback para Down não pode capturar as
	// palavras do próprio comando como se fossem nomes de release.
	sf := &StackFile{Commands: Commands{
		Down: "gc deployer uninstall alfa\ngc deployer uninstall beta",
	}}

	got := sf.ReleaseNames()
	for _, forbidden := range []string{"gc", "deployer", "uninstall", "check"} {
		if slices.Contains(got, forbidden) {
			t.Errorf("%q não é nome de release: %v", forbidden, got)
		}
	}
	if want := []string{"alfa", "beta"}; !slices.Equal(got, want) {
		t.Errorf("esperava %v, recebeu %v", want, got)
	}
}

func TestReleaseNamesDeduplicates(t *testing.T) {
	sf := &StackFile{Commands: Commands{
		Check: "gc deployer check alfa && gc deployer check alfa",
	}}

	if want := []string{"alfa"}; !slices.Equal(sf.ReleaseNames(), want) {
		t.Errorf("esperava %v, recebeu %v", want, sf.ReleaseNames())
	}
}
