# Proposta de descrição de Pull Request — modelo, NÃO publicado

**Título:** `docs: corrige comando em CAMINHO_DO_ARQUIVO`

## Contexto / Issue
Relacionado a `#NUMERO_REAL` (substitua pelo número efetivo). Descreva o defeito confirmado.

## Antes / depois
- Antes: `<comportamento anterior confirmado>`
- Depois: `<comportamento após alteração>`

## Arquivos alterados / fora do escopo
- Alterado: `<arquivo real>`
- Não alterado: código Go, autenticação, jobs, migrations e rotinas privilegiadas.

## Validação executada
- `git diff --check`: `<PASSOU/FALHOU>`
- Validação do comando/documentação: `<resultado real ou NÃO EXECUTADO>`
- Testes Go: `<comando e resultado, se aplicável>`
- Plataforma e commit: `<dados do ambiente de teste>`

## Riscos e limitações
Descreva os riscos avaliados e o que não pôde ser verificado.

## Checklist
- [ ] Diff lido integralmente.
- [ ] Ausência de segredos e dados internos confirmada.
- [ ] Issue e requisito referenciados.
- [ ] Mantenedor indicado para revisão.

> Use `Closes #NUMERO_REAL` somente quando o PR realmente resolver a Issue.
