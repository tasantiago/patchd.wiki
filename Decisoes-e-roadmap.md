# Decisões e roadmap

O patchd possui requisitos bastante detalhados. **Esta página não é um cronograma oficial**, nem afirma que todos os recursos descritos nos documentos foram testados em produção.

## Como classificar trabalho

| Status | Significado |
| --- | --- |
| Implementado e testado | Código encontrado na revisão, testes executados e evidência registrada |
| Implementado sem validação atual | Código observado, mas não foi possível repetir os testes no laboratório |
| Em desenvolvimento | Issue/PR ativo descreve implementação parcial |
| Planejado | Requisito aceito, porém implementação não confirmada |
| Fora do escopo | Especificação rejeita inclusão nesta fase |

## Fontes para acompanhar evolução

- [Requisitos com RF e RNF](https://github.com/tasantiago/patchd/blob/main/docs/requisitos.md).
- [Issues abertas](https://github.com/tasantiago/patchd/issues) e [PRs](https://github.com/tasantiago/patchd/pulls).
- [Segurança](https://github.com/tasantiago/patchd/blob/main/docs/seguranca.md).
- [Histórico de commits](https://github.com/tasantiago/patchd/commits/main/).

## Exemplos de decisões já descritas nos requisitos

- O agente coleta e executa; servidor decide.
- Dados sem frescor não podem ser considerados saudáveis.
- Colisão de identidade gera análise e não fusão silenciosa.
- Jobs possuem lista fechada de tipos e validação criptográfica.
- Avanço por anéis evita atingir toda a frota sem observação piloto.
- Segredos operacionais não entram no controle de versão.

## Modelo sugerido de registro de decisão (ADR)

```markdown
# ADR-0001 — Título da decisão
Data: AAAA-MM-DD
Status: proposta | aceita | substituída
Contexto: qual problema concreto precisamos resolver?
Opções: A / B / C, com custos e riscos
Decisão: o que escolhemos e por quê?
Consequências: impacto em segurança, compatibilidade e operação
Referências: issue, PR, requisito, teste
```

Adicione decisões novas ao repositório versionado (por exemplo, `docs/adr/` **se o mantenedor aprovar criar essa pasta**) e referencie-as pela Wiki.
