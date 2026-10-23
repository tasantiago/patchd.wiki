# Servidor, API e banco de dados

## Visão

O `patchd-server` concentra o estado da frota, recebe check-ins e evidências, compara dados com catálogos, controla autorizações e cria jobs/campanhas. Os requisitos e os documentos operacionais indicam **PostgreSQL** como banco do servidor.

## Grupos de funcionalidades

| Área | O que observar em uma alteração |
| --- | --- |
| Enrollment | Validade/uso dos tokens, identidade e credencial da máquina |
| Check-in e coletas | Autenticação do agente, versionamento e validação do corpo |
| Compliance | Precedência das regras, frescor, fontes e não disponibilidade do catálogo |
| Jobs/campanhas | Estado transacional, idempotência, autorização, prazo e auditoria |
| Painel web | Separação entre admin e leitura, CSRF/origem, escape de conteúdo e UX |
| Persistência | Migrations, transações, índices, retenção, auditoria, consulta parametrizada |
| Operação | Healthcheck, métricas, backup, atualização reversível e segredos externos |

## API: como investigar uma rota

A [matriz de rotas](https://github.com/tasantiago/patchd/blob/main/docs/rotas.md) declara, por exemplo:

- `POST /api/v1/enroll` — pública no nível HTTP, mas exige token de registro válido.
- `POST /api/v1/agent/checkin` — exige credencial da máquina.
- `POST /api/v1/agent/inventory` — exige credencial da máquina.
- `POST /api/v1/agent/scan` — exige credencial da máquina.
- `POST /api/v1/agent/jobs/{id}/result` — devolução de resultado autenticado.

**Não há aqui uma especificação completa de payloads.** Antes de desenvolver um cliente ou mudar contratos, confira o handler, testes e tipos usados no código. A matriz de rotas é **gerada por teste** e não deve ser editada manualmente.

## Mudanças no banco

1. Explique o motivo e impacto no modelo atual.
2. Inclua migration **compatível com o processo de atualização** do servidor.
3. Escreva teste com PostgreSQL de laboratório isolado.
4. Analise múltiplos processos, transações concorrentes e idempotência.
5. Documente como backup/rollback se comportam se a migration executar.

Veja os cuidados operacionais em [docs/operacao.md](https://github.com/tasantiago/patchd/blob/main/docs/operacao.md). Não execute scripts de produção para validar uma migration.
