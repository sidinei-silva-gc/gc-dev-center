package gcstack

// Status é o estado de um projeto no cluster.
type Status string

const (
	StatusRunning Status = "rodando"
	StatusPartial Status = "parcial"
	StatusStopped Status = "parado"
	// StatusUnknown é a resposta honesta quando o .stack não declara seus
	// releases: sem o denominador não dá para separar "rodando" de "parcial".
	StatusUnknown Status = "desconhecido"
)

// ProjectStatus cruza os releases que o projeto declara com os que estão no
// cluster. Só "deployed" conta como de pé.
func ProjectStatus(p Project, releases []Release) Status {
	if len(p.Releases) == 0 {
		return StatusUnknown
	}

	deployed := make(map[string]bool, len(releases))
	for _, r := range releases {
		if r.Status == deployedStatus {
			deployed[r.Name] = true
		}
	}

	up := 0
	for _, name := range p.Releases {
		if deployed[name] {
			up++
		}
	}

	switch up {
	case 0:
		return StatusStopped
	case len(p.Releases):
		return StatusRunning
	default:
		return StatusPartial
	}
}

// BundleStatus agrega o estado das dependências de um bundle de stacks, que não
// instala release próprio — seu `check` é literalmente `echo ok`.
//
// Dependências de status desconhecido são ignoradas: não se sabe nada sobre elas,
// e deixá-las contar como paradas mentiria sobre o bundle.
func BundleStatus(deps []Status) Status {
	var running, stopped, partial int
	for _, s := range deps {
		switch s {
		case StatusRunning:
			running++
		case StatusStopped:
			stopped++
		case StatusPartial:
			partial++
		}
	}

	known := running + stopped + partial
	switch {
	case known == 0:
		return StatusUnknown
	case partial > 0 || (running > 0 && stopped > 0):
		return StatusPartial
	case running == known:
		return StatusRunning
	default:
		return StatusStopped
	}
}

// CatalogStatus resolve o status de todo o catálogo de uma vez.
//
// Em duas passadas, porque um bundle depende do estado de outros projetos:
// primeiro os que instalam release próprio, depois os bundles.
func CatalogStatus(projects []Project, releases []Release) map[string]Status {
	status := make(map[string]Status, len(projects))

	for _, p := range projects {
		if p.Group != GroupStacks {
			status[p.ID] = ProjectStatus(p, releases)
		}
	}

	for _, p := range projects {
		if p.Group != GroupStacks {
			continue
		}
		deps := make([]Status, 0, len(p.Dependencies))
		for _, dep := range p.Dependencies {
			if s, ok := status[dep]; ok {
				deps = append(deps, s)
			}
		}
		status[p.ID] = BundleStatus(deps)
	}

	return status
}
