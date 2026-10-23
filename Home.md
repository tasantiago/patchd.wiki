# patchd — Wiki de desenvolvimento

**Bem-vindo ao projeto patchd.** Este é o ponto de entrada para quem quer entender, testar, corrigir ou ampliar o sistema. A documentação é escrita em português do Brasil, com trilhas acessíveis a pessoas desenvolvedoras de níveis júnior e pleno.

> **Estado desta Wiki:** documentação de integração elaborada inicialmente em 22/10/2026, a partir do README e dos documentos públicos do repositório. Para confirmar uma funcionalidade, consulte o código da branch do PR e seus testes. Uma funcionalidade descrita como requisito não deve ser presumida operacional.

## Em uma frase

O patchd é um **mini-ITOM de inventário, atualizações e gestão de patches** para Windows, Linux e macOS, escrito em Go. O **agente coleta e executa; o servidor decide**.

## Quero começar

| Eu quero… | Comece por… |
| --- | --- |
| Conhecer o projeto | [Visão geral](https://github.com/tasantiago/patchd/wiki/Visao-geral-do-projeto) e [Glossário](https://github.com/tasantiago/patchd/wiki/Glossario) |
| Rodar o ambiente | [Ambiente de desenvolvimento](https://github.com/tasantiago/patchd/wiki/Ambiente-de-desenvolvimento) |
| Entender o desenho | [Arquitetura](https://github.com/tasantiago/patchd/wiki/Arquitetura) e [Fluxos principais](https://github.com/tasantiago/patchd/wiki/Fluxos-principais) |
| Entender o código | [Mapa do repositório](https://github.com/tasantiago/patchd/wiki/Mapa-do-repositorio) |
| Fazer minha primeira contribuição | [Trilha júnior](https://github.com/tasantiago/patchd/wiki/Trilha-junior), [Primeiras issues](https://github.com/tasantiago/patchd/wiki/Primeiras-issues) e [Como contribuir](https://github.com/tasantiago/patchd/wiki/Como-contribuir) |
| Assumir uma mudança maior | [Trilha pleno](https://github.com/tasantiago/patchd/wiki/Trilha-pleno) e [Testes e qualidade](https://github.com/tasantiago/patchd/wiki/Testes-e-qualidade) |
| Investigar problema | [Diagnóstico e depuração](https://github.com/tasantiago/patchd/wiki/Diagnostico-e-depuracao) |

## Componentes que você vai encontrar

- **patchd-agent:** coleta inventário, realiza buscas e executa apenas jobs reconhecidos, sob as limitações e permissões do sistema operacional.
- **patchd-server:** recebe os dados, persiste informações, calcula o estado de conformidade e administra jobs, campanhas e painel web.
- **PostgreSQL:** persistência do servidor.
- **Fontes nativas do SO:** WUA/WSUS, gerenciadores de pacotes e mecanismos do macOS, conforme as fontes de verdade documentadas.

## Princípios que todo PR deve respeitar

1. O servidor determina a política; o agente não inventa decisões de negócio.
2. Um job só é considerado concluído com evidência de efeito, não exclusivamente com `exit code` zero.
3. Inventário e conformidade precisam de **fonte, data e contexto**: dado antigo não é dado saudável.
4. Sem execução arbitrária de shell ou comando remoto como funcionalidade de jobs.
5. Mudanças que afetem privilégio, instalação, reboot ou firmware exigem testes específicos e revisão de segurança.
6. **Dados reais, credenciais, nomes internos, certificados privados e inventários de pessoas jamais entram em PRs públicos.**

## Referências oficiais no repositório

- [README](https://github.com/tasantiago/patchd/blob/main/README.md)
- [Requisitos](https://github.com/tasantiago/patchd/blob/main/docs/requisitos.md)
- [Fontes de verdade por SO](https://github.com/tasantiago/patchd/blob/main/docs/fontes-de-verdade.md)
- [Operação](https://github.com/tasantiago/patchd/blob/main/docs/operacao.md)
- [Modelo de ameaças](https://github.com/tasantiago/patchd/blob/main/docs/seguranca.md)
- [Matriz de rotas gerada](https://github.com/tasantiago/patchd/blob/main/docs/rotas.md)

**Trilha pleno em andamento:** [Módulo 1 — Arquitetura e contratos](https://github.com/tasantiago/patchd/wiki/Trilha-pleno-01-Arquitetura-e-contratos) · [Módulo 2 — API REST, validação e autorização](https://github.com/tasantiago/patchd/wiki/Trilha-pleno-02-API-REST-validacao-e-autorizacao) · [Módulo 3 — PostgreSQL, transações e migrations](https://github.com/tasantiago/patchd/wiki/Trilha-pleno-03-PostgreSQL-transacoes-e-migrations) · [Módulo 4 — Comunicação agente-servidor e resiliência](https://github.com/tasantiago/patchd/wiki/Trilha-pleno-04-Comunicacao-agente-servidor-e-resiliencia).

**Próxima página:** [Comece aqui em 30 minutos](https://github.com/tasantiago/patchd/wiki/Comece-aqui).


## Formação de colaboradores

- [Trilha júnior — Módulo 1: primeiro contato](https://github.com/tasantiago/patchd/wiki/Trilha-junior-01-Primeiro-contato)
- [Trilha júnior — Módulo 2: ambiente de desenvolvimento](https://github.com/tasantiago/patchd/wiki/Trilha-junior-02-Ambiente-de-desenvolvimento)
- [Trilha júnior — Módulo 3: entendendo o código Go](https://github.com/tasantiago/patchd/wiki/Trilha-junior-03-Entendendo-o-codigo-Go)
- [Trilha júnior — Módulo 4: testes e qualidade de código](https://github.com/tasantiago/patchd/wiki/Trilha-junior-04-Testes-e-qualidade-de-codigo)
- [Trilha júnior — Módulo 5: primeira contribuição](https://github.com/tasantiago/patchd/wiki/Trilha-junior-05-Primeira-contribuicao)

### Trilha pleno

- [Módulo 1 — Arquitetura e contratos entre componentes](https://github.com/tasantiago/patchd/wiki/Trilha-pleno-01-Arquitetura-e-contratos)
- [Módulo 2 — API REST, validação e autorização](https://github.com/tasantiago/patchd/wiki/Trilha-pleno-02-API-REST-validacao-e-autorizacao)
- [Módulo 3 — PostgreSQL, transações e migrations](https://github.com/tasantiago/patchd/wiki/Trilha-pleno-03-PostgreSQL-transacoes-e-migrations)
- [Módulo 4 — Comunicação agente-servidor e resiliência](https://github.com/tasantiago/patchd/wiki/Trilha-pleno-04-Comunicacao-agente-servidor-e-resiliencia)
- [Visão completa da trilha pleno](https://github.com/tasantiago/patchd/wiki/Trilha-pleno)
