# GC Dev Center

App desktop (Go + Wails) que complementa a CLI do GC Stack: o que ela não cobre
(logs cruzados, central de PRs, Claude CLI, anotações) e uma camada visual sobre
o que ela já faz (cluster, projetos, AWS/Vault).

Visão e requisitos completos: @project.md

## Regras duras

- **Nunca commitar nem fazer push sem pedido explícito.** Nada de alteração remota.
- **Nunca reimplementar orquestração do gc-stack.** Ordem de dependências, retries de
  ingress, unseal do Vault: isso é do `gc`. Duplicar vira dívida que diverge em silêncio.
- **O gc-stack é repo de leitura.** Não editar nada em `../gc-stack`. Vale para a IA
  editando arquivos — o app em runtime chama o `gc`, e o `gc` escreve lá (ver gotchas).
- Quando pedirem análise ou opinião, responda — não altere arquivo.

## Arquitetura em uma frase

Lê estado direto da fonte (`kind`/`docker`/`helm -o json`/`kubectl -o json` e os
arquivos `.stack`); **muta** chamando o binário `gc` por subprocess, com a saída
streamada para a UI.

O estado real do ambiente nunca esteve na CLI — está no k8s, no helm e no docker.
A CLI é insubstituível só na orquestração, e é só isso que consumimos dela.

Detalhe e o porquê das alternativas descartadas: @ia/arquitetura.md

## Layout

```
internal/gcstack/   adapter do GC Stack — reader (estado) e runner (execução do gc)
internal/config/    config do app (~/.config/gc-dev-center/config.json)
frontend/           React + TypeScript + Tailwind
ia/                 docs para IA
doc/                docs para humano
```

Fora de `internal/gcstack/`, nada chama `exec.Command` nem conhece `helm`/`kubectl`.

## Build

```bash
wails dev    -tags webkit2_41   # desenvolvimento
wails build  -tags webkit2_41   # release
```

A tag é obrigatória: o host tem `webkit2gtk-4.1` e o Wails v2 assume `4.0` por padrão.

## Commits

Conventional Commits, **em inglês**, alinhado ao gc-stack.

```
tipo(escopo): assunto no imperativo

Corpo opcional: explique POR QUE, não o que o diff já mostra.
```

**Tipos:** `feat` `fix` `refactor` `perf` `docs` `test` `build` `ci` `chore` `revert`

**Escopos:** `cluster` `projects` `doctor` `config` `logs` `aws` `prs` `claude` `notes`
`ui` `gcstack` `build`. Sem escopo quando a mudança for transversal.

**Assunto:** imperativo (`add`, não `added`/`adds`), minúscula, sem ponto final, ≤72 chars.

**Regras:**
- Um commit = uma mudança coerente. Não misture refactor com feature.
- Breaking change: `!` após o escopo (`feat(config)!: ...`) e `BREAKING CHANGE:` no corpo.
- Commits são assinados por GPG (já configurado no host).
- Commit feito com IA termina com o trailer `Co-Authored-By:` correspondente.

**Branches:** `tipo/descricao-curta-em-kebab` (ex. `feat/cluster-status-panel`).

Bons: `feat(cluster): stream gc output to the UI panel` ·
`fix(gcstack): treat a failed helm release as not running`
Ruins: `ajustes` · `fix bug` · `feat: changes in cluster.go`

## Documentação

- `ia/` — só o que se reaproveita entre sessões: arquitetura, decisões, contratos,
  gotchas. Plano de feature já concluída **não entra** (e sai de `ia/fases/` ao fim dela).
- `doc/` — para humano ler. Curto, escaneável, sem parede de texto.
- Nunca documentar o que o código já diz.

## Gotchas

- `cli/internal/**` do gc-stack **não é importável** (regra `internal` do Go) e as actions
  não retornam dados — logam num logger global e chamam `Unwrap()`, que mata o processo.
  Nenhum comando tem `--json`. Por isso o adapter lê a fonte em vez da CLI.
- App gráfico aberto pelo lançador **não herda** env do `.zshrc`, então `GC_STACK_PATH`
  pode vir vazio. É só palpite inicial; a verdade é a config do app.
- **`gc` pode não estar no PATH do processo.** O `setup.sh` instala um `alias gc=` quando
  detecta conflito de nome, e alias não existe em shell não-interativo (o erro 127 que o
  gc-stack já documenta). Pior: o alias pode apontar para um Go antigo e mascarar o
  binário atual. Resolver por: config → `$GOPATH/bin/gc` → PATH → `$SHELL -lc 'command -v gc'`,
  guardar o caminho absoluto, **nunca consultar alias**.
- Processo-filho precisa de env montado via `$SHELL -lc env`: os scripts `up` dos `.stack`
  chamam `gc deployer install` pelo nome e leem `GITHUB_ACCESS_TOKEN`, `HOST_HOME`, `~/.npmrc`.
- **Chamar `gc` escreve na árvore do gc-stack:** `project up` de projeto legado cria
  `.stack` e `.infra/localstack.sh` no repo do projeto; o `gc` se auto-reinstala quando a
  versão difere de `cli/VERSION` (a primeira chamada pode travar num rebuild); `gc update`
  dá `git pull`. Não esconder isso do usuário.
- **Sem TTY o `gc` fica mudo.** `shell.Spin` se auto-desabilita, e esperas de minutos
  (`kubectl wait`, o retry 40×3s do vault) não mostram nada. Use PTY.
- `gc project up` **sem argumento** abre um multi-select `huh` e trava um PTY. Sempre
  passar nomes explícitos.
- `gc cluster down` é `kind delete cluster`: destrói, não pausa. Não existe "parar cluster".
- `helm status` sai 0 mesmo com release `failed`. Para saber se está de pé, leia
  `.info.status` de `helm status -o json` e aceite só `"deployed"`.
- Charts do gc-stack rotulam pods com `app.kubernetes.io/name`, não `app`.
- **O nome do release ≠ nome do projeto** e o `.stack` não tem campo para ele:
  `service-payment-backend` instala `service-payment-system-api`, `-cron` e `-worker`;
  `worker-v1-go` instala nove. Os nomes só existem dentro da string bash de
  `commands.check`/`commands.down`, como argumentos de `gc deployer check|uninstall`.
  Extrair por parse (nunca executar o bash na leitura) e cruzar com `helm list -o json`.
  Casar por prefixo de nome é **proibido** — erraria calado. Sem release identificado,
  o status é `desconhecido`.
