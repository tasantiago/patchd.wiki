# Como contribuir com o patchd

> Para o roteiro de diagnóstico e primeira melhoria no patchd, consulte [Trilha júnior — Módulo 5: diagnóstico e contribuição](https://github.com/tasantiago/patchd/wiki/Trilha-junior-05-Primeira-contribuicao).

## 1. Antes de escrever código

Encontre ou abra uma issue, descrevendo problema, comportamento esperado, evidências reproduzíveis e limites. Evite enviar uma mudança grande sem discutir interface, segurança e impacto. Veja [Primeiras issues](https://github.com/tasantiago/patchd/wiki/Primeiras-issues) para ideias de tarefas que **precisam ser validadas**, não uma lista de bugs confirmados.

## 2. Prepare a branch

```bash
git switch main
git pull --ff-only
git switch -c docs/melhorar-guia-onboarding
```

Use nome curto e informativo, por exemplo `fix/scan-retry`, `test/compliance-frescor`, `docs/fluxo-checkin`.

## 3. Faça a mudança pequena

- Entenda a rotina atual e os testes.
- Crie teste que mostre o comportamento (quando aplicável).
- Faça apenas a alteração necessária, preferindo não misturar refatoração grande com correção pequena.
- Atualize comentários em português e a documentação adequada.

## 4. Valide e registre

```bash
gofmt -l ./cmd ./internal
go test ./...
go vet ./...
git diff --check
git status --short
```

Se algum comando for incompatível com a plataforma, ou se a suíte depender de um serviço indisponível, descreva o motivo no PR. **Nunca** faça testes com dados reais nem em produção.

## 5. Commit, push e PR

```bash
git add <arquivos-especificos>
git commit -m "docs: adiciona guia inicial de contribuicao"
git push -u origin docs/melhorar-guia-onboarding
```

Para colaboradores sem permissão de push, use fork e abra PR da branch do fork. O título deve explicar o resultado; o corpo deve incluir issue, mudança, riscos, como testar, resultados e efeitos em outras plataformas.

## 6. Revisão

Quem revisa deverá conseguir responder: a solução atende ao requisito? Os testes exercitam o problema? Alguma credencial, máquina ou operador passa a ter acesso indevido? Existe risco de instalação/reboot inesperado?

## Convenções propostas — para validação dos mantenedores

- Issues pequenas e objetivas; labels `good first issue`, `nivel/junior`, `nivel/pleno`, `area/agent`, `area/server`, `area/docs`, `tipo/teste`.
- PRs pequenos, com uma finalidade e rastreabilidade à issue.
- Mantenedor aprova mudanças em fronteiras de segurança.
- Não presumir aprovação automática com testes verdes.

Os arquivos-modelo de Issue e Pull Request entregues no pacote são sugestões para colocar no repositório principal.

## Contribuições de escopo pleno

Para uma mudança que atravesse componentes, utilize o roteiro do [Módulo 7 — Entrega ponta a ponta e revisão técnica](https://github.com/tasantiago/patchd/wiki/Trilha-pleno-07-Entrega-ponta-a-ponta-e-revisao-tecnica) para registrar o problema, contratos afetados, testes, segurança, compatibilidade e reversão antes de solicitar a revisão.

## Exemplo prático: PR de correção documental sem misturar alterações

```bash
git status --short
git switch -c docs/esclarece-coleta
git grep -n -i -e 'coleta' -e 'inventario' -- docs '*.md'
# Edite um documento já existente; depois:
git diff --check
git diff --name-only
```

No PR informe **problema observado**, **arquivo/linha**, **mudança**, **evidência**, **como revisar** e **escopo não alterado**. Se o comando de busca não encontrar nada, procure outra expressão e não crie uma regra a partir da ausência de resultado.
