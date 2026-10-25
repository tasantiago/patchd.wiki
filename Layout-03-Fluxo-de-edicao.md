# Layout — Aula 3: editar uma tela, do diagnóstico ao Pull Request

[Voltar ao módulo de layout](https://github.com/tasantiago/patchd/wiki/Modulo-edicao-de-layout)

## 1. Exemplo de demanda

**Problema:** uma tela exibe uma lista vazia, mas não diferencia ausência de resultados de falha na coleta ou ausência de permissão. **Resultado esperado:** mensagens coerentes para cada estado, preservando comportamento da API e a autorização.

Essa é uma atividade proposta; localize primeiro uma tela com esse comportamento no código real. Não abra uma Issue alegando que o defeito existe se ele não foi reproduzido.

## 2. Fluxo de implementação

```mermaid
flowchart TD
  A[Reproduzir em homologação] --> B[Mapear rota, dados e componente]
  B --> C[Definir estados e critérios de aceite]
  C --> D[Implementar alteração mínima]
  D --> E[Testar estados, teclado e tela pequena]
  E --> F[Comparar antes e depois]
  F --> G[PR e revisão]
```

### Passo A — criar branch e registrar contexto

```bash
git status --short
git rev-parse --short HEAD
git switch -c ui/diferenciar-estados-da-lista
```

Se houver alterações locais de outra tarefa, não misture os trabalhos: comunique-se com o mantenedor e crie uma branch apropriada após preservar suas mudanças.

### Passo B — localizar arquivos e relações

Use o mapa da [Aula 1](https://github.com/tasantiago/patchd/wiki/Layout-01-Mapeamento-da-interface). Anote arquivos exatos de componente/template, serviço HTTP, strings, estilos e testes. Evite criar diretórios novos por conveniência sem verificar a estrutura existente.

### Passo C — definir a matriz de estados

| Entrada do componente | Mensagem/ação visível | Expectativa |
| --- | --- | --- |
| carregando | indicador de progresso com rótulo | não mostrar tabela vazia como definitiva |
| resposta válida sem itens | “Nenhum resultado para os filtros” | oferecer limpar filtros se aplicável |
| falha de transporte | “Não foi possível carregar” | não inventar ausência de dispositivos |
| HTTP 401 | instrução de sessão expirada | não exibir dados protegidos |
| HTTP 403 | “Acesso não autorizado para esta ação” | não sugerir contornar permissão |
| dado atrasado/antigo | mostrar origem e horário fornecidos | não apresentar como estado atual |

**Atenção:** são exemplos de apresentação. O mapeamento deve usar o contrato confirmado na versão atual, não inventar resposta `401` se a tela não usa esse fluxo.

### Passo D — alterar somente a camada visual

Não reduza validações na API para fazer a tela “funcionar”. Não altere condições de habilitação de ações críticas sem revisar permissões. Caso surja necessidade de mudar um payload, registre em Issue e combine com o responsável pela API.

### Passo E — validar

Se existir toolchain JS, descubra os scripts em `package.json` antes de executar (`npm run`/equivalente); se os templates forem Go, valide os testes dos handlers e a renderização correspondente. Como verificações gerais do repositório Go:

```bash
go test ./...
go vet ./...
git diff --check
git diff --stat
```

Se os testes dependerem de integrações indisponíveis, indique precisamente quais passaram, falharam ou não foram executados. Não marque como aprovado o que não foi executado.

## 3. Evidências de revisão

- Commit base e branch.
- Capturas **antes/depois** com dados exclusivamente sintéticos.
- Uma captura desktop e uma em viewport estreita.
- Evidência de navegação pelo teclado.
- Estados: normal, vazio, carregando, sem permissão, erro e dado atrasado quando relevantes.
- Resultado dos testes com comando e status.
- Descrição de contratos/API não alterados.

### Modelo de descrição do PR

```markdown
## Motivo
Melhorar a interpretação dos estados da tela [caminho confirmado].

## Alteração
- [descrição curta]
- [componente/template real]

## O que não mudou
Sem alterações no significado dos estados, permissões ou jobs.

## Evidências
- Antes/depois: [anexos com dados sintéticos]
- Desktop/mobile: [anexos]
- Testes: `...` — passou/falhou/não executado

## Riscos e rollback
- [risco]
- Reverter commit de UI, observando se houve mudança de contrato
```

## 4. Checklist de código

- [ ] Cada texto de estado corresponde a um estado validado da API.
- [ ] Não criei HTML inseguro a partir de entradas não confiáveis.
- [ ] Não alterei proteção de rotas nem políticas para “habilitar o botão”.
- [ ] CSS evita colisões com outras telas.
- [ ] Sem informação sensível nas capturas, logs ou fixtures.
- [ ] Mudança pequena e facilmente reversível.

**Próxima:** [Aula 4 — Qualidade e revisão](https://github.com/tasantiago/patchd/wiki/Layout-04-Qualidade-e-revisao).

## Prática detalhada — implementar o estado da lista sem tocar na autorização

O código abaixo é um **exemplo didático em JavaScript** que mostra a transformação entre resposta HTTP e estado visual. A URL de API, o formato do retorno e os componentes não foram confirmados no projeto; não copie diretamente para produção.

```javascript
async function consultarLista(url, signal) {
  try {
    const resposta = await fetch(url, { signal, credentials: "same-origin" });
    if (resposta.status === 403) return { tipo: "forbidden", itens: [] };
    if (!resposta.ok) return { tipo: "error", itens: [] };

    const dados = await resposta.json();
    if (!Array.isArray(dados)) return { tipo: "error", itens: [] };
    return dados.length === 0
      ? { tipo: "empty", itens: [] }
      : { tipo: "ready", itens: dados };
  } catch (erro) {
    if (erro?.name === "AbortError") return { tipo: "cancelled", itens: [] };
    return { tipo: "error", itens: [] };
  }
}
```

Em uma API real, a lista pode vir dentro de um objeto (`{items: [...]}`), possuir paginação ou utilizar outro formato. **Confirme o contrato** antes de adaptar o exemplo. Uma resposta 401 deve encaminhar o fluxo de autenticação definido pelo aplicativo, não ser mascarada como lista vazia.

### Roteiro de validação reproduzível

1. Abra o painel de rede do navegador e filtre pela requisição associada à tela.
2. Execute uma consulta normal. Anote o status HTTP, o campo que contém a lista e o resultado exibido.
3. Em homologação e com autorização, teste uma consulta que retorne lista vazia de verdade.
4. Simule falha de rede pela ferramenta de desenvolvimento e confira o estado `error`.
5. Teste com perfil restrito e verifique o **403 do servidor** e a mensagem da interface.
6. Confirme que a tentativa de forjar um botão ou chamar a API diretamente não contorna autorização.
7. Faça `git diff --check` e inclua evidências dos estados no PR (com dados anonimizados).

**Resultado esperado:** uma pessoa operadora consegue distinguir ausência de dados, erro técnico e ausência de permissão. A interface não altera permissões, inventário nem resultados dos jobs.

### Exemplo de teste de regressão (matriz)

| Caso | HTTP | Corpo | Estado esperado |
| --- | --- | --- | --- |
| A | 200 | `[]` | `empty` |
| B | 200 | `[ {...} ]` | `ready` |
| C | 403 | qualquer | `forbidden` |
| D | 503 | indisponível | `error` |
| E | sem resposta | timeout/conexão | `error` |

O formato de corpo é ilustrativo. Configure os mocks conforme a API real e a biblioteca de testes já adotada.
