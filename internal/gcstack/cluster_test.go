package gcstack

import (
	"context"
	"errors"
	"slices"
	"testing"
)

func TestParseKindClustersFindsDevEnv(t *testing.T) {
	got := ParseKindClusters([]byte("outro-cluster\nk8s-dev-env\n"))

	if !slices.Contains(got, ClusterName) {
		t.Errorf("esperava %q na lista, recebeu %v", ClusterName, got)
	}
}

func TestParseKindClustersEmptyWhenNoClusters(t *testing.T) {
	if got := ParseKindClusters([]byte("\n")); len(got) != 0 {
		t.Errorf("esperava lista vazia, recebeu %v", got)
	}
}

func TestParseKindClustersIgnoresNoKindClustersMessage(t *testing.T) {
	// O kind escreve esta frase quando não há cluster nenhum.
	got := ParseKindClusters([]byte("No kind clusters found.\n"))

	if slices.Contains(got, ClusterName) {
		t.Errorf("a mensagem de 'nenhum cluster' não é um nome de cluster: %v", got)
	}
}

func TestParseNodesReadsReadyCondition(t *testing.T) {
	raw := []byte(`{"items":[
	  {"metadata":{"name":"k8s-dev-env-control-plane"},
	   "status":{"conditions":[
	     {"type":"MemoryPressure","status":"False"},
	     {"type":"Ready","status":"True"}]}}
	]}`)

	got, err := ParseNodes(raw)
	if err != nil {
		t.Fatalf("ParseNodes falhou: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("esperava 1 nó, recebeu %d", len(got))
	}
	if got[0].Name != "k8s-dev-env-control-plane" {
		t.Errorf("nome: recebeu %q", got[0].Name)
	}
	if got[0].Status != "Ready" {
		t.Errorf("status: esperava Ready, recebeu %q", got[0].Status)
	}
}

func TestParseNodesReportsNotReady(t *testing.T) {
	raw := []byte(`{"items":[
	  {"metadata":{"name":"n1"},
	   "status":{"conditions":[{"type":"Ready","status":"False"}]}}
	]}`)

	got, err := ParseNodes(raw)
	if err != nil {
		t.Fatalf("ParseNodes falhou: %v", err)
	}
	if got[0].Status != "NotReady" {
		t.Errorf("esperava NotReady, recebeu %q", got[0].Status)
	}
}

func failingResolver() Resolver {
	fail := func(string) (string, error) { return "", errors.New("não achado") }
	return Resolver{LookPath: fail, ShellLookup: fail}
}

func TestClusterStatusDownWhenKindListEmpty(t *testing.T) {
	state, err := ClusterStatus(context.Background(), failingResolver(), t.TempDir())
	if err != nil {
		t.Fatalf("cluster fora do ar não é erro: %v", err)
	}
	if state.Up {
		t.Error("sem kind disponível o cluster não está de pé")
	}
	if len(state.Nodes) != 0 {
		t.Errorf("esperava nenhum nó, recebeu %v", state.Nodes)
	}
}

func TestClusterStatusDownWhenKubectlFails(t *testing.T) {
	// kind responde que o cluster existe, mas o kubectl não alcança a API:
	// para quem está desenhando a tela, isso é "não está de pé", não um erro.
	state, err := ClusterStatus(context.Background(), failingResolver(), t.TempDir())
	if err != nil {
		t.Fatalf("esperava erro nil, recebeu %v", err)
	}
	if state.IngressReady {
		t.Error("sem kubectl não há como afirmar que o ingress está pronto")
	}
}
