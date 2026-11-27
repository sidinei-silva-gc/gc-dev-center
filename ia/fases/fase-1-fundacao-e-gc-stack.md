# Design — Fase 1: Fundação + GC Stack

> Documento de trabalho. **Apagar ao fim da fase 1.**

## Intenção

Dar ao dev uma tela única para preparar o ambiente e operar o GC Stack — setup,
doctor, cluster e projetos — sem decorar comandos nem ler saída de terminal para
saber o que está de pé.

A dor concreta: hoje descobrir o estado do ambiente exige rodar `gc doctor`,
`gc cluster status`, `helm list` e `kubectl get pods` e cruzar as saídas na cabeça.

## Objetivos

1. Instalar e configurar: achar ou clonar o gc-stack, rodar o setup, verificar o host.
2. Ver o estado real do cluster e dos projetos sem rodar comando.
3. Subir/descer cluster e projetos pela UI, com a saída do `gc` visível enquanto roda.

## Não-objetivos (fases seguintes)

Logs cruzados, AWS/Vault, Pull Requests, Claude CLI, anotações, atalhos, notificações.

## Anti-objetivos (falha mesmo se funcionar)

- **Reimplementar a orquestração do gc-stack.** Ordem de dependências, retries de
  ingress, unseal do Vault vivem no `gc` e continuam lá.
- **Virar um `kubectl` genérico.** O app fala em "projeto" e "cluster".
- **Exigir o app para trabalhar.** Quem usa só o CLI não é penalizado; o app não
  guarda estado que o `gc` não enxergue.

## Restrições

- `cli/internal/**` do gc-stack não é importável e as actions não retornam dados
  (`func StartCluster()`, logger global em stderr, `Unwrap()` que mata o processo).
  Nenhum comando tem `--json`.
- Linux e macOS. Windows só via WSL2.
- App gráfico não herda env do shell: `GC_STACK_PATH` pode vir vazio e `gc` pode não
  estar no PATH do processo.
- Só `webkit2gtk-4.1` no host de referência: Wails v2 exige `-tags webkit2_41`.

## Abordagens consideradas

| | Como | Por quê |
|---|---|---|
| **A** | Dentro de `gc-stack/cli`, importando `internal` | Descartada. Obriga reescrever cada action para retornar valor, num repo da equipe; PR de infra por ajuste de UI; o auto-update por `cli/VERSION` conflita com o build do desktop |
| **B** | Repo separado, só executando `gc` e parseando stdout | Descartada como única via. Saída é texto humano: mudança de log quebra em silêncio |
| **C** | Repo separado, **híbrido** | **Escolhida** |

**C:** lê estado direto da fonte (`kind`/`docker`/`helm -o json`/`kubectl -o json` +
parse dos `.stack`); muta chamando o `gc` por subprocess com saída streamada.
O estado real nunca esteve na CLI — está no k8s, no helm e no docker. A CLI é
insubstituível só na orquestração, e é só isso que consumimos dela.

Escape futuro opcional: contribuir `--json` upstream na CLI.

## Decisões

### Stack

Go + **Wails v2** (v3 alpha), build com `-tags webkit2_41`.
Frontend **React + TypeScript + Tailwind** — stack de front que a GC já usa.
Repo **separado**: metade do produto não tem relação com gc-stack, o `AGENTS.md`
de lá proíbe commits, e o artefato de release é outro.

### Camadas

`internal/gcstack` é o único ponto de contato com processos e arquivos do gc-stack,
com dois lados: **reader** (estado, sem efeito colateral, seguro para polling) e
**runner** (executa `gc`, emite saída como evento). Fora dele, nada chama
`exec.Command` nem conhece `helm`/`kubectl`/`kind`/`docker`.

### Mapeamento projeto → releases

O `.stack` não tem campo de release, e o nome do release raramente é o do projeto:
`worker-v1-go` instala nove. Os nomes só aparecem dentro da string bash de
`commands.check`/`commands.down`, como argumentos de `gc deployer check|uninstall`.

**Decisão:** extrair os nomes dessas chamadas por parse — **sem executar o bash** —
e cruzar com `helm list -o json`. Status do projeto: `rodando` (todos deployed),
`parcial` (alguns), `parado` (nenhum), `desconhecido` (parse não achou release).

Casamento por prefixo de nome fica **proibido**: `service-payment-backend` instala
`service-payment-system-*` e o prefixo erraria calado. `desconhecido` é honesto.

### Resolução de binários e ambiente

Ordem para achar o `gc`: config do app → `$GOPATH/bin/gc` → PATH do processo →
`$SHELL -lc 'command -v gc'`. O caminho absoluto resolvido vai para a config e é
revalidado a cada start.

**Alias nunca é consultado.** No host de referência o `alias gc` do `.zshrc` aponta
para um Go antigo (1.26.5) e mascara o binário atual (1.27.3). Aliases também não
existem em shell não-interativo — é o gotcha de código 127 que o gc-stack já
documenta.

Processos-filho recebem env montado a partir de `$SHELL -lc env`, não o env do
processo gráfico. Os scripts `up` dos `.stack` dependem disso: chamam `gc deployer
install` pelo nome e leem `GITHUB_ACCESS_TOKEN`, `HOST_HOME` e `~/.npmrc`.

### Doctor em dois níveis, sem duplicar versões

- **Doctor do app:** consigo resolver e executar `gc`, `docker`, `kind`, `kubectl`,
  `helm`? O daemon do docker responde? O caminho configurado é um gc-stack válido?
  Mais `gh` e chave SSH do GitHub, que o `gc doctor` não cobre.
- **`gc doctor`:** botão que roda o comando no terminal embutido, saída crua.

Os mínimos de versão vivem em `configs.ToolDependencies` no gc-stack e **continuam
só lá**. Replicar seria a dívida que diverge em silêncio que o anti-objetivo proíbe.
Checagens que exigem cluster de pé (vault, credenciais AWS) ficam com o `gc doctor`,
não no doctor do app, para não reportar vermelho num host correto com cluster parado.

### Runner: PTY

**PTY sempre, não pipes.** Sem TTY o `gc` perde o spinner e a UI fica muda em esperas
de minutos (`kubectl wait`, o retry 40×3s do vault). E o `sudo` do setup precisa de tty.

O terminal embutido **é** a UI de senha: o `sudo` pergunta no tty e o dev digita ali.
Nenhuma credencial é guardada ou trafega pelo app.

- Nomes de projeto **sempre explícitos**. `gc project up` pelado cai no multi-select
  `huh` e trava o PTY.
- **Uma mutação por vez**, serializada. O `gc` já resolve dependências; invocações
  paralelas correm sobre as mesmas dependências.
- **Sem cancelar na fase 1.** Matar no meio de um `helm install` deixa release órfã —
  o gc-stack já tem a cicatriz "cannot reuse a name that is still in use".
- Saída é efêmera por sessão do app.

### Chamar `gc` mexe na árvore do gc-stack

`project up` de projeto legado cria `.stack` e `.infra/localstack.sh` dentro do repo
do projeto; o `gc` se auto-reinstala quando a versão difere de `cli/VERSION` (a
primeira chamada pode demorar por rebuild); `gc update` dá `git pull`.

O app não esconde: tudo aparece no terminal. A regra "gc-stack é repo de leitura"
vale para a IA editando arquivos, não para o app em runtime.

### Cluster não tem "parar"

`gc cluster down` é `kind delete cluster` + remoção do registry: destrói. Não existe
pausa upstream. A fase 1 tem só **descer**, com confirmação. O requisito "parar
cluster" do `project.md` fica registrado como inexistente no gc-stack.

## Entregas

1. **Shell do app** — scaffold Wails, navegação lateral, tema claro/escuro,
   componente de terminal (PTY) reusado pelas entregas 2, 4 e 5.
2. **Setup** — localizar ou clonar o gc-stack; detectar "clonado mas não configurado";
   rodar `setup.sh` e `gc update` pelo terminal embutido, com sudo no tty; persistir
   config em `~/.config/gc-dev-center/config.json`.
3. **Doctor do app** — SO, docker (daemon), kind, kubectl, helm, go, gh, chave SSH,
   gc resolvido. Botão separado para `gc doctor`.
4. **Cluster** — painel enxuto: nós, registry, ingress pronto ou não, contagem de
   releases saudáveis. Subir e descer com saída ao vivo.
5. **Projetos** — três grupos: **Serviços** (`projects/*`), **Plataforma**
   (`platform/projects/*`) e **Stacks** (os 8 bundles, subir vários de uma vez).
   Status via o mapeamento acima; dependências visíveis; repo não clonado aparece
   esmaecido com ação de `gc project init`. Subprojetos (`mysql/mcp`,
   `service-gcid/kratos`) aninhados sob o pai.

## Deixado para quem implementa

- Biblioteca de componentes e layout fino das telas
- `client-go` vs. `kubectl -o json` no reader
- Política de refresh (polling vs. watch)
- Estratégia de teste da camada `gcstack`
- Formato exato do `config.json`
- Idioma da UI (pt-BR, acompanhando CLI e docs)
