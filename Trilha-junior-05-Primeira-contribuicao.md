# Trilha júnior · Módulo 5 — Primeira contribuição ao patchd

> **Público:** desenvolvedores júnior e pleno em sua primeira contribuição.  
> **Pré-requisito:** [Módulo 4 — Testes e qualidade de código](https://github.com/tasantiago/patchd/wiki/Trilha-junior-04-Testes-e-qualidade-de-codigo).  
> **Objetivo:** transformar uma tarefa pequena e aprovada em uma contribuição rastreável, verificável e revisável.  
> **Entregável:** uma Issue relacionada, branch isolada, mudança de escopo mínimo, evidências de validação e **Pull Request aberto para revisão**. Aprovação e merge dependem do mantenedor.

**Limite da verificação (23/10/2026):** esta aula foi criada usando a estrutura da Wiki preparada nos módulos anteriores e as orientações públicas do GitHub. Não foi possível consultar integralmente a revisão atual do código-fonte do `patchd`. Nenhuma Issue, branch ou PR foi criada no repositório remoto durante a elaboração. Os exemplos de Issue/PR são **modelos**, não tarefas ou resultados efetivamente existentes.

## 1. O que significa contribuir?

Contribuir **não** significa apenas enviar código que funciona na sua máquina. Uma contribuição adequada permite que outras pessoas respondam:

1. **Por que** esta alteração é necessária?
2. **O que** mudou e o que permaneceu intocado?
3. **Como** reproduzir a falha anterior ou verificar a melhoria?
4. **Que risco** a mudança apresenta para agente, servidor e usuários?
5. **Como** um revisor pode validar sem acesso à sua máquina?

O caminho desta aula é:

```text
Ler requisito → escolher Issue → combinar escopo → criar branch
          → alterar → validar → revisar o diff → commit
          → push → abrir PR → receber feedback → corrigir
```

**Lembrete de arquitetura:** o agente coleta/executa, o servidor decide. Não transforme um PR de aprendizado em mudanças de autenticação, distribuição de jobs, execução privilegiada, firmware, reboot ou atualização de máquinas reais.

## 2. Escolha uma tarefa que exista de verdade

Antes de programar, consulte a lista de [Issues do patchd](https://github.com/tasantiago/patchd/issues) e [Primeiras issues — sugestões](https://github.com/tasantiago/patchd/wiki/Primeiras-issues).

**Ordem recomendada de dificuldade:**

| Tipo | Exemplo de tarefa *condicional* | Quando escolher |
| --- | --- | --- |
| Documentação | Corrigir **um** link quebrado ou comando incorreto após reproduzir o problema | Primeira contribuição de alguém júnior |
| Teste unitário | Acrescentar caso de entrada inválida a uma função pura já identificada | Quando conhece o pacote e seu contrato |
| Mensagem de erro | Tornar uma mensagem mais clara, sem expor dados sensíveis nem alterar contrato | Quando há falha confirmada e teste disponível |
| Integração | Testar comportamento com PostgreSQL isolado | Somente com orientação de mantenedor |

> A tabela é uma carteira de **possibilidades**. Não afirmamos que tais falhas existam atualmente. Se um problema já foi corrigido ou não puder ser reproduzido, **não** crie código artificial apenas para completar o treinamento; escolha outra Issue.

### Exemplo de primeira Issue: documentação verificável

**Título sugerido (somente se o problema for confirmado):** `docs: corrigir instrução de execução dos testes em [arquivo]`

Inclua na Issue:

- **Referência:** arquivo e link para o trecho da branch atual;
- **Situação observada:** comando ou instrução que não corresponde ao comportamento real;
- **Como foi verificado:** commit, SO, ferramenta e resultado (sem segredos);
- **Mudança solicitada:** somente corrigir o trecho identificado;
- **Critérios de aceite:** texto correto, comando reproduzível, sem alterações no código Go;
- **Fora do escopo:** alterar implementação, dependências, esquema do banco ou APIs.

Se não houver falha de documentação, outra boa proposta é ampliar a documentação de um procedimento **realmente ausente**, desde que o mantenedor confirme que o conteúdo agregará valor.

## 3. Registre o ponto de partida

Antes de alterar qualquer arquivo, registre em seu bloco de notas:

```bash
git status --short
git branch --show-current
git rev-parse --short HEAD
git remote -v
```

Confira: a pasta é mesmo a do `patchd`? O diretório de trabalho está limpo? Qual commit será usado para reproduzir o problema? O remoto aponta para o repositório ou para o seu fork?

> Nunca use `git reset --hard`, `git clean -fd` ou `git push --force` para seguir este tutorial. Esses comandos podem descartar mudanças ou reescrever histórico, e **não são necessários** nesta aula.

## 4. Prepare o repositório e a branch

Há dois caminhos. Escolha apenas **um**.

### A. Você **tem permissão de escrita** no repositório

```bash
git clone https://github.com/tasantiago/patchd.git
cd patchd
git switch main
git pull --ff-only origin main
git switch -c docs/primeira-contribuicao
```

Se já clonou o projeto, comece dentro da pasta e pule o `git clone`. Antes do `git pull`, confira que suas mudanças locais estão salvas. `main` é usado aqui como referência do material anterior; caso o branch padrão tenha sido alterado, adapte após verificar no GitHub.

### B. Você **não tem permissão de escrita**: use um fork

1. Abra [tasantiago/patchd](https://github.com/tasantiago/patchd) e clique em **Fork**.
2. No comando abaixo, substitua `SEU_USUARIO` pelo nome da **sua conta GitHub** (não pelo autor do patchd):

```bash
git clone https://github.com/SEU_USUARIO/patchd.git
cd patchd
git remote add upstream https://github.com/tasantiago/patchd.git
git fetch upstream
git switch main
git merge --ff-only upstream/main
git switch -c docs/primeira-contribuicao
```

O `upstream` é uma referência ao projeto original. Confirme o resultado com `git remote -v` e **não** envie commits à `main`.

Se `upstream` já existir, não rode `git remote add` novamente. Consulte `git remote -v` e ajuste o procedimento conforme o estado existente.

### Nome de branch

Prefira prefixos que explicam a finalidade:

| Prefixo | Exemplo |
| --- | --- |
| `docs/` | `docs/ajustar-comando-testes` |
| `test/` | `test/parser-entrada-invalida` |
| `fix/` | `fix/validacao-entrada-vazia` |

Um PR deve ter **um objetivo**. Evite criar uma branch genérica chamada `minhas-alteracoes` e reutilizá-la para tarefas diferentes.

## 5. Faça uma alteração pequena — oficina guiada

### Roteiro principal: correção de documentação

Esta oficina só deve virar PR se você **identificou e confirmou** uma inconsistência real.

1. Abra o arquivo indicado na Issue, preferencialmente dentro de `docs/` ou `README.md`.
2. Leia o parágrafo inteiro e a fonte de verdade correspondente.
3. Reproduza o problema **somente em laboratório** se envolver comandos.
4. Corrija apenas a instrução afetada; preserve os demais trechos.
5. Confira se a instrução funciona para o ambiente descrito; não substitua evidências por expectativas.
6. Se a inconsistência estiver **somente na Wiki**, lembre-se de que a Wiki usa um repositório Git diferente (`patchd.wiki.git`): sua alteração **não** aparece no PR do código principal. Faça-a no fluxo de edição da Wiki com o responsável pela documentação.

Compare a alteração:

```bash
git diff -- README.md docs/
git diff --check
git status --short
```

O resultado esperado para a tarefa de documentação é um diff pequeno, sem `go.mod`, banco, arquivos gerados ou credenciais alterados.

### Roteiro alternativo: adicionar um teste de Go

Somente depois de identificar uma função pura existente e a expectativa de comportamento:

```bash
# Confirme o arquivo real antes de substituir o exemplo.
git ls-files '*_test.go'

# Execute o pacote que contém a função, adaptando o caminho.
go test ./CAMINHO/DO/PACOTE
```

Escreva um caso com dados sintéticos que demonstre o comportamento esperado. Em seguida:

```bash
# Somente se você alterou arquivos Go. Substitua pelo arquivo real.
gofmt -w CAMINHO/DO/ARQUIVO_test.go
go test ./CAMINHO/DO/PACOTE
go vet ./CAMINHO/DO/PACOTE
```

Se um teste falhar por indisponibilidade de PostgreSQL ou de outro serviço, registre a dependência e o limite. **Não** conecte a produção nem modifique o teste para fazê-lo parecer aprovado.

## 6. Autorrevisão antes do commit

Faça a verificação mesmo em tarefas pequenas:

```bash
git diff --check
git diff --stat
git diff
git status --short
```

Leia o `diff` como se fosse um revisor desconhecido: cada linha alterada é necessária? Há dados internos? Algum comando executa operações privilegiadas? A documentação aponta para um arquivo que realmente existe? O texto continua compreensível para um júnior?

Registre as validações sem inventar resultados:

| Verificação | Como reportar |
| --- | --- |
| `git diff --check` | **PASSOU** somente se o comando retornar sucesso |
| Comando/documento corrigido | **VALIDADO** se houver reprodução local; caso contrário **NÃO VALIDADO** |
| Teste Go | **PASSOU**, **FALHOU** ou **NÃO EXECUTADO**, com motivo |
| Windows / Linux / macOS | Informar somente plataformas efetivamente testadas |
| Revisão de segurança | Descrever se a alteração tem ou não efeitos privilegiados |

Nunca coloque nomes reais de máquinas, IPs internos, tokens, usuários, senhas, dados de inventário, chaves privadas ou logs sensíveis na Issue ou no PR público.

## 7. Prepare um commit legível

Em vez de `git add .`, adicione explicitamente **apenas** os arquivos do escopo:

```bash
# Exemplo: substitua o caminho pelo arquivo realmente alterado.
git add -- docs/ARQUIVO_VALIDADO.md
git diff --cached --check
git diff --cached --stat
git commit -m "docs: corrige orientacao de testes"
```

Se a mudança foi no `README.md`, adicione `README.md`; se foi em um teste, adicione o arquivo `*_test.go` correto. **Não** crie `ARQUIVO_VALIDADO.md` como parte do exercício — é um marcador a ser substituído pelo caminho da sua Issue.

Mensagem de commit recomendada: `tipo: descrição curta do resultado`, como `test: cobre entrada vazia no parser`. Evite mensagens vagas como `update` ou `fix stuff`.

## 8. Envie a branch e abra o Pull Request

```bash
git push -u origin docs/primeira-contribuicao
```

Abra [Pull Requests do patchd](https://github.com/tasantiago/patchd/pulls) e escolha **New pull request**. Confirme:

- **Base repository:** `tasantiago/patchd`;
- **Base branch:** normalmente `main`, depois de conferir a branch padrão;
- **Head/compare:** sua branch, em seu fork ou no repositório original conforme sua permissão.

Proposta de título: `docs: corrige orientação de testes em [arquivo]`.

O corpo precisa ter: relação com a Issue, problema anterior, mudança, arquivos afetados, comandos executados e resultados **reais**, risco e limitações. Use o [template de PR](https://github.com/tasantiago/patchd/blob/main/.github/PULL_REQUEST_TEMPLATE.md) **se ele existir na branch publicada**. O pacote da Wiki contém um modelo caso ainda não tenha sido adicionado ao repositório.

### Modelo de descrição de PR

```markdown
## Problema
Descreva o problema reproduzido e a referência à Issue.

## Mudança
- O que foi alterado.
- O que ficou fora do escopo.

## Validação
- Commit-base: <hash>
- `git diff --check`: <resultado real>
- Comando ou teste: <comando e resultado real>
- Não testado: <limitação, se houver>

## Riscos
- Efeito operacional: nenhum / descrever se houver.
- Dados sensíveis no diff: verificado.

## Rastreabilidade
Relacionado a #<NUMERO_DA_ISSUE>
```

Use `Closes #123` apenas quando o PR realmente resolver a Issue indicada; não copie números fictícios.

## 9. O que fazer com a revisão

Os comentários são parte da contribuição:

1. Leia a solicitação e confirme que entendeu o comportamento esperado.
2. Faça as correções **na mesma branch** do PR, preservando o escopo.
3. Repita as verificações afetadas e registre o resultado.
4. Faça um novo commit e `git push` para atualizar o PR.
5. Responda ao revisor explicando a mudança ou a dúvida técnica.

Um teste verde não substitui análise humana, especialmente quando a alteração toca contratos ou segurança. **Não** faça merge na branch principal sem a autorização e a revisão definidas pelos mantenedores.

## 10. Critérios de aceite da primeira contribuição

### Checklist do colaborador

- [ ] Escolhi uma Issue real ou uma proposta expressamente aprovada.
- [ ] Registrei o commit-base e o problema que vou resolver.
- [ ] Usei branch específica; não trabalhei diretamente em `main`.
- [ ] Minha mudança tem um objetivo e não altera recursos fora do escopo.
- [ ] Li o diff completo antes de fazer commit.
- [ ] Registrei verificações **executadas de fato** e limitações.
- [ ] O PR explica problema, solução, testes, riscos e vínculo com a Issue.
- [ ] Não incluí dados internos, segredos nem operações inseguras.
- [ ] Solicitei revisão e respondi aos comentários.

### Rubrica do mantenedor

| Dimensão | Satisfatório quando… |
| --- | --- |
| Contexto | Há evidência de problema/necessidade e link para requisito ou Issue |
| Escopo | A alteração é pequena e altera somente o necessário |
| Correção | Instrução ou código atende ao comportamento acordado |
| Qualidade | Verificações cabíveis e limitações estão registradas com transparência |
| Segurança | Não há segredo, dado sensível ou efeito operacional não aprovado |
| Colaboração | PR compreensível e retorno à revisão respeitoso e técnico |

**A formação está concluída quando** o colaborador consegue entregar autonomamente um PR revisável e explicar seu raciocínio técnico. A aprovação ou o merge são decisões do mantenedor; não são presumidos nem exigidos para comprovar o aprendizado.

## 11. Depois da trilha júnior

A próxima formação é a [Trilha pleno](https://github.com/tasantiago/patchd/wiki/Trilha-pleno), que deverá abordar mudanças com interfaces entre componentes, testes de integração, evolução de contratos e segurança. O caminho sugerido é repetir o ciclo Issue → PR com um teste unitário real e, depois, assumir uma mudança com dependência isolada e avaliação de compatibilidade.

---

### Referências

- [Como contribuir com o patchd](https://github.com/tasantiago/patchd/wiki/Como-contribuir)
- [Segurança no desenvolvimento](https://github.com/tasantiago/patchd/wiki/Seguranca-no-desenvolvimento)
- [Primeiras issues](https://github.com/tasantiago/patchd/wiki/Primeiras-issues)
- [GitHub Docs — Contribuindo com um projeto](https://docs.github.com/pt/get-started/exploring-projects-on-github/contributing-to-a-project)
- [GitHub Docs — Branches, forks, commits e Pull Requests](https://docs.github.com/pt/pull-requests/concepts/writing-code-for-a-project)
- [GitHub Docs — Criando PR a partir de fork](https://docs.github.com/en/pull-requests/how-tos/create-pull-requests/creating-a-pull-request-from-a-fork)


**Próxima fase:** [Trilha pleno — Módulo 1: arquitetura e contratos](https://github.com/tasantiago/patchd/wiki/Trilha-pleno-01-Arquitetura-e-contratos).

## Exemplo prático adicional — primeiro PR documental verificável

**Issue exemplo:** “Melhorar a explicação do comportamento de timeout na documentação de comunicação”. Primeiro comprove qual arquivo contém a orientação atual e se ela está incompleta.

```bash
git switch main
git pull --ff-only origin main
git switch -c docs/explicar-timeout
git grep -n -i 'timeout' -- docs '*.md'
# Edite o arquivo REAL identificado, depois:
git diff --check
git diff --stat
git status --short
```

Adicione somente os arquivos intencionalmente modificados e abra PR com **problema, mudança, evidência e limites**. Não altere código privilegiado na primeira contribuição. Se sua conta não tiver acesso de escrita, faça fork e ajuste o remoto antes do push conforme o fluxo oficial de contribuição.
