# Layout — Aula 4: qualidade, acessibilidade e aprovação

[Voltar ao módulo de layout](https://github.com/tasantiago/patchd/wiki/Modulo-edicao-de-layout)

## 1. Como saber que a interface ficou melhor?

Uma mudança de aparência não se torna correta apenas porque ficou mais bonita. Para o patchd, ela deve facilitar leitura de estado de ativos, evitar decisões operacionais erradas e preservar autorização e rastreabilidade.

## 2. Matriz de validação

| Dimensão | Como testar | Critério |
| --- | --- | --- |
| Desktop | viewport ampla em navegador moderno | conteúdo completo, filtros acessíveis, colunas legíveis |
| Largura estreita | viewport móvel no DevTools e dispositivo, quando disponível | sem ações invisíveis ou rolagem horizontal imprevisível |
| Teclado | Tab, Shift+Tab, Enter, Espaço, Esc conforme controle | ordem de foco coerente e foco visível |
| Leitor de tela | testes manuais com ferramenta disponível | rótulos e estados comunicados por semântica |
| Contraste | avaliação de texto, foco e ícones | aplicar WCAG para contraste pertinente |
| Estados | vazio, erro, carregando, acesso negado, sem evidência | texto não contradiz o contrato |
| Formulário | inválido, conflito, cancelamento, confirmação | usuário compreende o que ocorreu |
| Segurança | usuário com permissão limitada | servidor continua negando ações indevidas |
| Internacionalização | textos, datas e números | idioma e formato consistentes |
| Regressão | outras telas que usam estilo comum | estilos compartilhados não quebram outras páginas |

## 3. Casos que costumam falhar em revisão

### Caso A — badge verde para estado sem inventário

**Falha:** a interface pinta `unknown` como verde porque interpreta valor ausente como `false` na condição “há falha?”.  
**Correção de engenharia:** representar explicitamente o estado `desconhecido`, sem inventar conformidade.  
**Teste:** fixture com ausência de coleta deve resultar em mensagem de avaliação indisponível.

### Caso B — botão desapareceu, mas API aceita operação

**Falha:** o desenvolvedor oculta `Executar` para o perfil leitor, mas o endpoint não valida autorização.  
**Correção de engenharia:** revisar backend e bloquear o merge até existir teste negativo de autorização.  
**Teste:** requisição autenticada sem a permissão de executar deve ser negada pelo servidor.

### Caso C — tabela quebra em celular

**Falha:** uma tabela grande desaparece sob uma coluna lateral fixa.  
**Correção de engenharia:** priorizar colunas essenciais e oferecer rolagem horizontal deliberada, descrições e alternativa de detalhes.  
**Teste:** verificar campos obrigatórios e ações em viewport estreita, sem perda de acesso por teclado.

## 4. Critérios de aprovação do mantenedor

O mantenedor deve conseguir responder:

1. A UI expressa fielmente a fonte de verdade do servidor?
2. A alteração está confinada à apresentação ou exige contrato novo?
3. Os estados de erro, ausência, carregamento e permissão estão claros?
4. A interface funciona com teclado e em larguras diferentes?
5. Há regressão em outras telas que reutilizam componente/estilo?
6. Capturas e fixtures não contêm dados internos?
7. Testes executados e não executados estão diferenciados?
8. O PR é reversível sem degradar migração ou API?

## 5. Atividade final

**Entrega recomendada:** um PR para melhorar uma tela de **consulta** real, sem afetar instalação de software, firmware, campanhas nem autorização. O PR deve incluir mapa técnico da tela, descrição do contrato, evidências antes/depois e testes. A aprovação da formação depende de revisão do mantenedor, não apenas de checklist marcado.

## 6. Referências

- [Web Content Accessibility Guidelines (WCAG) 2.2](https://www.w3.org/TR/WCAG22/)
- [MDN — Responsive design](https://developer.mozilla.org/en-US/docs/Learn_web_development/Core/CSS_layout/Responsive_Design)
- [OWASP — Cross-Site Scripting Prevention](https://cheatsheetseries.owasp.org/cheatsheets/Cross_Site_Scripting_Prevention_Cheat_Sheet.html)
- [OWASP — Broken Access Control](https://owasp.org/Top10/2021/A01_2021-Broken_Access_Control/)
- [Como contribuir](https://github.com/tasantiago/patchd/wiki/Como-contribuir)

**Voltar:** [Índice do módulo de layout](https://github.com/tasantiago/patchd/wiki/Modulo-edicao-de-layout).

## Prática de revisão — duas versões da mesma tela

**Cenário fictício:** um badge “Conforme” é mostrado para um computador cuja última coleta falhou. O revisor deve impedir que `null`, `undefined` ou erro de API sejam convertidos em sucesso visual.

Exemplo JavaScript **didático** de mapeamento conservador:

```javascript
function rotuloCompliance(avaliacao) {
  if (!avaliacao || avaliacao.evidenciaValida !== true) {
    return "Não avaliado";
  }
  if (avaliacao.conforme === true) return "Conforme";
  if (avaliacao.conforme === false) return "Não conforme";
  return "Não avaliado";
}
```

**Teste manual:** experimente `{conforme: true, evidenciaValida: true}`, `{conforme: false, evidenciaValida: true}`, `{conforme: true, evidenciaValida: false}` e `null`. Os textos esperados são, respectivamente, **Conforme**, **Não conforme**, **Não avaliado** e **Não avaliado**. Os nomes dos campos são fictícios.

### Miniroteiro de acessibilidade em 10 minutos

1. Usando apenas o teclado, alcance menu, filtros, tabela e ação principal.
2. Observe se o foco permanece visível (inclusive dentro de painéis roláveis).
3. Amplie o navegador para 200% e confira quebra de texto e ausência de sobreposição.
4. Verifique se “Pendente” e “Concluído” são distinguíveis **sem cor**.
5. Faça o leitor de tela anunciar mensagem de erro e contagem de resultados, se houver ferramenta disponível.
6. Repita com usuário sem autorização e confirme que a API bloqueia acesso.

**Evidência de aceite:** commit e PR; antes/depois com dados anônimos; casos de erro, vazio e 403; riscos de regressão; resultado dos testes existentes. Não declare “acessível” apenas porque passou um teste automático.
