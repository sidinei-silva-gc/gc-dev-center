# Fase 1 — Plano de Implementação

> **Para executores:** SUB-SKILL OBRIGATÓRIA — use `superpowers:subagent-driven-development`
> ou `superpowers:executing-plans` para implementar tarefa a tarefa. Passos usam `- [ ]`.
>
> Documento de trabalho. **Apagar ao fim da fase 1**, junto com o design.

**Objetivo:** app desktop que prepara o ambiente e opera cluster e projetos do GC Stack
pela interface, sem o dev decorar comando nem cruzar saída de terminal.

**Arquitetura:** lê estado direto da fonte (`kind`/`docker`/`helm -o json`/`kubectl -o json`
+ parse dos `.stack`) e muta chamando o binário `gc` num PTY com saída streamada.
`internal/gcstack` é o único ponto de contato com processos externos; o resto do app só vê
tipos Go.

**Stack:** Go + Wails v2.17.1, React + TypeScript + Tailwind, `creack/pty`, `goccy/go-yaml`.

**Spec:** `ia/fases/fase-1-fundacao-e-gc-stack.md`

## Restrições globais

- Go **1.26+**. Wails **v2** (v3 é alpha).
- Todo build e dev roda com **`-tags webkit2_41`**.
- Linux e macOS. Windows só via WSL2.
- **Fora de `internal/gcstack/`, nada chama `exec.Command`** nem conhece `helm`, `kubectl`,
  `kind` ou `docker`.
- **Nunca executar o bash dos `.stack` no caminho de leitura.**
- **Nunca casar release com projeto por prefixo de nome.** Sem release identificado, o
  status é `StatusUnknown`.
- **Nunca consultar alias de shell** para achar binário.
- `gc project up` e `gc project down` sempre com nomes explícitos.
- UI em **pt-BR**.
- Commits: Conventional Commits em inglês, escopos de `AGENTS.md`.

## Review Focus

Classes de entrada que a spec implica e que nenhuma tarefa exercitaria por acidente.
Cada uma tem teste na tarefa dona.

1. **`StackPath` configurado sumiu ou não é um gc-stack** — o app abre na tela de setup, não quebra. (Task 2)
2. **Cluster parado** — `helm list` e `kubectl` falham; isso é `parado`, não erro de tela. (Task 6, Task 7)
3. **`.stack` com YAML inválido** — o projeto é marcado inválido e o catálogo inteiro sobrevive. (Task 5)
4. **`commands.check` que não chama `gc deployer`** (ex. `make build && ...`) — status `desconhecido`, nunca `parado`. (Task 4)
5. **Bundle de stacks** (`check: "echo ok"`, zero releases) — status é o **agregado das dependências**. (Task 6)

## Estrutura de arquivos

| Arquivo | Responsabilidade |
|---|---|
| `main.go` | bootstrap do Wails |
| `app.go` | fachada exposta ao frontend — fina, só orquestra |
| `internal/config/config.go` | `Config`, `Load`, `Save`, caminho XDG |
| `internal/gcstack/resolve.go` | resolução de binários e env do processo-filho |
| `internal/gcstack/stackfile.go` | parse do `.stack` e extração de releases |
| `internal/gcstack/catalog.go` | descoberta e agrupamento de projetos |
| `internal/gcstack/helm.go` | `helm list -o json` → releases |
| `internal/gcstack/status.go` | catálogo × releases → status de projeto |
| `internal/gcstack/cluster.go` | estado do cluster |
| `internal/gcstack/runner.go` | runner PTY, serialização, eventos |
| `internal/doctor/doctor.go` | checks do app |
| `frontend/src/` | React |

---

### Task 1: Scaffold e build

**Files:** Create `main.go`, `app.go`, `wails.json`, `go.mod`, `frontend/**`, `Makefile`

- [ ] **Step 1:** Gerar o scaffold num diretório temporário e mover para a raiz, preservando
      `.git`, `AGENTS.md`, `README.md`, `project.md`, `ia/`, `.gitignore`:
      `wails init -n gc-dev-center -t react-ts -d <tmp>`
- [ ] **Step 2:** Módulo `github.com/GamersClub/gc-dev-center`. Remover a demo (`Greet`) de `app.go`.
- [ ] **Step 3:** `Makefile` com `dev`, `build` e `test`, todos passando `-tags webkit2_41`.
- [ ] **Step 4:** Instalar Tailwind no `frontend/` via npm.
- [ ] **Step 5:** Verificar — `make build` termina com código 0 e gera `build/bin/gc-dev-center`.
- [ ] **Step 6:** Commit — `build: scaffold wails app with react and tailwind`

---

### Task 2: `internal/config`

**Files:** Create `internal/config/config.go`, `internal/config/config_test.go`

**Interfaces — Produces:**
```go
type Config struct { StackPath string `json:"stackPath"`; GCBinPath string `json:"gcBinPath"` }
func Path() string                       // $XDG_CONFIG_HOME/gc-dev-center/config.json
func Load() (*Config, error)             // zero-value Config, nil error se o arquivo não existe
func Save(c *Config) error               // cria o diretório se preciso
func (c *Config) ValidStackPath() bool   // existe e contém platform/ e projects/
```

- [ ] **Step 1: Teste que falha** — `config_test.go`, com `t.Setenv("XDG_CONFIG_HOME", t.TempDir())`:
  - `TestLoadReturnsEmptyConfigWhenFileMissing` → `cfg.StackPath == ""`, `err == nil`
  - `TestSaveThenLoadRoundTrips` → salva `StackPath: "/x"`, carrega, compara
  - `TestPathRespectsXDGConfigHome` → `Path()` começa com o temp dir
  - `TestValidStackPathFalseWhenDirectoryMissing` → caminho inexistente → `false` *(Review Focus 1)*
  - `TestValidStackPathFalseWhenNotAStack` → temp dir vazio → `false` *(Review Focus 1)*
  - `TestValidStackPathTrueForRealLayout` → temp dir com `platform/` e `projects/` → `true`
- [ ] **Step 2:** Rodar — `go test ./internal/config/ -v`. Esperado: FAIL, pacote não existe.
- [ ] **Step 3:** Implementar as cinco funções acima. `XDG_CONFIG_HOME` vazio cai em `~/.config`.
- [ ] **Step 4:** Rodar — Esperado: PASS.
- [ ] **Step 5:** Commit — `feat(config): add app configuration with xdg path resolution`

---

### Task 3: Resolução de binários e ambiente

**Files:** Create `internal/gcstack/resolve.go`, `internal/gcstack/resolve_test.go`

**Interfaces — Produces:**
```go
type Resolver struct { Configured string; GoPathBin string; LookPath func(string) (string, error); ShellLookup func(string) (string, error) }
func (r Resolver) Resolve(tool string) (string, error)  // ordem: Configured → GoPathBin → LookPath → ShellLookup
func ChildEnv(stackPath string) []string                // base de `$SHELL -lc env` + GC_STACK_PATH
```
Os dois campos `func` existem para o teste injetar; em produção são `exec.LookPath` e
uma chamada a `$SHELL -lc 'command -v <tool>'`.

- [ ] **Step 1: Teste que falha** — `resolve_test.go`:
  - `TestResolvePrefersConfiguredPath` → `Configured` setado vence mesmo com `LookPath` respondendo
  - `TestResolveFallsBackToGoPathBin` → sem `Configured`, acha o binário no `GoPathBin`
  - `TestResolveFallsBackToShellLookupWhenNotOnPath` → `LookPath` erra, `ShellLookup` acerta
  - `TestResolveErrorsWhenNowhereFound` → todas as fontes falham → erro nomeando a ferramenta
  - `TestChildEnvCarriesStackPath` → `ChildEnv("/x")` contém `GC_STACK_PATH=/x`
- [ ] **Step 2:** Rodar — Esperado: FAIL.
- [ ] **Step 3:** Implementar. `ChildEnv` parseia a saída de `$SHELL -lc env` linha a linha e
      sobrescreve `GC_STACK_PATH` com o valor recebido. Alias não é consultado em nenhuma etapa.
- [ ] **Step 4:** Rodar — Esperado: PASS.
- [ ] **Step 5:** Commit — `feat(gcstack): resolve binaries without relying on shell aliases`

---

### Task 4: Parse do `.stack` e extração de releases

**Files:** Create `internal/gcstack/stackfile.go`, `stackfile_test.go`, `testdata/*.stack`

**Interfaces — Produces:**
```go
type Commands struct { Up, Down, Check string }
type StackFile struct { Dependencies []string; Commands Commands; Localstack string }
func ParseStackFile(path string) (*StackFile, error)
func (s *StackFile) ReleaseNames() []string  // args de `gc deployer check|uninstall` em Check, senão Down
```

- [ ] **Step 1: Teste que falha.** Fixtures em `testdata/`, copiadas do gc-stack real:
      `worker-v1-go.stack` (9 releases num `check` multilinha), `payment.stack`
      (`gc deployer check service-payment-system-api service-payment-system-cron service-payment-system-worker`),
      `bundle.stack` (`check: "echo ok"`), `make.stack` (`check: "make check_dev"`),
      `broken.stack` (YAML inválido).
  - `TestParseReadsDependenciesAndCommands` → `worker-v1-go.stack` → `Dependencies == []string{"mysql","localstack"}`
  - `TestReleaseNamesFromMultilineCheck` → 9 nomes, começando em `worker-v1-go-create-match`
  - `TestReleaseNamesIgnoresProjectName` → `payment.stack` → os 3 `service-payment-system-*`, e **não** `service-payment-backend` *(prova que não há prefix match)*
  - `TestReleaseNamesEmptyForEchoCommand` → `bundle.stack` → `len == 0`
  - `TestReleaseNamesEmptyForNonDeployerCommand` → `make.stack` → `len == 0` *(Review Focus 4)*
  - `TestParseReturnsErrorOnInvalidYAML` → `broken.stack` → erro não-nil
- [ ] **Step 2:** Rodar — `go test ./internal/gcstack/ -run TestParse -v`. Esperado: FAIL.
- [ ] **Step 3:** Implementar com `goccy/go-yaml`. `ReleaseNames` normaliza o espaço em branco
      do comando, localiza `gc deployer check` ou `gc deployer uninstall` e devolve os tokens
      seguintes até o fim ou até o próximo operador de shell (`&&`, `;`, `|`). Nenhum `exec`.
- [ ] **Step 4:** Rodar — Esperado: PASS.
- [ ] **Step 5:** Commit — `feat(gcstack): parse stack files and extract helm release names`

---

### Task 5: Catálogo de projetos

**Files:** Create `internal/gcstack/catalog.go`, `catalog_test.go`, `testdata/stackroot/**`

**Interfaces — Consumes:** `ParseStackFile`, `StackFile.ReleaseNames` (Task 4)
**Interfaces — Produces:**
```go
type Group string // GroupServices "servicos" | GroupPlatform "plataforma" | GroupStacks "stacks"
type Project struct {
    ID, Name string; Group Group; Path string
    Cloned, Invalid bool; Parent string
    Dependencies, Releases []string
}
func Catalog(stackPath string) ([]Project, error)
```

- [ ] **Step 1: Teste que falha.** `testdata/stackroot/` com `projects/alpha/.stack`,
      `projects/beta/` (pasta sem `.stack`, não clonado), `projects/gamma/.stack` inválido,
      `platform/projects/mysql/.stack`, `platform/projects/mysql/mcp/.stack` (subprojeto),
      `platform/projects/stacks/v1.stack`:
  - `TestCatalogGroupsByOrigin` → `alpha` em `GroupServices`, `mysql` em `GroupPlatform`, `v1` em `GroupStacks`
  - `TestCatalogMarksUncloned` → `beta` → `Cloned == false`
  - `TestCatalogSurvivesInvalidStackFile` → `gamma` → `Invalid == true`, e os outros projetos continuam na lista *(Review Focus 3)*
  - `TestCatalogNestsSubprojects` → `mysql/mcp` → `Parent == "mysql"`, `ID == "mysql/mcp"`
  - `TestCatalogReadsBundleDependencies` → `v1` → `Dependencies` com os nomes do bundle
- [ ] **Step 2:** Rodar — Esperado: FAIL.
- [ ] **Step 3:** Implementar. `platform/projects/stacks/` guarda arquivos `<nome>.stack` soltos,
      não diretórios — o `ID` vem do nome do arquivo sem extensão. Um `.stack` inválido marca
      só aquele projeto; o erro de retorno fica reservado a `stackPath` ilegível.
- [ ] **Step 4:** Rodar — Esperado: PASS.
- [ ] **Step 5:** Commit — `feat(gcstack): discover and group projects from the stack tree`

---

### Task 6: Releases do helm e status de projeto

**Files:** Create `internal/gcstack/helm.go`, `internal/gcstack/status.go`, `status_test.go`

**Interfaces — Consumes:** `Project` (Task 5), `Resolver` (Task 3)
**Interfaces — Produces:**
```go
type Release struct { Name, Status string }  // Status cru do helm
type Status string // StatusRunning "rodando" | StatusPartial "parcial" | StatusStopped "parado" | StatusUnknown "desconhecido"
func ParseHelmList(raw []byte) ([]Release, error)
func ListReleases(ctx context.Context, r Resolver) ([]Release, error)  // helm list -o json; erro → nil, nil
func ProjectStatus(p Project, releases []Release) Status
func BundleStatus(deps []Status) Status
```

- [ ] **Step 1: Teste que falha:**
  - `TestParseHelmListReadsNameAndStatus` → JSON com 2 releases → nomes e status corretos
  - `TestProjectStatusRunningWhenAllDeployed` → 3 releases, todas `deployed` → `StatusRunning`
  - `TestProjectStatusPartialWhenSomeDeployed` → 2 de 3 → `StatusPartial`
  - `TestProjectStatusTreatsFailedAsNotDeployed` → release com status `failed` → não conta como de pé
  - `TestProjectStatusStoppedWhenNoneFound` → releases conhecidas, nenhuma no cluster → `StatusStopped`
  - `TestProjectStatusUnknownWhenNoReleasesIdentified` → `p.Releases` vazio → `StatusUnknown` *(Review Focus 4)*
  - `TestBundleStatusAggregatesDependencies` → todas `rodando` → `StatusRunning`; mistura → `StatusPartial`; todas `parado` → `StatusStopped` *(Review Focus 5)*
  - `TestListReleasesReturnsEmptyWhenClusterDown` → `Resolver` que erra → `nil, nil`, sem erro *(Review Focus 2)*
- [ ] **Step 2:** Rodar — Esperado: FAIL.
- [ ] **Step 3:** Implementar. Só `"deployed"` conta como de pé — `helm status` sai 0 mesmo com
      release `failed`. Cluster fora do ar não é erro de aplicação: `ListReleases` devolve lista vazia.
- [ ] **Step 4:** Rodar — Esperado: PASS.
- [ ] **Step 5:** Commit — `feat(gcstack): derive project status from helm releases`

---

### Task 7: Estado do cluster

**Files:** Create `internal/gcstack/cluster.go`, `cluster_test.go`

**Interfaces — Produces:**
```go
type ClusterState struct {
    Up bool; Nodes []Node; RegistryUp bool; IngressReady bool
    HealthyReleases, TotalReleases int
}
type Node struct { Name, Status string }
func ParseKindClusters(raw []byte) []string                    // procura "k8s-dev-env"
func ParseNodes(raw []byte) ([]Node, error)                    // kubectl get nodes -o json
func ClusterStatus(ctx context.Context, r Resolver) (ClusterState, error)
```

- [ ] **Step 1: Teste que falha:**
  - `TestParseKindClustersFindsDevEnv` → saída com `k8s-dev-env` → presente
  - `TestParseNodesReadsReadyCondition` → JSON com nó `Ready` → `Status == "Ready"`
  - `TestClusterStatusDownWhenKindListEmpty` → `Up == false`, `err == nil` *(Review Focus 2)*
  - `TestClusterStatusDownWhenKubectlFails` → kind lista o cluster mas `kubectl` erra → `Up == false`, sem erro *(Review Focus 2)*
- [ ] **Step 2:** Rodar — Esperado: FAIL.
- [ ] **Step 3:** Implementar. Nome do cluster `k8s-dev-env`, registry `k8s-dev-env-registry`.
      Ingress pronto = deployment `ingress-nginx-controller` com réplica disponível.
      Selecionar pod por `app.kubernetes.io/name`, nunca por `app`.
- [ ] **Step 4:** Rodar — Esperado: PASS.
- [ ] **Step 5:** Commit — `feat(cluster): read real cluster state from kind, docker and kubectl`

---

### Task 8: Runner PTY

**Files:** Create `internal/gcstack/runner.go`, `runner_test.go`

**Interfaces — Consumes:** `Resolver`, `ChildEnv` (Task 3)
**Interfaces — Produces:**
```go
type Runner struct { /* mutex de serialização */ }
type Line struct { Text string; Done bool; ExitCode int }
func NewRunner(r Resolver, stackPath string) *Runner
func (r *Runner) Run(ctx context.Context, tool string, args []string, out chan<- Line) error  // ErrBusy se já há uma rodando
func (r *Runner) Write(p []byte) (int, error)   // entrada do usuário no PTY, inclusive senha de sudo
var ErrBusy = errors.New("já existe uma operação em andamento")
var ErrNeedsExplicitNames = errors.New("project up/down exige nomes explícitos")
```

- [ ] **Step 1: Teste que falha:**
  - `TestRunStreamsOutputLines` → roda `echo ola` → recebe `"ola"` e um `Line{Done:true, ExitCode:0}`
  - `TestRunAllocatesATTY` → roda `test -t 1` → `ExitCode == 0`
  - `TestRunRejectsBareProjectUp` → `tool="gc"`, `args=["project","up"]` → `ErrNeedsExplicitNames`
  - `TestRunRejectsBareProjectDown` → idem para `down`
  - `TestRunAcceptsNonGCTool` → `tool="git"` com dois args → roda sem disparar a validação acima
  - `TestRunIsSerialized` → segunda chamada durante a primeira → `ErrBusy`
  - `TestRunReportsNonZeroExit` → comando que falha → `ExitCode != 0`
- [ ] **Step 2:** Rodar — Esperado: FAIL.
- [ ] **Step 3:** Implementar com `github.com/creack/pty`. Sem TTY o `gc` perde o spinner e a UI
      fica muda em esperas de minutos; e o `sudo` do setup precisa de tty. Sem cancelamento
      nesta fase: matar no meio de um `helm install` deixa release órfã.
- [ ] **Step 4:** Rodar — Esperado: PASS.
- [ ] **Step 5:** Commit — `feat(gcstack): run gc commands in a pty with serialized execution`

---

### Task 9: Doctor do app

**Files:** Create `internal/doctor/doctor.go`, `doctor_test.go`

**Interfaces — Consumes:** `Resolver` (Task 3), `Config.ValidStackPath` (Task 2)
**Interfaces — Produces:**
```go
type Check struct { Name string; OK bool; Detail string }
func Run(ctx context.Context, r Resolver, stackPath string) []Check
```
Checks: SO, `gc`, `docker` (binário **e** daemon respondendo), `kind`, `kubectl`, `helm`, `go`,
`gh`, chave SSH do GitHub, caminho do gc-stack válido.

- [ ] **Step 1: Teste que falha:**
  - `TestRunReportsMissingToolAsNotOK` → `Resolver` que não acha `kind` → check `kind` com `OK == false` e `Detail` não vazio
  - `TestRunReportsResolvedToolAsOK` → ferramenta achada → `OK == true`, `Detail` com o caminho absoluto
  - `TestRunFlagsInvalidStackPath` → caminho inexistente → check do gc-stack com `OK == false`
  - `TestRunNeverPanicsWithEmptyResolver` → `Resolver{}` zerado → devolve a lista completa, todos `OK == false`
- [ ] **Step 2:** Rodar — Esperado: FAIL.
- [ ] **Step 3:** Implementar. **Não replicar mínimos de versão** — eles vivem em
      `configs.ToolDependencies` no gc-stack e quem checa isso é o `gc doctor`. Checks que
      exigem cluster de pé (vault, credenciais AWS) ficam de fora.
- [ ] **Step 4:** Rodar — Esperado: PASS.
- [ ] **Step 5:** Commit — `feat(doctor): check what the app itself needs to run`

---

### Task 10: Fachada `app.go`

**Files:** Modify `app.go`

**Interfaces — Consumes:** tudo das Tasks 2–9
**Interfaces — Produces (métodos ligados ao frontend):**
```go
type ProjectView struct { gcstack.Project; Status gcstack.Status }
func (a *App) GetConfig() config.Config
func (a *App) SetStackPath(path string) error
func (a *App) PickStackFolder() (string, error)          // diálogo nativo do Wails
func (a *App) CloneStack(targetDir string) error         // git clone do gc-stack via Runner
func (a *App) RunDoctor() []doctor.Check
func (a *App) GetClusterState() gcstack.ClusterState
func (a *App) ListProjects() []ProjectView
func (a *App) RunGC(args []string) error                 // emite evento "terminal:line"
func (a *App) SendInput(text string) error
```

- [ ] **Step 1:** Implementar os métodos como orquestração fina: nenhuma regra de negócio,
      nenhum `exec.Command`. `RunGC` e `CloneStack` consomem o canal de `Runner.Run` e reemitem via
      `runtime.EventsEmit(ctx, "terminal:line", line)`.
- [ ] **Step 2:** Registrar o bind em `main.go` e gerar os tipos: `wails build -tags webkit2_41`.
- [ ] **Step 3:** Verificar — `frontend/wailsjs/go/main/App.d.ts` declara os 9 métodos.
- [ ] **Step 4:** Commit — `feat(ui): expose gcstack operations to the frontend`

---

### Task 11: Shell da UI e terminal

**Files:** Create `frontend/src/App.tsx`, `components/Sidebar.tsx`, `components/Terminal.tsx`,
`hooks/useTerminal.ts`

- [ ] **Step 1:** Navegação lateral com as quatro áreas (Setup, Doctor, Cluster, Projetos) e
      alternância claro/escuro persistida em `localStorage`.
- [ ] **Step 2:** `Terminal.tsx` — painel que escuta `terminal:line`, renderiza com `xterm.js`
      (que já interpreta o ANSI do `gc`) e encaminha o que o usuário digita para `SendInput`.
      É o mesmo componente usado pelas Tasks 12, 13 e 14, e é a UI de senha do `sudo`.
- [ ] **Step 3:** Verificar — `make dev`, o app abre, a navegação troca de área e o terminal
      exibe a saída de um comando disparado manualmente.
- [ ] **Step 4:** Commit — `feat(ui): add app shell and embedded terminal panel`

---

### Task 12: Telas de Setup e Doctor

**Files:** Create `frontend/src/screens/Setup.tsx`, `screens/Doctor.tsx`

- [ ] **Step 1:** Setup — três estados: **sem gc-stack** (clonar ou apontar pasta),
      **clonado mas não configurado** (botão que roda `source setup.sh` e `gc update` no
      terminal, com o `sudo` perguntando no próprio painel) e **pronto**.
      O estado vem de `GetConfig` + `RunDoctor`, nunca de palpite.
- [ ] **Step 2:** Doctor — lista de `Check` com verde/vermelho e o `Detail`, mais um botão
      separado "Rodar `gc doctor`" que joga a saída crua no terminal.
- [ ] **Step 3:** Verificar — com `StackPath` apontando para pasta inexistente, o app abre em
      Setup sem quebrar *(Review Focus 1)*.
- [ ] **Step 4:** Commit — `feat(config): add setup and doctor screens`

---

### Task 13: Tela de Cluster

**Files:** Create `frontend/src/screens/Cluster.tsx`

- [ ] **Step 1:** Painel enxuto: nós e seus status, registry, ingress pronto ou não, e
      contagem de releases saudáveis sobre o total. Sem lista de pods.
- [ ] **Step 2:** Botões Subir e Descer. **Descer exige confirmação** e o texto diz que
      destrói o cluster — `gc cluster down` é `kind delete cluster`, não existe pausa.
      A saída vai para o terminal.
- [ ] **Step 3:** Verificar — com o cluster parado a tela mostra "parado" e nenhum erro *(Review Focus 2)*.
- [ ] **Step 4:** Commit — `feat(cluster): add cluster panel with lifecycle actions`

---

### Task 14: Tela de Projetos

**Files:** Create `frontend/src/screens/Projects.tsx`, `components/ProjectCard.tsx`

- [ ] **Step 1:** Três grupos — **Serviços**, **Plataforma**, **Stacks** — com busca por nome.
      Subprojetos aninhados sob o pai.
- [ ] **Step 2:** Cada cartão mostra status (`rodando`/`parcial`/`parado`/`desconhecido`),
      dependências e os releases identificados. `desconhecido` traz a explicação de que o
      `.stack` não declara releases via `gc deployer` — não é erro.
- [ ] **Step 3:** Ações: Subir e Descer com nomes explícitos; projeto não clonado aparece
      esmaecido com ação de clonar (`gc project init`). Bundles sobem a stack inteira.
- [ ] **Step 4:** Verificar — `make build` passa, e um projeto com `.stack` inválido aparece
      marcado sem derrubar a lista *(Review Focus 3)*.
- [ ] **Step 5:** Commit — `feat(projects): add grouped project list with lifecycle actions`
