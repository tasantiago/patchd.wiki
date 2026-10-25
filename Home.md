# patchd — Wiki: sistema, operação e desenvolvimento

**Bem-vindo ao projeto patchd.** Este é o ponto de entrada para quem quer entender, testar, corrigir ou ampliar o sistema. A documentação é escrita em português do Brasil, com trilhas acessíveis a pessoas desenvolvedoras de níveis júnior e pleno.

> **Estado desta Wiki:** documentação de integração elaborada inicialmente em 22/10/2026, a partir do README e dos documentos públicos do repositório. Para confirmar uma funcionalidade, consulte o código da branch do PR e seus testes. Uma funcionalidade descrita como requisito não deve ser presumida operacional.

## Em uma frase

O patchd é um **mini-ITOM de inventário, atualizações e gestão de patches** para Windows, Linux e macOS, escrito em Go. O **agente coleta e executa; o servidor decide**.

## Exemplos práticos (novo)

A Wiki agora inclui atividades reproduzíveis, comandos somente de leitura, exemplos de código didáticos e roteiros de diagnóstico para layout, instalação, operação e trilhas de desenvolvimento. Consulte o [Índice de exemplos práticos](https://github.com/tasantiago/patchd/wiki/Exemplos-praticos). As demonstrações não substituem validação da release instalada.

## Quero começar

| Eu quero… | Comece por… |
| --- | --- |
| Conhecer o projeto | [Visão geral](https://github.com/tasantiago/patchd/wiki/Visao-geral-do-projeto) e [Glossário](https://github.com/tasantiago/patchd/wiki/Glossario) |
| Rodar o ambiente | [Ambiente de desenvolvimento](https://github.com/tasantiago/patchd/wiki/Ambiente-de-desenvolvimento) |
| Entender o desenho | [Arquitetura](https://github.com/tasantiago/patchd/wiki/Arquitetura) e [Fluxos principais](https://github.com/tasantiago/patchd/wiki/Fluxos-principais) |
| Entender o código | [Mapa do repositório](https://github.com/tasantiago/patchd/wiki/Mapa-do-repositorio) |
| Fazer minha primeira contribuição | [Trilha júnior](https://github.com/tasantiago/patchd/wiki/Trilha-junior), [Primeiras issues](https://github.com/tasantiago/patchd/wiki/Primeiras-issues) e [Como contribuir](https://github.com/tasantiago/patchd/wiki/Como-contribuir) |
| Assumir uma mudança maior | [Trilha pleno](https://github.com/tasantiago/patchd/wiki/Trilha-pleno) e [Testes e qualidade](https://github.com/tasantiago/patchd/wiki/Testes-e-qualidade) |
| Editar o layout e o painel | [Módulo de edição de layout](https://github.com/tasantiago/patchd/wiki/Modulo-edicao-de-layout) |
| Instalar, configurar ou usar o patchd | [Manual do usuário e administrador](https://github.com/tasantiago/patchd/wiki/Manual-do-usuario) |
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

**Trilha pleno — sete módulos aprofundados:** [Módulo 7 — Entrega ponta a ponta e revisão técnica](https://github.com/tasantiago/patchd/wiki/Trilha-pleno-07-Entrega-ponta-a-ponta-e-revisao-tecnica). A formação individual depende da avaliação do mantenedor.

**Próxima página:** [Comece aqui em 30 minutos](https://github.com/tasantiago/patchd/wiki/Comece-aqui).


## Trilha Júnior reformulada — foco no produto

A formação júnior agora acompanha a **jornada de um dispositivo no patchd**: instalação, comunicação, inventário, avaliação de conformidade, execução controlada e diagnóstico. Go e Git ficam em segundo plano até a primeira contribuição. [Veja o roteiro dos cinco módulos](https://github.com/tasantiago/patchd/wiki/Trilha-junior).

## Formação de colaboradores

- [Trilha júnior — Módulo 1: conhecendo o patchd](https://github.com/tasantiago/patchd/wiki/Trilha-junior-01-Primeiro-contato)
- [Trilha júnior — Módulo 2: instalação, agente e comunicação](https://github.com/tasantiago/patchd/wiki/Trilha-junior-02-Ambiente-de-desenvolvimento)
- [Trilha júnior — Módulo 3: inventário e fontes de dados](https://github.com/tasantiago/patchd/wiki/Trilha-junior-03-Entendendo-o-codigo-Go)
- [Trilha júnior — Módulo 4: atualizações, compliance e jobs](https://github.com/tasantiago/patchd/wiki/Trilha-junior-04-Testes-e-qualidade-de-codigo)
- [Trilha júnior — Módulo 5: diagnóstico e contribuição](https://github.com/tasantiago/patchd/wiki/Trilha-junior-05-Primeira-contribuicao)

### Trilha pleno

- [Módulo 1 — Arquitetura e contratos entre componentes](https://github.com/tasantiago/patchd/wiki/Trilha-pleno-01-Arquitetura-e-contratos)
- [Módulo 2 — API REST, validação e autorização](https://github.com/tasantiago/patchd/wiki/Trilha-pleno-02-API-REST-validacao-e-autorizacao)
- [Módulo 3 — PostgreSQL, transações e migrations](https://github.com/tasantiago/patchd/wiki/Trilha-pleno-03-PostgreSQL-transacoes-e-migrations)
- [Módulo 4 — Comunicação agente-servidor e resiliência](https://github.com/tasantiago/patchd/wiki/Trilha-pleno-04-Comunicacao-agente-servidor-e-resiliencia)
- [Módulo 5 — Jobs, campanhas e máquinas de estados](https://github.com/tasantiago/patchd/wiki/Trilha-pleno-05-Jobs-campanhas-e-maquinas-de-estados)
- [Módulo 6 — Integração multiplataforma e fontes de verdade](https://github.com/tasantiago/patchd/wiki/Trilha-pleno-06-Integracao-multiplataforma-e-fontes-de-verdade)
- [Módulo 7 — Entrega ponta a ponta e revisão técnica](https://github.com/tasantiago/patchd/wiki/Trilha-pleno-07-Entrega-ponta-a-ponta-e-revisao-tecnica)
- [Visão completa da trilha pleno](https://github.com/tasantiago/patchd/wiki/Trilha-pleno)

**Nova edição:** [Trilha Pleno — Manual aprofundado, sete módulos revisados](https://github.com/tasantiago/patchd/wiki/Trilha-pleno). Exemplos didáticos não representam implementação verificada.


## Desenvolvimento da interface e operação do sistema

- [Módulo de edição de layout e interface](https://github.com/tasantiago/patchd/wiki/Modulo-edicao-de-layout): localização do código, componentes, alteração visual, responsividade e revisão.
- [Manual do usuário e administrador](https://github.com/tasantiago/patchd/wiki/Manual-do-usuario): instalação, configuração, utilização, manutenção e diagnóstico.

**Importante:** comandos exatos de instalação e bibliotecas de interface devem ser confirmados na release e no checkout utilizados.
