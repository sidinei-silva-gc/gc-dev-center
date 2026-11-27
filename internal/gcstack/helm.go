package gcstack

import (
	"context"
	"encoding/json"
	"os/exec"
)

// Release é um release helm instalado no cluster.
type Release struct {
	Name   string `json:"name"`
	Status string `json:"status"`
}

// deployedStatus é o único status do helm que significa "de pé".
//
// `helm status` sai com código 0 mesmo quando o release está failed, então
// qualquer checagem por código de saída trata release quebrado como saudável.
const deployedStatus = "deployed"

// ParseHelmList lê a saída de `helm list -o json`.
func ParseHelmList(raw []byte) ([]Release, error) {
	var releases []Release
	if err := json.Unmarshal(raw, &releases); err != nil {
		return nil, err
	}
	return releases, nil
}

// ListReleases devolve os releases instalados no cluster.
//
// Cluster fora do ar não é erro de aplicação: é a resposta "nada está rodando".
// Quem chama está montando uma tela, não diagnosticando o helm.
func ListReleases(ctx context.Context, r Resolver) ([]Release, error) {
	helm, err := r.Resolve("helm")
	if err != nil {
		return nil, nil
	}

	out, err := exec.CommandContext(ctx, helm, "list", "-A", "-o", "json").Output()
	if err != nil {
		return nil, nil
	}

	releases, err := ParseHelmList(out)
	if err != nil {
		return nil, nil
	}
	return releases, nil
}
