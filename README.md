# GC Dev Center

Central do desenvolvedor da Gamers Club. Um app desktop que complementa o
[GC Stack](https://github.com/GamersClub/gc-stack): faz pela interface o que hoje
exige decorar comandos, e cobre o que a CLI não cobre.

> 🚧 Em desenvolvimento. A fase 1 já opera cluster e projetos. Veja [Status](#status).

## Por que existe

A CLI do GC Stack orquestra muito bem o ambiente local, mas não é o papel dela ser
uma central de desenvolvimento. Para saber o estado do ambiente hoje você roda
`gc doctor`, `gc cluster status`, `helm list` e `kubectl get pods` — e cruza as
saídas na cabeça. E coisas como acompanhar os logs de três serviços que dependem
um do outro, ou ver quais PRs estão parados sem nenhum review, não têm onde morar.

O Dev Center resolve as duas pontas: uma tela para o GC Stack, e um lugar para o
resto do dia a dia.

## O que faz

| | |
|---|---|
| **Ambiente** | Verifica dependências do host, acha ou clona o gc-stack, roda o setup |
| **Cluster** | Status real, sobe e desce, com a saída do `gc` ao vivo |
| **Projetos** | Lista, status, sobe e desce, com as dependências visíveis |
| **Logs** | Vários serviços ao mesmo tempo, numa linha do tempo só, com filtro |
| **AWS** | Login por MFA e gestão do vault local |
| **Pull Requests** | Os que esperam review e ainda não têm nenhum |
| **Claude CLI** | Sessões, histórico e configuração |
| **Anotações** | Notas do dev, por categoria, com busca |

## Pré-requisitos

- Linux ou macOS. Windows só via WSL2 — mesma limitação do GC Stack.
- [Go 1.26+](https://go.dev/doc/install), [Node 20+](https://nodejs.org) e
  [Wails v2](https://wails.io/docs/gettingstarted/installation)
- GC Stack instalado e funcionando
- `webkit2gtk` e `gtk3` (no Linux)

## Rodando

```bash
git clone git@github.com:GamersClub/gc-dev-center.git
cd gc-dev-center
wails dev -tags webkit2_41
```

A tag `webkit2_41` é necessária em distros que só empacotam `webkit2gtk-4.1`
(Arch, Fedora recente, Ubuntu 24.04+). Se o seu sistema tem o `4.0`, pode omitir.

Na primeira execução o app pergunta onde está o GC Stack — ou clona para você.

## Status

| Fase | Entrega | |
|---|---|---|
| 1 | Fundação + GC Stack: setup, cluster, projetos | ✅ pronta |
| 2 | Logs cruzados | 🔨 próxima |
| 3 | AWS e Vault | ⏳ |
| 4 | Pull Requests | ⏳ |
| 5 | Claude CLI | ⏳ |
| 6 | Anotações e dashboard | ⏳ |
| 7 | Configurações, atalhos e notificações | ⏳ |

## Mais

- [Visão e requisitos](./project.md)
