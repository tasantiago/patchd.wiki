# Manual do usuário e do administrador — patchd

**Finalidade:** orientar instalação, configuração e uso do patchd, com instruções separadas para quem administra a infraestrutura e para quem utiliza o painel ou funções de autoatendimento.

> **Atenção sobre versões:** este manual foi preparado a partir da Wiki anterior e de referências técnicas; em 23/10/2026 não foi possível consultar o commit remoto atual nem verificar um pacote de instalação de produção. Nomes exatos de telas, menus, variáveis de ambiente, executáveis, serviços e passos de implantação **dependem da versão** e devem ser confirmados em `README.md`, `docs/operacao.md`, `docs/requisitos.md`, `docs/rotas.md`, `deploy/` e nos artefatos de release. O manual **não inventa um instalador ou uma URL de acesso**.

## Escolha seu caminho

| Perfil e tarefa | Página |
| --- | --- |
| Administrador: planejar e instalar servidor/agente | [1 — Instalação](https://github.com/tasantiago/patchd/wiki/Usuario-01-Instalacao) |
| Administrador: acesso, banco, políticas e integrações | [2 — Configuração inicial](https://github.com/tasantiago/patchd/wiki/Usuario-02-Configuracao) |
| Operador e usuário: navegar, consultar e acompanhar tarefas | [3 — Utilização](https://github.com/tasantiago/patchd/wiki/Usuario-03-Utilizacao) |
| Administrador: atualização, backup e reversão | [4 — Manutenção](https://github.com/tasantiago/patchd/wiki/Usuario-04-Manutencao) |
| Suporte: identificar problemas e reunir evidências | [5 — Diagnóstico](https://github.com/tasantiago/patchd/wiki/Usuario-05-Diagnostico) |

## Visão geral

O patchd é um sistema de inventário e gerenciamento de atualizações para Windows, Linux e macOS, com agente, servidor, API, persistência PostgreSQL e funcionalidades descritas para painel web. Em termos de responsabilidade, o agente coleta e executa ações autorizadas; o servidor valida identidades, persiste estado e decide políticas.

```mermaid
flowchart LR
  U[Usuário/operador] --> W[Painel web]
  W --> S[Servidor patchd]
  S <--> P[(PostgreSQL)]
  A[Agentes] <--> S
  A --> O[Sistemas operacionais]
```

Este esquema é conceitual. Não confirma se cada funcionalidade da interface está disponível na revisão instalada.

## Papéis: não presumir nomes reais

| Papel funcional | Tarefas habituais | Cuidados |
| --- | --- | --- |
| Administrador de plataforma | Instalação, configuração, usuários e manutenção | Segredos, backups, mudanças de alto impacto |
| Operador de TI | Consulta de frota, análise de estado e acompanhamento de jobs | Respeitar escopo, aprovação e evidência |
| Usuário final | Consulta/solicitação de software autorizado, se habilitado | Não pode ampliar privilégios por meio da interface |
| Auditor/leitura | Consulta limitada aos dados autorizados | Sem poder administrativo |

Os nomes e permissões de papéis acima são **perfis de referência**. Verifique os perfis reais de autenticação/autorização na implantação; não assuma que eles já existem com estes nomes.

## Conceitos que o usuário precisa compreender

- **Inventário:** fotografia de informações coletadas com fonte e horário.
- **Último contato:** indica comunicação recente do agente, não comprova que todos os coletores funcionaram.
- **Atualização disponível:** atualização identificada pela fonte nativa; não indica instalação concluída.
- **Job:** tarefa autorizada e atribuída a alvo determinado.
- **Campanha:** execução coordenada em grupos/anéis, se disponível.
- **Compliance:** resultado da avaliação com regra, dados e contexto; indisponibilidade não deve virar conformidade.
- **Autoatendimento:** solicitação de programas homologados, se a funcionalidade estiver habilitada na versão instalada.

## Princípios operacionais

1. Instale e teste em homologação antes de conectar máquinas de produção.
2. Não habilite ações remotas sem configurar autenticação, TLS, políticas e autorização.
3. Uma ação solicitada, entregue ou executada **não é necessariamente uma atualização comprovada**.
4. Um host sem dados recentes deve ser tratado como **não avaliado** até haver evidência válida.
5. Nunca copie tokens, arquivos `.env`, chaves, dados pessoais ou inventário real para issues públicas.
6. Consulte a documentação oficial do checkout exato antes de executar scripts de implantação ou migrações.

## Fontes do projeto

- [README do projeto](https://github.com/tasantiago/patchd/blob/main/README.md)
- [Requisitos](https://github.com/tasantiago/patchd/blob/main/docs/requisitos.md)
- [Operação](https://github.com/tasantiago/patchd/blob/main/docs/operacao.md)
- [Fontes de verdade](https://github.com/tasantiago/patchd/blob/main/docs/fontes-de-verdade.md)
- [Segurança](https://github.com/tasantiago/patchd/blob/main/docs/seguranca.md)
- [Matriz de rotas](https://github.com/tasantiago/patchd/blob/main/docs/rotas.md)

**Comece aqui:** [Instalação](https://github.com/tasantiago/patchd/wiki/Usuario-01-Instalacao).

## Exemplos práticos por perfil

| Perfil | Comece pelo exemplo | O que poderá comprovar |
| --- | --- | --- |
| Administrador instalador | [Inspeção de pré-requisitos e método de instalação](https://github.com/tasantiago/patchd/wiki/Usuario-01-Instalacao#exemplos-praticos-de-instalacao-sem-assumir-a-release) | Que identificou o método real e registrou a revisão antes de instalar |
| Administrador de segurança | [Matriz de acesso e verificação TLS](https://github.com/tasantiago/patchd/wiki/Usuario-02-Configuracao#exemplos-praticos-de-configuracao-controlada) | Que o escopo e as permissões foram testados |
| Operador | [Leitura de um equipamento com inventário defasado](https://github.com/tasantiago/patchd/wiki/Usuario-03-Utilizacao#exemplos-praticos-de-operacao) | Que não confundiu dado ausente com conformidade |
| Administrador de operação | [Backup lógico de homologação e inspeção de atualização](https://github.com/tasantiago/patchd/wiki/Usuario-04-Manutencao#exemplos-praticos-de-manutencao) | Que um artefato pode ser gerado e restaurado em ambiente isolado |
| Atendimento e suporte | [Diagnóstico DNS → TLS → HTTP → agente](https://github.com/tasantiago/patchd/wiki/Usuario-05-Diagnostico#exemplos-praticos-de-diagnostico-em-camadas) | Que identificou a camada afetada antes de agir |

**Regra para todos os procedimentos:** se o comando depende de uma rota, uma variável, um nome de serviço ou de um binário do patchd, primeiro verifique isso na **release realmente instalada**. Uma instrução não confirmada é marcada como exemplo, e não como comando oficial.

### Como registrar uma execução (modelo preenchível)

```text
Ambiente: homologação
Release / commit: <confirmar>
Operação realizada: <descrever>
Conta/perfil autorizado: <registrar sem credenciais>
Pré-condições verificadas: <itens>
Comando / ação: <comando sem segredos>
Resultado esperado: <observável>
Resultado real: <observável>
Mensagem de erro: <se houver, anonimizada>
Ação posterior: <encerrar, corrigir ou escalar>
```
