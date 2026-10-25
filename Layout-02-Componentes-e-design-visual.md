# Layout — Aula 2: componentes, legibilidade e identidade visual

[Voltar ao módulo de layout](https://github.com/tasantiago/patchd/wiki/Modulo-edicao-de-layout)

## 1. Antes de criar um componente, procure um existente

Tabelas, filtros, cartões de indicadores, modais de confirmação e badges de estado tendem a aparecer em múltiplas telas. Se cada colaborador implementar um estilo diferente, o painel fica incoerente. Por isso, o fluxo recomendado é:

1. Identificar padrões já usados na interface do commit analisado.
2. Localizar folhas de estilo, componentes e utilitários reais.
3. Reaproveitar classes/variáveis existentes, se houver.
4. Propor uma nova abstração **somente** se reduzir duplicação comprovada.
5. Documentar estados e comportamento antes de escrever CSS.

## 2. Design tokens (padrão proposto, não implementado)

Caso o projeto ainda não possua tokens, uma proposta mínima pode ser:

```css
/* Exemplo DIDÁTICO. Não substitua tokens existentes sem aprovação. */
:root {
  --ui-space-1: 0.25rem;
  --ui-space-2: 0.5rem;
  --ui-space-3: 0.75rem;
  --ui-space-4: 1rem;
  --ui-radius: 0.5rem;
  --ui-text: #1f2937;
  --ui-background: #ffffff;
  --ui-focus: #1d4ed8;
}

.ui-panel {
  padding: var(--ui-space-4);
  border-radius: var(--ui-radius);
  background: var(--ui-background);
  color: var(--ui-text);
}

.ui-panel :focus-visible {
  outline: 3px solid var(--ui-focus);
  outline-offset: 2px;
}
```

Cores de status (`aplicado`, `pendente`, `falhou`, `desconhecido`) devem usar **texto e/ou ícones com rótulos acessíveis**, e não apenas cor. Verifique contraste entre texto e fundo. Tokens, classes e exemplos devem ser adaptados ao framework e estilo já encontrados.

## 3. Componentes prioritários no patchd

| Componente | Dados necessários | Estados que precisam existir |
| --- | --- | --- |
| Tabela de dispositivos | ID, nome autorizado, último contato | carregando, vazia, erro, desatualizada |
| Indicador de compliance | valor, fonte, horário, regra | conforme, não conforme, desconhecido/não avaliável |
| Status de job | identificador, estado, última evidência | pendente, em execução, falha, confirmação incompleta |
| Filtro e pesquisa | texto, critérios, paginação | sem resultado, filtro ativo, erro |
| Formulário administrativo | campos permitidos por perfil | inválido, sem permissão, conflito, salvo |
| Confirmação de ação crítica | alvo, escopo, ação e consequências | revisão de escopo, confirmação, cancelamento |

Esses itens são **candidatos de interface** provenientes do domínio funcional do projeto. Sua existência exata e nome de tela precisam ser verificados no checkout atual.

## 4. Exemplo: estado desconhecido não deve virar sucesso

**Situação:** a fonte de inventário está indisponível. O usuário vê um badge verde “Atualizado”. Isso é um erro de comunicação de estado, mesmo que o CSS esteja correto.

**Contrato visual proposto:**

```text
Status: Não foi possível avaliar
Motivo: coleta indisponível
Última evidência válida: [horário, se fornecido pela API]
Ação: Atualizar a consulta [apenas se disponível/permitida]
```

A interface **não inventa** última coleta, CVE resolvida ou número de patches. Se o servidor só retornar `unknown`, o texto deve respeitar esse significado. Mudanças de significado exigem discussão de contrato com a equipe de backend.

## 5. Padrões para formulários

- Campo obrigatório deve ter indicação textual, rótulo e mensagem de erro específica.
- Erro deve ficar próximo ao campo ou no resumo com referência ao campo.
- Feedback de sucesso só aparece após confirmação real do servidor.
- Botões que geram operações perigosas devem indicar claramente a ação e a consequência.
- Não colocar secrets, tokens ou IPs internos em exemplos e capturas.
- Não usar apenas placeholder como rótulo de campo.

## 6. Exemplo mínimo de semântica acessível

```html
<!-- Estrutura ilustrativa, não template do patchd -->
<section aria-labelledby="title-device-list">
  <h2 id="title-device-list">Dispositivos</h2>
  <p role="status" aria-live="polite">12 resultados encontrados.</p>
  <table>
    <caption>Inventário visível para o perfil atual</caption>
    <thead><tr><th scope="col">Dispositivo</th><th scope="col">Estado</th></tr></thead>
    <tbody>
      <tr><th scope="row">EXEMPLO-01</th><td>Não avaliado</td></tr>
    </tbody>
  </table>
</section>
```

A marcação acima precisa ser adaptada à tecnologia real. Ao renderizar conteúdo dinâmico, utilize escape seguro do framework ou do `html/template`; não concatene valores externos em HTML.

## 7. Atividade de análise

Escolha uma tela real em homologação e documente:

- elementos inconsistentes ou repetidos;
- nomenclatura de estados divergente do domínio;
- padrões de espaçamento e hierarquia;
- contraste, foco e indicação de erros;
- proposta de melhoria **sem** alterar a autorização do servidor.

**Entregável:** especificação de um componente com aparência, estados, dados de entrada, acessibilidade e testes associados.

**Próxima:** [Aula 3 — Fluxo de edição](https://github.com/tasantiago/patchd/wiki/Layout-03-Fluxo-de-edicao).  
**Referências:** [MDN — CSS custom properties](https://developer.mozilla.org/en-US/docs/Web/CSS/CSS_cascading_variables/Using_CSS_custom_properties), [WCAG 2.2](https://www.w3.org/TR/WCAG22/).

## Prática guiada — estados visuais e semânticos de inventário

**Exemplo didático de HTML**, independente de framework. Adapte ao template/componente real somente após localizá-lo. O servidor continua responsável por autorização.

```html
<section aria-labelledby="inventario-titulo">
  <h2 id="inventario-titulo">Inventário de equipamentos</h2>
  <p id="inventario-estado" role="status" aria-live="polite">
    Coleta indisponível. Verifique a última atualização.
  </p>
  <button type="button">Tentar novamente</button>
</section>
```

`role="status"` pode anunciar mudanças de estado sem roubar o foco. Não declare que há zero atualizações quando a consulta falhou. O botão só deve aparecer se existir uma operação de consulta novamente permitida pelo contrato, com tratamento de erro e limite de tentativas.

### Exemplo CSS — adaptação a larguras menores

```css
/* Demonstração isolada: não substituir classes reais sem análise. */
.tabela-inventario {
  max-width: 100%;
  overflow-x: auto;
}
.tabela-inventario table { border-collapse: collapse; width: 100%; }
.tabela-inventario th,
.tabela-inventario td { padding: .75rem; text-align: left; }
.botao-acao:focus-visible {
  outline: 3px solid #175cd3;
  outline-offset: 2px;
}
@media (max-width: 48rem) {
  .painel-filtros { display: grid; grid-template-columns: 1fr; }
}
```

**Como conferir:** abra DevTools, simule uma largura de 375 px e faça Tab por todos os controles. Texto não deve ser cortado e o botão de ação não pode ficar inacessível. Se houver scroll horizontal na tabela, esse mecanismo deve estar perceptível e utilizável pelo teclado.

### Matriz de mensagens (exemplo de produto)

| Entrada | Texto adequado | Texto inadequado |
| --- | --- | --- |
| `loading` | "Buscando equipamentos..." | "Nenhum equipamento" |
| `empty` com resposta válida | "Nenhum resultado para estes filtros" | "Erro no servidor" |
| `forbidden` | "Você não tem permissão para consultar estes dados" | "Lista vazia" |
| `error` | "Não foi possível carregar. Tente novamente" | "Tudo conforme" |
| `unknown` | "Não há evidência suficiente" | "Atualizado" |

**Fonte de avaliação de acessibilidade:** [WCAG 2.2](https://www.w3.org/TR/WCAG22/). Use contraste e foco adequados e não dependa apenas de cores para comunicar estado.
