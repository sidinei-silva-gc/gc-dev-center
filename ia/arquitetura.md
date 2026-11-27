# Arquitetura

Documento durável. Registra decisões e o porquê delas, não o estado do código.

## A decisão central: como falar com o GC Stack

O Dev Center **lê estado direto da fonte** e **muta chamando o `gc`**.

| Operação | Caminho |
|---|---|
| Estado do cluster, releases, pods | `kind`, `docker`, `helm -o json`, `kubectl -o json` |
| Catálogo de projetos e dependências | parse dos arquivos `.stack` |
| `cluster up/down`, `project up/down`, `aws login` | subprocess do `gc`, saída streamada |

**Por quê:** o estado real nunca esteve na CLI — está no k8s, no helm e no docker.
A CLI é insubstituível na orquestração (ordem de dependências, retries de ingress,
unseal do Vault), e é só isso que consumimos dela.

**O que isso compra:** mutação herda todo update do gc-stack de graça, porque não
reimplementamos nada. Leitura só quebra se o schema do `.stack` mudar, que é um
contrato documentado — não texto de log.

### Alternativas descartadas

**Importar `cli/internal` do gc-stack.** Impossível sem morar dentro de `cli/`
(regra `internal` do Go), e inútil mesmo assim: as actions não retornam dados.
São corpos de comando — `func StartCluster()`, logger global, `Unwrap()` que mata
o processo. Daria em reescrever cada action num repo da equipe, com PR de infra a
cada ajuste de UI, e o auto-update por `cli/VERSION` brigaria com o build do desktop.

**Só executar `gc` e parsear stdout.** A saída é texto humano: uma mudança de log
quebra a leitura em silêncio, sem erro de compilação e sem teste vermelho.

**Escape futuro:** se o time quiser, um `--json` contribuído upstream na CLI é um PR
pequeno que melhora a CLI também. Opcional, nunca pré-requisito.

### Por que repo separado, e não dentro do gc-stack

1. Metade do escopo do produto (PRs, Claude CLI, anotações) não tem relação com gc-stack.
2. O `AGENTS.md` do gc-stack proíbe commits; é repo de infra da equipe.
3. O artefato de release é outro: binário por SO vs. CLI que se auto-atualiza.
4. Para enxergar `cli/internal`, o app desktop teria que morar dentro do módulo da CLI.

## Camadas

```
frontend/              React + TypeScript + Tailwind
   ↓ binds + eventos do Wails
app.go                 fachada exposta ao frontend — fina, só orquestra
internal/<domínio>/    regra de negócio em tipos Go
internal/gcstack/      ÚNICO ponto de contato com processos e arquivos do gc-stack
internal/config/       ~/.config/gc-dev-center/config.json
```

**Invariante:** fora de `internal/gcstack/`, nada chama `exec.Command` nem conhece
`helm`, `kubectl`, `kind` ou `docker`. Trocar o caminho de leitura (subprocess →
`client-go`) não pode vazar para o resto do app.

`internal/gcstack` tem dois lados:

- **reader** — devolve tipos Go. Sem efeito colateral, seguro para polling.
- **runner** — executa o `gc`, emite linhas de saída como evento do Wails enquanto roda.
  Nunca request/response: comandos como `cluster up` levam minutos.

## Localização do gc-stack

A CLI usa `GC_STACK_PATH`. App gráfico aberto pelo lançador do desktop **não herda**
env do `.zshrc`, então essa variável pode vir vazia mesmo num host configurado.

Ordem de resolução: config do app → `GC_STACK_PATH` → pergunta ao usuário.
A config do app é a verdade; o env var é só palpite inicial.

## Plataformas

Linux e macOS. Windows só via WSL2 — o gc-stack tem a mesma limitação, e um app
Windows nativo não alcançaria o cluster que roda dentro do WSL.

Wails v2 (v3 ainda alpha). Build exige `-tags webkit2_41` onde só há `webkit2gtk-4.1`.
