# Guia para mantenedores — como tornar o projeto acolhedor

## Recomendação de governança

- Use issues pequenas com critérios de aceite, nível e componente.
- Indique um responsável pela triagem; a issue não significa autorização automática para executar em endpoints.
- Faça revisão por pares de contratos, operações privilegiadas e alterações em banco.
- Incentive testes reproduzíveis e revisão de documentação no mesmo PR que mudar comportamento.
- Mantenha uma trilha de onboarding de júnior e pleno usando issues de baixo risco.
- Não publique nem aceite detalhes internos reais em exemplos públicos.

## Labels sugeridas (não são afirmação de labels já criadas)

| Dimensão | Exemplos |
| --- | --- |
| Nível | `nivel/junior`, `nivel/pleno`, `nivel/avancado` |
| Área | `area/agent`, `area/server`, `area/painel`, `area/docs`, `area/seguranca` |
| Tipo | `tipo/bug`, `tipo/teste`, `tipo/refactor`, `tipo/feature` |
| Fluxo | `good first issue`, `needs-reproduction`, `needs-design`, `blocked` |

## O que revisar no PR

1. Motivação, escopo e issue relacionada.
2. Testes e efeitos indesejados ou negativas.
3. Impacto em agente e servidor de versões diferentes.
4. Segredos, autorização, integridade, auditabilidade e dados pessoais.
5. Migração, rollout, rollback e observabilidade se afetar produção.
6. Exatidão das páginas da Wiki e da documentação versionada.

## Política de evolução da Wiki

Esta Wiki **não deve duplicar grandes trechos de docs/requisitos.md**. Prefira explicação didática, diagrama, passos de laboratório e links. Informação operacional/contratual deve continuar em `docs/` para revisão junto ao código. Reavalie os exemplos desta Wiki quando evoluírem rotas, SO suportado, toolchain ou segurança.

## Tarefa de lançamento

Publicar `Home.md`, `_Sidebar.md` e demais páginas, revisar links, criar labels e duas issues com testes de pequena abrangência, e convidar uma pessoa júnior e uma plena para validar o onboarding sem assistência.

## Avaliação final da Trilha Pleno

Para avaliar uma entrega completa, consulte [Módulo 7 — Entrega ponta a ponta e revisão técnica](https://github.com/tasantiago/patchd/wiki/Trilha-pleno-07-Entrega-ponta-a-ponta-e-revisao-tecnica). A aprovação depende de evidências reais de requisitos, testes, segurança, compatibilidade e plano de reversão; a publicação dos materiais não confere certificação.
