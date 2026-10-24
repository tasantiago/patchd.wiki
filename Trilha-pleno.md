# Trilha Pleno — Formação aprofundada para desenvolvimento do patchd

> **Edição aprofundada de outubro de 2026.** Sete módulos reescritos para ensinar passo a passo, com estudos de caso, exemplos Go/SQL/HTTP, análises de falha, matrizes de teste, exercícios vinculados ao próprio código e critérios de revisão. **Não há laboratórios separados**.

## Como estudar

Os comandos de busca desta edição estão escritos para **Bash, Git Bash ou WSL**; no PowerShell, adapte `grep`, `head` e `|| true`, mantendo a mesma investigação. Não execute comandos administrativos nem aponte testes para produção.

1. Leia a situação-problema e explique com suas palavras o que pode dar errado.
2. Consulte o commit do `patchd` que será usado na atividade e encontre as funções existentes.
3. Compare o código real com o desenho **didático** apresentado na Wiki.
4. Escreva testes/contratos/ADR e discuta mudanças de interface ou banco antes de implementá-las.
5. Use a ficha de entrega ao fim da aula e registre o resultado de cada teste executado.
6. Solicite revisão antes de executar qualquer ação privilegiada, de produzir uma migration ou de alterar a API pública.

**Condição importante:** em 23/10/2026, a revisão remota mais recente do repositório não pôde ser consultada nesta sessão. O conteúdo baseia-se na Wiki entregue anteriormente e em documentação técnica oficial. Exemplos com `*_example`, JSON e rotas são didáticos, não cópias verificadas da implementação atual.

## Módulos e entregas

| Módulo | Página | Competência e entrega |
| --- | --- | --- |
| 1 | [Arquitetura e contratos entre componentes](https://github.com/tasantiago/patchd/wiki/Trilha-pleno-01-Arquitetura-e-contratos) | Mapa de chamadas e contratos — Explica o fluxo efetivamente encontrado, com riscos e decisão justificada |
| 2 | [API REST, validação e autorização](https://github.com/tasantiago/patchd/wiki/Trilha-pleno-02-API-REST-validacao-e-autorizacao) | Revisão de endpoint — Demonstra controle de função e objeto com testes negativos |
| 3 | [PostgreSQL, transações e migrations](https://github.com/tasantiago/patchd/wiki/Trilha-pleno-03-PostgreSQL-transacoes-e-migrations) | Desenho de persistência — Comprova invariantes, concorrência e evolução segura do schema |
| 4 | [Comunicação agente-servidor e resiliência](https://github.com/tasantiago/patchd/wiki/Trilha-pleno-04-Comunicacao-agente-servidor-e-resiliencia) | Plano de resiliência — Diferencia entrega, confirmação, offline e reenvio seguro |
| 5 | [Jobs, campanhas e máquinas de estados](https://github.com/tasantiago/patchd/wiki/Trilha-pleno-05-Jobs-campanhas-e-maquinas-de-estados) | Máquina de estados e revisão de job — Explica deduplicação, autorização, verificação e rollout |
| 6 | [Integração multiplataforma e fontes de verdade](https://github.com/tasantiago/patchd/wiki/Trilha-pleno-06-Integracao-multiplataforma-e-fontes-de-verdade) | Revisão de fonte nativa — Preserva origem e limitações, incluindo tratamento de falhas |
| 7 | [Entrega ponta a ponta e revisão técnica](https://github.com/tasantiago/patchd/wiki/Trilha-pleno-07-Entrega-ponta-a-ponta-e-revisao-tecnica) | Pull Request completo — Relaciona mudança real a teste, segurança, compatibilidade e reversão |

## O que diferencia esta edição

- **Mais explicação:** todo conceito é apresentado com problema, causa, decisão, risco e evidência.
- **Mais exemplos:** código Go e SQL comentado na própria página, com limites explicitados.
- **Mais segurança:** foco em identidade, objeto autorizado, jobs com validade e controle de execução repetida.
- **Mais operacional:** comunicação com falhas, filas offline, concorrência, campanhas, migrations e rollback.
- **Mais vínculo com a implementação:** comandos de localização, ficha de evidências e proibição de inventar nomes de função ou schema.
- **Sem pastas extras:** apenas Markdown na Wiki, como solicitado.

## Critérios de avanço e avaliação

O colaborador só passa de módulo depois de apresentar a entrega descrita e receber retorno do mantenedor. O material não substitui documentação de requisitos do repositório, testes, revisão de segurança nem política de implantação.

**Trilha anterior:** [Trilha Júnior](https://github.com/tasantiago/patchd/wiki/Trilha-junior). **Referências:** [Arquitetura](https://github.com/tasantiago/patchd/wiki/Arquitetura), [Fontes por SO](https://github.com/tasantiago/patchd/wiki/Fontes-de-dados-por-SO), [Segurança](https://github.com/tasantiago/patchd/wiki/Seguranca-no-desenvolvimento), [Contribuição](https://github.com/tasantiago/patchd/wiki/Como-contribuir).
