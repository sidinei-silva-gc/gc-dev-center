package gcstack

import (
	"context"
	"encoding/json"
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
func ListReleases(ctx context.Context, r Resolver, stackPath string) ([]Release, error) {
	out, err := readCommand(ctx, r, stackPath, "helm", "list", "-A", "-o", "json")
	if err != nil {
		return nil, nil
	}

	releases, err := ParseHelmList(out)
	if err != nil {
		return nil, nil
	}
	return releases, nil
}
