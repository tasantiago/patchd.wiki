# Trilha pleno — do desenho técnico à entrega ponta a ponta

**Objetivo:** preparar a pessoa desenvolvedora para assumir mudanças que atravessam agente, API, banco e comportamento operacional, com autonomia de análise e responsabilidade de revisão.

> **Pré-requisito:** trilha júnior concluída ou demonstração das competências equivalentes.  
> **Método:** entender → localizar evidências no commit → desenhar → testar isoladamente → submeter revisão → implementar em etapas quando autorizado.  
> **Regra:** um requisito documentado não é evidência de funcionalidade já operacional. Confira código, testes e comportamento da revisão analisada.

## Sequência dos módulos

| Módulo | Tema | Entrega esperada |
| --- | --- | --- |
| 1 | [Arquitetura e contratos entre componentes](https://github.com/tasantiago/patchd/wiki/Trilha-pleno-01-Arquitetura-e-contratos) | Mapa de fluxo, ficha de contrato, ADR e laboratório HTTP |
| 2 | [API REST, validação e autorização](https://github.com/tasantiago/patchd/wiki/Trilha-pleno-02-API-REST-validacao-e-autorizacao) | Contrato testado com cenários de falha e de negação |
| 3 | [PostgreSQL, transações e migrations](https://github.com/tasantiago/patchd/wiki/Trilha-pleno-03-PostgreSQL-transacoes-e-migrations) | Desenho de persistência, concorrência e plano de migration documentados |
| 4 | [Comunicação agente-servidor e resiliência](https://github.com/tasantiago/patchd/wiki/Trilha-pleno-04-Comunicacao-agente-servidor-e-resiliencia) | Desenho de reconexão, reenvio seguro, offline e compatibilidade |
| 5 | [Jobs, campanhas e máquinas de estados](https://github.com/tasantiago/patchd/wiki/Trilha-pleno-05-Jobs-campanhas-e-maquinas-de-estados) | Fluxo idempotente, auditável e com permissões verificadas |
| 6 | [Integração multiplataforma e fontes de verdade](https://github.com/tasantiago/patchd/wiki/Trilha-pleno-06-Integracao-multiplataforma-e-fontes-de-verdade) | Fonte de verdade, contrato preservado e proposta testável por SO |
| 7 | Entrega ponta a ponta e revisão | PR de funcionalidade completa, evidências e estratégia de reversão |

O módulo 7 é **planejamento pedagógico** e sua página de aula ainda não foi publicada. Não crie links para páginas inexistentes.

## A responsabilidade de uma pessoa pleno

1. Mapear o comportamento atual e mostrar evidências.
2. Propor contratos e decisões arquiteturais com alternativas e riscos.
3. Antecipar falhas de rede, versões, dados antigos, concorrência e segurança.
4. Escrever testes de sucesso **e de negação**, inclusive para regressão.
5. Validar em ambiente isolado e registrar exatamente o que foi executado.
6. Apresentar um PR revisável, de escopo claro e com documentação sincronizada.

## Formato dos módulos atuais

A partir do módulo 3, as atividades e exemplos são publicados **somente nas páginas da Wiki**, vinculados à análise do próprio `patchd`. Não é necessário instalar ou publicar pastas separadas de laboratórios. Os exemplos anteriores são opcionais e não fazem parte deste pacote.

## Como avançar

Ao concluir cada módulo, o mantenedor revisa os entregáveis e indica se a pessoa pode começar o próximo. A formação não concede, por si só, acesso a sistemas, segredos, banco operacional ou máquinas gerenciadas.

## Aulas publicadas

- **[Módulo 1 — Arquitetura e contratos](https://github.com/tasantiago/patchd/wiki/Trilha-pleno-01-Arquitetura-e-contratos)**
- **[Módulo 2 — API REST, validação e autorização](https://github.com/tasantiago/patchd/wiki/Trilha-pleno-02-API-REST-validacao-e-autorizacao)**
- **[Módulo 3 — PostgreSQL, transações e migrations](https://github.com/tasantiago/patchd/wiki/Trilha-pleno-03-PostgreSQL-transacoes-e-migrations)**
- **[Módulo 4 — Comunicação agente-servidor e resiliência](https://github.com/tasantiago/patchd/wiki/Trilha-pleno-04-Comunicacao-agente-servidor-e-resiliencia)**
- **[Módulo 5 — Jobs, campanhas e máquinas de estados](https://github.com/tasantiago/patchd/wiki/Trilha-pleno-05-Jobs-campanhas-e-maquinas-de-estados)**
- **[Módulo 6 — Integração multiplataforma e fontes de verdade](https://github.com/tasantiago/patchd/wiki/Trilha-pleno-06-Integracao-multiplataforma-e-fontes-de-verdade)**

Leia também [Arquitetura](https://github.com/tasantiago/patchd/wiki/Arquitetura), [Segurança no desenvolvimento](https://github.com/tasantiago/patchd/wiki/Seguranca-no-desenvolvimento) e [Como contribuir](https://github.com/tasantiago/patchd/wiki/Como-contribuir).
