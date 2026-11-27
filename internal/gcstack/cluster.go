package gcstack

import (
	"context"
	"encoding/json"
	"os/exec"
	"strings"
)

// Nomes fixados pelo gc-stack em cli/internal/actions/cluster.go.
const (
	ClusterName  = "k8s-dev-env"
	RegistryName = "k8s-dev-env-registry"
)

// Node é um nó do cluster.
type Node struct {
	Name   string `json:"name"`
	Status string `json:"status"`
}

// ClusterState é o painel do cluster: o suficiente para o dev saber se pode
// trabalhar, sem virar um navegador de pods.
type ClusterState struct {
	Up              bool   `json:"up"`
	Nodes           []Node `json:"nodes"`
	RegistryUp      bool   `json:"registryUp"`
	IngressReady    bool   `json:"ingressReady"`
	HealthyReleases int    `json:"healthyReleases"`
	TotalReleases   int    `json:"totalReleases"`
}

// ParseKindClusters lê a saída de `kind get clusters`, que é uma lista de nomes
// crus — ou uma frase em inglês quando não há cluster nenhum.
func ParseKindClusters(raw []byte) []string {
	var names []string
	for _, line := range strings.Split(string(raw), "\n") {
		name := strings.TrimSpace(line)
		if name == "" || strings.Contains(name, " ") {
			continue
		}
		names = append(names, name)
	}
	return names
}

// ParseNodes lê a saída de `kubectl get nodes -o json`.
func ParseNodes(raw []byte) ([]Node, error) {
	var payload struct {
		Items []struct {
			Metadata struct {
				Name string `json:"name"`
			} `json:"metadata"`
			Status struct {
				Conditions []struct {
					Type   string `json:"type"`
					Status string `json:"status"`
				} `json:"conditions"`
			} `json:"status"`
		} `json:"items"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return nil, err
	}

	nodes := make([]Node, 0, len(payload.Items))
	for _, item := range payload.Items {
		node := Node{Name: item.Metadata.Name, Status: "NotReady"}
		for _, c := range item.Status.Conditions {
			if c.Type == "Ready" && c.Status == "True" {
				node.Status = "Ready"
			}
		}
		nodes = append(nodes, node)
	}
	return nodes, nil
}

// ClusterStatus lê o estado do cluster direto da fonte.
//
// Nenhuma falha aqui é erro de aplicação: um cluster parado, um kubectl ausente
// ou uma API fora do ar são todos a mesma resposta para quem desenha a tela —
// "não está de pé".
func ClusterStatus(ctx context.Context, r Resolver) (ClusterState, error) {
	var state ClusterState

	kind, err := r.Resolve("kind")
	if err != nil {
		return state, nil
	}
	out, err := output(ctx, kind, "get", "clusters")
	if err != nil {
		return state, nil
	}
	if !containsCluster(ParseKindClusters(out)) {
		return state, nil
	}

	state.RegistryUp = registryRunning(ctx, r)

	kubectl, err := r.Resolve("kubectl")
	if err != nil {
		return state, nil
	}
	raw, err := output(ctx, kubectl, "get", "nodes", "-o", "json")
	if err != nil {
		return state, nil
	}
	nodes, err := ParseNodes(raw)
	if err != nil {
		return state, nil
	}

	state.Up = true
	state.Nodes = nodes
	state.IngressReady = ingressReady(ctx, kubectl)

	releases, _ := ListReleases(ctx, r)
	state.TotalReleases = len(releases)
	for _, rel := range releases {
		if rel.Status == deployedStatus {
			state.HealthyReleases++
		}
	}
	return state, nil
}

func containsCluster(names []string) bool {
	for _, name := range names {
		if name == ClusterName {
			return true
		}
	}
	return false
}

// registryRunning checa o registry local que o gc-stack sobe junto do cluster.
func registryRunning(ctx context.Context, r Resolver) bool {
	docker, err := r.Resolve("docker")
	if err != nil {
		return false
	}
	out, err := output(ctx, docker, "inspect", "-f", "{{.State.Running}}", RegistryName)
	return err == nil && strings.TrimSpace(string(out)) == "true"
}

// ingressReady pergunta pelo deployment do ingress-nginx. Instalar um Ingress
// antes do webhook de admissão responder falha, então essa é a diferença entre
// "cluster de pé" e "cluster utilizável".
func ingressReady(ctx context.Context, kubectl string) bool {
	out, err := output(ctx, kubectl,
		"get", "deployment", "ingress-nginx-controller",
		"-n", "ingress-nginx",
		"-o", "jsonpath={.status.availableReplicas}")
	if err != nil {
		return false
	}
	value := strings.TrimSpace(string(out))
	return value != "" && value != "0"
}

func output(ctx context.Context, name string, args ...string) ([]byte, error) {
	return exec.CommandContext(ctx, name, args...).Output()
}
