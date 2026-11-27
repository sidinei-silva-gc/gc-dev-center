# GC Dev Center

## Contexto

A Gamersclub tem um sistema próprio de ambiente local para desenvolvimento o GC Stack: https://github.com/GamersClub/gc-stack ele é um orquestrador de serviços locais que usa o Kind para criar um cluster e orquestrar todos os serviços da Gamersclub que precisam ser executados localmente para desenvolvimento

Dentro do GC Stack existem também um CLI que permite executar comando que auxiliam no desenvolvimento local usando o gc stack, desde subir e gerenciar cluster, subir e gerenciar serviços, gerenciar credenciais AWS (login via MFA/STS, salvas no vault), Gerencia o vault local de credenciais, dentre outros comandos e funcionalidade: https://github.com/GamersClub/gc-stack/blob/main/.docs/guides/visao-geral.md

No entanto a CLI do GC Stack faz o trabalho de orquestrar os serviços, mas não é o foco dela prover uma experiência de desenvolvimento local completa, como por exemplo, acompanhar logs de serviços de maneira cruzada, ou seja, acompanhar logs de serviços selecionados em conjunto, ou seja, acompanhar logs de serviços que dependem uns dos outros, ou funcionalidades como ter uma central do desenvolvedor, que permita listar Pull requests que estão aguardando revisão e que não tenha nenhuma outra revisão, ou uma maneira fácil de gerenciar o seu claude cli trazendo uma experiência de desenvolvimento local mais completa, com funcionalidades que não são foco do GC Stack CLI.

Pensando nisso, foi criado o GC Dev Center, que é uma aplicação desktop que tem como objetivo prover uma experiência de desenvolvimento local que complemente o GC Stack CLI, trazendo funcionalidades que não são foco do GC Stack CLI, assim como trazer uma maneira visual de fazer os comandos que o GC Stack CLI já faz, mas de uma maneira mais visual e intuitiva, para que o desenvolvedor possa focar no desenvolvimento e não em como executar os comandos do GC Stack CLI.

## Requisitos Funcionais

- Ajudar no setup do GC Stack e ambiente local de desenvolvimento
  - Verificar qual sistema operacional o desenvolvedor esta
  - Verificar algumas ferramentas que são necessárias para o desenvolvimento local, como docker, kind, kubectl, etc
  - Verificar chave ssh do github e cli do github instalada e configurada
  - Verificar dependencies do GC Stack CLI, como python, pip, etc
  - Fazer clone usando ssh do github ou apontar para a pasta onde esta o GC Stack
  - Fazer os comandos de setup, ver status com doctor e fazer update do GC Stack CLI
- Subir e gerenciar cluster local do GC Stack
  - Subir cluster local do GC Stack
  - Ver status do cluster local do GC Stack
  - Parar cluster local do GC Stack
  - Deletar cluster local do GC Stack
- Gerenciar serviços do GC Stack
  - Subir serviços do GC Stack
  - Ver status dos serviços do GC Stack
  - Parar serviços do GC Stack
  - Deletar serviços do GC Stack
- Gerenciar logs de serviços do GC Stack
  - Acompanhar logs de serviços do GC Stack
  - Acompanhar logs de serviços selecionados em conjunto, ou seja, acompanhar logs de serviços que dependem uns dos outros
  - Filtrar logs por serviço, nível de log, mensagem, etc
  - Salvar logs em arquivo
- Gerenciar credenciais AWS
  - Login via MFA/STS, salvas no vault
  - Gerenciar o vault local de credenciais
  - Gerenciar credenciais AWS de maneira visual, como criar, editar e deletar credenciais
  - Gerenciar perfis de credenciais AWS, como criar, editar e deletar perfis
- Gerenciar Pull Requests
  - Listar Pull Requests que estão aguardando revisão e que não tenha nenhuma outra revisão
  - Abrir Pull Request no navegador
  - Aprovar Pull Request
  - Rejeitar Pull Request
  - Comentar Pull Request
- Gerenciar claude cli
  - Listar comandos do claude cli
  - Executar comandos do claude cli
  - Gerenciar configurações do claude cli, como criar, editar e deletar configurações
  - Listar todas as sessões e chats do claude cli e permitir que o desenvolvedor possa abrir uma sessão ou chat específico do claude cli
  - Gerenciar histórico de comandos do claude cli, como listar, buscar e deletar histórico de comandos
  - Gerenciar histórico de respostas do claude cli, como listar, buscar e deletar histórico de respostas
- Central do desenvolvedor
  - Dashboard com informações do desenvolvedor, como nome, email, github username, etc
- Anotações do desenvolvedor
  - Permitir que o desenvolvedor possa criar, editar e deletar anotações
  - Permitir que o desenvolvedor possa organizar as anotações em categorias
  - Permitir que o desenvolvedor possa buscar anotações por palavra-chave
  - Permitir que o desenvolvedor possa marcar anotações como favoritas
- Gerenciar configurações do GC Dev Center
  - Permitir que o desenvolvedor possa configurar o GC Dev Center, como tema, idioma, etc
  - Permitir que o desenvolvedor possa configurar atalhos de teclado para os comandos do GC Dev Center
  - Permitir que o desenvolvedor possa configurar notificações do GC Dev Center, como notificações de Pull Requests, notificações de logs, etc
- ...

## Requisitos Não Funcionais

- Interface amigável, intuitiva, responsiva e moderna, que siga as boas práticas de UX/UI
- Multiplataforma, suportando Windows, MacOS e Linux
- Desempenho, garantindo que a aplicação seja rápida e responsiva, mesmo com muitos serviços e logs sendo monitorados
- Linguagem Go com Wails

## Status de Desenvolvimento

